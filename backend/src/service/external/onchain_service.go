package external

import (
    "context"
    "fmt"
    "math/big"
    "strings"
    "sync"
    "github.com/horizonlabs/pulsarfi-backend/src/abi"
    agentcore "github.com/horizonlabs/pulsarfi-backend/src/app/core/agent"
    "github.com/horizonlabs/pulsarfi-backend/src/config"
    "github.com/horizonlabs/pulsarfi-backend/src/contracts"
    "github.com/horizonlabs/pulsarfi-backend/src/model"

    "github.com/ethereum/go-ethereum/accounts/abi/bind"
    "github.com/ethereum/go-ethereum/common"
    "github.com/ethereum/go-ethereum/crypto"
    "github.com/ethereum/go-ethereum/ethclient"
)

const onchainSummaryMaximumLength = 300

type OnchainService struct {
    contract *abi.AgentTaskManager
    ethClient *ethclient.Client
    transactor *bind.TransactOpts
    submissionLock sync.Mutex
}

// ctx: dial and chain id lookup context.
// onchainConfig: RPC URL, agent wallet key and AgentTaskManager address.
func NewOnchainService(ctx context.Context, onchainConfig config.OnchainConfig) (*OnchainService, error) {
    ethClient, err := ethclient.DialContext(ctx, onchainConfig.RPCURL)
    if err != nil {
        return nil, fmt.Errorf("onchain: dial rpc: %w", err)
    }

    privateKey, err := crypto.HexToECDSA(onchainConfig.AgentWalletPrivateKey)
    if err != nil {
        return nil, fmt.Errorf("onchain: parse agent wallet private key: %w", err)
    }

    chainID, err := ethClient.ChainID(ctx)
    if err != nil {
        return nil, fmt.Errorf("onchain: fetch chain id: %w", err)
    }

    transactor, err := bind.NewKeyedTransactorWithChainID(privateKey, chainID)
    if err != nil {
        return nil, fmt.Errorf("onchain: build transactor: %w", err)
    }

    contract, err := abi.NewAgentTaskManager(common.HexToAddress(onchainConfig.AgentTaskManager), ethClient)
    if err != nil {
        return nil, fmt.Errorf("onchain: bind contract: %w", err)
    }

    return &OnchainService{contract: contract, ethClient: ethClient, transactor: transactor}, nil
}

func (service *OnchainService) CreateTask(ctx context.Context, owner string, isActionable bool, summary string, promptHash [32]byte) (uint64, error) {
    service.submissionLock.Lock()
    defer service.submissionLock.Unlock()

    transaction, err := service.contract.CreateTask(service.transactOptions(ctx), common.HexToAddress(owner), isActionable, summary, promptHash)
    if err != nil {
        return 0, fmt.Errorf("onchain: createTask: %w", err)
    }

    receipt, err := bind.WaitMined(ctx, service.ethClient, transaction)
    if err != nil {
        return 0, fmt.Errorf("onchain: wait createTask: %w", err)
    }

    for _, receiptLog := range receipt.Logs {
        event, err := service.contract.ParseTaskCreated(*receiptLog)
        if err == nil {
            return event.TaskId.Uint64(), nil
        }
    }

    return 0, fmt.Errorf("onchain: createTask: TaskCreated event not found in receipt %s", transaction.Hash())
}

func (service *OnchainService) MarkActionable(ctx context.Context, onChainTaskID uint64) error {
    service.submissionLock.Lock()
    defer service.submissionLock.Unlock()

    transaction, err := service.contract.MarkActionable(service.transactOptions(ctx), new(big.Int).SetUint64(onChainTaskID))
    if err != nil {
        return fmt.Errorf("onchain: markActionable: %w", err)
    }

    _, err = bind.WaitMined(ctx, service.ethClient, transaction)

    return err
}

// ctx: request context.
// onChainTaskID: AgentTaskManager task id.
// permission: the terms the task owner signed, the deadline and the owner's EIP-712 signature.
func (service *OnchainService) GrantTradePermission(ctx context.Context, onChainTaskID uint64, permission contracts.TradePermission) error {
    service.submissionLock.Lock()
    defer service.submissionLock.Unlock()

    taskID := new(big.Int).SetUint64(onChainTaskID)

    existing, err := service.contract.TradePermissions(&bind.CallOpts{Context: ctx}, taskID)
    if err == nil && existing.ExpiresAt > 0 {
        return nil
    }

    terms, err := service.toPermissionTerms(permission)
    if err != nil {
        return err
    }

    deadline := big.NewInt(permission.Deadline.Unix())

    transaction, err := service.contract.GrantTradePermission(service.transactOptions(ctx), taskID, terms, deadline, permission.OwnerSignature)
    if err != nil {
        return fmt.Errorf("onchain: grantTradePermission: %w", err)
    }

    _, err = bind.WaitMined(ctx, service.ethClient, transaction)

    return err
}

func (service *OnchainService) RecordSubTasks(ctx context.Context, onChainTaskID uint64, rows []model.AgentSubTask) ([]uint64, string, error) {
    service.submissionLock.Lock()
    defer service.submissionLock.Unlock()

    records, err := service.toSubTaskRecords(onChainTaskID, rows)
    if err != nil {
        return nil, "", err
    }

    transaction, err := service.contract.RecordSubTasks(service.transactOptions(ctx), new(big.Int).SetUint64(onChainTaskID), records)
    if err != nil {
        return nil, "", fmt.Errorf("onchain: recordSubTasks: %w", err)
    }

    receipt, err := bind.WaitMined(ctx, service.ethClient, transaction)
    if err != nil {
        return nil, "", fmt.Errorf("onchain: wait recordSubTasks: %w", err)
    }

    subTaskIDs := make([]uint64, 0, len(rows))
    for _, receiptLog := range receipt.Logs {
        event, err := service.contract.ParseSubTaskRecorded(*receiptLog)
        if err != nil {
            continue
        }

        subTaskIDs = append(subTaskIDs, event.SubTaskId.Uint64())
    }

    if len(subTaskIDs) != len(rows) {
        return nil, "", fmt.Errorf("onchain: recordSubTasks: expected %d SubTaskRecorded events, got %d in receipt %s", len(rows), len(subTaskIDs), transaction.Hash())
    }

    return subTaskIDs, transaction.Hash().Hex(), nil
}

func (service *OnchainService) CancelTask(ctx context.Context, onChainTaskID uint64) error {
    service.submissionLock.Lock()
    defer service.submissionLock.Unlock()

    transaction, err := service.contract.CancelTask(service.transactOptions(ctx), new(big.Int).SetUint64(onChainTaskID))
    if err != nil {
        return fmt.Errorf("onchain: cancelTask: %w", err)
    }

    _, err = bind.WaitMined(ctx, service.ethClient, transaction)

    return err
}

// ctx: request context.
// onChainTaskID: AgentTaskManager task id.
// subTaskID: on-chain id of the recorded decide step.
// ticker: stock ticker; the contract derives the token from it.
// side: buy or sell.
// amount: raw input amount for the side.
// minimumOutputAmount: raw minimum output, must be above zero.
// summary: label stored in the trade record.
// reasoningHash: hash of the decide step reasoning.
func (service *OnchainService) ExecuteTrade(ctx context.Context, onChainTaskID uint64, subTaskID uint64, ticker string, side contracts.TradeSide, amount *big.Int, minimumOutputAmount *big.Int, summary string, reasoningHash [32]byte) (*agentcore.ExecuteTradeOutput, error) {
    service.submissionLock.Lock()
    defer service.submissionLock.Unlock()

    transaction, err := service.contract.ExecuteTrade(
        service.transactOptions(ctx),
        new(big.Int).SetUint64(onChainTaskID),
        new(big.Int).SetUint64(subTaskID),
        ticker,
        service.toTradeSide(side),
        amount,
        minimumOutputAmount,
        summary,
        reasoningHash,
    )
    if err != nil {
        return nil, fmt.Errorf("onchain: executeTrade: %w", err)
    }

    receipt, err := bind.WaitMined(ctx, service.ethClient, transaction)
    if err != nil {
        return nil, fmt.Errorf("onchain: wait executeTrade: %w", err)
    }

    for _, receiptLog := range receipt.Logs {
        event, err := service.contract.ParseTradeExecuted(*receiptLog)
        if err != nil {
            continue
        }

        output := &agentcore.ExecuteTradeOutput{
            TxHash: transaction.Hash().Hex(),
            TradeID: event.TradeId.Uint64(),
            BlockNumber: receipt.BlockNumber.Int64(),
            LogIndex: int(receiptLog.Index),
            Amount: amount,
            ReceivedAmount: minimumOutputAmount,
            ProtocolFee: big.NewInt(0),
        }

        tradeRecord, err := service.contract.Trades(&bind.CallOpts{Context: ctx}, event.TradeId)
        if err == nil && tradeRecord.Amount != nil && tradeRecord.Amount.Sign() > 0 {
            output.Amount = tradeRecord.Amount
        }

        if err == nil && tradeRecord.ReceivedAmount != nil && tradeRecord.ReceivedAmount.Sign() > 0 {
            output.ReceivedAmount = tradeRecord.ReceivedAmount
        }
        return output, nil
    }

    return nil, fmt.Errorf("onchain: executeTrade: TradeExecuted event not found in receipt %s", transaction.Hash())
}

func (service *OnchainService) TradePermissionRemaining(ctx context.Context, onChainTaskID uint) (string, error) {
    permission, err := service.contract.TradePermissions(&bind.CallOpts{Context: ctx}, new(big.Int).SetUint64(uint64(onChainTaskID)))
    if err != nil {
        return "", fmt.Errorf("onchain: tradePermissions: %w", err)
    }

    return new(big.Int).Sub(permission.TotalBudget, permission.UsedBudget).String(), nil
}

func (service *OnchainService) transactOptions(ctx context.Context) *bind.TransactOpts {
    options := *service.transactor
    options.Context = ctx

    return &options
}

func (service *OnchainService) toPermissionTerms(permission contracts.TradePermission) (abi.AgentTaskManagerTradePermissionTerms, error) {
    totalBudget, ok := new(big.Int).SetString(permission.TotalBudget, 10)
    if !ok {
        return abi.AgentTaskManagerTradePermissionTerms{}, fmt.Errorf("onchain: grantTradePermission: invalid total budget %q", permission.TotalBudget)
    }

    maximumAmountPerTrade := big.NewInt(0)
    if permission.MaxAmountPerTrade != "" {
        parsed, ok := new(big.Int).SetString(permission.MaxAmountPerTrade, 10)
        if !ok {
            return abi.AgentTaskManagerTradePermissionTerms{}, fmt.Errorf("onchain: grantTradePermission: invalid max amount per trade %q", permission.MaxAmountPerTrade)
        }

        maximumAmountPerTrade = parsed
    }

    return abi.AgentTaskManagerTradePermissionTerms{
        Side: service.toTradeSide(permission.Side),
        Ticker: permission.Ticker,
        TotalBudget: totalBudget,
        Duration: big.NewInt(int64(permission.Duration.Seconds())),
        MaxAmountPerTrade: maximumAmountPerTrade,
        CooldownInterval: big.NewInt(int64(permission.CooldownInterval)),
    }, nil
}

func (service *OnchainService) toSubTaskRecords(onChainTaskID uint64, rows []model.AgentSubTask) ([]abi.AgentTaskManagerSubTaskRecord, error) {
    records := make([]abi.AgentTaskManagerSubTaskRecord, 0, len(rows))
    for _, row := range rows {
        agent, err := service.toSubTaskAgent(row.Agent)
        if err != nil {
            return nil, err
        }

        status, err := service.toSubTaskStatus(row.Status)
        if err != nil {
            return nil, err
        }

        output := ""
        if row.Output != nil {
            output = *row.Output
        }

        records = append(records, abi.AgentTaskManagerSubTaskRecord{
            TaskId: new(big.Int).SetUint64(onChainTaskID),
            Agent: agent,
            StepName: row.StepName,
            Status: status,
            RoutingTarget: "",
            Summary: service.truncateSummary(row.Reasoning),
            ReasoningHash: crypto.Keccak256Hash([]byte(row.Reasoning)),
            OutputHash: crypto.Keccak256Hash([]byte(output)),
            DecisionHash: common.HexToHash(row.DecisionHash),
            PreviousDecisionHash: common.HexToHash(row.PrevDecisionHash),
        })
    }

    return records, nil
}

func (service *OnchainService) toSubTaskAgent(agentName string) (uint8, error) {
    switch strings.ToLower(agentName) {
    case "supervisor":
        return 0, nil
    case "analyzer":
        return 1, nil
    case "executor":
        return 2, nil
    default:
        return 0, fmt.Errorf("onchain: unknown agent %q", agentName)
    }
}

func (service *OnchainService) toSubTaskStatus(status string) (uint8, error) {
    switch strings.ToLower(status) {
    case "done":
        return 0, nil
    case "failed":
        return 1, nil
    case "needs_input":
        return 2, nil
    default:
        return 0, fmt.Errorf("onchain: unknown sub task status %q", status)
    }
}

func (service *OnchainService) toTradeSide(side contracts.TradeSide) uint8 {
    if side == contracts.TradeSideSell {
        return 1
    }

    return 0
}

func (service *OnchainService) truncateSummary(summary string) string {
    if len(summary) <= onchainSummaryMaximumLength {
        return summary
    }

    return summary[:onchainSummaryMaximumLength]
}
