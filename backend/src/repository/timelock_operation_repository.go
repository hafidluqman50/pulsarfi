package repository

import (
    "context"
    "time"
    "github.com/horizonlabs/pulsarfi-backend/src/model"

    "gorm.io/gorm"
    "gorm.io/gorm/clause"
)

type TimelockOperationRepository struct {
    DB *gorm.DB
}

func (repository *TimelockOperationRepository) CreateIfMissing(ctx context.Context, operation model.TimelockOperation) error {
    return repository.DB.WithContext(ctx).
        Clauses(clause.OnConflict{DoNothing: true}).
        Create(&operation).Error
}

func (repository *TimelockOperationRepository) MarkCallExecuted(ctx context.Context, operationID string, callIndex int) error {
    return repository.DB.WithContext(ctx).
        Model(&model.TimelockOperation{}).
        Where("operation_id = ? AND call_index = ?", operationID, callIndex).
        Updates(map[string]any{"status": "executed", "updated_at": time.Now()}).Error
}

func (repository *TimelockOperationRepository) MarkOperationCancelled(ctx context.Context, operationID string) error {
    return repository.DB.WithContext(ctx).
        Model(&model.TimelockOperation{}).
        Where("operation_id = ? AND status = ?", operationID, "scheduled").
        Updates(map[string]any{"status": "cancelled", "updated_at": time.Now()}).Error
}

func (repository *TimelockOperationRepository) FindScheduled(ctx context.Context) ([]model.TimelockOperation, error) {
    var operations []model.TimelockOperation
    err := repository.DB.WithContext(ctx).
        Where("status = ?", "scheduled").
        Order("ready_at ASC, operation_id ASC, call_index ASC").
        Find(&operations).Error

    return operations, err
}
