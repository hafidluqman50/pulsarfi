package executor

import (
    "context"
    "fmt"
    "log/slog"
    "math"
    "math/big"
    "strings"
    agentcore "github.com/horizonlabs/pulsarfi-backend/src/app/core/agent"
    "github.com/horizonlabs/pulsarfi-backend/src/contracts"
    dbmodel "github.com/horizonlabs/pulsarfi-backend/src/model"
    "github.com/horizonlabs/pulsarfi-backend/src/repository"
    "github.com/horizonlabs/pulsarfi-backend/src/service/realtime"

    "github.com/cloudwego/eino/components/tool"
    "github.com/cloudwego/eino/components/tool/utils"
    "github.com/ethereum/go-ethereum/common"
)

const (
    idrxDecimals = 2
    stockDecimals = 18
    defaultSlippageBasisPoints = 100
)

func convertTradeAmounts(side contracts.TradeSide, rawInputAmount *big.Int, idrxPerWholeStock float64) (*big.Int, *big.Int, error) {
    if idrxPerWholeStock <= 0 {
        return nil, nil, fmt.Errorf("convertTradeAmounts: non-positive spot price %v", idrxPerWholeStock)
    }

    if side == contracts.TradeSideSell {
        threshold := new(big.Int).Exp(big.NewInt(10), big.NewInt(14), nil)
        if rawInputAmount.Cmp(threshold) >= 0 {
            return new(big.Int).Set(rawInputAmount), big.NewInt(1), nil
        }

        price := big.NewFloat(idrxPerWholeStock)
        idrxDisplay := new(big.Float).Quo(new(big.Float).SetInt(rawInputAmount), big.NewFloat(math.Pow10(idrxDecimals)))
        wholeStock := new(big.Float).Quo(idrxDisplay, price)
        stockRaw := new(big.Float).Mul(wholeStock, big.NewFloat(math.Pow10(stockDecimals)))
        convertedAmount, _ := stockRaw.Int(nil)
        return convertedAmount, big.NewInt(1), nil
    }

    return new(big.Int).Set(rawInputAmount), big.NewInt(1), nil
}

type holdingsRequest struct{}

type holdingsResponse struct {
    Holdings []string `json:"holdings" jsonschema_description:"Ticker symbols the wallet currently holds a position in, across the whole portfolio, not just the ticker under consideration."`
}

func newHoldingsTool(portfolio PortfolioReader) (tool.InvokableTool, error) {
    return utils.InferTool(
        "get_portfolio_holdings",
        "Returns every ticker the owner's wallet currently holds a position in, so you can weigh concentration/diversification before sizing an action. Takes no arguments — the wallet is resolved server-side.",
        func(ctx context.Context, _ holdingsRequest) (holdingsResponse, error) {
            run, ok := agentcore.RunContextFrom(ctx)
            if !ok || run.Wallet == "" {
                return holdingsResponse{}, fmt.Errorf("get_portfolio_holdings: no wallet bound to this run")
            }

            holdings, err := portfolio.Holdings(ctx, run.Wallet)
            if err != nil {
                return holdingsResponse{}, err
            }

            tickers := make([]string, 0, len(holdings))
            for _, holding := range holdings {
                tickers = append(tickers, holding.Ticker)
            }

            return holdingsResponse{Holdings: tickers}, nil
        },
    )
}

type spotPriceRequest struct {
    Ticker string `json:"ticker" jsonschema_description:"The tokenized ticker to price, e.g. BRPTP. Must be a real listed ticker."`
    Amount string `json:"amount" jsonschema_description:"How many whole stock tokens to value, e.g. \"20\"."`
}

type spotPriceResponse struct {
    Ticker string `json:"ticker"`
    WholeStockAmount string `json:"whole_stock_amount"`
    IdrxTotal string `json:"idrx_total" jsonschema_description:"What this amount is worth in IDRX at the pool's current spot price, human-readable (2 decimals). This is a valuation, NOT a promise of what a real swap would return."`
    IdrxPerWholeStock string `json:"idrx_per_whole_stock" jsonschema_description:"Spot price per whole token. Identical at any size — the contract values linearly and does not model price impact."`
}

func newSpotPriceTool(stocks StockLookup, prices SpotPriceReader) (tool.InvokableTool, error) {
    return utils.InferTool(
        "get_spot_price",
        "Returns what a quantity of a ticker is worth in IDRX right now, read from the live on-chain pool. Call this before deciding an amount — never guess a price. Note: this values linearly at spot and does NOT model slippage or price impact, so treat it as a valuation, not as the amount a large trade would actually return.",
        func(ctx context.Context, request spotPriceRequest) (spotPriceResponse, error) {
            stock, found, err := stocks.FindByTicker(ctx, request.Ticker)
            if err != nil {
                return spotPriceResponse{}, fmt.Errorf("get_spot_price: lookup ticker: %w", err)
            } else if !found {
                return spotPriceResponse{}, fmt.Errorf("get_spot_price: %q is not a known ticker", request.Ticker)
            }

            wholeStock, ok := new(big.Float).SetString(request.Amount)
            if !ok || wholeStock.Sign() <= 0 {
                return spotPriceResponse{}, fmt.Errorf("get_spot_price: amount %q is not a positive number", request.Amount)
            }

            stockRaw, _ := new(big.Float).Mul(wholeStock, big.NewFloat(math.Pow10(stockDecimals))).Int(nil)

            idrxRaw, err := prices.QuoteStockToIdrx(ctx, stock.Ticker, stockRaw)
            if err != nil {
                return spotPriceResponse{}, fmt.Errorf("get_spot_price: quote: %w", err)
            }

            idrxDisplay := new(big.Float).Quo(new(big.Float).SetInt(idrxRaw), big.NewFloat(math.Pow10(idrxDecimals)))
            perToken := new(big.Float).Quo(idrxDisplay, wholeStock)
            return spotPriceResponse{
                Ticker: stock.Ticker,
                WholeStockAmount: request.Amount,
                IdrxTotal: idrxDisplay.Text('f', idrxDecimals),
                IdrxPerWholeStock: perToken.Text('f', idrxDecimals),
            }, nil
        },
    )
}

type balanceRequest struct{}

type balanceResponse struct {
    Wallet string `json:"wallet"`
    IdrxTotal string `json:"idrx_total" jsonschema_description:"Spendable IDRX balance held by this wallet right now, human-readable (2 decimals)."`
}

func newBalanceTool(balances BalanceReader) (tool.InvokableTool, error) {
    return utils.InferTool(
        "get_idrx_balance",
        "Returns the owner's spendable IDRX balance right now, read on-chain. Call this before sizing a buy — a trade larger than the real balance cannot execute, regardless of what the Task's budget allows. Takes no arguments — the wallet is resolved server-side.",
        func(ctx context.Context, _ balanceRequest) (balanceResponse, error) {
            run, ok := agentcore.RunContextFrom(ctx)
            if !ok || run.Wallet == "" {
                return balanceResponse{}, fmt.Errorf("get_idrx_balance: no wallet bound to this run")
            }

            balanceRaw, err := balances.IDRXBalance(ctx, run.Wallet)
            if err != nil {
                return balanceResponse{}, fmt.Errorf("get_idrx_balance: %w", err)
            }

            display := new(big.Float).Quo(new(big.Float).SetInt(balanceRaw), big.NewFloat(math.Pow10(idrxDecimals)))
            return balanceResponse{Wallet: run.Wallet, IdrxTotal: display.Text('f', idrxDecimals)}, nil
        },
    )
}

type submitTradeRequest struct {
    Ticker string `json:"ticker" jsonschema_description:"The exact ticker to trade — your own conclusion, matching the Task's trigger. Must be a real, existing ticker."`
    Side string `json:"side" jsonschema_description:"buy or sell — your own conclusion, matching the Task's trigger."`
    Amount string `json:"amount" jsonschema_description:"For BUY: IDRX budget amount to spend (e.g. \"5000000\"). For SELL: Quantity of whole stock tokens to sell (e.g. \"20\"). Clamped server-side to the Task's remaining TradePermission headroom regardless of what you request."`
    Reasoning string `json:"reasoning" jsonschema_description:"Short, specific reasoning citing the evidence and severity that justified this exact ticker, side, and amount — never a generic restatement of the trigger condition."`
    Label string `json:"label" jsonschema_description:"A short, human-readable description of this trade, in the same language you are replying to the user in — e.g. 'Menjual 20% BRPT' or 'Selling 20% of BRPT'. Shown to the user as this step's title."`
}

type submitTradeResponse struct {
    TxHash string `json:"tx_hash"`
}

func parseAmountToInt(amount string) (*big.Int, bool) {
    amount = strings.TrimSpace(amount)
    if amount == "" {
        return nil, false
    }

    integerAmount, ok := new(big.Int).SetString(amount, 10)
    if ok {
        return integerAmount, true
    }

    decimalAmount, ok := new(big.Float).SetString(amount)
    if ok {
        truncated, _ := decimalAmount.Int(nil)
        return truncated, true
    }

    return nil, false
}

func clampToRemaining(amount string, remaining string) string {
    amountInteger, ok := parseAmountToInt(amount)
    if !ok || amountInteger.Sign() <= 0 {
        return "0"
    }

    remainingInteger, ok := parseAmountToInt(remaining)
    if !ok || remainingInteger.Sign() <= 0 {
        return "0"
    }

    if amountInteger.Cmp(remainingInteger) > 0 {
        return remainingInteger.String()
    }

    return amountInteger.String()
}

func newSubmitTradeTool(taskExecutor TaskExecutor, stocks StockLookup, prices SpotPriceReader, trades TradeRecorder, stockTransactions StockTransactionRecorder) (tool.InvokableTool, error) {
    return utils.InferTool(
        "submit_trade",
        "Submits a trade on-chain against the current Task's armed TradePermission. Call this only once you've decided the trigger is confirmed and an action should fire now — you supply ticker, side, and amount yourself, none of it is pre-set on the Task.",
        func(ctx context.Context, request submitTradeRequest) (submitTradeResponse, error) {
            run, ok := agentcore.RunContextFrom(ctx)
            if !ok {
                return submitTradeResponse{}, fmt.Errorf("submit_trade: no run context bound to this call")
            }

            if run.OnChainTaskID == nil {
                return submitTradeResponse{}, fmt.Errorf("submit_trade: task is not armed, no TradePermission exists yet")
            }

            stock, found, err := stocks.FindByTicker(ctx, request.Ticker)
            if err != nil {
                return submitTradeResponse{}, fmt.Errorf("submit_trade: lookup ticker: %w", err)
            }

            if !found {
                return submitTradeResponse{}, fmt.Errorf("submit_trade: %q is not a known ticker, refusing", request.Ticker)
            }

            if stock.ContractAddress == nil {
                return submitTradeResponse{}, fmt.Errorf("submit_trade: %q has no on-chain contract address yet, cannot trade", stock.Ticker)
            }

            side := contracts.TradeSideSell
            if request.Side == "buy" {
                side = contracts.TradeSideBuy
            }

            remaining, err := taskExecutor.TradePermissionRemaining(ctx, uint(*run.OnChainTaskID))
            if err != nil {
                return submitTradeResponse{}, fmt.Errorf("submit_trade: read remaining TradePermission: %w", err)
            }

            rawAmount := request.Amount
            if amountInteger, ok := parseAmountToInt(request.Amount); ok {
                if remainingInteger, remainingParsed := parseAmountToInt(remaining); remainingParsed {
                    if side == contracts.TradeSideBuy {
                        scaled := new(big.Int).Mul(amountInteger, big.NewInt(100))
                        if amountInteger.Cmp(remainingInteger) < 0 && scaled.Cmp(remainingInteger) <= 0 {
                            rawAmount = scaled.String()
                        }
                    } else {
                        scaledStock := new(big.Int).Mul(amountInteger, new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil))
                        if amountInteger.Cmp(remainingInteger) < 0 && scaledStock.Cmp(remainingInteger) <= 0 {
                            rawAmount = scaledStock.String()
                        } else if amountInteger.Cmp(remainingInteger) > 0 {
                            if stockPrice, err := prices.OnchainSpotPrice(ctx, stock.Ticker); err == nil && stockPrice > 0 {
                                tokensFromIdrx := float64(amountInteger.Int64()) / stockPrice
                                wholeTokens := int64(math.Round(tokensFromIdrx))
                                if wholeTokens > 0 {
                                    calculatedStock := new(big.Int).Mul(big.NewInt(wholeTokens), new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil))
                                    if calculatedStock.Cmp(remainingInteger) <= 0 {
                                        rawAmount = calculatedStock.String()
                                    }
                                }
                            }
                        }
                    }
                }
            }

            clampedAmount := clampToRemaining(rawAmount, remaining)
            if clampedAmount == "0" {
                return submitTradeResponse{}, fmt.Errorf(
                    "submit_trade: task has no spendable trade permission (remaining budget is 0) — it has not been armed yet, or its budget is used up; ask the owner to arm it before trying again")
            }

            intent := contracts.TradeIntent{Ticker: stock.Ticker, Side: side, Amount: clampedAmount}

            if run.Stream != nil {
                run.Stream.StepStarted("executor", "decide", request.Label)
            }

            decideRow, err := run.Recorder.Record(ctx, "executor", "decide", "done", request.Reasoning, request.Label, map[string]any{
                "ticker": intent.Ticker,
                "side": intent.Side,
                "amount": intent.Amount,
            })
            if err != nil {
                return submitTradeResponse{}, fmt.Errorf("submit_trade: record decide: %w", err)
            }

            if decideRow.OnChainSubTaskID == nil {
                return submitTradeResponse{}, fmt.Errorf("submit_trade: decide row has no on-chain sub task id, refusing to execute a trade with nothing to reference")
            }

            spotPrice, err := prices.OnchainSpotPrice(ctx, stock.Ticker)
            if err != nil {
                return submitTradeResponse{}, fmt.Errorf("submit_trade: read on-chain spot price: %w", err)
            }

            clampedAmountRaw, ok := new(big.Int).SetString(clampedAmount, 10)
            if !ok {
                return submitTradeResponse{}, fmt.Errorf("submit_trade: clamped amount %q is not a valid integer", clampedAmount)
            }

            chainAmount, minimumOutputAmount, err := convertTradeAmounts(side, clampedAmountRaw, spotPrice)
            if err != nil {
                return submitTradeResponse{}, fmt.Errorf("submit_trade: convert trade amounts: %w", err)
            }

            if run.Stream != nil {
                run.Stream.StepStarted("executor", "execute", request.Label)
            }

            reasoningHash := common.HexToHash(decideRow.DecisionHash)
            tradeOutput, err := taskExecutor.ExecuteTrade(ctx, uint64(*run.OnChainTaskID), uint64(*decideRow.OnChainSubTaskID), stock.Ticker, side, chainAmount, minimumOutputAmount, request.Label, reasoningHash)
            if err != nil {
                _, _ = run.Recorder.Record(ctx, "executor", "execute", "failed", err.Error(), request.Label, nil)
                return submitTradeResponse{}, fmt.Errorf("submit_trade: execute: %w", err)
            }

            if _, err := run.Recorder.Record(ctx, "executor", "execute", "done", "on-chain execution submitted", request.Label, map[string]any{
                "tx_hash": tradeOutput.TxHash,
                "trade_id": tradeOutput.TradeID,
            }); err != nil {
                return submitTradeResponse{}, fmt.Errorf("submit_trade: record execute: %w", err)
            }

            onChainTradeID := int64(tradeOutput.TradeID)
            if _, err := trades.Create(ctx, dbmodel.AgentTrade{
                TaskID: run.Recorder.TaskID(),
                SubTaskID: decideRow.ID,
                OnChainTradeID: &onChainTradeID,
                TxHash: &tradeOutput.TxHash,
                Ticker: stock.Ticker,
                Side: string(side),
                Amount: chainAmount.String(),
                Summary: request.Label,
            }); err != nil {
                return submitTradeResponse{}, fmt.Errorf("submit_trade: trade executed (tx %s) but failed to record in agent_trades: %w", tradeOutput.TxHash, err)
            }

            if stockTransactions != nil && run.Wallet != "" {
                idrxAmount := tradeOutput.Amount.String()
                stockAmount := tradeOutput.ReceivedAmount.String()
                if side == contracts.TradeSideSell {
                    idrxAmount = tradeOutput.ReceivedAmount.String()
                    stockAmount = tradeOutput.Amount.String()
                }

                protocolFee := "0"
                if tradeOutput.ProtocolFee != nil {
                    protocolFee = tradeOutput.ProtocolFee.String()
                }

                if _, err := stockTransactions.Create(ctx, repository.StockTransactionCreateInput{
                    StockID: stock.ID,
                    WalletAddress: strings.ToLower(strings.TrimSpace(run.Wallet)),
                    Side: string(side),
                    IdrxAmount: idrxAmount,
                    StockAmount: stockAmount,
                    ProtocolFeeIdrx: protocolFee,
                    TxHash: tradeOutput.TxHash,
                    BlockNumber: tradeOutput.BlockNumber,
                    LogIndex: tradeOutput.LogIndex,
                }); err != nil {
                    slog.WarnContext(ctx, "submit_trade: failed to record in stock_transactions", "tx_hash", tradeOutput.TxHash, "error", err)
                } else {
                    syncReasoning := fmt.Sprintf("Transaction on-chain data (%s) successfully recorded to database (agent_trades & stock_transactions) and portfolio activity.", tradeOutput.TxHash)
                    if _, err := run.Recorder.Record(ctx, "executor", "sync_database", "done", syncReasoning, "Database Sync & Portfolio Activity", map[string]any{
                        "tx_hash": tradeOutput.TxHash,
                        "stock_id": stock.ID,
                        "database_synced": true,
                        "stock_transaction": true,
                    }); err != nil {
                        slog.WarnContext(ctx, "submit_trade: failed to record sync_database subtask", "error", err)
                    }

                    realtime.Publish(fmt.Sprintf("stock-transactions:%s", strings.ToLower(strings.TrimSpace(run.Wallet))), map[string]any{
                        "tx_hash": tradeOutput.TxHash,
                    })
                }
            }

            return submitTradeResponse{TxHash: tradeOutput.TxHash}, nil
        },
    )
}
