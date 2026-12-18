package taskrequest

import (
    "github.com/gin-gonic/gin"
)

type ArmRequest struct {
    TotalBudget string `json:"total_budget" binding:"required"`
    DurationSec int64 `json:"duration_sec" binding:"required,gt=0"`
    TokenAddress string `json:"token_address"`
    MaxAmountPerTrade string `json:"max_amount_per_trade"`
    CooldownInterval uint32 `json:"cooldown_interval"`
    IsRecurring bool `json:"is_recurring"`

    Side string `json:"side" binding:"omitempty,oneof=buy sell"`
    Ticker string `json:"ticker"`
    OwnerSignature string `json:"owner_signature" binding:"omitempty,startswith=0x"`
    SignatureDeadline int64 `json:"signature_deadline" binding:"omitempty,gt=0"`
}

func NewArmRequest(c *gin.Context) (ArmRequest, error) {
    var armRequest ArmRequest
    if err := c.ShouldBindJSON(&armRequest); err != nil {
        return ArmRequest{}, err
    }

    return armRequest, nil
}
