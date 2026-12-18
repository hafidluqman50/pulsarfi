package indexer

import (
    "context"
    "fmt"
    "log/slog"
    "math/big"
    "strings"
    "sync"
    "time"
    bindings "github.com/horizonlabs/pulsarfi-backend/src/abi"
    "github.com/horizonlabs/pulsarfi-backend/src/model"
    "github.com/horizonlabs/pulsarfi-backend/src/repository"

    "github.com/ethereum/go-ethereum"
    "github.com/ethereum/go-ethereum/accounts/abi/bind"
    "github.com/ethereum/go-ethereum/common"
    "github.com/ethereum/go-ethereum/core/types"
    "github.com/ethereum/go-ethereum/ethclient"
)

const (
    timelockCheckpointID = int64(2)
    timelockUnknownActionLabel = "unknown"
)

type TimelockIndexerConfig struct {
    RPCURL string
    TimelockAddress string
    StartBlock int64
    PollInterval time.Duration
    BatchSize int64
    Confirmations int64
}

type TimelockIndexerService struct {
    Operations *repository.TimelockOperationRepository
    Checkpoints *repository.TransferIndexerCheckpointRepository
    Config TimelockIndexerConfig

    client *ethclient.Client
    timelock *bindings.TimelockControllerFilterer
    timelockAddress common.Address
    eventTopics []common.Hash
    actionLabels map[string]string
    blockTimes map[uint64]time.Time
    stopChannel chan struct{}
    stopOnce sync.Once
}

// operations: timelock operation repository.
// checkpoints: shared indexer checkpoint repository; the timelock cursor uses row id 2.
// indexerConfig: RPC URL, timelock address, start block and polling settings.
func NewTimelockIndexerService(operations *repository.TimelockOperationRepository, checkpoints *repository.TransferIndexerCheckpointRepository, indexerConfig TimelockIndexerConfig) (*TimelockIndexerService, error) {
    timelockABI, err := bindings.TimelockControllerMetaData.GetAbi()
    if err != nil {
        return nil, fmt.Errorf("timelock_indexer: load timelock abi: %w", err)
    }

    service := &TimelockIndexerService{
        Operations: operations,
        Checkpoints: checkpoints,
        Config: indexerConfig,
        timelockAddress: common.HexToAddress(indexerConfig.TimelockAddress),
        eventTopics: []common.Hash{
            timelockABI.Events["CallScheduled"].ID,
            timelockABI.Events["CallExecuted"].ID,
            timelockABI.Events["Cancelled"].ID,
        },
        blockTimes: map[uint64]time.Time{},
        stopChannel: make(chan struct{}),
    }

    service.actionLabels, err = service.loadActionLabels()
    if err != nil {
        return nil, err
    }

    return service, nil
}

func (service *TimelockIndexerService) Start(ctx context.Context) {
    if strings.TrimSpace(service.Config.RPCURL) == "" || !common.IsHexAddress(service.Config.TimelockAddress) {
        slog.WarnContext(ctx, "timelock_indexer: disabled, missing rpc url or timelock address")
        return
    }

    client, err := ethclient.DialContext(ctx, service.Config.RPCURL)
    if err != nil {
        slog.ErrorContext(ctx, "timelock_indexer: dial failed", "error", err)
        return
    }

    timelock, err := bindings.NewTimelockControllerFilterer(service.timelockAddress, client)
    if err != nil {
        client.Close()
        slog.ErrorContext(ctx, "timelock_indexer: bind timelock failed", "timelock", service.timelockAddress.Hex(), "error", err)
        return
    }

    service.client = client
    service.timelock = timelock

    go service.runLoop(ctx)
}

func (service *TimelockIndexerService) Stop() {
    service.stopOnce.Do(func() {
        close(service.stopChannel)
    })
}

func (service *TimelockIndexerService) IndexOnce(ctx context.Context) error {
    latestBlock, err := service.client.BlockNumber(ctx)
    if err != nil {
        return fmt.Errorf("timelock_indexer: read latest block: %w", err)
    }

    targetBlock := int64(latestBlock) - service.positiveOrDefault(service.Config.Confirmations, defaultConfirmations)
    if targetBlock < 0 {
        return nil
    }

    lastIndexedBlock, err := service.loadLastIndexedBlock(ctx)
    if err != nil {
        return err
    }

    if targetBlock <= lastIndexedBlock {
        return nil
    }

    toBlock := min(targetBlock, lastIndexedBlock+service.positiveOrDefault(service.Config.BatchSize, defaultBatchSize))

    err = service.indexRange(ctx, lastIndexedBlock+1, toBlock)
    if err != nil {
        return err
    }

    return service.Checkpoints.Upsert(ctx, timelockCheckpointID, toBlock)
}

func (service *TimelockIndexerService) runLoop(ctx context.Context) {
    defer service.client.Close()

    interval := service.Config.PollInterval
    if interval <= 0 {
        interval = defaultPollInterval
    }

    slog.InfoContext(ctx, "timelock_indexer: started", "timelock", service.timelockAddress.Hex(), "interval_ms", interval.Milliseconds())

    ticker := time.NewTicker(interval)
    defer ticker.Stop()

    service.indexAndLog(ctx)

    for {
        select {
        case <-service.stopChannel:
            slog.InfoContext(ctx, "timelock_indexer: stopped")
            return
        case <-ctx.Done():
            slog.InfoContext(ctx, "timelock_indexer: stopped")
            return
        case <-ticker.C:
            service.indexAndLog(ctx)
        }
    }
}

func (service *TimelockIndexerService) indexAndLog(ctx context.Context) {
    startedAt := time.Now()

    err := service.IndexOnce(ctx)
    if err != nil {
        slog.ErrorContext(ctx, "timelock_indexer: index run failed", "duration_ms", time.Since(startedAt).Milliseconds(), "error", err)
    }
}

func (service *TimelockIndexerService) loadLastIndexedBlock(ctx context.Context) (int64, error) {
    checkpoint, found, err := service.Checkpoints.FindByID(ctx, timelockCheckpointID)
    if err != nil {
        return 0, fmt.Errorf("timelock_indexer: load checkpoint: %w", err)
    }

    if found {
        return checkpoint.LastIndexedBlock, nil
    }

    return max(service.Config.StartBlock-1, -1), nil
}

func (service *TimelockIndexerService) indexRange(ctx context.Context, fromBlock int64, toBlock int64) error {
    eventLogs, err := service.client.FilterLogs(ctx, ethereum.FilterQuery{
        FromBlock: big.NewInt(fromBlock),
        ToBlock: big.NewInt(toBlock),
        Addresses: []common.Address{service.timelockAddress},
        Topics: [][]common.Hash{service.eventTopics},
    })
    if err != nil {
        return fmt.Errorf("timelock_indexer: filter logs %d-%d: %w", fromBlock, toBlock, err)
    }

    clear(service.blockTimes)

    for _, eventLog := range eventLogs {
        err = service.recordEvent(ctx, eventLog)
        if err != nil {
            return fmt.Errorf("timelock_indexer: record log tx=%s index=%d: %w", eventLog.TxHash.Hex(), eventLog.Index, err)
        }
    }

    return nil
}

func (service *TimelockIndexerService) recordEvent(ctx context.Context, eventLog types.Log) error {
    if len(eventLog.Topics) == 0 {
        return nil
    }

    switch eventLog.Topics[0] {
    case service.eventTopics[0]:
        return service.recordScheduled(ctx, eventLog)
    case service.eventTopics[1]:
        return service.recordExecuted(ctx, eventLog)
    case service.eventTopics[2]:
        return service.recordCancelled(ctx, eventLog)
    default:
        return nil
    }
}

func (service *TimelockIndexerService) recordScheduled(ctx context.Context, eventLog types.Log) error {
    event, err := service.timelock.ParseCallScheduled(eventLog)
    if err != nil {
        return fmt.Errorf("decode CallScheduled: %w", err)
    }

    blockTime, err := service.loadBlockTime(ctx, eventLog.BlockNumber)
    if err != nil {
        return err
    }

    selector := ""
    if len(event.Data) >= 4 {
        selector = common.Bytes2Hex(event.Data[:4])
    }

    return service.Operations.CreateIfMissing(ctx, model.TimelockOperation{
        OperationID: common.Hash(event.Id).Hex(),
        CallIndex: int(event.Index.Int64()),
        Target: strings.ToLower(event.Target.Hex()),
        Selector: "0x" + selector,
        ActionLabel: service.labelAction(selector),
        Calldata: "0x" + common.Bytes2Hex(event.Data),
        ScheduledBlock: int64(eventLog.BlockNumber),
        ReadyAt: blockTime.Add(time.Duration(event.Delay.Int64()) * time.Second),
        Status: "scheduled",
        TransactionHash: eventLog.TxHash.Hex(),
    })
}

func (service *TimelockIndexerService) recordExecuted(ctx context.Context, eventLog types.Log) error {
    event, err := service.timelock.ParseCallExecuted(eventLog)
    if err != nil {
        return fmt.Errorf("decode CallExecuted: %w", err)
    }

    return service.Operations.MarkCallExecuted(ctx, common.Hash(event.Id).Hex(), int(event.Index.Int64()))
}

func (service *TimelockIndexerService) recordCancelled(ctx context.Context, eventLog types.Log) error {
    event, err := service.timelock.ParseCancelled(eventLog)
    if err != nil {
        return fmt.Errorf("decode Cancelled: %w", err)
    }

    return service.Operations.MarkOperationCancelled(ctx, common.Hash(event.Id).Hex())
}

func (service *TimelockIndexerService) loadBlockTime(ctx context.Context, blockNumber uint64) (time.Time, error) {
    cachedTime, found := service.blockTimes[blockNumber]
    if found {
        return cachedTime, nil
    }

    header, err := service.client.HeaderByNumber(ctx, new(big.Int).SetUint64(blockNumber))
    if err != nil {
        return time.Time{}, fmt.Errorf("read block %d header: %w", blockNumber, err)
    }

    blockTime := time.Unix(int64(header.Time), 0).UTC()
    service.blockTimes[blockNumber] = blockTime

    return blockTime, nil
}

func (service *TimelockIndexerService) labelAction(selector string) string {
    label, found := service.actionLabels[selector]
    if !found {
        return timelockUnknownActionLabel
    }

    return label
}

func (service *TimelockIndexerService) positiveOrDefault(value int64, fallback int64) int64 {
    if value <= 0 {
        return fallback
    }

    return value
}

func (service *TimelockIndexerService) loadActionLabels() (map[string]string, error) {
    actionLabels := map[string]string{}
    for _, metadata := range []*bind.MetaData{bindings.PulsarProtocolMetaData, bindings.AgentTaskManagerMetaData, bindings.TimelockControllerMetaData} {
        contractABI, err := metadata.GetAbi()
        if err != nil {
            return nil, fmt.Errorf("timelock_indexer: load action abi: %w", err)
        }

        for _, method := range contractABI.Methods {
            actionLabels[common.Bytes2Hex(method.ID)] = method.Name
        }
    }

    return actionLabels, nil
}
