package model

import (
    "time"
)

type TimelockOperation struct {
    OperationID string `gorm:"column:operation_id;primaryKey" json:"operation_id"`
    CallIndex int `gorm:"column:call_index;primaryKey" json:"call_index"`
    Target string `gorm:"column:target" json:"target"`
    Selector string `gorm:"column:selector" json:"selector"`
    ActionLabel string `gorm:"column:action_label" json:"action_label"`
    Calldata string `gorm:"column:calldata" json:"calldata"`
    ScheduledBlock int64 `gorm:"column:scheduled_block" json:"scheduled_block"`
    ReadyAt time.Time `gorm:"column:ready_at" json:"ready_at"`
    Status string `gorm:"column:status" json:"status"`
    TransactionHash string `gorm:"column:transaction_hash" json:"transaction_hash"`
    CreatedAt time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
    UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

func (TimelockOperation) TableName() string { return "timelock_operations" }
