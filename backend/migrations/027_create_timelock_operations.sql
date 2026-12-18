CREATE TABLE IF NOT EXISTS timelock_operations (
    operation_id VARCHAR(66) NOT NULL,
    call_index INTEGER NOT NULL,
    target VARCHAR(42) NOT NULL,
    selector VARCHAR(10) NOT NULL,
    action_label VARCHAR(100) NOT NULL,
    calldata TEXT NOT NULL,
    scheduled_block BIGINT NOT NULL,
    ready_at TIMESTAMP WITH TIME ZONE NOT NULL,
    status VARCHAR(20) NOT NULL,
    transaction_hash VARCHAR(66) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    PRIMARY KEY (operation_id, call_index),
    CONSTRAINT timelock_operations_status_check CHECK (status IN ('scheduled', 'executed', 'cancelled'))
);

CREATE INDEX IF NOT EXISTS idx_timelock_operations_status_ready_at ON timelock_operations(status, ready_at);
