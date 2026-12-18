package indexer_test

import (
    "context"
    "math/big"
    "os"
    "strings"
    "testing"
    "time"
    bindings "github.com/horizonlabs/pulsarfi-backend/src/abi"
    "github.com/horizonlabs/pulsarfi-backend/src/config"
    "github.com/horizonlabs/pulsarfi-backend/src/model"
    "github.com/horizonlabs/pulsarfi-backend/src/repository"
    "github.com/horizonlabs/pulsarfi-backend/src/service/indexer"

    "github.com/ethereum/go-ethereum/accounts/abi/bind"
    "github.com/ethereum/go-ethereum/common"
    "github.com/ethereum/go-ethereum/crypto"
    "github.com/ethereum/go-ethereum/ethclient"
)

const anvilDefaultPrivateKey = "ac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80"

const timelockTestDelaySeconds = 60

type timelockHarness struct {
    ctx context.Context
    client *ethclient.Client
    transactor *bind.TransactOpts
    timelockAddress common.Address
    timelock *bindings.TimelockController
    deployBlock uint64
    repositories *repository.Registry
}

func TestTimelockIndexer_RecordsScheduledCallWithReadyAtAndLabel(t *testing.T) {
    harness := newTimelockHarness(t)

    operationID, scheduledBlock := harness.scheduleUpdateDelay(t, big.NewInt(120), [32]byte{1})
    harness.mineBlocks(t, 6)

    service := harness.startIndexer(t)
    defer service.Stop()

    operation := harness.waitForScheduledOperation(t, operationID)

    if operation.ActionLabel != "updateDelay" {
        t.Fatalf("expected action label %q, got %q", "updateDelay", operation.ActionLabel)
    }

    if operation.Target != strings.ToLower(harness.timelockAddress.Hex()) {
        t.Fatalf("expected target %s, got %s", strings.ToLower(harness.timelockAddress.Hex()), operation.Target)
    }

    header, err := harness.client.HeaderByNumber(harness.ctx, new(big.Int).SetUint64(scheduledBlock))
    if err != nil {
        t.Fatalf("read scheduled block header: %v", err)
    }

    expectedReadyAt := time.Unix(int64(header.Time)+timelockTestDelaySeconds, 0).UTC()
    if !operation.ReadyAt.UTC().Equal(expectedReadyAt) {
        t.Fatalf("expected ready_at %v, got %v", expectedReadyAt, operation.ReadyAt.UTC())
    }
}

func TestTimelockIndexer_DropsCancelledOperationFromPendingList(t *testing.T) {
    harness := newTimelockHarness(t)

    operationID, _ := harness.scheduleUpdateDelay(t, big.NewInt(180), [32]byte{2})
    harness.mineBlocks(t, 6)

    service := harness.startIndexer(t)
    defer service.Stop()

    harness.waitForScheduledOperation(t, operationID)

    transaction, err := harness.timelock.Cancel(harness.transactor, operationID)
    if err != nil {
        t.Fatalf("cancel operation: %v", err)
    }

    _, err = bind.WaitMined(harness.ctx, harness.client, transaction)
    if err != nil {
        t.Fatalf("wait cancel: %v", err)
    }

    harness.mineBlocks(t, 6)

    deadline := time.Now().Add(20 * time.Second)
    for time.Now().Before(deadline) {
        _, stillPending := harness.findScheduled(t, operationID)
        if !stillPending {
            return
        }

        time.Sleep(500 * time.Millisecond)
    }

    t.Fatalf("expected operation %x to leave the pending list after Cancelled", operationID)
}

func newTimelockHarness(t *testing.T) *timelockHarness {
    t.Helper()

    anvilURL := os.Getenv("ANVIL_RPC_URL")
    databaseURL := os.Getenv("TEST_DATABASE_URL")
    if anvilURL == "" || databaseURL == "" {
        t.Skip("ANVIL_RPC_URL and TEST_DATABASE_URL not set, skipping timelock indexer test")
    }

    ctx := context.Background()

    client, err := ethclient.DialContext(ctx, anvilURL)
    if err != nil {
        t.Fatalf("dial anvil: %v", err)
    }

    t.Cleanup(client.Close)

    db, err := config.NewDatabase(databaseURL)
    if err != nil {
        t.Fatalf("connect test database: %v", err)
    }

    migration, err := os.ReadFile("../../../migrations/027_create_timelock_operations.sql")
    if err != nil {
        t.Fatalf("read migration: %v", err)
    }

    err = db.Exec(string(migration)).Error
    if err != nil {
        t.Fatalf("apply migration: %v", err)
    }

    privateKey, err := crypto.HexToECDSA(anvilDefaultPrivateKey)
    if err != nil {
        t.Fatalf("parse anvil key: %v", err)
    }

    chainID, err := client.ChainID(ctx)
    if err != nil {
        t.Fatalf("read chain id: %v", err)
    }

    transactor, err := bind.NewKeyedTransactorWithChainID(privateKey, chainID)
    if err != nil {
        t.Fatalf("build transactor: %v", err)
    }

    deployer := crypto.PubkeyToAddress(privateKey.PublicKey)

    timelockAddress, transaction, timelock, err := bindings.DeployTimelockController(transactor, client, big.NewInt(timelockTestDelaySeconds), []common.Address{deployer}, []common.Address{deployer}, deployer)
    if err != nil {
        t.Fatalf("deploy timelock: %v", err)
    }

    receipt, err := bind.WaitMined(ctx, client, transaction)
    if err != nil {
        t.Fatalf("wait timelock deploy: %v", err)
    }

    repositories := repository.NewRegistry(db)

    t.Cleanup(func() {
        db.Where("target = ?", strings.ToLower(timelockAddress.Hex())).Delete(&model.TimelockOperation{})
        db.Exec("DELETE FROM transfer_indexer_checkpoints WHERE id = 2")
    })

    db.Exec("DELETE FROM transfer_indexer_checkpoints WHERE id = 2")

    return &timelockHarness{
        ctx: ctx,
        client: client,
        transactor: transactor,
        timelockAddress: timelockAddress,
        timelock: timelock,
        deployBlock: receipt.BlockNumber.Uint64(),
        repositories: repositories,
    }
}

func (harness *timelockHarness) scheduleUpdateDelay(t *testing.T, newDelay *big.Int, salt [32]byte) ([32]byte, uint64) {
    t.Helper()

    timelockABI, err := bindings.TimelockControllerMetaData.GetAbi()
    if err != nil {
        t.Fatalf("load timelock abi: %v", err)
    }

    calldata, err := timelockABI.Pack("updateDelay", newDelay)
    if err != nil {
        t.Fatalf("encode updateDelay: %v", err)
    }

    callOptions := &bind.CallOpts{Context: harness.ctx}

    operationID, err := harness.timelock.HashOperation(callOptions, harness.timelockAddress, big.NewInt(0), calldata, [32]byte{}, salt)
    if err != nil {
        t.Fatalf("hash operation: %v", err)
    }

    transaction, err := harness.timelock.Schedule(harness.transactor, harness.timelockAddress, big.NewInt(0), calldata, [32]byte{}, salt, big.NewInt(timelockTestDelaySeconds))
    if err != nil {
        t.Fatalf("schedule updateDelay: %v", err)
    }

    receipt, err := bind.WaitMined(harness.ctx, harness.client, transaction)
    if err != nil {
        t.Fatalf("wait schedule: %v", err)
    }

    return operationID, receipt.BlockNumber.Uint64()
}

func (harness *timelockHarness) mineBlocks(t *testing.T, blockCount int) {
    t.Helper()

    err := harness.client.Client().CallContext(harness.ctx, nil, "anvil_mine", blockCount)
    if err != nil {
        t.Fatalf("anvil_mine: %v", err)
    }
}

func (harness *timelockHarness) startIndexer(t *testing.T) *indexer.TimelockIndexerService {
    t.Helper()

    service, err := indexer.NewTimelockIndexerService(harness.repositories.TimelockOperation, harness.repositories.TransferCheckpoint, indexer.TimelockIndexerConfig{
        RPCURL: os.Getenv("ANVIL_RPC_URL"),
        TimelockAddress: harness.timelockAddress.Hex(),
        StartBlock: int64(harness.deployBlock),
        PollInterval: 500 * time.Millisecond,
        BatchSize: 1000,
        Confirmations: 1,
    })
    if err != nil {
        t.Fatalf("build timelock indexer: %v", err)
    }

    service.Start(harness.ctx)

    return service
}

func (harness *timelockHarness) waitForScheduledOperation(t *testing.T, operationID [32]byte) model.TimelockOperation {
    t.Helper()

    deadline := time.Now().Add(20 * time.Second)
    for time.Now().Before(deadline) {
        operation, found := harness.findScheduled(t, operationID)
        if found {
            return operation
        }

        time.Sleep(500 * time.Millisecond)
    }

    t.Fatalf("expected operation %x to be indexed as scheduled", operationID)

    return model.TimelockOperation{}
}

func (harness *timelockHarness) findScheduled(t *testing.T, operationID [32]byte) (model.TimelockOperation, bool) {
    t.Helper()

    operations, err := harness.repositories.TimelockOperation.FindScheduled(harness.ctx)
    if err != nil {
        t.Fatalf("list scheduled operations: %v", err)
    }

    for _, operation := range operations {
        if operation.OperationID == common.Hash(operationID).Hex() {
            return operation, true
        }
    }

    return model.TimelockOperation{}, false
}
