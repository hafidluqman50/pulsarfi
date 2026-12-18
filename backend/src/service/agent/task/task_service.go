package task

import (
    "context"
    "fmt"
    "strings"
    agentcore "github.com/horizonlabs/pulsarfi-backend/src/app/core/agent"
    "github.com/horizonlabs/pulsarfi-backend/src/contracts"
    "github.com/horizonlabs/pulsarfi-backend/src/model"
    "github.com/horizonlabs/pulsarfi-backend/src/repository"
    "github.com/horizonlabs/pulsarfi-backend/src/service/agent/orchestrator"

    "github.com/cloudwego/eino/adk"
)

const activityFeedLimit = 200

type AgentContractClient interface {
    CreateTask(ctx context.Context, owner string, isActionable bool, summary string, promptHash [32]byte) (onChainTaskID uint64, err error)
    GrantTradePermission(ctx context.Context, onChainTaskID uint64, permission contracts.TradePermission) error
    RecordSubTasks(ctx context.Context, onChainTaskID uint64, rows []model.AgentSubTask) (onChainSubTaskIDs []uint64, transactionHash string, err error)
    CancelTask(ctx context.Context, onChainTaskID uint64) error
    TradePermissionRemaining(ctx context.Context, onChainTaskID uint) (string, error)
}

type TaskService struct {
    Tasks *repository.AgentTaskRepository
    SubTasks *repository.AgentSubTaskRepository
    Trades *repository.AgentTradeRepository
    ChatMessages *repository.AgentChatMessageRepository
    Chats *repository.AgentChatRepository
    Chain AgentContractClient
    Executor adk.Agent
    Orchestrator *orchestrator.Orchestrator
}

func (service *TaskService) ListTasks(ctx context.Context, walletAddress string) ([]model.AgentTask, error) {
    return service.Tasks.FindByWallet(ctx, strings.ToLower(walletAddress))
}

func (service *TaskService) GetActivity(ctx context.Context, walletAddress string) ([]model.AgentSubTask, error) {
    return service.SubTasks.FindByOwnerWallet(ctx, strings.ToLower(walletAddress), activityFeedLimit)
}

func (service *TaskService) GetReasoningChain(ctx context.Context, taskID int64) ([]model.AgentSubTask, error) {
    _, found, err := service.Tasks.FindByID(ctx, taskID)
    if err != nil {
        return nil, err
    }

    if !found {
        return nil, agentcore.ErrTaskNotFound
    }

    return service.SubTasks.FindByTaskID(ctx, taskID)
}

func (service *TaskService) GetTrades(ctx context.Context, taskID int64, walletAddress string) ([]model.AgentTrade, error) {
    _, err := service.loadOwnedTask(ctx, taskID, walletAddress)
    if err != nil {
        return nil, err
    }

    return service.Trades.FindByTaskID(ctx, taskID)
}

func (service *TaskService) DisarmTask(ctx context.Context, taskID int64, walletAddress string) error {
    task, err := service.loadOwnedTask(ctx, taskID, walletAddress)
    if err != nil {
        return err
    }

    if task.OnChainTaskID == nil {
        return agentcore.ErrTaskNotArmed
    }

    err = service.Chain.CancelTask(ctx, uint64(*task.OnChainTaskID))
    if err != nil {
        return fmt.Errorf("agent: on-chain cancelTask: %w", err)
    }

    return service.Tasks.SetCancelled(ctx, taskID)
}

func (service *TaskService) PauseTask(ctx context.Context, taskID int64, walletAddress string) error {
    _, err := service.loadOwnedTask(ctx, taskID, walletAddress)
    if err != nil {
        return err
    }

    return service.Tasks.SetPaused(ctx, taskID, true)
}

func (service *TaskService) ResumeTask(ctx context.Context, taskID int64, walletAddress string) error {
    _, err := service.loadOwnedTask(ctx, taskID, walletAddress)
    if err != nil {
        return err
    }

    return service.Tasks.SetPaused(ctx, taskID, false)
}

func (service *TaskService) SettleHorizonTask(ctx context.Context, taskID int64, walletAddress string, policy string) error {
    _, err := service.loadOwnedTask(ctx, taskID, walletAddress)
    if err != nil {
        return err
    }

    status := "completed"
    if policy == "leave_open" {
        status = "settled_held"
    }

    return service.Tasks.SetExitPolicy(ctx, taskID, policy, status)
}

func (service *TaskService) loadOwnedTask(ctx context.Context, taskID int64, walletAddress string) (model.AgentTask, error) {
    task, found, err := service.Tasks.FindByID(ctx, taskID)
    if err != nil {
        return model.AgentTask{}, err
    }

    if !found {
        return model.AgentTask{}, agentcore.ErrTaskNotFound
    }

    if !strings.EqualFold(task.WalletAddress, walletAddress) {
        return model.AgentTask{}, agentcore.ErrWalletMismatch
    }

    return task, nil
}
