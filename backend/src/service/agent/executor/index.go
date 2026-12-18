package executor

import (
    "context"
    "errors"
    "fmt"
    "log/slog"
    "math/big"
    agentcore "github.com/horizonlabs/pulsarfi-backend/src/app/core/agent"
    helper "github.com/horizonlabs/pulsarfi-backend/src/app/helper"
    "github.com/horizonlabs/pulsarfi-backend/src/contracts"
    dbmodel "github.com/horizonlabs/pulsarfi-backend/src/model"
    "github.com/horizonlabs/pulsarfi-backend/src/repository"

    "github.com/cloudwego/eino/adk"
    "github.com/cloudwego/eino/components/model"
    "github.com/cloudwego/eino/components/tool"
    "github.com/cloudwego/eino/compose"
    "github.com/cloudwego/eino/schema"
)

type TaskExecutor interface {
    ExecuteTrade(ctx context.Context, onChainTaskID uint64, subTaskID uint64, ticker string, side contracts.TradeSide, amount *big.Int, minimumOutputAmount *big.Int, summary string, reasoningHash [32]byte) (*agentcore.ExecuteTradeOutput, error)
    TradePermissionRemaining(ctx context.Context, onChainTaskID uint) (remaining string, err error)
}

type StockLookup interface {
    FindByTicker(ctx context.Context, ticker string) (dbmodel.Stock, bool, error)
}

type SpotPriceReader interface {
    OnchainSpotPrice(ctx context.Context, ticker string) (idrxPerWholeStock float64, err error)
    QuoteStockToIdrx(ctx context.Context, ticker string, stockAmountRaw *big.Int) (idrxRaw *big.Int, err error)
}

type BalanceReader interface {
    IDRXBalance(ctx context.Context, wallet string) (idrxRaw *big.Int, err error)
}

type TradeRecorder interface {
    Create(ctx context.Context, trade dbmodel.AgentTrade) (dbmodel.AgentTrade, error)
}

type StockTransactionRecorder interface {
    Create(ctx context.Context, input repository.StockTransactionCreateInput) (dbmodel.StockTransaction, error)
}

func New(ctx context.Context, chatModel model.ToolCallingChatModel, portfolio PortfolioReader, taskExecutor TaskExecutor, stocks StockLookup, prices SpotPriceReader, balances BalanceReader, trades TradeRecorder, stockTransactions StockTransactionRecorder, extraTools ...tool.BaseTool) (adk.Agent, error) {
    holdingsTool, err := newHoldingsTool(portfolio)
    if err != nil {
        return nil, fmt.Errorf("executor: build holdings tool: %w", err)
    }

    submitTool, err := newSubmitTradeTool(taskExecutor, stocks, prices, trades, stockTransactions)
    if err != nil {
        return nil, fmt.Errorf("executor: build submit_trade tool: %w", err)
    }

    spotPriceTool, err := newSpotPriceTool(stocks, prices)
    if err != nil {
        return nil, fmt.Errorf("executor: build get_spot_price tool: %w", err)
    }

    balanceTool, err := newBalanceTool(balances)
    if err != nil {
        return nil, fmt.Errorf("executor: build get_idrx_balance tool: %w", err)
    }

    baseTools := []tool.BaseTool{holdingsTool, spotPriceTool, balanceTool, submitTool}
    tools := append(baseTools, extraTools...)

    executorAgent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
        Name: "executor_agent",
        Description: "Decides the concrete action for a Task (sell, buy, or hold), sizes it within the pre-approved cap, and submits it on-chain when it decides to act.",
        Instruction: instructions,
        Model: chatModel,
        ToolsConfig: adk.ToolsConfig{ToolsNodeConfig: compose.ToolsNodeConfig{Tools: helper.WrapToolsGraceful(tools)}},
        MaxIterations: 10,
    })
    if err != nil {
        return nil, fmt.Errorf("executor: build agent: %w", err)
    }

    return executorAgent, nil
}

type ArmedTaskReader interface {
    FindByID(ctx context.Context, id int64) (dbmodel.AgentTask, bool, error)
}

func NewNode(runner *adk.Runner, tasks ArmedTaskReader, step agentcore.StepFunc) agentcore.NodeFunc {
    return func(ctx context.Context, state *agentcore.TurnState) (*agentcore.TurnState, error) {
        run, ok := agentcore.RunContextFrom(ctx)
        if !ok {
            return state, errors.New("executor: no run context bound to this node")
        }

        if state == nil {
            return nil, errors.New("executor: node started without state")
        }

        task, err := requireArmedTask(ctx, tasks, run)
        if err != nil {
            return state, err
        }

        decision := run.Decision
        rawPrompt := run.RawPrompt
        if task.RawPrompt != nil {
            rawPrompt = *task.RawPrompt
        }

        request := helper.BuildExecutorRequest(rawPrompt, decision.Shape, decision.MentionedTicker, decision.Side, decision.BudgetIDRX, decision.SellAmount, state.NovaFindings)

        err = recordCometRoute(ctx, run)
        if err != nil {
            return state, err
        }

        tipBefore := run.Recorder.TerminalHash()
        run.Stream.SetCurrent("executor", "decide")

        stepState, reply, err := step(ctx, runner, "comet", state, []adk.Message{schema.UserMessage(request)})
        if err != nil {
            recordCometFailure(ctx, run, err)

            return stepState, fmt.Errorf("executor: comet run: %w", err)
        }

        return recordCometResult(ctx, run, stepState, reply, tipBefore)
    }
}

func requireArmedTask(ctx context.Context, tasks ArmedTaskReader, run *agentcore.RunContext) (dbmodel.AgentTask, error) {
    task, found, err := tasks.FindByID(ctx, run.TaskID)
    if err != nil {
        return dbmodel.AgentTask{}, fmt.Errorf("executor: load task %d: %w", run.TaskID, err)
    }

    if !found || task.ArmedAt == nil || task.OnChainTaskID == nil {
        return dbmodel.AgentTask{}, fmt.Errorf("executor: task %d is not armed", run.TaskID)
    }

    return task, nil
}

func recordCometRoute(ctx context.Context, run *agentcore.RunContext) error {
    label := run.Decision.Label
    run.Stream.StepStarted("supervisor", "route_to_executor", label)

    _, err := run.Recorder.Record(ctx, "supervisor", "route_to_executor", "done", "Routed to Comet for execution.", label, nil)
    if err != nil {
        return fmt.Errorf("executor: record route_to_executor: %w", err)
    }

    return nil
}

func recordCometFailure(ctx context.Context, run *agentcore.RunContext, cause error) {
    _, err := run.Recorder.Record(ctx, "executor", "decide", "failed", cause.Error(), run.Decision.Label, nil)
    if err != nil {
        slog.ErrorContext(ctx, "executor: record decide failed step", "chat_id", run.ChatID.String(), "error", err)
    }
}

func recordCometResult(ctx context.Context, run *agentcore.RunContext, state *agentcore.TurnState, reply string, tipBefore string) (*agentcore.TurnState, error) {
    if run.Recorder.TerminalHash() == tipBefore {
        _, err := run.Recorder.Record(ctx, "executor", "decide", "done", reply, run.Decision.Label, nil)
        if err != nil {
            return state, fmt.Errorf("executor: record decide step: %w", err)
        }
    }

    state.CometDone = true
    note := fmt.Sprintf("System note: Comet finished executing Task %d. His result:\n\n%s\n\nConfirm the result to the user.", state.TaskID, reply)
    state.Messages = append(state.Messages, schema.UserMessage(note))

    return state, nil
}
