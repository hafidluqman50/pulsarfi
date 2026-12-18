package task

import (
    "context"
    "log/slog"
    "time"
    "github.com/horizonlabs/pulsarfi-backend/src/model"
)

const (
    recordSubTasksGracePeriod = 2 * time.Minute
    subTaskRetryPollInterval = 1 * time.Minute
)

func (service *TaskService) RunSubTaskRetry(ctx context.Context) {
    service.retryUnconfirmedSubTasks(ctx)

    ticker := time.NewTicker(subTaskRetryPollInterval)
    defer ticker.Stop()

    for {
        select {
        case <-ctx.Done():
            return
        case <-ticker.C:
            service.retryUnconfirmedSubTasks(ctx)
        }
    }
}

func (service *TaskService) retryUnconfirmedSubTasks(ctx context.Context) {
    cutoff := time.Now().Add(-recordSubTasksGracePeriod)

    unconfirmedRows, err := service.SubTasks.FindUnconfirmed(ctx, cutoff)
    if err != nil {
        slog.ErrorContext(ctx, "subtask_retry: failed to load unconfirmed rows", "error", err)
        return
    }

    rowsByTaskID := map[int64][]model.AgentSubTask{}
    for _, row := range unconfirmedRows {
        rowsByTaskID[row.TaskID] = append(rowsByTaskID[row.TaskID], row)
    }

    for taskID, rows := range rowsByTaskID {
        task, found, err := service.Tasks.FindByID(ctx, taskID)
        if err != nil || !found || task.OnChainTaskID == nil {
            slog.ErrorContext(ctx, "subtask_retry: task missing or not armed, skipping", "task_id", taskID, "error", err)
            continue
        }

        err = service.recordSubTasks(ctx, uint64(*task.OnChainTaskID), rows)
        if err != nil {
            slog.ErrorContext(ctx, "subtask_retry: resubmit failed, will retry next tick", "task_id", taskID, "error", err)
        }
    }
}
