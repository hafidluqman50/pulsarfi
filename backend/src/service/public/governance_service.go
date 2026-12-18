package public

import (
    "context"
    "fmt"
    "time"
    "github.com/horizonlabs/pulsarfi-backend/src/repository"
)

type PendingGovernanceOperation struct {
    ID string `json:"id"`
    OperationID string `json:"operation_id"`
    CallIndex int `json:"call_index"`
    Target string `json:"target"`
    ActionLabel string `json:"action_label"`
    ReadyAt time.Time `json:"ready_at"`
    Status string `json:"status"`
}

type GovernanceService struct {
    Operations *repository.TimelockOperationRepository
}

func (service *GovernanceService) ListPendingOperations(ctx context.Context) ([]PendingGovernanceOperation, error) {
    operations, err := service.Operations.FindScheduled(ctx)
    if err != nil {
        return nil, fmt.Errorf("governance: load scheduled operations: %w", err)
    }

    pendingOperations := make([]PendingGovernanceOperation, 0, len(operations))
    for _, operation := range operations {
        pendingOperations = append(pendingOperations, PendingGovernanceOperation{
            ID: fmt.Sprintf("%s-%d", operation.OperationID, operation.CallIndex),
            OperationID: operation.OperationID,
            CallIndex: operation.CallIndex,
            Target: operation.Target,
            ActionLabel: operation.ActionLabel,
            ReadyAt: operation.ReadyAt,
            Status: operation.Status,
        })
    }

    return pendingOperations, nil
}
