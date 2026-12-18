package public

import (
    "log/slog"
    "github.com/horizonlabs/pulsarfi-backend/src/http/response"

    "github.com/gin-gonic/gin"
)

func GetPendingGovernanceHandler(c *gin.Context) {
    if publicGovernanceSvc == nil {
        response.InternalError(c, "service not configured")
        return
    }

    pendingOperations, err := publicGovernanceSvc.ListPendingOperations(c.Request.Context())
    if err != nil {
        slog.ErrorContext(c.Request.Context(), "governance: list pending operations failed", "error", err)
        response.InternalError(c, "failed to fetch pending governance operations")
        return
    }

    response.OK(c, "pending governance operations retrieved", pendingOperations)
}
