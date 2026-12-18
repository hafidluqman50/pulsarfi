package agent

import (
    "errors"
    "log/slog"
    "strconv"
    "github.com/horizonlabs/pulsarfi-backend/src/app/core"
    agentcore "github.com/horizonlabs/pulsarfi-backend/src/app/core/agent"
    usermw "github.com/horizonlabs/pulsarfi-backend/src/http/middleware/user"
    taskrequest "github.com/horizonlabs/pulsarfi-backend/src/http/request/agent/task"
    "github.com/horizonlabs/pulsarfi-backend/src/http/response"
    "github.com/horizonlabs/pulsarfi-backend/src/contracts"
    "github.com/horizonlabs/pulsarfi-backend/src/service/agent/task"

    "github.com/gin-gonic/gin"
)

func ListTasksHandler(c *gin.Context) {
    if !ensureService(c) {
        return
    }

    claims, ok := usermw.Get(c)
    if !ok {
        response.Unauthorized(c, "authentication required")
        return
    }

    tasks, err := taskSvc.ListTasks(c.Request.Context(), claims.WalletAddress)
    if err != nil {
        response.InternalError(c, "failed to fetch tasks")
        return
    }

    response.OK(c, "tasks retrieved", tasks)
}

func GetActivityHandler(c *gin.Context) {
    if !ensureService(c) {
        return
    }

    claims, ok := usermw.Get(c)
    if !ok {
        response.Unauthorized(c, "authentication required")
        return
    }

    activityRows, err := taskSvc.GetActivity(c.Request.Context(), claims.WalletAddress)
    if err != nil {
        response.InternalError(c, "failed to fetch activity")
        return
    }

    response.OK(c, "activity retrieved", activityRows)
}

func ArmTaskHandler(c *gin.Context) {
    if !ensureService(c) {
        return
    }

    claims, ok := usermw.Get(c)
    if !ok {
        response.Unauthorized(c, "authentication required")
        return
    }

    taskID, err := strconv.ParseInt(c.Param("id"), 10, 64)
    if err != nil {
        response.BadRequest(c, "invalid task id")
        return
    }

    armRequest, err := taskrequest.NewArmRequest(c)
    if err != nil {
        response.BadRequest(c, err.Error())
        return
    }

    armResult, err := taskSvc.ArmTask(c.Request.Context(), taskID, claims.WalletAddress, task.ArmTaskInput{
        TotalBudget: armRequest.TotalBudget,
        DurationSec: armRequest.DurationSec,
        TokenAddress: armRequest.TokenAddress,
        MaxAmountPerTrade: armRequest.MaxAmountPerTrade,
        CooldownInterval: armRequest.CooldownInterval,
        IsRecurring: armRequest.IsRecurring,
        Side: contracts.TradeSide(armRequest.Side),
        Ticker: armRequest.Ticker,
        OwnerSignature: armRequest.OwnerSignature,
        SignatureDeadline: armRequest.SignatureDeadline,
    })
    var appError *core.AppError
    if errors.As(err, &appError) {
        c.AbortWithStatusJSON(appError.StatusCode, response.Body{StatusCode: appError.StatusCode, Message: appError.Message})
        return
    }

    if errors.Is(err, agentcore.ErrTaskNotFound) {
        response.NotFound(c, "task not found")
        return
    }

    if errors.Is(err, agentcore.ErrWalletMismatch) {
        response.Forbidden(c, "task does not belong to the authenticated wallet")
        return
    }

    if err != nil {
        slog.ErrorContext(c.Request.Context(), "agent: arm task failed", "task_id", taskID, "error", err)
        response.InternalError(c, "failed to arm task")
        return
    }

    response.OK(c, "task armed", armResult)
}

func DisarmTaskHandler(c *gin.Context) {
    if !ensureService(c) {
        return
    }

    claims, ok := usermw.Get(c)
    if !ok {
        response.Unauthorized(c, "authentication required")
        return
    }

    taskID, err := strconv.ParseInt(c.Param("id"), 10, 64)
    if err != nil {
        response.BadRequest(c, "invalid task id")
        return
    }

    err = taskSvc.DisarmTask(c.Request.Context(), taskID, claims.WalletAddress)
    if errors.Is(err, agentcore.ErrTaskNotFound) {
        response.NotFound(c, "task not found")
        return
    }

    if errors.Is(err, agentcore.ErrWalletMismatch) {
        response.Forbidden(c, "task does not belong to the authenticated wallet")
        return
    }

    if errors.Is(err, agentcore.ErrTaskNotArmed) {
        response.UnprocessableEntity(c, "task has not been armed yet", nil)
        return
    }

    if err != nil {
        response.InternalError(c, "failed to disarm task")
        return
    }

    response.OK(c, "task disarmed", nil)
}

func PauseTaskHandler(c *gin.Context) {
    if !ensureService(c) {
        return
    }

    claims, ok := usermw.Get(c)
    if !ok {
        response.Unauthorized(c, "authentication required")
        return
    }

    taskID, err := strconv.ParseInt(c.Param("id"), 10, 64)
    if err != nil {
        response.BadRequest(c, "invalid task id")
        return
    }

    err = taskSvc.PauseTask(c.Request.Context(), taskID, claims.WalletAddress)
    if errors.Is(err, agentcore.ErrTaskNotFound) {
        response.NotFound(c, "task not found")
        return
    }

    if errors.Is(err, agentcore.ErrWalletMismatch) {
        response.Forbidden(c, "task does not belong to the authenticated wallet")
        return
    }

    if err != nil {
        response.InternalError(c, "failed to pause task")
        return
    }

    response.OK(c, "task paused", nil)
}

func ResumeTaskHandler(c *gin.Context) {
    if !ensureService(c) {
        return
    }

    claims, ok := usermw.Get(c)
    if !ok {
        response.Unauthorized(c, "authentication required")
        return
    }

    taskID, err := strconv.ParseInt(c.Param("id"), 10, 64)
    if err != nil {
        response.BadRequest(c, "invalid task id")
        return
    }

    err = taskSvc.ResumeTask(c.Request.Context(), taskID, claims.WalletAddress)
    if errors.Is(err, agentcore.ErrTaskNotFound) {
        response.NotFound(c, "task not found")
        return
    }

    if errors.Is(err, agentcore.ErrWalletMismatch) {
        response.Forbidden(c, "task does not belong to the authenticated wallet")
        return
    }

    if err != nil {
        response.InternalError(c, "failed to resume task")
        return
    }

    response.OK(c, "task resumed", nil)
}

func GetTaskTradesHandler(c *gin.Context) {
    if !ensureService(c) {
        return
    }

    claims, ok := usermw.Get(c)
    if !ok {
        response.Unauthorized(c, "authentication required")
        return
    }

    taskID, err := strconv.ParseInt(c.Param("id"), 10, 64)
    if err != nil {
        response.BadRequest(c, "invalid task id")
        return
    }

    trades, err := taskSvc.GetTrades(c.Request.Context(), taskID, claims.WalletAddress)
    if errors.Is(err, agentcore.ErrTaskNotFound) {
        response.NotFound(c, "task not found")
        return
    }

    if errors.Is(err, agentcore.ErrWalletMismatch) {
        response.Forbidden(c, "task does not belong to the authenticated wallet")
        return
    }

    if err != nil {
        response.InternalError(c, "failed to fetch trades")
        return
    }

    response.OK(c, "trades retrieved", trades)
}

func GetReasoningHandler(c *gin.Context) {
    if !ensureService(c) {
        return
    }

    taskID, err := strconv.ParseInt(c.Param("id"), 10, 64)
    if err != nil {
        response.BadRequest(c, "invalid task id")
        return
    }

    reasoningChain, err := taskSvc.GetReasoningChain(c.Request.Context(), taskID)
    if errors.Is(err, agentcore.ErrTaskNotFound) {
        response.NotFound(c, "task not found")
        return
    }

    if err != nil {
        response.InternalError(c, "failed to fetch reasoning chain")
        return
    }

    response.OK(c, "reasoning chain retrieved", reasoningChain)
}

func ExecuteTaskHandler(c *gin.Context) {
    if !ensureService(c) {
        return
    }

    claims, ok := usermw.Get(c)
    if !ok {
        response.Unauthorized(c, "authentication required")
        return
    }

    taskID, err := strconv.ParseInt(c.Param("id"), 10, 64)
    if err != nil {
        response.BadRequest(c, "invalid task id")
        return
    }

    executeResult, err := taskSvc.ExecuteTask(c.Request.Context(), taskID, claims.WalletAddress)
    if errors.Is(err, agentcore.ErrTaskNotFound) {
        response.NotFound(c, "task not found")
        return
    }

    if errors.Is(err, agentcore.ErrWalletMismatch) {
        response.Forbidden(c, "task does not belong to the authenticated wallet")
        return
    }

    if errors.Is(err, agentcore.ErrTaskNotArmed) {
        response.UnprocessableEntity(c, "task has not been armed yet", nil)
        return
    }

    if errors.Is(err, agentcore.ErrTaskNotActionable) {
        response.UnprocessableEntity(c, "task is not actionable", nil)
        return
    }

    if err != nil {
        slog.ErrorContext(c.Request.Context(), "agent: execute task failed", "task_id", taskID, "error", err)
        response.InternalError(c, "failed to execute task")
        return
    }

    response.OK(c, "task executed", executeResult)
}

type HorizonRequest struct {
    Policy string `json:"policy" binding:"required,oneof=leave_open close_position"`
}

func SettleHorizonTaskHandler(c *gin.Context) {
    if !ensureService(c) {
        return
    }

    claims, ok := usermw.Get(c)
    if !ok {
        response.Unauthorized(c, "authentication required")
        return
    }

    taskID, err := strconv.ParseInt(c.Param("id"), 10, 64)
    if err != nil {
        response.BadRequest(c, "invalid task id")
        return
    }

    var horizonRequest HorizonRequest
    if err := c.ShouldBindJSON(&horizonRequest); err != nil {
        response.BadRequest(c, err.Error())
        return
    }

    err = taskSvc.SettleHorizonTask(c.Request.Context(), taskID, claims.WalletAddress, horizonRequest.Policy)
    if errors.Is(err, agentcore.ErrTaskNotFound) {
        response.NotFound(c, "task not found")
        return
    }

    if errors.Is(err, agentcore.ErrWalletMismatch) {
        response.Forbidden(c, "task does not belong to the authenticated wallet")
        return
    }

    if err != nil {
        slog.ErrorContext(c.Request.Context(), "agent: settle horizon task failed", "task_id", taskID, "error", err)
        response.InternalError(c, "failed to settle horizon task")
        return
    }

    response.OK(c, "horizon task settled", gin.H{"task_id": taskID, "policy": horizonRequest.Policy})
}
