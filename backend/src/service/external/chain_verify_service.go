package external

import (
    "context"
    "errors"
    "fmt"
    "math/big"
    "os"
    "strings"

    "github.com/ethereum/go-ethereum/accounts/abi"
    "github.com/ethereum/go-ethereum/common"
    "github.com/ethereum/go-ethereum/core/types"
    "github.com/ethereum/go-ethereum/crypto"
    "github.com/ethereum/go-ethereum/ethclient"
)

var (
    ErrReceiptNotFound = errors.New("chainverify: transaction receipt not found")
    ErrTxFailed = errors.New("chainverify: transaction reverted")
    ErrEventNotFound = errors.New("chainverify: expected event not found in receipt logs")
    ErrNotDirectTransfer = errors.New("chainverify: transaction target is not the stock token")
)

var (
    redeemRequestedTopic = crypto.Keccak256Hash([]byte("RedeemRequested(uint256,address,string,uint256,uint256)"))
    swappedTopic = crypto.Keccak256Hash([]byte("Swapped(string,address,bool,uint256,uint256)"))
    transferTopic = crypto.Keccak256Hash([]byte("Transfer(address,address,uint256)"))
)

var (
    stringType, _ = abi.NewType("string", "", nil)
    uint256Type, _ = abi.NewType("uint256", "", nil)
    boolType, _ = abi.NewType("bool", "", nil)
)

var (
    redeemRequestedDataArguments = abi.Arguments{{Type: stringType}, {Type: uint256Type}, {Type: uint256Type}}
    swappedDataArguments = abi.Arguments{{Type: boolType}, {Type: uint256Type}, {Type: uint256Type}}
)

type RedeemRequestedEvent struct {
    RequestID *big.Int
    User common.Address
    Ticker string
    TokenAmount *big.Int
    FeeIdrx *big.Int
}

type SwappedEvent struct {
    User common.Address
    BuyStock bool
    AmountIn *big.Int
    AmountOut *big.Int
}

type TransferEvent struct {
    From common.Address
    To common.Address
    Amount *big.Int
}

type ChainVerifyService struct {
    client *ethclient.Client
    protocolAddress common.Address
}

func NewChainVerifyServiceFromEnv() (*ChainVerifyService, error) {
    return NewChainVerifyService(os.Getenv("ALCHEMY_RPC_URL"), os.Getenv("PULSAR_PROTOCOL"))
}

func NewChainVerifyService(rpcURL string, protocolAddress string) (*ChainVerifyService, error) {
    if strings.TrimSpace(rpcURL) == "" || strings.TrimSpace(protocolAddress) == "" {
        return nil, fmt.Errorf("chainverify: missing RPC URL or protocol address")
    }

    client, err := ethclient.Dial(rpcURL)
    if err != nil {
        return nil, fmt.Errorf("chainverify: dial: %w", err)
    }

    return &ChainVerifyService{client: client, protocolAddress: common.HexToAddress(protocolAddress)}, nil
}

func (service *ChainVerifyService) VerifyRedeemRequested(ctx context.Context, transactionHash string) (*RedeemRequestedEvent, error) {
    receipt, err := service.loadSuccessfulReceipt(ctx, transactionHash)
    if err != nil {
        return nil, err
    }

    for _, receiptLog := range receipt.Logs {
        if receiptLog.Address != service.protocolAddress || len(receiptLog.Topics) != 3 || receiptLog.Topics[0] != redeemRequestedTopic {
            continue
        }

        values, err := redeemRequestedDataArguments.Unpack(receiptLog.Data)
        if err != nil {
            return nil, fmt.Errorf("chainverify: decode RedeemRequested data: %w", err)
        }

        ticker, tickerOk := values[0].(string)
        tokenAmount, tokenAmountOk := values[1].(*big.Int)
        feeIdrx, feeOk := values[2].(*big.Int)
        if !tickerOk || !tokenAmountOk || !feeOk {
            return nil, fmt.Errorf("chainverify: unexpected field type in RedeemRequested log")
        }

        return &RedeemRequestedEvent{
            RequestID: new(big.Int).SetBytes(receiptLog.Topics[1].Bytes()),
            User: common.BytesToAddress(receiptLog.Topics[2].Bytes()),
            Ticker: ticker,
            TokenAmount: tokenAmount,
            FeeIdrx: feeIdrx,
        }, nil
    }

    return nil, ErrEventNotFound
}

func (service *ChainVerifyService) VerifySwapped(ctx context.Context, transactionHash string, ticker string) (*SwappedEvent, error) {
    receipt, err := service.loadSuccessfulReceipt(ctx, transactionHash)
    if err != nil {
        return nil, err
    }

    tickerTopic := crypto.Keccak256Hash([]byte(ticker))

    for _, receiptLog := range receipt.Logs {
        if receiptLog.Address != service.protocolAddress || len(receiptLog.Topics) != 3 {
            continue
        }

        if receiptLog.Topics[0] != swappedTopic || receiptLog.Topics[1] != tickerTopic {
            continue
        }

        values, err := swappedDataArguments.Unpack(receiptLog.Data)
        if err != nil {
            return nil, fmt.Errorf("chainverify: decode Swapped data: %w", err)
        }

        buyStock, buyStockOk := values[0].(bool)
        amountIn, amountInOk := values[1].(*big.Int)
        amountOut, amountOutOk := values[2].(*big.Int)
        if !buyStockOk || !amountInOk || !amountOutOk {
            return nil, fmt.Errorf("chainverify: unexpected field type in Swapped log")
        }

        return &SwappedEvent{
            User: common.BytesToAddress(receiptLog.Topics[2].Bytes()),
            BuyStock: buyStock,
            AmountIn: amountIn,
            AmountOut: amountOut,
        }, nil
    }

    return nil, ErrEventNotFound
}

// ctx: request context.
// transactionHash: hash of a direct transfer or transferFrom call on the token.
// tokenAddress: stock token contract; the transaction must target it.
// logIndex: index of the Transfer log in the block.
func (service *ChainVerifyService) VerifyTransfer(ctx context.Context, transactionHash string, tokenAddress common.Address, logIndex int) (*TransferEvent, error) {
    receipt, err := service.loadSuccessfulReceipt(ctx, transactionHash)
    if err != nil {
        return nil, err
    }

    transaction, _, err := service.client.TransactionByHash(ctx, common.HexToHash(strings.TrimSpace(transactionHash)))
    if err != nil {
        return nil, fmt.Errorf("chainverify: transaction lookup: %w", err)
    }

    target := transaction.To()
    if target == nil || *target != tokenAddress {
        return nil, ErrNotDirectTransfer
    }

    for _, receiptLog := range receipt.Logs {
        if receiptLog.Address != tokenAddress || int(receiptLog.Index) != logIndex {
            continue
        }

        if len(receiptLog.Topics) != 3 || receiptLog.Topics[0] != transferTopic {
            continue
        }

        return &TransferEvent{
            From: common.BytesToAddress(receiptLog.Topics[1].Bytes()),
            To: common.BytesToAddress(receiptLog.Topics[2].Bytes()),
            Amount: new(big.Int).SetBytes(receiptLog.Data),
        }, nil
    }

    return nil, ErrEventNotFound
}

func (service *ChainVerifyService) loadSuccessfulReceipt(ctx context.Context, transactionHash string) (*types.Receipt, error) {
    receipt, err := service.client.TransactionReceipt(ctx, common.HexToHash(strings.TrimSpace(transactionHash)))
    if err != nil {
        return nil, fmt.Errorf("%w: %s (%v)", ErrReceiptNotFound, transactionHash, err)
    }

    if receipt.Status != types.ReceiptStatusSuccessful {
        return nil, fmt.Errorf("%w: %s", ErrTxFailed, transactionHash)
    }

    return receipt, nil
}
