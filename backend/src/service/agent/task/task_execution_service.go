package task

import (
    "context"
    "encoding/json"
    "errors"
    "fmt"
    "log/slog"
    "strings"
    "time"
    agentcore "github.com/horizonlabs/pulsarfi-backend/src/app/core/agent"
    "github.com/horizonlabs/pulsarfi-backend/src/contracts"
    "github.com/horizonlabs/pulsarfi-backend/src/model"
    "github.com/horizonlabs/pulsarfi-backend/src/repository"

    "github.com/google/uuid"
)

func (service *TaskService) ExecuteTask(ctx context.Context, taskID int64, walletAddress string) (agentcore.ExecuteTaskResult, error) {
    task, err := service.loadOwnedTask(ctx, taskID, walletAddress)
    if err != nil {
        return agentcore.ExecuteTaskResult{}, err
    }

    if !task.IsActionable {
        return agentcore.ExecuteTaskResult{}, agentcore.ErrTaskNotActionable
    }

    if task.ArmedAt == nil || task.OnChainTaskID == nil {
        return agentcore.ExecuteTaskResult{}, agentcore.ErrTaskNotArmed
    }

    if task.Status == "executed" {
        return service.loadExecutedResult(ctx, task)
    }

    if service.Orchestrator == nil {
        return agentcore.ExecuteTaskResult{}, errors.New("agent: orchestrator not initialized")
    }

    tradesBefore, _ := service.Trades.FindByTaskID(ctx, taskID)
    tradeCountBefore := len(tradesBefore)

    slog.InfoContext(ctx, "agent: resuming task execution via orchestrator graph", "task_id", taskID, "on_chain_id", *task.OnChainTaskID)

    executeResult, err := service.Orchestrator.ResumeExecute(ctx, taskID, walletAddress)
    if err != nil {
        service.saveExecutionMessage(ctx, task, fmt.Sprintf("On-chain execution failed: %s", err.Error()))
        return agentcore.ExecuteTaskResult{}, fmt.Errorf("agent: orchestrator resume execute: %w", err)
    }

    status, executedTrades := service.reconcileTradeStatus(ctx, taskID, task.Status, tradeCountBefore)

    reply := service.cleanExecutionReply(executeResult.Reply)
    if strings.TrimSpace(reply) != "" {
        service.saveExecutionMessage(ctx, task, reply)
    }

    return agentcore.ExecuteTaskResult{TaskID: taskID, Status: status, Reply: reply, Trades: executedTrades}, nil
}

func (service *TaskService) loadExecutedResult(ctx context.Context, task model.AgentTask) (agentcore.ExecuteTaskResult, error) {
    var card *contracts.CardContract
    if task.TriggerDescription != nil && *task.TriggerDescription != "" {
        var trigger struct {
            Card *contracts.CardContract `json:"card"`
        }

        err := json.Unmarshal([]byte(*task.TriggerDescription), &trigger)
        if err == nil {
            card = trigger.Card
        }
    }

    trades, _ := service.Trades.FindByTaskID(ctx, task.ID)

    reply := "This task was already executed."
    if card != nil && card.Ledger.ExecutedDesc != "" {
        reply = card.Ledger.ExecutedDesc
    }

    return agentcore.ExecuteTaskResult{TaskID: task.ID, Status: task.Status, Reply: reply, Trades: trades}, nil
}

func (service *TaskService) reconcileTradeStatus(ctx context.Context, taskID int64, currentStatus string, tradeCountBefore int) (string, []model.AgentTrade) {
    tradesAfter, err := service.Trades.FindByTaskID(ctx, taskID)
    if err != nil {
        return currentStatus, nil
    }

    if len(tradesAfter) > tradeCountBefore {
        _ = service.Tasks.SetStatus(ctx, taskID, "executed")
        _ = service.Tasks.SetExecutedAt(ctx, taskID, time.Now())
        return "executed", tradesAfter[tradeCountBefore:]
    }

    if len(tradesAfter) > 0 {
        return "executed", tradesAfter
    }

    return currentStatus, nil
}

func (service *TaskService) saveExecutionMessage(ctx context.Context, task model.AgentTask, content string) {
    if service.ChatMessages == nil || strings.TrimSpace(content) == "" {
        return
    }

    chatID, found := service.findExecutionChatID(ctx, task)
    if !found {
        return
    }

    _, err := service.ChatMessages.Create(ctx, repository.AgentChatMessageCreateInput{
        ChatID: chatID,
        Sender: "supervisor",
        ContentType: "text",
        Content: content,
        UIRefTaskID: nil,
    })
    if err != nil {
        slog.ErrorContext(ctx, "agent: persist execution reply to chat failed", "task_id", task.ID, "error", err)
    }
}

func (service *TaskService) findExecutionChatID(ctx context.Context, task model.AgentTask) (uuid.UUID, bool) {
    if task.SourceMessageID != nil {
        sourceMessage, found, err := service.ChatMessages.FindByID(ctx, *task.SourceMessageID)
        if err == nil && found {
            return sourceMessage.ChatID, true
        }
    }

    if service.Chats == nil {
        return uuid.UUID{}, false
    }

    chats, err := service.Chats.FindByOwnerWallet(ctx, task.WalletAddress)
    if err != nil || len(chats) == 0 {
        return uuid.UUID{}, false
    }

    return chats[0].ID, true
}

func (service *TaskService) cleanExecutionReply(rawReply string) string {
    trimmed := service.stripCodeFence(strings.TrimSpace(rawReply))

    if strings.HasPrefix(trimmed, "{") && strings.HasSuffix(trimmed, "}") {
        reply, ok := service.extractReplyField(trimmed)
        if ok {
            return reply
        }
    }

    return trimmed
}

func (service *TaskService) stripCodeFence(trimmed string) string {
    if !strings.HasPrefix(trimmed, "```") {
        return trimmed
    }

    lines := strings.Split(trimmed, "\n")
    if len(lines) < 2 {
        return trimmed
    }

    if strings.HasPrefix(strings.TrimSpace(lines[len(lines)-1]), "```") {
        lines = lines[1 : len(lines)-1]
    } else {
        lines = lines[1:]
    }

    return strings.TrimSpace(strings.Join(lines, "\n"))
}

func (service *TaskService) extractReplyField(trimmed string) (string, bool) {
    var parsed struct {
        Reasoning string `json:"reasoning"`
        Reply string `json:"reply"`
        Message string `json:"message"`
        Explanation string `json:"explanation"`
        Status string `json:"status"`
    }

    err := json.Unmarshal([]byte(trimmed), &parsed)
    if err != nil {
        return "", false
    }

    switch {
    case parsed.Reasoning != "":
        return parsed.Reasoning, true
    case parsed.Reply != "":
        return parsed.Reply, true
    case parsed.Message != "":
        return parsed.Message, true
    case parsed.Explanation != "":
        return parsed.Explanation, true
    case parsed.Status != "":
        return fmt.Sprintf("Status eksekusi: %s", parsed.Status), true
    default:
        return "", false
    }
}
