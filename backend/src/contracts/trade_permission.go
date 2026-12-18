package contracts

import (
    "time"
)

type TradePermission struct {
    Side TradeSide
    Ticker string
    TotalBudget string
    Duration time.Duration
    MaxAmountPerTrade string
    CooldownInterval uint32

    Deadline time.Time
    OwnerSignature []byte
}
