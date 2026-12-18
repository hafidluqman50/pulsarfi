package task

import (
    "context"
    "fmt"
    "log/slog"
    "math/big"
    "net/http"
    "time"
    "github.com/horizonlabs/pulsarfi-backend/src/app/core"
    "github.com/horizonlabs/pulsarfi-backend/src/contracts"
    "github.com/horizonlabs/pulsarfi-backend/src/model"
    "github.com/horizonlabs/pulsarfi-backend/src/service/agent/subtask"

    "github.com/ethereum/go-ethereum/common/hexutil"
)

type ArmTaskInput struct {
    TotalBudget string `json:"total_budget"`
    DurationSec int64 `json:"duration_sec"`
    TokenAddress string `json:"token_address"`
    MaxAmountPerTrade string `json:"max_amount_per_trade,omitempty"`
    CooldownInterval uint32 `json:"cooldown_interval,omitempty"`
    IsRecurring bool `json:"is_recurring,omitempty"`

    Side contracts.TradeSide `json:"side,omitempty"`
    Ticker string `json:"ticker,omitempty"`
    OwnerSignature string `json:"-"`
    SignatureDeadline int64 `json:"-"`
}

type ArmTaskResult struct {
    OnChainTaskID int64 `json:"on_chain_task_id"`
    TokenAddress string `json:"token_address,omitempty"`
    TotalBudget string `json:"total_budget,omitempty"`
}

// ctx: request context.
// taskID: off-chain task id.
// walletAddress: authenticated task owner.
// input: arm terms plus the owner's EIP-712 trade permission signature.
func (service *TaskService) ArmTask(ctx context.Context, taskID int64, walletAddress string, input ArmTaskInput) (ArmTaskResult, error) {
    task, err := service.loadOwnedTask(ctx, taskID, walletAddress)
    if err != nil {
        return ArmTaskResult{}, err
    }

    if task.OnChainTaskID == nil {
        return ArmTaskResult{}, fmt.Errorf("agent: task %d has no on-chain id", taskID)
    }

    onChainTaskID := uint64(*task.OnChainTaskID)

    if task.IsActionable {
        err = service.grantTradePermission(ctx, taskID, onChainTaskID, input)
        if err != nil {
            return ArmTaskResult{}, err
        }

        err = service.recordArmed(ctx, task, onChainTaskID, input.TotalBudget)
        if err != nil {
            slog.ErrorContext(ctx, "agent: record armed sub task failed", "task_id", taskID, "error", err)
        }
    }

    err = service.recordPendingSubTasks(ctx, taskID, onChainTaskID)
    if err != nil {
        slog.ErrorContext(ctx, "agent: catch-up recordSubTasks failed, leaving for retry", "task_id", taskID, "error", err)
    }

    return ArmTaskResult{OnChainTaskID: int64(onChainTaskID), TokenAddress: input.TokenAddress, TotalBudget: input.TotalBudget}, nil
}

func (service *TaskService) grantTradePermission(ctx context.Context, taskID int64, onChainTaskID uint64, input ArmTaskInput) error {
    permission, err := service.validateTradePermission(input)
    if err != nil {
        return err
    }

    err = service.Chain.GrantTradePermission(ctx, onChainTaskID, permission)
    if err != nil {
        return fmt.Errorf("agent: on-chain grantTradePermission: %w", err)
    }

    return service.saveArmedGuardrails(ctx, taskID, input, permission.Duration)
}

func (service *TaskService) validateTradePermission(input ArmTaskInput) (contracts.TradePermission, error) {
    if input.Side != contracts.TradeSideBuy && input.Side != contracts.TradeSideSell {
        return contracts.TradePermission{}, &core.AppError{Message: "agent: trade permission side must be buy or sell", StatusCode: http.StatusUnprocessableEntity}
    }

    if input.Ticker == "" {
        return contracts.TradePermission{}, &core.AppError{Message: "agent: trade permission ticker is required", StatusCode: http.StatusUnprocessableEntity}
    }

    if input.SignatureDeadline <= time.Now().Unix() {
        return contracts.TradePermission{}, &core.AppError{Message: "agent: trade permission signature expired", StatusCode: http.StatusUnprocessableEntity}
    }

    ownerSignature, err := hexutil.Decode(input.OwnerSignature)
    if err != nil || len(ownerSignature) == 0 {
        return contracts.TradePermission{}, &core.AppError{Message: "agent: trade permission owner signature is invalid", StatusCode: http.StatusUnprocessableEntity, Cause: err}
    }

    return contracts.TradePermission{
        Side: input.Side,
        Ticker: input.Ticker,
        TotalBudget: input.TotalBudget,
        Duration: time.Duration(input.DurationSec) * time.Second,
        MaxAmountPerTrade: input.MaxAmountPerTrade,
        CooldownInterval: input.CooldownInterval,
        Deadline: time.Unix(input.SignatureDeadline, 0),
        OwnerSignature: ownerSignature,
    }, nil
}

func (service *TaskService) saveArmedGuardrails(ctx context.Context, taskID int64, input ArmTaskInput, duration time.Duration) error {
    armedAt := time.Now()

    var nextRunAt *time.Time
    if input.IsRecurring && input.CooldownInterval > 0 {
        scheduledRun := armedAt.Add(time.Duration(input.CooldownInterval) * time.Second)
        nextRunAt = &scheduledRun
    }

    var horizonExpiresAt *time.Time
    if input.DurationSec > 0 {
        horizonEnd := armedAt.Add(duration)
        horizonExpiresAt = &horizonEnd
    }

    var maximumAmountPerTrade int64
    if input.MaxAmountPerTrade != "" {
        parsed, ok := new(big.Int).SetString(input.MaxAmountPerTrade, 10)
        if ok {
            maximumAmountPerTrade = parsed.Int64()
        }
    }

    err := service.Tasks.SetArmedWithGuardrails(ctx, taskID, armedAt, input.IsRecurring, int32(input.CooldownInterval), maximumAmountPerTrade, nextRunAt, horizonExpiresAt)
    if err != nil {
        return fmt.Errorf("agent: permission granted on-chain for task %d but persisting armed guardrails failed: %w", taskID, err)
    }

    return nil
}

func (service *TaskService) recordArmed(ctx context.Context, task model.AgentTask, onChainTaskID uint64, totalBudget string) error {
    summary := ""
    if task.Summary != nil {
        summary = *task.Summary
    }

    recorder, err := subtask.NewSubTaskRecorder(ctx, service.SubTasks, service.Chain, onChainTaskID, task.ID, summary, task.WalletAddress)
    if err != nil {
        return fmt.Errorf("agent: build subtask recorder for armed step: %w", err)
    }

    _, err = recorder.Record(ctx, "supervisor", "armed", "done", fmt.Sprintf("Armed on-chain with budget %s.", totalBudget), "", nil)

    return err
}

func (service *TaskService) recordPendingSubTasks(ctx context.Context, taskID int64, onChainTaskID uint64) error {
    allRows, err := service.SubTasks.FindByTaskID(ctx, taskID)
    if err != nil {
        return err
    }

    pendingRows := make([]model.AgentSubTask, 0, len(allRows))
    for _, row := range allRows {
        if !row.RecordedOnChain {
            pendingRows = append(pendingRows, row)
        }
    }

    return service.recordSubTasks(ctx, onChainTaskID, pendingRows)
}

func (service *TaskService) recordSubTasks(ctx context.Context, onChainTaskID uint64, rows []model.AgentSubTask) error {
    if len(rows) == 0 {
        return nil
    }

    _, transactionHash, err := service.Chain.RecordSubTasks(ctx, onChainTaskID, rows)
    if err != nil {
        return err
    }

    rowIDs := make([]int64, len(rows))
    for rowIndex, row := range rows {
        rowIDs[rowIndex] = row.ID
    }

    return service.SubTasks.MarkRecordedOnChain(ctx, rowIDs, transactionHash)
}
