package agent_test

import (
    "context"
    "crypto/ecdsa"
    "encoding/json"
    "fmt"
    "math/big"
    "os"
    "strconv"
    "strings"
    "testing"
    "time"
    bindings "github.com/horizonlabs/pulsarfi-backend/src/abi"
    "github.com/horizonlabs/pulsarfi-backend/src/auth"
    "github.com/horizonlabs/pulsarfi-backend/src/config"
    "github.com/horizonlabs/pulsarfi-backend/src/contracts"
    "github.com/horizonlabs/pulsarfi-backend/src/repository"
    "github.com/horizonlabs/pulsarfi-backend/src/service"
    "github.com/horizonlabs/pulsarfi-backend/src/service/agent/orchestrator"
    agenttask "github.com/horizonlabs/pulsarfi-backend/src/service/agent/task"
    "github.com/horizonlabs/pulsarfi-backend/src/service/realtime"

    "github.com/ethereum/go-ethereum"
    "github.com/ethereum/go-ethereum/accounts/abi"
    "github.com/ethereum/go-ethereum/accounts/abi/bind"
    "github.com/ethereum/go-ethereum/common"
    "github.com/ethereum/go-ethereum/common/hexutil"
    "github.com/ethereum/go-ethereum/common/math"
    "github.com/ethereum/go-ethereum/core/types"
    "github.com/ethereum/go-ethereum/crypto"
    "github.com/ethereum/go-ethereum/ethclient"
    "github.com/ethereum/go-ethereum/signer/core/apitypes"
    "github.com/google/uuid"
    "github.com/joho/godotenv"
)

const approveABI = `[{"name":"approve","type":"function","inputs":[{"name":"spender","type":"address"},{"name":"amount","type":"uint256"}],"outputs":[{"name":"","type":"bool"}]}]`

func TestLiveAgentAsTool_ArmAndExecute(t *testing.T) {
    taskIDText := os.Getenv("LIVE_ARM_TASK_ID")
    if os.Getenv("LIVE_AGENT_FLOW") != "1" || taskIDText == "" {
        t.Skip("set LIVE_AGENT_FLOW=1 and LIVE_ARM_TASK_ID=<task id>: this test signs and sends real testnet transactions")
    }

    taskID, err := strconv.ParseInt(taskIDText, 10, 64)
    if err != nil {
        t.Fatalf("LIVE_ARM_TASK_ID: %v", err)
    }

    if err := godotenv.Load("../../../.env"); err != nil {
        t.Logf("no .env loaded (%v), relying on already-exported environment", err)
    }

    ctx := context.Background()

    signerEnv, err := godotenv.Read("../../../../smart-contract/.env")
    if err != nil {
        t.Fatalf("read smart-contract/.env: %v", err)
    }

    privateKey, err := crypto.HexToECDSA(strings.TrimPrefix(strings.TrimSpace(signerEnv["DEMO_INVESTOR_RETAIL_PRIVATE_KEY"]), "0x"))
    if err != nil {
        t.Fatalf("DEMO_INVESTOR_RETAIL_PRIVATE_KEY is missing or malformed")
    }

    signer := crypto.PubkeyToAddress(privateKey.PublicKey)

    db, err := config.NewDatabase(os.Getenv("DATABASE_URL"))
    if err != nil {
        t.Fatalf("connect db: %v", err)
    }

    repos := repository.NewRegistry(db)
    registry := service.NewRegistry(service.Config{Repos: repos})
    if registry.AgentTask == nil || registry.AgentChat == nil {
        t.Fatal("agent services disabled: check the DeepSeek, Alchemy, agent wallet and task manager settings in .env")
    }

    task, found, err := repos.AgentTask.FindByID(ctx, taskID)
    if err != nil || !found {
        t.Fatalf("task %d not found: %v", taskID, err)
    }

    if !strings.EqualFold(task.WalletAddress, signer.Hex()) {
        t.Fatalf("refusing to sign: task %d belongs to %s, the key belongs to %s", taskID, task.WalletAddress, signer.Hex())
    }

    if !task.IsActionable || task.ArmedAt != nil || task.OnChainTaskID == nil {
        t.Fatalf("task %d is not an unarmed, actionable, on-chain Task", taskID)
    }

    var trigger struct {
        Side string `json:"side"`
        Ticker string `json:"resolved_ticker"`
        BudgetIDRX string `json:"confirmed_budget_idrx"`
    }

    if err := json.Unmarshal([]byte(*task.TriggerDescription), &trigger); err != nil || trigger.Side != "buy" || trigger.BudgetIDRX == "" || trigger.Ticker == "" {
        t.Fatalf("this test only arms a buy Task with a confirmed IDRX budget, got side=%q budget=%q", trigger.Side, trigger.BudgetIDRX)
    }

    budgetIDRX, ok := new(big.Int).SetString(trigger.BudgetIDRX, 10)
    if !ok {
        t.Fatalf("budget %q is not a number", trigger.BudgetIDRX)
    }

    rawBudget := new(big.Int).Mul(budgetIDRX, big.NewInt(100)) // IDRX has 2 decimals

    chatID := chatOfTask(t, repos, taskID)
    stored, hasPause, _ := registry.AgentChat.CheckPointStore.GetInterruptID(ctx, chatID.String())
    if !hasPause || !strings.HasPrefix(stored, "arm|") {
        t.Fatalf("task %d has no Arm pause waiting (%q): ExecuteTask could not resume it", taskID, stored)
    }

    conn := newCaptureConn()
    go realtime.Default().Serve(conn, &auth.Claims{WalletAddress: signer.Hex(), Role: "user"})
    defer close(conn.incoming)
    conn.subscribe(orchestrator.ChatStreamTopic(chatID))

    idrx := common.HexToAddress(os.Getenv("IDRX_ADDRESS"))
    manager := common.HexToAddress(os.Getenv("AGENT_TASK_MANAGER_ADDRESS"))

    client, err := ethclient.DialContext(ctx, os.Getenv("ALCHEMY_RPC_URL"))
    if err != nil {
        t.Fatalf("dial rpc: %v", err)
    }

    duration := int64(24 * 60 * 60)
    deadline := time.Now().Add(15 * time.Minute).Unix()
    ownerSignature := signTradePermission(t, ctx, client, privateKey, manager, uint64(*task.OnChainTaskID), trigger.Ticker, rawBudget, duration, deadline)

    arm, err := registry.AgentTask.ArmTask(ctx, taskID, signer.Hex(), agenttask.ArmTaskInput{
        TotalBudget: rawBudget.String(),
        DurationSec: duration,
        TokenAddress: idrx.Hex(),
        Side: contracts.TradeSideBuy,
        Ticker: trigger.Ticker,
        OwnerSignature: ownerSignature,
        SignatureDeadline: deadline,
    })
    if err != nil {
        t.Fatalf("ArmTask: %v", err)
    }

    t.Logf("[arm] granted trade permission: on_chain_task_id=%d total_budget_raw=%s", arm.OnChainTaskID, arm.TotalBudget)

    approveHash := sendApprove(t, ctx, client, privateKey, signer, idrx, manager, rawBudget)
    t.Logf("[approve] confirmed on-chain: https://sepolia.arbiscan.io/tx/%s", approveHash)

    started := time.Now()
    result, err := registry.AgentTask.ExecuteTask(ctx, taskID, signer.Hex())
    if err != nil {
        t.Fatalf("ExecuteTask: %v", err)
    }

    summary := summarize(conn.drain())
    t.Logf("[execute] took %s, status=%s, trades=%d", time.Since(started).Round(time.Second), result.Status, len(result.Trades))
    t.Logf("[execute] reply: %s", strings.TrimSpace(result.Reply))
    t.Logf("[execute] live events after Arm: %v | reply_delta chunks=%d | thinking=%v", summary.eventTypes, summary.replyDeltas, summary.thinking)
    t.Logf("[execute] tool_calls: %v", summary.toolCalls)
    t.Logf("[execute] sub_tasks (last snapshot): %v", summary.subTasks)
    for _, trade := range result.Trades {
        t.Logf("[execute] trade: %s", fmt.Sprintf("%+v", trade))
    }

    rows, _ := repos.AgentSubTask.FindByTaskID(ctx, taskID)
    var steps []string
    for _, row := range rows {
        steps = append(steps, row.Agent+"/"+row.StepName)
    }

    t.Logf("[execute] persisted sub task chain: %v", steps)

    if result.Status != "executed" || len(result.Trades) == 0 {
        t.Errorf("expected an executed trade, got status=%q trades=%d", result.Status, len(result.Trades))
    }

    if summary.thinking["executor"] == 0 {
        t.Errorf("expected Comet's thinking to stream live after Arm, got %v", summary.thinking)
    }

    if found, _ := registry.AgentChat.CheckPointStore.Has(ctx, chatID.String()); found {
        t.Errorf("the checkpoint must be gone after the execution")
    }
}

func signTradePermission(t *testing.T, ctx context.Context, client *ethclient.Client, key *ecdsa.PrivateKey, manager common.Address, onChainTaskID uint64, ticker string, totalBudget *big.Int, duration int64, deadline int64) string {
    chainID, err := client.ChainID(ctx)
    if err != nil {
        t.Fatalf("read chain id: %v", err)
    }

    caller, err := bindings.NewAgentTaskManagerCaller(manager, client)
    if err != nil {
        t.Fatalf("bind AgentTaskManager: %v", err)
    }

    owner := crypto.PubkeyToAddress(key.PublicKey)
    nonce, err := caller.Nonces(&bind.CallOpts{Context: ctx}, owner)
    if err != nil {
        t.Fatalf("read owner nonce: %v", err)
    }

    typedData := apitypes.TypedData{
        Types: apitypes.Types{
            "EIP712Domain": {
                {Name: "name", Type: "string"},
                {Name: "version", Type: "string"},
                {Name: "chainId", Type: "uint256"},
                {Name: "verifyingContract", Type: "address"},
            },
            "TradePermission": {
                {Name: "taskId", Type: "uint256"},
                {Name: "side", Type: "uint8"},
                {Name: "tickerHash", Type: "bytes32"},
                {Name: "totalBudget", Type: "uint256"},
                {Name: "duration", Type: "uint256"},
                {Name: "maxAmountPerTrade", Type: "uint256"},
                {Name: "cooldownInterval", Type: "uint256"},
                {Name: "nonce", Type: "uint256"},
                {Name: "deadline", Type: "uint256"},
            },
        },
        PrimaryType: "TradePermission",
        Domain: apitypes.TypedDataDomain{
            Name: "PulsarFi AgentTaskManager",
            Version: "1",
            ChainId: (*math.HexOrDecimal256)(chainID),
            VerifyingContract: manager.Hex(),
        },
        Message: apitypes.TypedDataMessage{
            "taskId": new(big.Int).SetUint64(onChainTaskID).String(),
            "side": "0",
            "tickerHash": crypto.Keccak256Hash([]byte(ticker)).Hex(),
            "totalBudget": totalBudget.String(),
            "duration": strconv.FormatInt(duration, 10),
            "maxAmountPerTrade": "0",
            "cooldownInterval": "0",
            "nonce": nonce.String(),
            "deadline": strconv.FormatInt(deadline, 10),
        },
    }

    digest, _, err := apitypes.TypedDataAndHash(typedData)
    if err != nil {
        t.Fatalf("hash trade permission: %v", err)
    }

    signature, err := crypto.Sign(digest, key)
    if err != nil {
        t.Fatalf("sign trade permission: %v", err)
    }

    signature[64] += 27

    return hexutil.Encode(signature)
}

func chatOfTask(t *testing.T, repos *repository.Registry, taskID int64) uuid.UUID {
    t.Helper()
    message, found, err := repos.AgentChatMessage.FindByUIRefTaskID(context.Background(), taskID)
    if err != nil || !found {
        t.Fatalf("no chat message references task %d: %v", taskID, err)
    }

    return message.ChatID
}

func sendApprove(t *testing.T, ctx context.Context, client *ethclient.Client, key *ecdsa.PrivateKey, from, token, spender common.Address, amount *big.Int) string {
    t.Helper()
    parsed, err := abi.JSON(strings.NewReader(approveABI))
    if err != nil {
        t.Fatalf("abi: %v", err)
    }

    data, err := parsed.Pack("approve", spender, amount)
    if err != nil {
        t.Fatalf("pack approve: %v", err)
    }

    chainID, err := client.ChainID(ctx)
    if err != nil || chainID.Int64() != 421614 {
        t.Fatalf("refusing to send: expected Arbitrum Sepolia (421614), got %v (%v)", chainID, err)
    }

    nonce, err := client.PendingNonceAt(ctx, from)
    if err != nil {
        t.Fatalf("nonce: %v", err)
    }

    tip, err := client.SuggestGasTipCap(ctx)
    if err != nil {
        t.Fatalf("tip: %v", err)
    }

    head, err := client.HeaderByNumber(ctx, nil)
    if err != nil {
        t.Fatalf("header: %v", err)
    }

    feeCap := new(big.Int).Add(new(big.Int).Mul(head.BaseFee, big.NewInt(2)), tip)
    gas, err := client.EstimateGas(ctx, ethereum.CallMsg{From: from, To: &token, Data: data})
    if err != nil {
        t.Fatalf("estimate gas (the approve would revert): %v", err)
    }

    transaction := types.NewTx(&types.DynamicFeeTx{
        ChainID: chainID, Nonce: nonce, GasTipCap: tip, GasFeeCap: feeCap, Gas: gas * 12 / 10, To: &token, Data: data,
    })
    signed, err := types.SignTx(transaction, types.LatestSignerForChainID(chainID), key)
    if err != nil {
        t.Fatalf("sign: %v", err)
    }

    if err := client.SendTransaction(ctx, signed); err != nil {
        t.Fatalf("send approve: %v", err)
    }

    receipt, err := bind.WaitMined(ctx, client, signed)
    if err != nil || receipt.Status != types.ReceiptStatusSuccessful {
        t.Fatalf("approve did not succeed on-chain: %v", err)
    }

    return signed.Hash().Hex()
}
