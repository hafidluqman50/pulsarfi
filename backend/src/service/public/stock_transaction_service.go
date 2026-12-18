package public

import (
    "context"
    "errors"
    "strings"
    "time"
    "github.com/horizonlabs/pulsarfi-backend/src/model"
    "github.com/horizonlabs/pulsarfi-backend/src/repository"
    "github.com/horizonlabs/pulsarfi-backend/src/service/external"

    "github.com/ethereum/go-ethereum/common"
)

var (
    ErrInvalidTransactionSide = errors.New("invalid transaction side")
    ErrWalletAddressRequired = errors.New("wallet address is required")
    ErrTransferAddressRequired = errors.New("transfer from and to addresses are required")
    ErrTransferSameAddress = errors.New("transfer from and to addresses must differ")
    ErrTransferRecordIncomplete = errors.New("transfer transaction record is incomplete")
    ErrOnChainMismatch = errors.New("submitted data does not match the on-chain transaction")
)

type SwapVerifier interface {
    VerifySwapped(ctx context.Context, transactionHash string, ticker string) (*external.SwappedEvent, error)
    VerifyTransfer(ctx context.Context, transactionHash string, tokenAddress common.Address, logIndex int) (*external.TransferEvent, error)
}

type StockTransactionService struct {
    Stocks *repository.StockRepository
    Transactions *repository.StockTransactionRepository
    Verifier SwapVerifier
}

type RecordStockTransactionRequest struct {
    Ticker string
    TxHash string
    WalletAddress string
    Side string
    IdrxAmount string
    StockAmount string
    ProtocolFeeIdrx string
    BlockNumber int64
    LogIndex int
    AuthenticatedWallet string
}

type RecordTransferRequest struct {
    Ticker string
    TxHash string
    FromAddress string
    ToAddress string
    IdrxAmount string
    StockAmount string
    BlockNumber int64
    LogIndex int
    AuthenticatedWallet string
}

type TransferTransactionResponse struct {
    Out StockTransactionResponse `json:"out"`
    In StockTransactionResponse `json:"in"`
}

type StockTransactionResponse struct {
    ID int64 `json:"id"`
    StockID int64 `json:"stock_id"`
    Ticker string `json:"ticker"`
    StockName string `json:"stock_name"`
    IdxTicker string `json:"idx_ticker"`
    WalletAddress string `json:"wallet_address"`
    Side string `json:"side"`
    IdrxAmount string `json:"idrx_amount"`
    StockAmount string `json:"stock_amount"`
    ProtocolFeeIdrx string `json:"protocol_fee_idrx"`
    TxHash string `json:"tx_hash"`
    BlockNumber int64 `json:"block_number"`
    LogIndex int `json:"log_index"`
    CreatedAt time.Time `json:"created_at"`
}

func (service *StockTransactionService) Record(ctx context.Context, request RecordStockTransactionRequest) (model.StockTransaction, bool, error) {
    side := strings.ToLower(request.Side)
    if side != "buy" && side != "sell" {
        return model.StockTransaction{}, false, ErrInvalidTransactionSide
    }

    existing, found, err := service.Transactions.FindByTxHash(ctx, request.TxHash)
    if err != nil {
        return model.StockTransaction{}, false, err
    }

    if found {
        return existing, false, nil
    }

    stock, found, err := service.Stocks.FindByTickerOrIdxTicker(ctx, request.Ticker)
    if err != nil {
        return model.StockTransaction{}, false, err
    }

    if !found {
        return model.StockTransaction{}, false, ErrStockNotFound
    }

    if !strings.EqualFold(request.AuthenticatedWallet, request.WalletAddress) {
        return model.StockTransaction{}, false, ErrWalletMismatch
    }

    if service.Verifier == nil {
        return model.StockTransaction{}, false, ErrVerifierUnavailable
    }

    event, err := service.Verifier.VerifySwapped(ctx, request.TxHash, stock.Ticker)
    if err != nil {
        return model.StockTransaction{}, false, ErrOnChainMismatch
    }

    if event.BuyStock != (side == "buy") {
        return model.StockTransaction{}, false, ErrOnChainMismatch
    }

    if !strings.EqualFold(event.User.Hex(), request.WalletAddress) {
        return model.StockTransaction{}, false, ErrOnChainMismatch
    }

    idrxAmount := event.AmountOut.String()
    stockAmount := event.AmountIn.String()
    if event.BuyStock {
        idrxAmount = event.AmountIn.String()
        stockAmount = event.AmountOut.String()
    }

    protocolFeeIdrx := request.ProtocolFeeIdrx
    if protocolFeeIdrx == "" {
        protocolFeeIdrx = "0"
    }

    transaction, err := service.Transactions.Create(ctx, repository.StockTransactionCreateInput{
        StockID: stock.ID,
        WalletAddress: strings.ToLower(request.WalletAddress),
        Side: side,
        IdrxAmount: idrxAmount,
        StockAmount: stockAmount,
        ProtocolFeeIdrx: protocolFeeIdrx,
        TxHash: request.TxHash,
        BlockNumber: request.BlockNumber,
        LogIndex: request.LogIndex,
    })

    return transaction, err == nil, err
}

func (service *StockTransactionService) ListByWallet(ctx context.Context, walletAddress string) ([]StockTransactionResponse, error) {
    if strings.TrimSpace(walletAddress) == "" {
        return nil, ErrWalletAddressRequired
    }

    transactions, err := service.Transactions.FindByWallet(ctx, walletAddress)
    if err != nil {
        return nil, err
    }

    items := make([]StockTransactionResponse, 0, len(transactions))
    for _, transaction := range transactions {
        items = append(items, service.toResponse(transaction))
    }

    return items, nil
}

func (service *StockTransactionService) RecordTransfer(ctx context.Context, request RecordTransferRequest) (TransferTransactionResponse, bool, error) {
    fromAddress := strings.ToLower(strings.TrimSpace(request.FromAddress))
    toAddress := strings.ToLower(strings.TrimSpace(request.ToAddress))
    if fromAddress == "" || toAddress == "" {
        return TransferTransactionResponse{}, false, ErrTransferAddressRequired
    }

    if fromAddress == toAddress {
        return TransferTransactionResponse{}, false, ErrTransferSameAddress
    }

    stock, found, err := service.Stocks.FindByTickerOrIdxTicker(ctx, request.Ticker)
    if err != nil {
        return TransferTransactionResponse{}, false, err
    }

    if !found {
        return TransferTransactionResponse{}, false, ErrStockNotFound
    }

    existingOut, outFound, err := service.Transactions.FindByTxHashLogWalletSide(ctx, request.TxHash, request.LogIndex, fromAddress, "transfer-out")
    if err != nil {
        return TransferTransactionResponse{}, false, err
    }

    existingIn, inFound, err := service.Transactions.FindByTxHashLogWalletSide(ctx, request.TxHash, request.LogIndex, toAddress, "transfer-in")
    if err != nil {
        return TransferTransactionResponse{}, false, err
    }

    if outFound && inFound {
        return TransferTransactionResponse{
            Out: service.toResponse(existingOut),
            In: service.toResponse(existingIn),
        }, false, nil
    }

    if outFound || inFound {
        return TransferTransactionResponse{}, false, ErrTransferRecordIncomplete
    }

    if !strings.EqualFold(request.AuthenticatedWallet, fromAddress) {
        return TransferTransactionResponse{}, false, ErrWalletMismatch
    }

    if stock.ContractAddress == nil || strings.TrimSpace(*stock.ContractAddress) == "" {
        return TransferTransactionResponse{}, false, ErrStockNotFound
    }

    if service.Verifier == nil {
        return TransferTransactionResponse{}, false, ErrVerifierUnavailable
    }

    event, err := service.Verifier.VerifyTransfer(ctx, request.TxHash, common.HexToAddress(*stock.ContractAddress), request.LogIndex)
    if err != nil {
        return TransferTransactionResponse{}, false, ErrOnChainMismatch
    }

    if !strings.EqualFold(event.From.Hex(), fromAddress) || !strings.EqualFold(event.To.Hex(), toAddress) {
        return TransferTransactionResponse{}, false, ErrOnChainMismatch
    }

    stockAmount := event.Amount.String()

    rows, err := service.Transactions.CreateMany(ctx, []repository.StockTransactionCreateInput{
        {
            StockID: stock.ID,
            WalletAddress: fromAddress,
            Side: "transfer-out",
            IdrxAmount: request.IdrxAmount,
            StockAmount: stockAmount,
            TxHash: request.TxHash,
            BlockNumber: request.BlockNumber,
            LogIndex: request.LogIndex,
        },
        {
            StockID: stock.ID,
            WalletAddress: toAddress,
            Side: "transfer-in",
            IdrxAmount: request.IdrxAmount,
            StockAmount: stockAmount,
            TxHash: request.TxHash,
            BlockNumber: request.BlockNumber,
            LogIndex: request.LogIndex,
        },
    })
    if err != nil {
        return TransferTransactionResponse{}, false, err
    }

    rows[0].Stock = stock
    rows[1].Stock = stock

    return TransferTransactionResponse{
        Out: service.toResponse(rows[0]),
        In: service.toResponse(rows[1]),
    }, true, nil
}

func (service *StockTransactionService) toResponse(transaction model.StockTransaction) StockTransactionResponse {
    return StockTransactionResponse{
        ID: transaction.ID,
        StockID: transaction.StockID,
        Ticker: transaction.Stock.Ticker,
        StockName: transaction.Stock.StockName,
        IdxTicker: transaction.Stock.IdxTicker,
        WalletAddress: transaction.WalletAddress,
        Side: transaction.Side,
        IdrxAmount: transaction.IdrxAmount,
        StockAmount: transaction.StockAmount,
        ProtocolFeeIdrx: transaction.ProtocolFeeIdrx,
        TxHash: transaction.TxHash,
        BlockNumber: transaction.BlockNumber,
        LogIndex: transaction.LogIndex,
        CreatedAt: transaction.CreatedAt,
    }
}
