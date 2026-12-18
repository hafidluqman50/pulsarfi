// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package abi

import (
	"context"
	"errors"
	"math/big"
	"strings"
	"time"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/event"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = errors.New
	_ = big.NewInt
	_ = strings.NewReader
	_ = ethereum.NotFound
	_ = bind.Bind
	_ = common.Big1
	_ = types.BloomLookup
	_ = event.NewSubscription
	_ = abi.ConvertType
	_ = time.Tick
	_ = context.Background
)

// PulsarProtocolMetaData contains all meta data concerning the PulsarProtocol contract.
var PulsarProtocolMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"CUSTODIAN_ROLE\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"DEFAULT_ADMIN_ROLE\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"GUARDIAN_ROLE\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"THRESHOLD\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint8\",\"internalType\":\"uint8\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"UPGRADE_INTERFACE_VERSION\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"string\",\"internalType\":\"string\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"accumulatedLiquidityFees\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"accumulatedTradeFees\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"activityPeriod\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"activityPoints\",\"inputs\":[{\"name\":\"period\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"custodian\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"points\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"addLiquidity\",\"inputs\":[{\"name\":\"ticker\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"idrxAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"stockAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"sqrtPriceLowerX96\",\"type\":\"uint160\",\"internalType\":\"uint160\"},{\"name\":\"sqrtPriceUpperX96\",\"type\":\"uint160\",\"internalType\":\"uint160\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"approveKYC\",\"inputs\":[{\"name\":\"wallet\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"approveMint\",\"inputs\":[{\"name\":\"proposalId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"approveRedeem\",\"inputs\":[{\"name\":\"requestId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"carriedLiquidityFees\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"closeExpiredMint\",\"inputs\":[{\"name\":\"proposalId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"closeExpiredRedeem\",\"inputs\":[{\"name\":\"requestId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"collectFees\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"distributeFees\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"emergencyWithdraw\",\"inputs\":[{\"name\":\"ticker\",\"type\":\"string\",\"internalType\":\"string\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"executeMint\",\"inputs\":[{\"name\":\"proposalId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"executeRedeem\",\"inputs\":[{\"name\":\"requestId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"executeReject\",\"inputs\":[{\"name\":\"requestId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"executeRejectMint\",\"inputs\":[{\"name\":\"proposalId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"getRoleAdmin\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getTickers\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"string[]\",\"internalType\":\"string[]\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"grantRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"hasApprovedMint\",\"inputs\":[{\"name\":\"proposalId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"custodian\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"voted\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"hasApprovedRedeem\",\"inputs\":[{\"name\":\"requestId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"custodian\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"voted\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"hasPendingRequest\",\"inputs\":[{\"name\":\"ticker\",\"type\":\"string\",\"internalType\":\"string\"}],\"outputs\":[{\"name\":\"pending\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"hasRejectedMint\",\"inputs\":[{\"name\":\"proposalId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"custodian\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"voted\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"hasRejectedRedeem\",\"inputs\":[{\"name\":\"requestId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"custodian\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"voted\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"hasRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"idrx\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"initialize\",\"inputs\":[{\"name\":\"admin_\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"guardian_\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"idrx_\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"treasury_\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"poolManager_\",\"type\":\"address\",\"internalType\":\"contractIPoolManager\"},{\"name\":\"swapHook_\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"opsContract_\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"custodians_\",\"type\":\"address[]\",\"internalType\":\"address[]\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"isActiveCustodian\",\"inputs\":[{\"name\":\"custodian\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"active\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"kycApproved\",\"inputs\":[{\"name\":\"wallet\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"approved\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"liquidityFeeBasisPoints\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"minimumDistributionThreshold\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"opsContract\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"pause\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"pauseHook\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"paused\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"poolKeys\",\"inputs\":[{\"name\":\"ticker\",\"type\":\"string\",\"internalType\":\"string\"}],\"outputs\":[{\"name\":\"currency0\",\"type\":\"address\",\"internalType\":\"Currency\"},{\"name\":\"currency1\",\"type\":\"address\",\"internalType\":\"Currency\"},{\"name\":\"fee\",\"type\":\"uint24\",\"internalType\":\"uint24\"},{\"name\":\"tickSpacing\",\"type\":\"int24\",\"internalType\":\"int24\"},{\"name\":\"hooks\",\"type\":\"address\",\"internalType\":\"contractIHooks\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"poolManager\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIPoolManager\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"proposalCount\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"proposals\",\"inputs\":[{\"name\":\"proposalId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"ticker\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"stockName\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"idxTicker\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"tokenAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"idrxAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"attestationHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"initialSqrtPriceX96\",\"type\":\"uint160\",\"internalType\":\"uint160\"},{\"name\":\"sqrtPriceLowerX96\",\"type\":\"uint160\",\"internalType\":\"uint160\"},{\"name\":\"sqrtPriceUpperX96\",\"type\":\"uint160\",\"internalType\":\"uint160\"},{\"name\":\"requester\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"approvalCount\",\"type\":\"uint8\",\"internalType\":\"uint8\"},{\"name\":\"rejectCount\",\"type\":\"uint8\",\"internalType\":\"uint8\"},{\"name\":\"executed\",\"type\":\"bool\",\"internalType\":\"bool\"},{\"name\":\"rejected\",\"type\":\"bool\",\"internalType\":\"bool\"},{\"name\":\"createdAt\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"proxiableUUID\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"quoteStockToIdrx\",\"inputs\":[{\"name\":\"ticker\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"tokenAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"redeemFeeBasisPoints\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"redeemRequestCount\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"redeemRequests\",\"inputs\":[{\"name\":\"requestId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"ticker\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"user\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"tokenAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"feeIdrx\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"approvalCount\",\"type\":\"uint8\",\"internalType\":\"uint8\"},{\"name\":\"rejectCount\",\"type\":\"uint8\",\"internalType\":\"uint8\"},{\"name\":\"processed\",\"type\":\"bool\",\"internalType\":\"bool\"},{\"name\":\"approved\",\"type\":\"bool\",\"internalType\":\"bool\"},{\"name\":\"createdAt\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"rejectMint\",\"inputs\":[{\"name\":\"proposalId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"rejectRedeem\",\"inputs\":[{\"name\":\"requestId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"renounceRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"callerConfirmation\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"requestMint\",\"inputs\":[{\"name\":\"ticker\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"stockName\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"idxTicker\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"tokenAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"idrxAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"attestationHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"initialSqrtPriceX96\",\"type\":\"uint160\",\"internalType\":\"uint160\"},{\"name\":\"sqrtPriceLowerX96\",\"type\":\"uint160\",\"internalType\":\"uint160\"},{\"name\":\"sqrtPriceUpperX96\",\"type\":\"uint160\",\"internalType\":\"uint160\"}],\"outputs\":[{\"name\":\"proposalId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"requestRedeem\",\"inputs\":[{\"name\":\"ticker\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"tokenAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"maximumFeeIdrx\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"revokeCustodian\",\"inputs\":[{\"name\":\"custodian\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"revokeKYC\",\"inputs\":[{\"name\":\"wallet\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"revokeRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setLiquidityFeeBasisPoints\",\"inputs\":[{\"name\":\"newFeeBasisPoints\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setMinimumDistributionThreshold\",\"inputs\":[{\"name\":\"threshold\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setOpsContract\",\"inputs\":[{\"name\":\"opsContract_\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setRedeemFeeBasisPoints\",\"inputs\":[{\"name\":\"newFeeBasisPoints\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setTradeFeeBasisPoints\",\"inputs\":[{\"name\":\"newFeeBasisPoints\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setTreasury\",\"inputs\":[{\"name\":\"treasury_\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"stocks\",\"inputs\":[{\"name\":\"ticker\",\"type\":\"string\",\"internalType\":\"string\"}],\"outputs\":[{\"name\":\"stock\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"supportsInterface\",\"inputs\":[{\"name\":\"interfaceId\",\"type\":\"bytes4\",\"internalType\":\"bytes4\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"swap\",\"inputs\":[{\"name\":\"ticker\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"amountIn\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"minimumAmountOut\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"buyStock\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"swapHook\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"totalActivityPoints\",\"inputs\":[{\"name\":\"period\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"points\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"tradeFeeBasisPoints\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"treasury\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"unlockCallback\",\"inputs\":[{\"name\":\"data\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"unpause\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"unpauseHook\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"upgradeToAndCall\",\"inputs\":[{\"name\":\"newImplementation\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"data\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[],\"stateMutability\":\"payable\"},{\"type\":\"event\",\"name\":\"CustodianRevoked\",\"inputs\":[{\"name\":\"custodian\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"guardian\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"EmergencyWithdrawn\",\"inputs\":[{\"name\":\"ticker\",\"type\":\"string\",\"indexed\":true,\"internalType\":\"string\"},{\"name\":\"idrxRecovered\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"stockRecovered\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"FeesCollected\",\"inputs\":[{\"name\":\"tradeFees\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"liquidityFees\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"FeesDistributed\",\"inputs\":[{\"name\":\"period\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"tradeFees\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"liquidityFees\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"carriedLiquidityFees\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Initialized\",\"inputs\":[{\"name\":\"version\",\"type\":\"uint64\",\"indexed\":false,\"internalType\":\"uint64\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"KYCApproved\",\"inputs\":[{\"name\":\"wallet\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"KYCRevoked\",\"inputs\":[{\"name\":\"wallet\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"LiquidityAdded\",\"inputs\":[{\"name\":\"ticker\",\"type\":\"string\",\"indexed\":true,\"internalType\":\"string\"},{\"name\":\"idrxAmount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"stockAmount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"LiquidityFeeBasisPointsUpdated\",\"inputs\":[{\"name\":\"feeBasisPoints\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"MinimumDistributionThresholdUpdated\",\"inputs\":[{\"name\":\"threshold\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"MintApproved\",\"inputs\":[{\"name\":\"proposalId\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"approver\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"approvalCount\",\"type\":\"uint8\",\"indexed\":false,\"internalType\":\"uint8\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"MintExecuted\",\"inputs\":[{\"name\":\"proposalId\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"MintExpired\",\"inputs\":[{\"name\":\"proposalId\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"closer\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"MintLeftoverReturned\",\"inputs\":[{\"name\":\"proposalId\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"executor\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"idrxAmount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"stockAmount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"MintRejected\",\"inputs\":[{\"name\":\"proposalId\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"executor\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"MintRejectionVoted\",\"inputs\":[{\"name\":\"proposalId\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"custodian\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"rejectCount\",\"type\":\"uint8\",\"indexed\":false,\"internalType\":\"uint8\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"MintRequested\",\"inputs\":[{\"name\":\"proposalId\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"requester\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"ticker\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OpsContractUpdated\",\"inputs\":[{\"name\":\"opsContract\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Paused\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"PoolCreated\",\"inputs\":[{\"name\":\"ticker\",\"type\":\"string\",\"indexed\":true,\"internalType\":\"string\"},{\"name\":\"sqrtPriceX96\",\"type\":\"uint160\",\"indexed\":false,\"internalType\":\"uint160\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RedeemApproved\",\"inputs\":[{\"name\":\"requestId\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"custodian\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"approvalCount\",\"type\":\"uint8\",\"indexed\":false,\"internalType\":\"uint8\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RedeemExecuted\",\"inputs\":[{\"name\":\"requestId\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"executor\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RedeemExpired\",\"inputs\":[{\"name\":\"requestId\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"closer\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RedeemFeeBasisPointsUpdated\",\"inputs\":[{\"name\":\"feeBasisPoints\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RedeemRejected\",\"inputs\":[{\"name\":\"requestId\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"executor\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RedeemRejectionVoted\",\"inputs\":[{\"name\":\"requestId\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"custodian\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"rejectCount\",\"type\":\"uint8\",\"indexed\":false,\"internalType\":\"uint8\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RedeemRequested\",\"inputs\":[{\"name\":\"requestId\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"user\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"ticker\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"},{\"name\":\"tokenAmount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"feeIdrx\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleAdminChanged\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"previousAdminRole\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"newAdminRole\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleGranted\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"sender\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleRevoked\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"sender\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"StockDeployed\",\"inputs\":[{\"name\":\"ticker\",\"type\":\"string\",\"indexed\":true,\"internalType\":\"string\"},{\"name\":\"contractAddress\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Swapped\",\"inputs\":[{\"name\":\"ticker\",\"type\":\"string\",\"indexed\":true,\"internalType\":\"string\"},{\"name\":\"user\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"buyStock\",\"type\":\"bool\",\"indexed\":false,\"internalType\":\"bool\"},{\"name\":\"amountIn\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"amountOut\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"TokensMinted\",\"inputs\":[{\"name\":\"ticker\",\"type\":\"string\",\"indexed\":true,\"internalType\":\"string\"},{\"name\":\"to\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"attestationHash\",\"type\":\"bytes32\",\"indexed\":false,\"internalType\":\"bytes32\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"TokensRedeemed\",\"inputs\":[{\"name\":\"ticker\",\"type\":\"string\",\"indexed\":true,\"internalType\":\"string\"},{\"name\":\"from\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"TradeFeeBasisPointsUpdated\",\"inputs\":[{\"name\":\"feeBasisPoints\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"TreasuryUpdated\",\"inputs\":[{\"name\":\"treasury\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Unpaused\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Upgraded\",\"inputs\":[{\"name\":\"implementation\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"AccessControlBadConfirmation\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"AccessControlUnauthorizedAccount\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"neededRole\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]},{\"type\":\"error\",\"name\":\"AddressEmptyCode\",\"inputs\":[{\"name\":\"target\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"AlreadyVoted\",\"inputs\":[{\"name\":\"id\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"custodian\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"BelowDistributionThreshold\",\"inputs\":[{\"name\":\"balance\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"threshold\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"ERC1967InvalidImplementation\",\"inputs\":[{\"name\":\"implementation\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"ERC1967NonPayable\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"EnforcedPause\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"ExpectedPause\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"FailedCall\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"FeeAboveMaximum\",\"inputs\":[{\"name\":\"feeBasisPoints\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"FeeChangeNotAllowed\",\"inputs\":[{\"name\":\"caller\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"InvalidAddress\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidAmount\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidInitialization\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidSqrtPrice\",\"inputs\":[{\"name\":\"sqrtPriceX96\",\"type\":\"uint160\",\"internalType\":\"uint160\"}]},{\"type\":\"error\",\"name\":\"KYCRequired\",\"inputs\":[{\"name\":\"wallet\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"MintRequestPending\",\"inputs\":[{\"name\":\"ticker\",\"type\":\"string\",\"internalType\":\"string\"}]},{\"type\":\"error\",\"name\":\"NotCustodian\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"NotInitializing\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"NotPoolManager\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"OpsNotConfigured\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"PoolExists\",\"inputs\":[{\"name\":\"ticker\",\"type\":\"string\",\"internalType\":\"string\"}]},{\"type\":\"error\",\"name\":\"PoolNotFound\",\"inputs\":[{\"name\":\"ticker\",\"type\":\"string\",\"internalType\":\"string\"}]},{\"type\":\"error\",\"name\":\"PoolPriceOutOfBounds\",\"inputs\":[{\"name\":\"sqrtPriceX96\",\"type\":\"uint160\",\"internalType\":\"uint160\"},{\"name\":\"sqrtPriceLowerX96\",\"type\":\"uint160\",\"internalType\":\"uint160\"},{\"name\":\"sqrtPriceUpperX96\",\"type\":\"uint160\",\"internalType\":\"uint160\"}]},{\"type\":\"error\",\"name\":\"ProposalClosed\",\"inputs\":[{\"name\":\"proposalId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"ProposalExpired\",\"inputs\":[{\"name\":\"proposalId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"ProposalNotExpired\",\"inputs\":[{\"name\":\"proposalId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"ProposalNotFound\",\"inputs\":[{\"name\":\"proposalId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"RedeemFeeTooHigh\",\"inputs\":[{\"name\":\"feeIdrx\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"maximumFeeIdrx\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"RedeemRequestAlreadyProcessed\",\"inputs\":[{\"name\":\"requestId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"RedeemRequestNotExpired\",\"inputs\":[{\"name\":\"requestId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"RedeemRequestNotFound\",\"inputs\":[{\"name\":\"requestId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"RedeemThresholdNotMet\",\"inputs\":[{\"name\":\"requestId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"current\",\"type\":\"uint8\",\"internalType\":\"uint8\"},{\"name\":\"required\",\"type\":\"uint8\",\"internalType\":\"uint8\"}]},{\"type\":\"error\",\"name\":\"SafeCastOverflowedUintDowncast\",\"inputs\":[{\"name\":\"bits\",\"type\":\"uint8\",\"internalType\":\"uint8\"},{\"name\":\"value\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"SafeCastOverflowedUintToInt\",\"inputs\":[{\"name\":\"value\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"SafeERC20FailedOperation\",\"inputs\":[{\"name\":\"token\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"SlippageExceeded\",\"inputs\":[{\"name\":\"amountOut\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"minimumAmountOut\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"StockMetadataMismatch\",\"inputs\":[{\"name\":\"ticker\",\"type\":\"string\",\"internalType\":\"string\"}]},{\"type\":\"error\",\"name\":\"StockNotFound\",\"inputs\":[{\"name\":\"ticker\",\"type\":\"string\",\"internalType\":\"string\"}]},{\"type\":\"error\",\"name\":\"ThresholdNotMet\",\"inputs\":[{\"name\":\"proposalId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"current\",\"type\":\"uint8\",\"internalType\":\"uint8\"},{\"name\":\"required\",\"type\":\"uint8\",\"internalType\":\"uint8\"}]},{\"type\":\"error\",\"name\":\"UUPSUnauthorizedCallContext\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"UUPSUnsupportedProxiableUUID\",\"inputs\":[{\"name\":\"slot\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]}]",
}

// PulsarProtocolABI is the input ABI used to generate the binding from.
// Deprecated: Use PulsarProtocolMetaData.ABI instead.
var PulsarProtocolABI = PulsarProtocolMetaData.ABI

// PulsarProtocol is an auto generated Go binding around an Ethereum contract.
type PulsarProtocol struct {
	PulsarProtocolCaller     // Read-only binding to the contract
	PulsarProtocolTransactor // Write-only binding to the contract
	PulsarProtocolFilterer   // Log filterer for contract events
}

// PulsarProtocolCaller is an auto generated read-only Go binding around an Ethereum contract.
type PulsarProtocolCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PulsarProtocolTransactor is an auto generated write-only Go binding around an Ethereum contract.
type PulsarProtocolTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PulsarProtocolFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type PulsarProtocolFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PulsarProtocolSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type PulsarProtocolSession struct {
	Contract     *PulsarProtocol   // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// PulsarProtocolCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type PulsarProtocolCallerSession struct {
	Contract *PulsarProtocolCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts         // Call options to use throughout this session
}

// PulsarProtocolTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type PulsarProtocolTransactorSession struct {
	Contract     *PulsarProtocolTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts         // Transaction auth options to use throughout this session
}

// PulsarProtocolRaw is an auto generated low-level Go binding around an Ethereum contract.
type PulsarProtocolRaw struct {
	Contract *PulsarProtocol // Generic contract binding to access the raw methods on
}

// PulsarProtocolCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type PulsarProtocolCallerRaw struct {
	Contract *PulsarProtocolCaller // Generic read-only contract binding to access the raw methods on
}

// PulsarProtocolTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type PulsarProtocolTransactorRaw struct {
	Contract *PulsarProtocolTransactor // Generic write-only contract binding to access the raw methods on
}

// NewPulsarProtocol creates a new instance of PulsarProtocol, bound to a specific deployed contract.
func NewPulsarProtocol(address common.Address, backend bind.ContractBackend) (*PulsarProtocol, error) {
	contract, err := bindPulsarProtocol(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &PulsarProtocol{PulsarProtocolCaller: PulsarProtocolCaller{contract: contract}, PulsarProtocolTransactor: PulsarProtocolTransactor{contract: contract}, PulsarProtocolFilterer: PulsarProtocolFilterer{contract: contract}}, nil
}

// NewPulsarProtocolCaller creates a new read-only instance of PulsarProtocol, bound to a specific deployed contract.
func NewPulsarProtocolCaller(address common.Address, caller bind.ContractCaller) (*PulsarProtocolCaller, error) {
	contract, err := bindPulsarProtocol(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &PulsarProtocolCaller{contract: contract}, nil
}

// NewPulsarProtocolTransactor creates a new write-only instance of PulsarProtocol, bound to a specific deployed contract.
func NewPulsarProtocolTransactor(address common.Address, transactor bind.ContractTransactor) (*PulsarProtocolTransactor, error) {
	contract, err := bindPulsarProtocol(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &PulsarProtocolTransactor{contract: contract}, nil
}

// NewPulsarProtocolFilterer creates a new log filterer instance of PulsarProtocol, bound to a specific deployed contract.
func NewPulsarProtocolFilterer(address common.Address, filterer bind.ContractFilterer) (*PulsarProtocolFilterer, error) {
	contract, err := bindPulsarProtocol(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &PulsarProtocolFilterer{contract: contract}, nil
}

// bindPulsarProtocol binds a generic wrapper to an already deployed contract.
func bindPulsarProtocol(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := PulsarProtocolMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_PulsarProtocol *PulsarProtocolRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _PulsarProtocol.Contract.PulsarProtocolCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_PulsarProtocol *PulsarProtocolRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.PulsarProtocolTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_PulsarProtocol *PulsarProtocolRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.PulsarProtocolTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_PulsarProtocol *PulsarProtocolCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _PulsarProtocol.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_PulsarProtocol *PulsarProtocolTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_PulsarProtocol *PulsarProtocolTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.contract.Transact(opts, method, params...)
}

// CUSTODIANROLE is a free data retrieval call binding the contract method 0xc79445d0.
//
// Solidity: function CUSTODIAN_ROLE() view returns(bytes32)
func (_PulsarProtocol *PulsarProtocolCaller) CUSTODIANROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _PulsarProtocol.contract.Call(opts, &out, "CUSTODIAN_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// CUSTODIANROLE is a free data retrieval call binding the contract method 0xc79445d0.
//
// Solidity: function CUSTODIAN_ROLE() view returns(bytes32)
func (_PulsarProtocol *PulsarProtocolSession) CUSTODIANROLE() ([32]byte, error) {
	return _PulsarProtocol.Contract.CUSTODIANROLE(&_PulsarProtocol.CallOpts)
}

// CUSTODIANROLE is a free data retrieval call binding the contract method 0xc79445d0.
//
// Solidity: function CUSTODIAN_ROLE() view returns(bytes32)
func (_PulsarProtocol *PulsarProtocolCallerSession) CUSTODIANROLE() ([32]byte, error) {
	return _PulsarProtocol.Contract.CUSTODIANROLE(&_PulsarProtocol.CallOpts)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_PulsarProtocol *PulsarProtocolCaller) DEFAULTADMINROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _PulsarProtocol.contract.Call(opts, &out, "DEFAULT_ADMIN_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_PulsarProtocol *PulsarProtocolSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _PulsarProtocol.Contract.DEFAULTADMINROLE(&_PulsarProtocol.CallOpts)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_PulsarProtocol *PulsarProtocolCallerSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _PulsarProtocol.Contract.DEFAULTADMINROLE(&_PulsarProtocol.CallOpts)
}

// GUARDIANROLE is a free data retrieval call binding the contract method 0x24ea54f4.
//
// Solidity: function GUARDIAN_ROLE() view returns(bytes32)
func (_PulsarProtocol *PulsarProtocolCaller) GUARDIANROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _PulsarProtocol.contract.Call(opts, &out, "GUARDIAN_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GUARDIANROLE is a free data retrieval call binding the contract method 0x24ea54f4.
//
// Solidity: function GUARDIAN_ROLE() view returns(bytes32)
func (_PulsarProtocol *PulsarProtocolSession) GUARDIANROLE() ([32]byte, error) {
	return _PulsarProtocol.Contract.GUARDIANROLE(&_PulsarProtocol.CallOpts)
}

// GUARDIANROLE is a free data retrieval call binding the contract method 0x24ea54f4.
//
// Solidity: function GUARDIAN_ROLE() view returns(bytes32)
func (_PulsarProtocol *PulsarProtocolCallerSession) GUARDIANROLE() ([32]byte, error) {
	return _PulsarProtocol.Contract.GUARDIANROLE(&_PulsarProtocol.CallOpts)
}

// THRESHOLD is a free data retrieval call binding the contract method 0x785ffb37.
//
// Solidity: function THRESHOLD() view returns(uint8)
func (_PulsarProtocol *PulsarProtocolCaller) THRESHOLD(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _PulsarProtocol.contract.Call(opts, &out, "THRESHOLD")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// THRESHOLD is a free data retrieval call binding the contract method 0x785ffb37.
//
// Solidity: function THRESHOLD() view returns(uint8)
func (_PulsarProtocol *PulsarProtocolSession) THRESHOLD() (uint8, error) {
	return _PulsarProtocol.Contract.THRESHOLD(&_PulsarProtocol.CallOpts)
}

// THRESHOLD is a free data retrieval call binding the contract method 0x785ffb37.
//
// Solidity: function THRESHOLD() view returns(uint8)
func (_PulsarProtocol *PulsarProtocolCallerSession) THRESHOLD() (uint8, error) {
	return _PulsarProtocol.Contract.THRESHOLD(&_PulsarProtocol.CallOpts)
}

// UPGRADEINTERFACEVERSION is a free data retrieval call binding the contract method 0xad3cb1cc.
//
// Solidity: function UPGRADE_INTERFACE_VERSION() view returns(string)
func (_PulsarProtocol *PulsarProtocolCaller) UPGRADEINTERFACEVERSION(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _PulsarProtocol.contract.Call(opts, &out, "UPGRADE_INTERFACE_VERSION")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// UPGRADEINTERFACEVERSION is a free data retrieval call binding the contract method 0xad3cb1cc.
//
// Solidity: function UPGRADE_INTERFACE_VERSION() view returns(string)
func (_PulsarProtocol *PulsarProtocolSession) UPGRADEINTERFACEVERSION() (string, error) {
	return _PulsarProtocol.Contract.UPGRADEINTERFACEVERSION(&_PulsarProtocol.CallOpts)
}

// UPGRADEINTERFACEVERSION is a free data retrieval call binding the contract method 0xad3cb1cc.
//
// Solidity: function UPGRADE_INTERFACE_VERSION() view returns(string)
func (_PulsarProtocol *PulsarProtocolCallerSession) UPGRADEINTERFACEVERSION() (string, error) {
	return _PulsarProtocol.Contract.UPGRADEINTERFACEVERSION(&_PulsarProtocol.CallOpts)
}

// AccumulatedLiquidityFees is a free data retrieval call binding the contract method 0xe37530bf.
//
// Solidity: function accumulatedLiquidityFees() view returns(uint256)
func (_PulsarProtocol *PulsarProtocolCaller) AccumulatedLiquidityFees(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _PulsarProtocol.contract.Call(opts, &out, "accumulatedLiquidityFees")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// AccumulatedLiquidityFees is a free data retrieval call binding the contract method 0xe37530bf.
//
// Solidity: function accumulatedLiquidityFees() view returns(uint256)
func (_PulsarProtocol *PulsarProtocolSession) AccumulatedLiquidityFees() (*big.Int, error) {
	return _PulsarProtocol.Contract.AccumulatedLiquidityFees(&_PulsarProtocol.CallOpts)
}

// AccumulatedLiquidityFees is a free data retrieval call binding the contract method 0xe37530bf.
//
// Solidity: function accumulatedLiquidityFees() view returns(uint256)
func (_PulsarProtocol *PulsarProtocolCallerSession) AccumulatedLiquidityFees() (*big.Int, error) {
	return _PulsarProtocol.Contract.AccumulatedLiquidityFees(&_PulsarProtocol.CallOpts)
}

// AccumulatedTradeFees is a free data retrieval call binding the contract method 0xfcb6bc1e.
//
// Solidity: function accumulatedTradeFees() view returns(uint256)
func (_PulsarProtocol *PulsarProtocolCaller) AccumulatedTradeFees(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _PulsarProtocol.contract.Call(opts, &out, "accumulatedTradeFees")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// AccumulatedTradeFees is a free data retrieval call binding the contract method 0xfcb6bc1e.
//
// Solidity: function accumulatedTradeFees() view returns(uint256)
func (_PulsarProtocol *PulsarProtocolSession) AccumulatedTradeFees() (*big.Int, error) {
	return _PulsarProtocol.Contract.AccumulatedTradeFees(&_PulsarProtocol.CallOpts)
}

// AccumulatedTradeFees is a free data retrieval call binding the contract method 0xfcb6bc1e.
//
// Solidity: function accumulatedTradeFees() view returns(uint256)
func (_PulsarProtocol *PulsarProtocolCallerSession) AccumulatedTradeFees() (*big.Int, error) {
	return _PulsarProtocol.Contract.AccumulatedTradeFees(&_PulsarProtocol.CallOpts)
}

// ActivityPeriod is a free data retrieval call binding the contract method 0x7c4cf793.
//
// Solidity: function activityPeriod() view returns(uint256)
func (_PulsarProtocol *PulsarProtocolCaller) ActivityPeriod(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _PulsarProtocol.contract.Call(opts, &out, "activityPeriod")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ActivityPeriod is a free data retrieval call binding the contract method 0x7c4cf793.
//
// Solidity: function activityPeriod() view returns(uint256)
func (_PulsarProtocol *PulsarProtocolSession) ActivityPeriod() (*big.Int, error) {
	return _PulsarProtocol.Contract.ActivityPeriod(&_PulsarProtocol.CallOpts)
}

// ActivityPeriod is a free data retrieval call binding the contract method 0x7c4cf793.
//
// Solidity: function activityPeriod() view returns(uint256)
func (_PulsarProtocol *PulsarProtocolCallerSession) ActivityPeriod() (*big.Int, error) {
	return _PulsarProtocol.Contract.ActivityPeriod(&_PulsarProtocol.CallOpts)
}

// ActivityPoints is a free data retrieval call binding the contract method 0x60d1b56c.
//
// Solidity: function activityPoints(uint256 period, address custodian) view returns(uint256 points)
func (_PulsarProtocol *PulsarProtocolCaller) ActivityPoints(opts *bind.CallOpts, period *big.Int, custodian common.Address) (*big.Int, error) {
	var out []interface{}
	err := _PulsarProtocol.contract.Call(opts, &out, "activityPoints", period, custodian)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ActivityPoints is a free data retrieval call binding the contract method 0x60d1b56c.
//
// Solidity: function activityPoints(uint256 period, address custodian) view returns(uint256 points)
func (_PulsarProtocol *PulsarProtocolSession) ActivityPoints(period *big.Int, custodian common.Address) (*big.Int, error) {
	return _PulsarProtocol.Contract.ActivityPoints(&_PulsarProtocol.CallOpts, period, custodian)
}

// ActivityPoints is a free data retrieval call binding the contract method 0x60d1b56c.
//
// Solidity: function activityPoints(uint256 period, address custodian) view returns(uint256 points)
func (_PulsarProtocol *PulsarProtocolCallerSession) ActivityPoints(period *big.Int, custodian common.Address) (*big.Int, error) {
	return _PulsarProtocol.Contract.ActivityPoints(&_PulsarProtocol.CallOpts, period, custodian)
}

// CarriedLiquidityFees is a free data retrieval call binding the contract method 0x6724e54c.
//
// Solidity: function carriedLiquidityFees() view returns(uint256)
func (_PulsarProtocol *PulsarProtocolCaller) CarriedLiquidityFees(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _PulsarProtocol.contract.Call(opts, &out, "carriedLiquidityFees")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// CarriedLiquidityFees is a free data retrieval call binding the contract method 0x6724e54c.
//
// Solidity: function carriedLiquidityFees() view returns(uint256)
func (_PulsarProtocol *PulsarProtocolSession) CarriedLiquidityFees() (*big.Int, error) {
	return _PulsarProtocol.Contract.CarriedLiquidityFees(&_PulsarProtocol.CallOpts)
}

// CarriedLiquidityFees is a free data retrieval call binding the contract method 0x6724e54c.
//
// Solidity: function carriedLiquidityFees() view returns(uint256)
func (_PulsarProtocol *PulsarProtocolCallerSession) CarriedLiquidityFees() (*big.Int, error) {
	return _PulsarProtocol.Contract.CarriedLiquidityFees(&_PulsarProtocol.CallOpts)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_PulsarProtocol *PulsarProtocolCaller) GetRoleAdmin(opts *bind.CallOpts, role [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _PulsarProtocol.contract.Call(opts, &out, "getRoleAdmin", role)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_PulsarProtocol *PulsarProtocolSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _PulsarProtocol.Contract.GetRoleAdmin(&_PulsarProtocol.CallOpts, role)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_PulsarProtocol *PulsarProtocolCallerSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _PulsarProtocol.Contract.GetRoleAdmin(&_PulsarProtocol.CallOpts, role)
}

// GetTickers is a free data retrieval call binding the contract method 0x01068dea.
//
// Solidity: function getTickers() view returns(string[])
func (_PulsarProtocol *PulsarProtocolCaller) GetTickers(opts *bind.CallOpts) ([]string, error) {
	var out []interface{}
	err := _PulsarProtocol.contract.Call(opts, &out, "getTickers")

	if err != nil {
		return *new([]string), err
	}

	out0 := *abi.ConvertType(out[0], new([]string)).(*[]string)

	return out0, err

}

// GetTickers is a free data retrieval call binding the contract method 0x01068dea.
//
// Solidity: function getTickers() view returns(string[])
func (_PulsarProtocol *PulsarProtocolSession) GetTickers() ([]string, error) {
	return _PulsarProtocol.Contract.GetTickers(&_PulsarProtocol.CallOpts)
}

// GetTickers is a free data retrieval call binding the contract method 0x01068dea.
//
// Solidity: function getTickers() view returns(string[])
func (_PulsarProtocol *PulsarProtocolCallerSession) GetTickers() ([]string, error) {
	return _PulsarProtocol.Contract.GetTickers(&_PulsarProtocol.CallOpts)
}

// HasApprovedMint is a free data retrieval call binding the contract method 0xe9dbde23.
//
// Solidity: function hasApprovedMint(uint256 proposalId, address custodian) view returns(bool voted)
func (_PulsarProtocol *PulsarProtocolCaller) HasApprovedMint(opts *bind.CallOpts, proposalId *big.Int, custodian common.Address) (bool, error) {
	var out []interface{}
	err := _PulsarProtocol.contract.Call(opts, &out, "hasApprovedMint", proposalId, custodian)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasApprovedMint is a free data retrieval call binding the contract method 0xe9dbde23.
//
// Solidity: function hasApprovedMint(uint256 proposalId, address custodian) view returns(bool voted)
func (_PulsarProtocol *PulsarProtocolSession) HasApprovedMint(proposalId *big.Int, custodian common.Address) (bool, error) {
	return _PulsarProtocol.Contract.HasApprovedMint(&_PulsarProtocol.CallOpts, proposalId, custodian)
}

// HasApprovedMint is a free data retrieval call binding the contract method 0xe9dbde23.
//
// Solidity: function hasApprovedMint(uint256 proposalId, address custodian) view returns(bool voted)
func (_PulsarProtocol *PulsarProtocolCallerSession) HasApprovedMint(proposalId *big.Int, custodian common.Address) (bool, error) {
	return _PulsarProtocol.Contract.HasApprovedMint(&_PulsarProtocol.CallOpts, proposalId, custodian)
}

// HasApprovedRedeem is a free data retrieval call binding the contract method 0x27d6cdb1.
//
// Solidity: function hasApprovedRedeem(uint256 requestId, address custodian) view returns(bool voted)
func (_PulsarProtocol *PulsarProtocolCaller) HasApprovedRedeem(opts *bind.CallOpts, requestId *big.Int, custodian common.Address) (bool, error) {
	var out []interface{}
	err := _PulsarProtocol.contract.Call(opts, &out, "hasApprovedRedeem", requestId, custodian)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasApprovedRedeem is a free data retrieval call binding the contract method 0x27d6cdb1.
//
// Solidity: function hasApprovedRedeem(uint256 requestId, address custodian) view returns(bool voted)
func (_PulsarProtocol *PulsarProtocolSession) HasApprovedRedeem(requestId *big.Int, custodian common.Address) (bool, error) {
	return _PulsarProtocol.Contract.HasApprovedRedeem(&_PulsarProtocol.CallOpts, requestId, custodian)
}

// HasApprovedRedeem is a free data retrieval call binding the contract method 0x27d6cdb1.
//
// Solidity: function hasApprovedRedeem(uint256 requestId, address custodian) view returns(bool voted)
func (_PulsarProtocol *PulsarProtocolCallerSession) HasApprovedRedeem(requestId *big.Int, custodian common.Address) (bool, error) {
	return _PulsarProtocol.Contract.HasApprovedRedeem(&_PulsarProtocol.CallOpts, requestId, custodian)
}

// HasPendingRequest is a free data retrieval call binding the contract method 0xcd2362c3.
//
// Solidity: function hasPendingRequest(string ticker) view returns(bool pending)
func (_PulsarProtocol *PulsarProtocolCaller) HasPendingRequest(opts *bind.CallOpts, ticker string) (bool, error) {
	var out []interface{}
	err := _PulsarProtocol.contract.Call(opts, &out, "hasPendingRequest", ticker)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasPendingRequest is a free data retrieval call binding the contract method 0xcd2362c3.
//
// Solidity: function hasPendingRequest(string ticker) view returns(bool pending)
func (_PulsarProtocol *PulsarProtocolSession) HasPendingRequest(ticker string) (bool, error) {
	return _PulsarProtocol.Contract.HasPendingRequest(&_PulsarProtocol.CallOpts, ticker)
}

// HasPendingRequest is a free data retrieval call binding the contract method 0xcd2362c3.
//
// Solidity: function hasPendingRequest(string ticker) view returns(bool pending)
func (_PulsarProtocol *PulsarProtocolCallerSession) HasPendingRequest(ticker string) (bool, error) {
	return _PulsarProtocol.Contract.HasPendingRequest(&_PulsarProtocol.CallOpts, ticker)
}

// HasRejectedMint is a free data retrieval call binding the contract method 0x83d0f4ef.
//
// Solidity: function hasRejectedMint(uint256 proposalId, address custodian) view returns(bool voted)
func (_PulsarProtocol *PulsarProtocolCaller) HasRejectedMint(opts *bind.CallOpts, proposalId *big.Int, custodian common.Address) (bool, error) {
	var out []interface{}
	err := _PulsarProtocol.contract.Call(opts, &out, "hasRejectedMint", proposalId, custodian)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasRejectedMint is a free data retrieval call binding the contract method 0x83d0f4ef.
//
// Solidity: function hasRejectedMint(uint256 proposalId, address custodian) view returns(bool voted)
func (_PulsarProtocol *PulsarProtocolSession) HasRejectedMint(proposalId *big.Int, custodian common.Address) (bool, error) {
	return _PulsarProtocol.Contract.HasRejectedMint(&_PulsarProtocol.CallOpts, proposalId, custodian)
}

// HasRejectedMint is a free data retrieval call binding the contract method 0x83d0f4ef.
//
// Solidity: function hasRejectedMint(uint256 proposalId, address custodian) view returns(bool voted)
func (_PulsarProtocol *PulsarProtocolCallerSession) HasRejectedMint(proposalId *big.Int, custodian common.Address) (bool, error) {
	return _PulsarProtocol.Contract.HasRejectedMint(&_PulsarProtocol.CallOpts, proposalId, custodian)
}

// HasRejectedRedeem is a free data retrieval call binding the contract method 0xe2afe8d0.
//
// Solidity: function hasRejectedRedeem(uint256 requestId, address custodian) view returns(bool voted)
func (_PulsarProtocol *PulsarProtocolCaller) HasRejectedRedeem(opts *bind.CallOpts, requestId *big.Int, custodian common.Address) (bool, error) {
	var out []interface{}
	err := _PulsarProtocol.contract.Call(opts, &out, "hasRejectedRedeem", requestId, custodian)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasRejectedRedeem is a free data retrieval call binding the contract method 0xe2afe8d0.
//
// Solidity: function hasRejectedRedeem(uint256 requestId, address custodian) view returns(bool voted)
func (_PulsarProtocol *PulsarProtocolSession) HasRejectedRedeem(requestId *big.Int, custodian common.Address) (bool, error) {
	return _PulsarProtocol.Contract.HasRejectedRedeem(&_PulsarProtocol.CallOpts, requestId, custodian)
}

// HasRejectedRedeem is a free data retrieval call binding the contract method 0xe2afe8d0.
//
// Solidity: function hasRejectedRedeem(uint256 requestId, address custodian) view returns(bool voted)
func (_PulsarProtocol *PulsarProtocolCallerSession) HasRejectedRedeem(requestId *big.Int, custodian common.Address) (bool, error) {
	return _PulsarProtocol.Contract.HasRejectedRedeem(&_PulsarProtocol.CallOpts, requestId, custodian)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_PulsarProtocol *PulsarProtocolCaller) HasRole(opts *bind.CallOpts, role [32]byte, account common.Address) (bool, error) {
	var out []interface{}
	err := _PulsarProtocol.contract.Call(opts, &out, "hasRole", role, account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_PulsarProtocol *PulsarProtocolSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _PulsarProtocol.Contract.HasRole(&_PulsarProtocol.CallOpts, role, account)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_PulsarProtocol *PulsarProtocolCallerSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _PulsarProtocol.Contract.HasRole(&_PulsarProtocol.CallOpts, role, account)
}

// Idrx is a free data retrieval call binding the contract method 0xe172c609.
//
// Solidity: function idrx() view returns(address)
func (_PulsarProtocol *PulsarProtocolCaller) Idrx(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _PulsarProtocol.contract.Call(opts, &out, "idrx")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Idrx is a free data retrieval call binding the contract method 0xe172c609.
//
// Solidity: function idrx() view returns(address)
func (_PulsarProtocol *PulsarProtocolSession) Idrx() (common.Address, error) {
	return _PulsarProtocol.Contract.Idrx(&_PulsarProtocol.CallOpts)
}

// Idrx is a free data retrieval call binding the contract method 0xe172c609.
//
// Solidity: function idrx() view returns(address)
func (_PulsarProtocol *PulsarProtocolCallerSession) Idrx() (common.Address, error) {
	return _PulsarProtocol.Contract.Idrx(&_PulsarProtocol.CallOpts)
}

// IsActiveCustodian is a free data retrieval call binding the contract method 0xb87cbc42.
//
// Solidity: function isActiveCustodian(address custodian) view returns(bool active)
func (_PulsarProtocol *PulsarProtocolCaller) IsActiveCustodian(opts *bind.CallOpts, custodian common.Address) (bool, error) {
	var out []interface{}
	err := _PulsarProtocol.contract.Call(opts, &out, "isActiveCustodian", custodian)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsActiveCustodian is a free data retrieval call binding the contract method 0xb87cbc42.
//
// Solidity: function isActiveCustodian(address custodian) view returns(bool active)
func (_PulsarProtocol *PulsarProtocolSession) IsActiveCustodian(custodian common.Address) (bool, error) {
	return _PulsarProtocol.Contract.IsActiveCustodian(&_PulsarProtocol.CallOpts, custodian)
}

// IsActiveCustodian is a free data retrieval call binding the contract method 0xb87cbc42.
//
// Solidity: function isActiveCustodian(address custodian) view returns(bool active)
func (_PulsarProtocol *PulsarProtocolCallerSession) IsActiveCustodian(custodian common.Address) (bool, error) {
	return _PulsarProtocol.Contract.IsActiveCustodian(&_PulsarProtocol.CallOpts, custodian)
}

// KycApproved is a free data retrieval call binding the contract method 0x6641cc64.
//
// Solidity: function kycApproved(address wallet) view returns(bool approved)
func (_PulsarProtocol *PulsarProtocolCaller) KycApproved(opts *bind.CallOpts, wallet common.Address) (bool, error) {
	var out []interface{}
	err := _PulsarProtocol.contract.Call(opts, &out, "kycApproved", wallet)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// KycApproved is a free data retrieval call binding the contract method 0x6641cc64.
//
// Solidity: function kycApproved(address wallet) view returns(bool approved)
func (_PulsarProtocol *PulsarProtocolSession) KycApproved(wallet common.Address) (bool, error) {
	return _PulsarProtocol.Contract.KycApproved(&_PulsarProtocol.CallOpts, wallet)
}

// KycApproved is a free data retrieval call binding the contract method 0x6641cc64.
//
// Solidity: function kycApproved(address wallet) view returns(bool approved)
func (_PulsarProtocol *PulsarProtocolCallerSession) KycApproved(wallet common.Address) (bool, error) {
	return _PulsarProtocol.Contract.KycApproved(&_PulsarProtocol.CallOpts, wallet)
}

// LiquidityFeeBasisPoints is a free data retrieval call binding the contract method 0x8fb4beff.
//
// Solidity: function liquidityFeeBasisPoints() view returns(uint256)
func (_PulsarProtocol *PulsarProtocolCaller) LiquidityFeeBasisPoints(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _PulsarProtocol.contract.Call(opts, &out, "liquidityFeeBasisPoints")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LiquidityFeeBasisPoints is a free data retrieval call binding the contract method 0x8fb4beff.
//
// Solidity: function liquidityFeeBasisPoints() view returns(uint256)
func (_PulsarProtocol *PulsarProtocolSession) LiquidityFeeBasisPoints() (*big.Int, error) {
	return _PulsarProtocol.Contract.LiquidityFeeBasisPoints(&_PulsarProtocol.CallOpts)
}

// LiquidityFeeBasisPoints is a free data retrieval call binding the contract method 0x8fb4beff.
//
// Solidity: function liquidityFeeBasisPoints() view returns(uint256)
func (_PulsarProtocol *PulsarProtocolCallerSession) LiquidityFeeBasisPoints() (*big.Int, error) {
	return _PulsarProtocol.Contract.LiquidityFeeBasisPoints(&_PulsarProtocol.CallOpts)
}

// MinimumDistributionThreshold is a free data retrieval call binding the contract method 0x18e3b2fc.
//
// Solidity: function minimumDistributionThreshold() view returns(uint256)
func (_PulsarProtocol *PulsarProtocolCaller) MinimumDistributionThreshold(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _PulsarProtocol.contract.Call(opts, &out, "minimumDistributionThreshold")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MinimumDistributionThreshold is a free data retrieval call binding the contract method 0x18e3b2fc.
//
// Solidity: function minimumDistributionThreshold() view returns(uint256)
func (_PulsarProtocol *PulsarProtocolSession) MinimumDistributionThreshold() (*big.Int, error) {
	return _PulsarProtocol.Contract.MinimumDistributionThreshold(&_PulsarProtocol.CallOpts)
}

// MinimumDistributionThreshold is a free data retrieval call binding the contract method 0x18e3b2fc.
//
// Solidity: function minimumDistributionThreshold() view returns(uint256)
func (_PulsarProtocol *PulsarProtocolCallerSession) MinimumDistributionThreshold() (*big.Int, error) {
	return _PulsarProtocol.Contract.MinimumDistributionThreshold(&_PulsarProtocol.CallOpts)
}

// OpsContract is a free data retrieval call binding the contract method 0xdc96d689.
//
// Solidity: function opsContract() view returns(address)
func (_PulsarProtocol *PulsarProtocolCaller) OpsContract(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _PulsarProtocol.contract.Call(opts, &out, "opsContract")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// OpsContract is a free data retrieval call binding the contract method 0xdc96d689.
//
// Solidity: function opsContract() view returns(address)
func (_PulsarProtocol *PulsarProtocolSession) OpsContract() (common.Address, error) {
	return _PulsarProtocol.Contract.OpsContract(&_PulsarProtocol.CallOpts)
}

// OpsContract is a free data retrieval call binding the contract method 0xdc96d689.
//
// Solidity: function opsContract() view returns(address)
func (_PulsarProtocol *PulsarProtocolCallerSession) OpsContract() (common.Address, error) {
	return _PulsarProtocol.Contract.OpsContract(&_PulsarProtocol.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_PulsarProtocol *PulsarProtocolCaller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _PulsarProtocol.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_PulsarProtocol *PulsarProtocolSession) Paused() (bool, error) {
	return _PulsarProtocol.Contract.Paused(&_PulsarProtocol.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_PulsarProtocol *PulsarProtocolCallerSession) Paused() (bool, error) {
	return _PulsarProtocol.Contract.Paused(&_PulsarProtocol.CallOpts)
}

// PoolKeys is a free data retrieval call binding the contract method 0x42c0baaf.
//
// Solidity: function poolKeys(string ticker) view returns(address currency0, address currency1, uint24 fee, int24 tickSpacing, address hooks)
func (_PulsarProtocol *PulsarProtocolCaller) PoolKeys(opts *bind.CallOpts, ticker string) (struct {
	Currency0   common.Address
	Currency1   common.Address
	Fee         *big.Int
	TickSpacing *big.Int
	Hooks       common.Address
}, error) {
	var out []interface{}
	err := _PulsarProtocol.contract.Call(opts, &out, "poolKeys", ticker)

	outstruct := new(struct {
		Currency0   common.Address
		Currency1   common.Address
		Fee         *big.Int
		TickSpacing *big.Int
		Hooks       common.Address
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Currency0 = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.Currency1 = *abi.ConvertType(out[1], new(common.Address)).(*common.Address)
	outstruct.Fee = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.TickSpacing = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.Hooks = *abi.ConvertType(out[4], new(common.Address)).(*common.Address)

	return *outstruct, err

}

// PoolKeys is a free data retrieval call binding the contract method 0x42c0baaf.
//
// Solidity: function poolKeys(string ticker) view returns(address currency0, address currency1, uint24 fee, int24 tickSpacing, address hooks)
func (_PulsarProtocol *PulsarProtocolSession) PoolKeys(ticker string) (struct {
	Currency0   common.Address
	Currency1   common.Address
	Fee         *big.Int
	TickSpacing *big.Int
	Hooks       common.Address
}, error) {
	return _PulsarProtocol.Contract.PoolKeys(&_PulsarProtocol.CallOpts, ticker)
}

// PoolKeys is a free data retrieval call binding the contract method 0x42c0baaf.
//
// Solidity: function poolKeys(string ticker) view returns(address currency0, address currency1, uint24 fee, int24 tickSpacing, address hooks)
func (_PulsarProtocol *PulsarProtocolCallerSession) PoolKeys(ticker string) (struct {
	Currency0   common.Address
	Currency1   common.Address
	Fee         *big.Int
	TickSpacing *big.Int
	Hooks       common.Address
}, error) {
	return _PulsarProtocol.Contract.PoolKeys(&_PulsarProtocol.CallOpts, ticker)
}

// PoolManager is a free data retrieval call binding the contract method 0xdc4c90d3.
//
// Solidity: function poolManager() view returns(address)
func (_PulsarProtocol *PulsarProtocolCaller) PoolManager(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _PulsarProtocol.contract.Call(opts, &out, "poolManager")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PoolManager is a free data retrieval call binding the contract method 0xdc4c90d3.
//
// Solidity: function poolManager() view returns(address)
func (_PulsarProtocol *PulsarProtocolSession) PoolManager() (common.Address, error) {
	return _PulsarProtocol.Contract.PoolManager(&_PulsarProtocol.CallOpts)
}

// PoolManager is a free data retrieval call binding the contract method 0xdc4c90d3.
//
// Solidity: function poolManager() view returns(address)
func (_PulsarProtocol *PulsarProtocolCallerSession) PoolManager() (common.Address, error) {
	return _PulsarProtocol.Contract.PoolManager(&_PulsarProtocol.CallOpts)
}

// ProposalCount is a free data retrieval call binding the contract method 0xda35c664.
//
// Solidity: function proposalCount() view returns(uint256)
func (_PulsarProtocol *PulsarProtocolCaller) ProposalCount(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _PulsarProtocol.contract.Call(opts, &out, "proposalCount")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ProposalCount is a free data retrieval call binding the contract method 0xda35c664.
//
// Solidity: function proposalCount() view returns(uint256)
func (_PulsarProtocol *PulsarProtocolSession) ProposalCount() (*big.Int, error) {
	return _PulsarProtocol.Contract.ProposalCount(&_PulsarProtocol.CallOpts)
}

// ProposalCount is a free data retrieval call binding the contract method 0xda35c664.
//
// Solidity: function proposalCount() view returns(uint256)
func (_PulsarProtocol *PulsarProtocolCallerSession) ProposalCount() (*big.Int, error) {
	return _PulsarProtocol.Contract.ProposalCount(&_PulsarProtocol.CallOpts)
}

// Proposals is a free data retrieval call binding the contract method 0x013cf08b.
//
// Solidity: function proposals(uint256 proposalId) view returns(string ticker, string stockName, string idxTicker, uint256 tokenAmount, uint256 idrxAmount, bytes32 attestationHash, uint160 initialSqrtPriceX96, uint160 sqrtPriceLowerX96, uint160 sqrtPriceUpperX96, address requester, uint8 approvalCount, uint8 rejectCount, bool executed, bool rejected, uint64 createdAt)
func (_PulsarProtocol *PulsarProtocolCaller) Proposals(opts *bind.CallOpts, proposalId *big.Int) (struct {
	Ticker              string
	StockName           string
	IdxTicker           string
	TokenAmount         *big.Int
	IdrxAmount          *big.Int
	AttestationHash     [32]byte
	InitialSqrtPriceX96 *big.Int
	SqrtPriceLowerX96   *big.Int
	SqrtPriceUpperX96   *big.Int
	Requester           common.Address
	ApprovalCount       uint8
	RejectCount         uint8
	Executed            bool
	Rejected            bool
	CreatedAt           uint64
}, error) {
	var out []interface{}
	err := _PulsarProtocol.contract.Call(opts, &out, "proposals", proposalId)

	outstruct := new(struct {
		Ticker              string
		StockName           string
		IdxTicker           string
		TokenAmount         *big.Int
		IdrxAmount          *big.Int
		AttestationHash     [32]byte
		InitialSqrtPriceX96 *big.Int
		SqrtPriceLowerX96   *big.Int
		SqrtPriceUpperX96   *big.Int
		Requester           common.Address
		ApprovalCount       uint8
		RejectCount         uint8
		Executed            bool
		Rejected            bool
		CreatedAt           uint64
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Ticker = *abi.ConvertType(out[0], new(string)).(*string)
	outstruct.StockName = *abi.ConvertType(out[1], new(string)).(*string)
	outstruct.IdxTicker = *abi.ConvertType(out[2], new(string)).(*string)
	outstruct.TokenAmount = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.IdrxAmount = *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)
	outstruct.AttestationHash = *abi.ConvertType(out[5], new([32]byte)).(*[32]byte)
	outstruct.InitialSqrtPriceX96 = *abi.ConvertType(out[6], new(*big.Int)).(**big.Int)
	outstruct.SqrtPriceLowerX96 = *abi.ConvertType(out[7], new(*big.Int)).(**big.Int)
	outstruct.SqrtPriceUpperX96 = *abi.ConvertType(out[8], new(*big.Int)).(**big.Int)
	outstruct.Requester = *abi.ConvertType(out[9], new(common.Address)).(*common.Address)
	outstruct.ApprovalCount = *abi.ConvertType(out[10], new(uint8)).(*uint8)
	outstruct.RejectCount = *abi.ConvertType(out[11], new(uint8)).(*uint8)
	outstruct.Executed = *abi.ConvertType(out[12], new(bool)).(*bool)
	outstruct.Rejected = *abi.ConvertType(out[13], new(bool)).(*bool)
	outstruct.CreatedAt = *abi.ConvertType(out[14], new(uint64)).(*uint64)

	return *outstruct, err

}

// Proposals is a free data retrieval call binding the contract method 0x013cf08b.
//
// Solidity: function proposals(uint256 proposalId) view returns(string ticker, string stockName, string idxTicker, uint256 tokenAmount, uint256 idrxAmount, bytes32 attestationHash, uint160 initialSqrtPriceX96, uint160 sqrtPriceLowerX96, uint160 sqrtPriceUpperX96, address requester, uint8 approvalCount, uint8 rejectCount, bool executed, bool rejected, uint64 createdAt)
func (_PulsarProtocol *PulsarProtocolSession) Proposals(proposalId *big.Int) (struct {
	Ticker              string
	StockName           string
	IdxTicker           string
	TokenAmount         *big.Int
	IdrxAmount          *big.Int
	AttestationHash     [32]byte
	InitialSqrtPriceX96 *big.Int
	SqrtPriceLowerX96   *big.Int
	SqrtPriceUpperX96   *big.Int
	Requester           common.Address
	ApprovalCount       uint8
	RejectCount         uint8
	Executed            bool
	Rejected            bool
	CreatedAt           uint64
}, error) {
	return _PulsarProtocol.Contract.Proposals(&_PulsarProtocol.CallOpts, proposalId)
}

// Proposals is a free data retrieval call binding the contract method 0x013cf08b.
//
// Solidity: function proposals(uint256 proposalId) view returns(string ticker, string stockName, string idxTicker, uint256 tokenAmount, uint256 idrxAmount, bytes32 attestationHash, uint160 initialSqrtPriceX96, uint160 sqrtPriceLowerX96, uint160 sqrtPriceUpperX96, address requester, uint8 approvalCount, uint8 rejectCount, bool executed, bool rejected, uint64 createdAt)
func (_PulsarProtocol *PulsarProtocolCallerSession) Proposals(proposalId *big.Int) (struct {
	Ticker              string
	StockName           string
	IdxTicker           string
	TokenAmount         *big.Int
	IdrxAmount          *big.Int
	AttestationHash     [32]byte
	InitialSqrtPriceX96 *big.Int
	SqrtPriceLowerX96   *big.Int
	SqrtPriceUpperX96   *big.Int
	Requester           common.Address
	ApprovalCount       uint8
	RejectCount         uint8
	Executed            bool
	Rejected            bool
	CreatedAt           uint64
}, error) {
	return _PulsarProtocol.Contract.Proposals(&_PulsarProtocol.CallOpts, proposalId)
}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_PulsarProtocol *PulsarProtocolCaller) ProxiableUUID(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _PulsarProtocol.contract.Call(opts, &out, "proxiableUUID")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_PulsarProtocol *PulsarProtocolSession) ProxiableUUID() ([32]byte, error) {
	return _PulsarProtocol.Contract.ProxiableUUID(&_PulsarProtocol.CallOpts)
}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_PulsarProtocol *PulsarProtocolCallerSession) ProxiableUUID() ([32]byte, error) {
	return _PulsarProtocol.Contract.ProxiableUUID(&_PulsarProtocol.CallOpts)
}

// QuoteStockToIdrx is a free data retrieval call binding the contract method 0x8f1d5526.
//
// Solidity: function quoteStockToIdrx(string ticker, uint256 tokenAmount) view returns(uint256)
func (_PulsarProtocol *PulsarProtocolCaller) QuoteStockToIdrx(opts *bind.CallOpts, ticker string, tokenAmount *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _PulsarProtocol.contract.Call(opts, &out, "quoteStockToIdrx", ticker, tokenAmount)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// QuoteStockToIdrx is a free data retrieval call binding the contract method 0x8f1d5526.
//
// Solidity: function quoteStockToIdrx(string ticker, uint256 tokenAmount) view returns(uint256)
func (_PulsarProtocol *PulsarProtocolSession) QuoteStockToIdrx(ticker string, tokenAmount *big.Int) (*big.Int, error) {
	return _PulsarProtocol.Contract.QuoteStockToIdrx(&_PulsarProtocol.CallOpts, ticker, tokenAmount)
}

// QuoteStockToIdrx is a free data retrieval call binding the contract method 0x8f1d5526.
//
// Solidity: function quoteStockToIdrx(string ticker, uint256 tokenAmount) view returns(uint256)
func (_PulsarProtocol *PulsarProtocolCallerSession) QuoteStockToIdrx(ticker string, tokenAmount *big.Int) (*big.Int, error) {
	return _PulsarProtocol.Contract.QuoteStockToIdrx(&_PulsarProtocol.CallOpts, ticker, tokenAmount)
}

// RedeemFeeBasisPoints is a free data retrieval call binding the contract method 0xba82051b.
//
// Solidity: function redeemFeeBasisPoints() view returns(uint256)
func (_PulsarProtocol *PulsarProtocolCaller) RedeemFeeBasisPoints(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _PulsarProtocol.contract.Call(opts, &out, "redeemFeeBasisPoints")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// RedeemFeeBasisPoints is a free data retrieval call binding the contract method 0xba82051b.
//
// Solidity: function redeemFeeBasisPoints() view returns(uint256)
func (_PulsarProtocol *PulsarProtocolSession) RedeemFeeBasisPoints() (*big.Int, error) {
	return _PulsarProtocol.Contract.RedeemFeeBasisPoints(&_PulsarProtocol.CallOpts)
}

// RedeemFeeBasisPoints is a free data retrieval call binding the contract method 0xba82051b.
//
// Solidity: function redeemFeeBasisPoints() view returns(uint256)
func (_PulsarProtocol *PulsarProtocolCallerSession) RedeemFeeBasisPoints() (*big.Int, error) {
	return _PulsarProtocol.Contract.RedeemFeeBasisPoints(&_PulsarProtocol.CallOpts)
}

// RedeemRequestCount is a free data retrieval call binding the contract method 0x43667ef8.
//
// Solidity: function redeemRequestCount() view returns(uint256)
func (_PulsarProtocol *PulsarProtocolCaller) RedeemRequestCount(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _PulsarProtocol.contract.Call(opts, &out, "redeemRequestCount")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// RedeemRequestCount is a free data retrieval call binding the contract method 0x43667ef8.
//
// Solidity: function redeemRequestCount() view returns(uint256)
func (_PulsarProtocol *PulsarProtocolSession) RedeemRequestCount() (*big.Int, error) {
	return _PulsarProtocol.Contract.RedeemRequestCount(&_PulsarProtocol.CallOpts)
}

// RedeemRequestCount is a free data retrieval call binding the contract method 0x43667ef8.
//
// Solidity: function redeemRequestCount() view returns(uint256)
func (_PulsarProtocol *PulsarProtocolCallerSession) RedeemRequestCount() (*big.Int, error) {
	return _PulsarProtocol.Contract.RedeemRequestCount(&_PulsarProtocol.CallOpts)
}

// RedeemRequests is a free data retrieval call binding the contract method 0xe85ba3e9.
//
// Solidity: function redeemRequests(uint256 requestId) view returns(string ticker, address user, uint256 tokenAmount, uint256 feeIdrx, uint8 approvalCount, uint8 rejectCount, bool processed, bool approved, uint64 createdAt)
func (_PulsarProtocol *PulsarProtocolCaller) RedeemRequests(opts *bind.CallOpts, requestId *big.Int) (struct {
	Ticker        string
	User          common.Address
	TokenAmount   *big.Int
	FeeIdrx       *big.Int
	ApprovalCount uint8
	RejectCount   uint8
	Processed     bool
	Approved      bool
	CreatedAt     uint64
}, error) {
	var out []interface{}
	err := _PulsarProtocol.contract.Call(opts, &out, "redeemRequests", requestId)

	outstruct := new(struct {
		Ticker        string
		User          common.Address
		TokenAmount   *big.Int
		FeeIdrx       *big.Int
		ApprovalCount uint8
		RejectCount   uint8
		Processed     bool
		Approved      bool
		CreatedAt     uint64
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Ticker = *abi.ConvertType(out[0], new(string)).(*string)
	outstruct.User = *abi.ConvertType(out[1], new(common.Address)).(*common.Address)
	outstruct.TokenAmount = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.FeeIdrx = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.ApprovalCount = *abi.ConvertType(out[4], new(uint8)).(*uint8)
	outstruct.RejectCount = *abi.ConvertType(out[5], new(uint8)).(*uint8)
	outstruct.Processed = *abi.ConvertType(out[6], new(bool)).(*bool)
	outstruct.Approved = *abi.ConvertType(out[7], new(bool)).(*bool)
	outstruct.CreatedAt = *abi.ConvertType(out[8], new(uint64)).(*uint64)

	return *outstruct, err

}

// RedeemRequests is a free data retrieval call binding the contract method 0xe85ba3e9.
//
// Solidity: function redeemRequests(uint256 requestId) view returns(string ticker, address user, uint256 tokenAmount, uint256 feeIdrx, uint8 approvalCount, uint8 rejectCount, bool processed, bool approved, uint64 createdAt)
func (_PulsarProtocol *PulsarProtocolSession) RedeemRequests(requestId *big.Int) (struct {
	Ticker        string
	User          common.Address
	TokenAmount   *big.Int
	FeeIdrx       *big.Int
	ApprovalCount uint8
	RejectCount   uint8
	Processed     bool
	Approved      bool
	CreatedAt     uint64
}, error) {
	return _PulsarProtocol.Contract.RedeemRequests(&_PulsarProtocol.CallOpts, requestId)
}

// RedeemRequests is a free data retrieval call binding the contract method 0xe85ba3e9.
//
// Solidity: function redeemRequests(uint256 requestId) view returns(string ticker, address user, uint256 tokenAmount, uint256 feeIdrx, uint8 approvalCount, uint8 rejectCount, bool processed, bool approved, uint64 createdAt)
func (_PulsarProtocol *PulsarProtocolCallerSession) RedeemRequests(requestId *big.Int) (struct {
	Ticker        string
	User          common.Address
	TokenAmount   *big.Int
	FeeIdrx       *big.Int
	ApprovalCount uint8
	RejectCount   uint8
	Processed     bool
	Approved      bool
	CreatedAt     uint64
}, error) {
	return _PulsarProtocol.Contract.RedeemRequests(&_PulsarProtocol.CallOpts, requestId)
}

// Stocks is a free data retrieval call binding the contract method 0x2efae33e.
//
// Solidity: function stocks(string ticker) view returns(address stock)
func (_PulsarProtocol *PulsarProtocolCaller) Stocks(opts *bind.CallOpts, ticker string) (common.Address, error) {
	var out []interface{}
	err := _PulsarProtocol.contract.Call(opts, &out, "stocks", ticker)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Stocks is a free data retrieval call binding the contract method 0x2efae33e.
//
// Solidity: function stocks(string ticker) view returns(address stock)
func (_PulsarProtocol *PulsarProtocolSession) Stocks(ticker string) (common.Address, error) {
	return _PulsarProtocol.Contract.Stocks(&_PulsarProtocol.CallOpts, ticker)
}

// Stocks is a free data retrieval call binding the contract method 0x2efae33e.
//
// Solidity: function stocks(string ticker) view returns(address stock)
func (_PulsarProtocol *PulsarProtocolCallerSession) Stocks(ticker string) (common.Address, error) {
	return _PulsarProtocol.Contract.Stocks(&_PulsarProtocol.CallOpts, ticker)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_PulsarProtocol *PulsarProtocolCaller) SupportsInterface(opts *bind.CallOpts, interfaceId [4]byte) (bool, error) {
	var out []interface{}
	err := _PulsarProtocol.contract.Call(opts, &out, "supportsInterface", interfaceId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_PulsarProtocol *PulsarProtocolSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _PulsarProtocol.Contract.SupportsInterface(&_PulsarProtocol.CallOpts, interfaceId)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_PulsarProtocol *PulsarProtocolCallerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _PulsarProtocol.Contract.SupportsInterface(&_PulsarProtocol.CallOpts, interfaceId)
}

// SwapHook is a free data retrieval call binding the contract method 0xc2dbba5f.
//
// Solidity: function swapHook() view returns(address)
func (_PulsarProtocol *PulsarProtocolCaller) SwapHook(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _PulsarProtocol.contract.Call(opts, &out, "swapHook")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// SwapHook is a free data retrieval call binding the contract method 0xc2dbba5f.
//
// Solidity: function swapHook() view returns(address)
func (_PulsarProtocol *PulsarProtocolSession) SwapHook() (common.Address, error) {
	return _PulsarProtocol.Contract.SwapHook(&_PulsarProtocol.CallOpts)
}

// SwapHook is a free data retrieval call binding the contract method 0xc2dbba5f.
//
// Solidity: function swapHook() view returns(address)
func (_PulsarProtocol *PulsarProtocolCallerSession) SwapHook() (common.Address, error) {
	return _PulsarProtocol.Contract.SwapHook(&_PulsarProtocol.CallOpts)
}

// TotalActivityPoints is a free data retrieval call binding the contract method 0x019ae582.
//
// Solidity: function totalActivityPoints(uint256 period) view returns(uint256 points)
func (_PulsarProtocol *PulsarProtocolCaller) TotalActivityPoints(opts *bind.CallOpts, period *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _PulsarProtocol.contract.Call(opts, &out, "totalActivityPoints", period)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalActivityPoints is a free data retrieval call binding the contract method 0x019ae582.
//
// Solidity: function totalActivityPoints(uint256 period) view returns(uint256 points)
func (_PulsarProtocol *PulsarProtocolSession) TotalActivityPoints(period *big.Int) (*big.Int, error) {
	return _PulsarProtocol.Contract.TotalActivityPoints(&_PulsarProtocol.CallOpts, period)
}

// TotalActivityPoints is a free data retrieval call binding the contract method 0x019ae582.
//
// Solidity: function totalActivityPoints(uint256 period) view returns(uint256 points)
func (_PulsarProtocol *PulsarProtocolCallerSession) TotalActivityPoints(period *big.Int) (*big.Int, error) {
	return _PulsarProtocol.Contract.TotalActivityPoints(&_PulsarProtocol.CallOpts, period)
}

// TradeFeeBasisPoints is a free data retrieval call binding the contract method 0xc3bf70f1.
//
// Solidity: function tradeFeeBasisPoints() view returns(uint256)
func (_PulsarProtocol *PulsarProtocolCaller) TradeFeeBasisPoints(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _PulsarProtocol.contract.Call(opts, &out, "tradeFeeBasisPoints")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TradeFeeBasisPoints is a free data retrieval call binding the contract method 0xc3bf70f1.
//
// Solidity: function tradeFeeBasisPoints() view returns(uint256)
func (_PulsarProtocol *PulsarProtocolSession) TradeFeeBasisPoints() (*big.Int, error) {
	return _PulsarProtocol.Contract.TradeFeeBasisPoints(&_PulsarProtocol.CallOpts)
}

// TradeFeeBasisPoints is a free data retrieval call binding the contract method 0xc3bf70f1.
//
// Solidity: function tradeFeeBasisPoints() view returns(uint256)
func (_PulsarProtocol *PulsarProtocolCallerSession) TradeFeeBasisPoints() (*big.Int, error) {
	return _PulsarProtocol.Contract.TradeFeeBasisPoints(&_PulsarProtocol.CallOpts)
}

// Treasury is a free data retrieval call binding the contract method 0x61d027b3.
//
// Solidity: function treasury() view returns(address)
func (_PulsarProtocol *PulsarProtocolCaller) Treasury(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _PulsarProtocol.contract.Call(opts, &out, "treasury")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Treasury is a free data retrieval call binding the contract method 0x61d027b3.
//
// Solidity: function treasury() view returns(address)
func (_PulsarProtocol *PulsarProtocolSession) Treasury() (common.Address, error) {
	return _PulsarProtocol.Contract.Treasury(&_PulsarProtocol.CallOpts)
}

// Treasury is a free data retrieval call binding the contract method 0x61d027b3.
//
// Solidity: function treasury() view returns(address)
func (_PulsarProtocol *PulsarProtocolCallerSession) Treasury() (common.Address, error) {
	return _PulsarProtocol.Contract.Treasury(&_PulsarProtocol.CallOpts)
}

// AddLiquidity is a paid mutator transaction binding the contract method 0xe0300060.
//
// Solidity: function addLiquidity(string ticker, uint256 idrxAmount, uint256 stockAmount, uint160 sqrtPriceLowerX96, uint160 sqrtPriceUpperX96) returns()
func (_PulsarProtocol *PulsarProtocolTransactor) AddLiquidity(opts *bind.TransactOpts, ticker string, idrxAmount *big.Int, stockAmount *big.Int, sqrtPriceLowerX96 *big.Int, sqrtPriceUpperX96 *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.contract.Transact(opts, "addLiquidity", ticker, idrxAmount, stockAmount, sqrtPriceLowerX96, sqrtPriceUpperX96)
}

// AddLiquidity is a paid mutator transaction binding the contract method 0xe0300060.
//
// Solidity: function addLiquidity(string ticker, uint256 idrxAmount, uint256 stockAmount, uint160 sqrtPriceLowerX96, uint160 sqrtPriceUpperX96) returns()
func (_PulsarProtocol *PulsarProtocolSession) AddLiquidity(ticker string, idrxAmount *big.Int, stockAmount *big.Int, sqrtPriceLowerX96 *big.Int, sqrtPriceUpperX96 *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.AddLiquidity(&_PulsarProtocol.TransactOpts, ticker, idrxAmount, stockAmount, sqrtPriceLowerX96, sqrtPriceUpperX96)
}

// AddLiquidity is a paid mutator transaction binding the contract method 0xe0300060.
//
// Solidity: function addLiquidity(string ticker, uint256 idrxAmount, uint256 stockAmount, uint160 sqrtPriceLowerX96, uint160 sqrtPriceUpperX96) returns()
func (_PulsarProtocol *PulsarProtocolTransactorSession) AddLiquidity(ticker string, idrxAmount *big.Int, stockAmount *big.Int, sqrtPriceLowerX96 *big.Int, sqrtPriceUpperX96 *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.AddLiquidity(&_PulsarProtocol.TransactOpts, ticker, idrxAmount, stockAmount, sqrtPriceLowerX96, sqrtPriceUpperX96)
}

// ApproveKYC is a paid mutator transaction binding the contract method 0x0e27324d.
//
// Solidity: function approveKYC(address wallet) returns()
func (_PulsarProtocol *PulsarProtocolTransactor) ApproveKYC(opts *bind.TransactOpts, wallet common.Address) (*types.Transaction, error) {
	return _PulsarProtocol.contract.Transact(opts, "approveKYC", wallet)
}

// ApproveKYC is a paid mutator transaction binding the contract method 0x0e27324d.
//
// Solidity: function approveKYC(address wallet) returns()
func (_PulsarProtocol *PulsarProtocolSession) ApproveKYC(wallet common.Address) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.ApproveKYC(&_PulsarProtocol.TransactOpts, wallet)
}

// ApproveKYC is a paid mutator transaction binding the contract method 0x0e27324d.
//
// Solidity: function approveKYC(address wallet) returns()
func (_PulsarProtocol *PulsarProtocolTransactorSession) ApproveKYC(wallet common.Address) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.ApproveKYC(&_PulsarProtocol.TransactOpts, wallet)
}

// ApproveMint is a paid mutator transaction binding the contract method 0x8aa6e6de.
//
// Solidity: function approveMint(uint256 proposalId) returns()
func (_PulsarProtocol *PulsarProtocolTransactor) ApproveMint(opts *bind.TransactOpts, proposalId *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.contract.Transact(opts, "approveMint", proposalId)
}

// ApproveMint is a paid mutator transaction binding the contract method 0x8aa6e6de.
//
// Solidity: function approveMint(uint256 proposalId) returns()
func (_PulsarProtocol *PulsarProtocolSession) ApproveMint(proposalId *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.ApproveMint(&_PulsarProtocol.TransactOpts, proposalId)
}

// ApproveMint is a paid mutator transaction binding the contract method 0x8aa6e6de.
//
// Solidity: function approveMint(uint256 proposalId) returns()
func (_PulsarProtocol *PulsarProtocolTransactorSession) ApproveMint(proposalId *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.ApproveMint(&_PulsarProtocol.TransactOpts, proposalId)
}

// ApproveRedeem is a paid mutator transaction binding the contract method 0x3eb09ece.
//
// Solidity: function approveRedeem(uint256 requestId) returns()
func (_PulsarProtocol *PulsarProtocolTransactor) ApproveRedeem(opts *bind.TransactOpts, requestId *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.contract.Transact(opts, "approveRedeem", requestId)
}

// ApproveRedeem is a paid mutator transaction binding the contract method 0x3eb09ece.
//
// Solidity: function approveRedeem(uint256 requestId) returns()
func (_PulsarProtocol *PulsarProtocolSession) ApproveRedeem(requestId *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.ApproveRedeem(&_PulsarProtocol.TransactOpts, requestId)
}

// ApproveRedeem is a paid mutator transaction binding the contract method 0x3eb09ece.
//
// Solidity: function approveRedeem(uint256 requestId) returns()
func (_PulsarProtocol *PulsarProtocolTransactorSession) ApproveRedeem(requestId *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.ApproveRedeem(&_PulsarProtocol.TransactOpts, requestId)
}

// CloseExpiredMint is a paid mutator transaction binding the contract method 0xf99a982c.
//
// Solidity: function closeExpiredMint(uint256 proposalId) returns()
func (_PulsarProtocol *PulsarProtocolTransactor) CloseExpiredMint(opts *bind.TransactOpts, proposalId *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.contract.Transact(opts, "closeExpiredMint", proposalId)
}

// CloseExpiredMint is a paid mutator transaction binding the contract method 0xf99a982c.
//
// Solidity: function closeExpiredMint(uint256 proposalId) returns()
func (_PulsarProtocol *PulsarProtocolSession) CloseExpiredMint(proposalId *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.CloseExpiredMint(&_PulsarProtocol.TransactOpts, proposalId)
}

// CloseExpiredMint is a paid mutator transaction binding the contract method 0xf99a982c.
//
// Solidity: function closeExpiredMint(uint256 proposalId) returns()
func (_PulsarProtocol *PulsarProtocolTransactorSession) CloseExpiredMint(proposalId *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.CloseExpiredMint(&_PulsarProtocol.TransactOpts, proposalId)
}

// CloseExpiredRedeem is a paid mutator transaction binding the contract method 0xcf437491.
//
// Solidity: function closeExpiredRedeem(uint256 requestId) returns()
func (_PulsarProtocol *PulsarProtocolTransactor) CloseExpiredRedeem(opts *bind.TransactOpts, requestId *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.contract.Transact(opts, "closeExpiredRedeem", requestId)
}

// CloseExpiredRedeem is a paid mutator transaction binding the contract method 0xcf437491.
//
// Solidity: function closeExpiredRedeem(uint256 requestId) returns()
func (_PulsarProtocol *PulsarProtocolSession) CloseExpiredRedeem(requestId *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.CloseExpiredRedeem(&_PulsarProtocol.TransactOpts, requestId)
}

// CloseExpiredRedeem is a paid mutator transaction binding the contract method 0xcf437491.
//
// Solidity: function closeExpiredRedeem(uint256 requestId) returns()
func (_PulsarProtocol *PulsarProtocolTransactorSession) CloseExpiredRedeem(requestId *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.CloseExpiredRedeem(&_PulsarProtocol.TransactOpts, requestId)
}

// CollectFees is a paid mutator transaction binding the contract method 0xc8796572.
//
// Solidity: function collectFees() returns()
func (_PulsarProtocol *PulsarProtocolTransactor) CollectFees(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _PulsarProtocol.contract.Transact(opts, "collectFees")
}

// CollectFees is a paid mutator transaction binding the contract method 0xc8796572.
//
// Solidity: function collectFees() returns()
func (_PulsarProtocol *PulsarProtocolSession) CollectFees() (*types.Transaction, error) {
	return _PulsarProtocol.Contract.CollectFees(&_PulsarProtocol.TransactOpts)
}

// CollectFees is a paid mutator transaction binding the contract method 0xc8796572.
//
// Solidity: function collectFees() returns()
func (_PulsarProtocol *PulsarProtocolTransactorSession) CollectFees() (*types.Transaction, error) {
	return _PulsarProtocol.Contract.CollectFees(&_PulsarProtocol.TransactOpts)
}

// DistributeFees is a paid mutator transaction binding the contract method 0xbb57ad20.
//
// Solidity: function distributeFees() returns()
func (_PulsarProtocol *PulsarProtocolTransactor) DistributeFees(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _PulsarProtocol.contract.Transact(opts, "distributeFees")
}

// DistributeFees is a paid mutator transaction binding the contract method 0xbb57ad20.
//
// Solidity: function distributeFees() returns()
func (_PulsarProtocol *PulsarProtocolSession) DistributeFees() (*types.Transaction, error) {
	return _PulsarProtocol.Contract.DistributeFees(&_PulsarProtocol.TransactOpts)
}

// DistributeFees is a paid mutator transaction binding the contract method 0xbb57ad20.
//
// Solidity: function distributeFees() returns()
func (_PulsarProtocol *PulsarProtocolTransactorSession) DistributeFees() (*types.Transaction, error) {
	return _PulsarProtocol.Contract.DistributeFees(&_PulsarProtocol.TransactOpts)
}

// EmergencyWithdraw is a paid mutator transaction binding the contract method 0x4ee527a3.
//
// Solidity: function emergencyWithdraw(string ticker) returns()
func (_PulsarProtocol *PulsarProtocolTransactor) EmergencyWithdraw(opts *bind.TransactOpts, ticker string) (*types.Transaction, error) {
	return _PulsarProtocol.contract.Transact(opts, "emergencyWithdraw", ticker)
}

// EmergencyWithdraw is a paid mutator transaction binding the contract method 0x4ee527a3.
//
// Solidity: function emergencyWithdraw(string ticker) returns()
func (_PulsarProtocol *PulsarProtocolSession) EmergencyWithdraw(ticker string) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.EmergencyWithdraw(&_PulsarProtocol.TransactOpts, ticker)
}

// EmergencyWithdraw is a paid mutator transaction binding the contract method 0x4ee527a3.
//
// Solidity: function emergencyWithdraw(string ticker) returns()
func (_PulsarProtocol *PulsarProtocolTransactorSession) EmergencyWithdraw(ticker string) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.EmergencyWithdraw(&_PulsarProtocol.TransactOpts, ticker)
}

// ExecuteMint is a paid mutator transaction binding the contract method 0xe7a486fb.
//
// Solidity: function executeMint(uint256 proposalId) returns()
func (_PulsarProtocol *PulsarProtocolTransactor) ExecuteMint(opts *bind.TransactOpts, proposalId *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.contract.Transact(opts, "executeMint", proposalId)
}

// ExecuteMint is a paid mutator transaction binding the contract method 0xe7a486fb.
//
// Solidity: function executeMint(uint256 proposalId) returns()
func (_PulsarProtocol *PulsarProtocolSession) ExecuteMint(proposalId *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.ExecuteMint(&_PulsarProtocol.TransactOpts, proposalId)
}

// ExecuteMint is a paid mutator transaction binding the contract method 0xe7a486fb.
//
// Solidity: function executeMint(uint256 proposalId) returns()
func (_PulsarProtocol *PulsarProtocolTransactorSession) ExecuteMint(proposalId *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.ExecuteMint(&_PulsarProtocol.TransactOpts, proposalId)
}

// ExecuteRedeem is a paid mutator transaction binding the contract method 0x83330ccb.
//
// Solidity: function executeRedeem(uint256 requestId) returns()
func (_PulsarProtocol *PulsarProtocolTransactor) ExecuteRedeem(opts *bind.TransactOpts, requestId *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.contract.Transact(opts, "executeRedeem", requestId)
}

// ExecuteRedeem is a paid mutator transaction binding the contract method 0x83330ccb.
//
// Solidity: function executeRedeem(uint256 requestId) returns()
func (_PulsarProtocol *PulsarProtocolSession) ExecuteRedeem(requestId *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.ExecuteRedeem(&_PulsarProtocol.TransactOpts, requestId)
}

// ExecuteRedeem is a paid mutator transaction binding the contract method 0x83330ccb.
//
// Solidity: function executeRedeem(uint256 requestId) returns()
func (_PulsarProtocol *PulsarProtocolTransactorSession) ExecuteRedeem(requestId *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.ExecuteRedeem(&_PulsarProtocol.TransactOpts, requestId)
}

// ExecuteReject is a paid mutator transaction binding the contract method 0xab9316c3.
//
// Solidity: function executeReject(uint256 requestId) returns()
func (_PulsarProtocol *PulsarProtocolTransactor) ExecuteReject(opts *bind.TransactOpts, requestId *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.contract.Transact(opts, "executeReject", requestId)
}

// ExecuteReject is a paid mutator transaction binding the contract method 0xab9316c3.
//
// Solidity: function executeReject(uint256 requestId) returns()
func (_PulsarProtocol *PulsarProtocolSession) ExecuteReject(requestId *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.ExecuteReject(&_PulsarProtocol.TransactOpts, requestId)
}

// ExecuteReject is a paid mutator transaction binding the contract method 0xab9316c3.
//
// Solidity: function executeReject(uint256 requestId) returns()
func (_PulsarProtocol *PulsarProtocolTransactorSession) ExecuteReject(requestId *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.ExecuteReject(&_PulsarProtocol.TransactOpts, requestId)
}

// ExecuteRejectMint is a paid mutator transaction binding the contract method 0x0171248c.
//
// Solidity: function executeRejectMint(uint256 proposalId) returns()
func (_PulsarProtocol *PulsarProtocolTransactor) ExecuteRejectMint(opts *bind.TransactOpts, proposalId *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.contract.Transact(opts, "executeRejectMint", proposalId)
}

// ExecuteRejectMint is a paid mutator transaction binding the contract method 0x0171248c.
//
// Solidity: function executeRejectMint(uint256 proposalId) returns()
func (_PulsarProtocol *PulsarProtocolSession) ExecuteRejectMint(proposalId *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.ExecuteRejectMint(&_PulsarProtocol.TransactOpts, proposalId)
}

// ExecuteRejectMint is a paid mutator transaction binding the contract method 0x0171248c.
//
// Solidity: function executeRejectMint(uint256 proposalId) returns()
func (_PulsarProtocol *PulsarProtocolTransactorSession) ExecuteRejectMint(proposalId *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.ExecuteRejectMint(&_PulsarProtocol.TransactOpts, proposalId)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_PulsarProtocol *PulsarProtocolTransactor) GrantRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _PulsarProtocol.contract.Transact(opts, "grantRole", role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_PulsarProtocol *PulsarProtocolSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.GrantRole(&_PulsarProtocol.TransactOpts, role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_PulsarProtocol *PulsarProtocolTransactorSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.GrantRole(&_PulsarProtocol.TransactOpts, role, account)
}

// Initialize is a paid mutator transaction binding the contract method 0xea4644bb.
//
// Solidity: function initialize(address admin_, address guardian_, address idrx_, address treasury_, address poolManager_, address swapHook_, address opsContract_, address[] custodians_) returns()
func (_PulsarProtocol *PulsarProtocolTransactor) Initialize(opts *bind.TransactOpts, admin_ common.Address, guardian_ common.Address, idrx_ common.Address, treasury_ common.Address, poolManager_ common.Address, swapHook_ common.Address, opsContract_ common.Address, custodians_ []common.Address) (*types.Transaction, error) {
	return _PulsarProtocol.contract.Transact(opts, "initialize", admin_, guardian_, idrx_, treasury_, poolManager_, swapHook_, opsContract_, custodians_)
}

// Initialize is a paid mutator transaction binding the contract method 0xea4644bb.
//
// Solidity: function initialize(address admin_, address guardian_, address idrx_, address treasury_, address poolManager_, address swapHook_, address opsContract_, address[] custodians_) returns()
func (_PulsarProtocol *PulsarProtocolSession) Initialize(admin_ common.Address, guardian_ common.Address, idrx_ common.Address, treasury_ common.Address, poolManager_ common.Address, swapHook_ common.Address, opsContract_ common.Address, custodians_ []common.Address) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.Initialize(&_PulsarProtocol.TransactOpts, admin_, guardian_, idrx_, treasury_, poolManager_, swapHook_, opsContract_, custodians_)
}

// Initialize is a paid mutator transaction binding the contract method 0xea4644bb.
//
// Solidity: function initialize(address admin_, address guardian_, address idrx_, address treasury_, address poolManager_, address swapHook_, address opsContract_, address[] custodians_) returns()
func (_PulsarProtocol *PulsarProtocolTransactorSession) Initialize(admin_ common.Address, guardian_ common.Address, idrx_ common.Address, treasury_ common.Address, poolManager_ common.Address, swapHook_ common.Address, opsContract_ common.Address, custodians_ []common.Address) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.Initialize(&_PulsarProtocol.TransactOpts, admin_, guardian_, idrx_, treasury_, poolManager_, swapHook_, opsContract_, custodians_)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_PulsarProtocol *PulsarProtocolTransactor) Pause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _PulsarProtocol.contract.Transact(opts, "pause")
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_PulsarProtocol *PulsarProtocolSession) Pause() (*types.Transaction, error) {
	return _PulsarProtocol.Contract.Pause(&_PulsarProtocol.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_PulsarProtocol *PulsarProtocolTransactorSession) Pause() (*types.Transaction, error) {
	return _PulsarProtocol.Contract.Pause(&_PulsarProtocol.TransactOpts)
}

// PauseHook is a paid mutator transaction binding the contract method 0xcd88760d.
//
// Solidity: function pauseHook() returns()
func (_PulsarProtocol *PulsarProtocolTransactor) PauseHook(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _PulsarProtocol.contract.Transact(opts, "pauseHook")
}

// PauseHook is a paid mutator transaction binding the contract method 0xcd88760d.
//
// Solidity: function pauseHook() returns()
func (_PulsarProtocol *PulsarProtocolSession) PauseHook() (*types.Transaction, error) {
	return _PulsarProtocol.Contract.PauseHook(&_PulsarProtocol.TransactOpts)
}

// PauseHook is a paid mutator transaction binding the contract method 0xcd88760d.
//
// Solidity: function pauseHook() returns()
func (_PulsarProtocol *PulsarProtocolTransactorSession) PauseHook() (*types.Transaction, error) {
	return _PulsarProtocol.Contract.PauseHook(&_PulsarProtocol.TransactOpts)
}

// RejectMint is a paid mutator transaction binding the contract method 0xcc56821d.
//
// Solidity: function rejectMint(uint256 proposalId) returns()
func (_PulsarProtocol *PulsarProtocolTransactor) RejectMint(opts *bind.TransactOpts, proposalId *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.contract.Transact(opts, "rejectMint", proposalId)
}

// RejectMint is a paid mutator transaction binding the contract method 0xcc56821d.
//
// Solidity: function rejectMint(uint256 proposalId) returns()
func (_PulsarProtocol *PulsarProtocolSession) RejectMint(proposalId *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.RejectMint(&_PulsarProtocol.TransactOpts, proposalId)
}

// RejectMint is a paid mutator transaction binding the contract method 0xcc56821d.
//
// Solidity: function rejectMint(uint256 proposalId) returns()
func (_PulsarProtocol *PulsarProtocolTransactorSession) RejectMint(proposalId *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.RejectMint(&_PulsarProtocol.TransactOpts, proposalId)
}

// RejectRedeem is a paid mutator transaction binding the contract method 0x53565824.
//
// Solidity: function rejectRedeem(uint256 requestId) returns()
func (_PulsarProtocol *PulsarProtocolTransactor) RejectRedeem(opts *bind.TransactOpts, requestId *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.contract.Transact(opts, "rejectRedeem", requestId)
}

// RejectRedeem is a paid mutator transaction binding the contract method 0x53565824.
//
// Solidity: function rejectRedeem(uint256 requestId) returns()
func (_PulsarProtocol *PulsarProtocolSession) RejectRedeem(requestId *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.RejectRedeem(&_PulsarProtocol.TransactOpts, requestId)
}

// RejectRedeem is a paid mutator transaction binding the contract method 0x53565824.
//
// Solidity: function rejectRedeem(uint256 requestId) returns()
func (_PulsarProtocol *PulsarProtocolTransactorSession) RejectRedeem(requestId *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.RejectRedeem(&_PulsarProtocol.TransactOpts, requestId)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_PulsarProtocol *PulsarProtocolTransactor) RenounceRole(opts *bind.TransactOpts, role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _PulsarProtocol.contract.Transact(opts, "renounceRole", role, callerConfirmation)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_PulsarProtocol *PulsarProtocolSession) RenounceRole(role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.RenounceRole(&_PulsarProtocol.TransactOpts, role, callerConfirmation)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_PulsarProtocol *PulsarProtocolTransactorSession) RenounceRole(role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.RenounceRole(&_PulsarProtocol.TransactOpts, role, callerConfirmation)
}

// RequestMint is a paid mutator transaction binding the contract method 0x819a80df.
//
// Solidity: function requestMint(string ticker, string stockName, string idxTicker, uint256 tokenAmount, uint256 idrxAmount, bytes32 attestationHash, uint160 initialSqrtPriceX96, uint160 sqrtPriceLowerX96, uint160 sqrtPriceUpperX96) returns(uint256 proposalId)
func (_PulsarProtocol *PulsarProtocolTransactor) RequestMint(opts *bind.TransactOpts, ticker string, stockName string, idxTicker string, tokenAmount *big.Int, idrxAmount *big.Int, attestationHash [32]byte, initialSqrtPriceX96 *big.Int, sqrtPriceLowerX96 *big.Int, sqrtPriceUpperX96 *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.contract.Transact(opts, "requestMint", ticker, stockName, idxTicker, tokenAmount, idrxAmount, attestationHash, initialSqrtPriceX96, sqrtPriceLowerX96, sqrtPriceUpperX96)
}

// RequestMint is a paid mutator transaction binding the contract method 0x819a80df.
//
// Solidity: function requestMint(string ticker, string stockName, string idxTicker, uint256 tokenAmount, uint256 idrxAmount, bytes32 attestationHash, uint160 initialSqrtPriceX96, uint160 sqrtPriceLowerX96, uint160 sqrtPriceUpperX96) returns(uint256 proposalId)
func (_PulsarProtocol *PulsarProtocolSession) RequestMint(ticker string, stockName string, idxTicker string, tokenAmount *big.Int, idrxAmount *big.Int, attestationHash [32]byte, initialSqrtPriceX96 *big.Int, sqrtPriceLowerX96 *big.Int, sqrtPriceUpperX96 *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.RequestMint(&_PulsarProtocol.TransactOpts, ticker, stockName, idxTicker, tokenAmount, idrxAmount, attestationHash, initialSqrtPriceX96, sqrtPriceLowerX96, sqrtPriceUpperX96)
}

// RequestMint is a paid mutator transaction binding the contract method 0x819a80df.
//
// Solidity: function requestMint(string ticker, string stockName, string idxTicker, uint256 tokenAmount, uint256 idrxAmount, bytes32 attestationHash, uint160 initialSqrtPriceX96, uint160 sqrtPriceLowerX96, uint160 sqrtPriceUpperX96) returns(uint256 proposalId)
func (_PulsarProtocol *PulsarProtocolTransactorSession) RequestMint(ticker string, stockName string, idxTicker string, tokenAmount *big.Int, idrxAmount *big.Int, attestationHash [32]byte, initialSqrtPriceX96 *big.Int, sqrtPriceLowerX96 *big.Int, sqrtPriceUpperX96 *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.RequestMint(&_PulsarProtocol.TransactOpts, ticker, stockName, idxTicker, tokenAmount, idrxAmount, attestationHash, initialSqrtPriceX96, sqrtPriceLowerX96, sqrtPriceUpperX96)
}

// RequestRedeem is a paid mutator transaction binding the contract method 0xf7a9d2a1.
//
// Solidity: function requestRedeem(string ticker, uint256 tokenAmount, uint256 maximumFeeIdrx) returns()
func (_PulsarProtocol *PulsarProtocolTransactor) RequestRedeem(opts *bind.TransactOpts, ticker string, tokenAmount *big.Int, maximumFeeIdrx *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.contract.Transact(opts, "requestRedeem", ticker, tokenAmount, maximumFeeIdrx)
}

// RequestRedeem is a paid mutator transaction binding the contract method 0xf7a9d2a1.
//
// Solidity: function requestRedeem(string ticker, uint256 tokenAmount, uint256 maximumFeeIdrx) returns()
func (_PulsarProtocol *PulsarProtocolSession) RequestRedeem(ticker string, tokenAmount *big.Int, maximumFeeIdrx *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.RequestRedeem(&_PulsarProtocol.TransactOpts, ticker, tokenAmount, maximumFeeIdrx)
}

// RequestRedeem is a paid mutator transaction binding the contract method 0xf7a9d2a1.
//
// Solidity: function requestRedeem(string ticker, uint256 tokenAmount, uint256 maximumFeeIdrx) returns()
func (_PulsarProtocol *PulsarProtocolTransactorSession) RequestRedeem(ticker string, tokenAmount *big.Int, maximumFeeIdrx *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.RequestRedeem(&_PulsarProtocol.TransactOpts, ticker, tokenAmount, maximumFeeIdrx)
}

// RevokeCustodian is a paid mutator transaction binding the contract method 0x0e633571.
//
// Solidity: function revokeCustodian(address custodian) returns()
func (_PulsarProtocol *PulsarProtocolTransactor) RevokeCustodian(opts *bind.TransactOpts, custodian common.Address) (*types.Transaction, error) {
	return _PulsarProtocol.contract.Transact(opts, "revokeCustodian", custodian)
}

// RevokeCustodian is a paid mutator transaction binding the contract method 0x0e633571.
//
// Solidity: function revokeCustodian(address custodian) returns()
func (_PulsarProtocol *PulsarProtocolSession) RevokeCustodian(custodian common.Address) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.RevokeCustodian(&_PulsarProtocol.TransactOpts, custodian)
}

// RevokeCustodian is a paid mutator transaction binding the contract method 0x0e633571.
//
// Solidity: function revokeCustodian(address custodian) returns()
func (_PulsarProtocol *PulsarProtocolTransactorSession) RevokeCustodian(custodian common.Address) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.RevokeCustodian(&_PulsarProtocol.TransactOpts, custodian)
}

// RevokeKYC is a paid mutator transaction binding the contract method 0x39ba645b.
//
// Solidity: function revokeKYC(address wallet) returns()
func (_PulsarProtocol *PulsarProtocolTransactor) RevokeKYC(opts *bind.TransactOpts, wallet common.Address) (*types.Transaction, error) {
	return _PulsarProtocol.contract.Transact(opts, "revokeKYC", wallet)
}

// RevokeKYC is a paid mutator transaction binding the contract method 0x39ba645b.
//
// Solidity: function revokeKYC(address wallet) returns()
func (_PulsarProtocol *PulsarProtocolSession) RevokeKYC(wallet common.Address) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.RevokeKYC(&_PulsarProtocol.TransactOpts, wallet)
}

// RevokeKYC is a paid mutator transaction binding the contract method 0x39ba645b.
//
// Solidity: function revokeKYC(address wallet) returns()
func (_PulsarProtocol *PulsarProtocolTransactorSession) RevokeKYC(wallet common.Address) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.RevokeKYC(&_PulsarProtocol.TransactOpts, wallet)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_PulsarProtocol *PulsarProtocolTransactor) RevokeRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _PulsarProtocol.contract.Transact(opts, "revokeRole", role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_PulsarProtocol *PulsarProtocolSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.RevokeRole(&_PulsarProtocol.TransactOpts, role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_PulsarProtocol *PulsarProtocolTransactorSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.RevokeRole(&_PulsarProtocol.TransactOpts, role, account)
}

// SetLiquidityFeeBasisPoints is a paid mutator transaction binding the contract method 0xbaaf9501.
//
// Solidity: function setLiquidityFeeBasisPoints(uint256 newFeeBasisPoints) returns()
func (_PulsarProtocol *PulsarProtocolTransactor) SetLiquidityFeeBasisPoints(opts *bind.TransactOpts, newFeeBasisPoints *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.contract.Transact(opts, "setLiquidityFeeBasisPoints", newFeeBasisPoints)
}

// SetLiquidityFeeBasisPoints is a paid mutator transaction binding the contract method 0xbaaf9501.
//
// Solidity: function setLiquidityFeeBasisPoints(uint256 newFeeBasisPoints) returns()
func (_PulsarProtocol *PulsarProtocolSession) SetLiquidityFeeBasisPoints(newFeeBasisPoints *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.SetLiquidityFeeBasisPoints(&_PulsarProtocol.TransactOpts, newFeeBasisPoints)
}

// SetLiquidityFeeBasisPoints is a paid mutator transaction binding the contract method 0xbaaf9501.
//
// Solidity: function setLiquidityFeeBasisPoints(uint256 newFeeBasisPoints) returns()
func (_PulsarProtocol *PulsarProtocolTransactorSession) SetLiquidityFeeBasisPoints(newFeeBasisPoints *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.SetLiquidityFeeBasisPoints(&_PulsarProtocol.TransactOpts, newFeeBasisPoints)
}

// SetMinimumDistributionThreshold is a paid mutator transaction binding the contract method 0x4f258d8a.
//
// Solidity: function setMinimumDistributionThreshold(uint256 threshold) returns()
func (_PulsarProtocol *PulsarProtocolTransactor) SetMinimumDistributionThreshold(opts *bind.TransactOpts, threshold *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.contract.Transact(opts, "setMinimumDistributionThreshold", threshold)
}

// SetMinimumDistributionThreshold is a paid mutator transaction binding the contract method 0x4f258d8a.
//
// Solidity: function setMinimumDistributionThreshold(uint256 threshold) returns()
func (_PulsarProtocol *PulsarProtocolSession) SetMinimumDistributionThreshold(threshold *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.SetMinimumDistributionThreshold(&_PulsarProtocol.TransactOpts, threshold)
}

// SetMinimumDistributionThreshold is a paid mutator transaction binding the contract method 0x4f258d8a.
//
// Solidity: function setMinimumDistributionThreshold(uint256 threshold) returns()
func (_PulsarProtocol *PulsarProtocolTransactorSession) SetMinimumDistributionThreshold(threshold *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.SetMinimumDistributionThreshold(&_PulsarProtocol.TransactOpts, threshold)
}

// SetOpsContract is a paid mutator transaction binding the contract method 0x7eb60d11.
//
// Solidity: function setOpsContract(address opsContract_) returns()
func (_PulsarProtocol *PulsarProtocolTransactor) SetOpsContract(opts *bind.TransactOpts, opsContract_ common.Address) (*types.Transaction, error) {
	return _PulsarProtocol.contract.Transact(opts, "setOpsContract", opsContract_)
}

// SetOpsContract is a paid mutator transaction binding the contract method 0x7eb60d11.
//
// Solidity: function setOpsContract(address opsContract_) returns()
func (_PulsarProtocol *PulsarProtocolSession) SetOpsContract(opsContract_ common.Address) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.SetOpsContract(&_PulsarProtocol.TransactOpts, opsContract_)
}

// SetOpsContract is a paid mutator transaction binding the contract method 0x7eb60d11.
//
// Solidity: function setOpsContract(address opsContract_) returns()
func (_PulsarProtocol *PulsarProtocolTransactorSession) SetOpsContract(opsContract_ common.Address) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.SetOpsContract(&_PulsarProtocol.TransactOpts, opsContract_)
}

// SetRedeemFeeBasisPoints is a paid mutator transaction binding the contract method 0x99184c41.
//
// Solidity: function setRedeemFeeBasisPoints(uint256 newFeeBasisPoints) returns()
func (_PulsarProtocol *PulsarProtocolTransactor) SetRedeemFeeBasisPoints(opts *bind.TransactOpts, newFeeBasisPoints *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.contract.Transact(opts, "setRedeemFeeBasisPoints", newFeeBasisPoints)
}

// SetRedeemFeeBasisPoints is a paid mutator transaction binding the contract method 0x99184c41.
//
// Solidity: function setRedeemFeeBasisPoints(uint256 newFeeBasisPoints) returns()
func (_PulsarProtocol *PulsarProtocolSession) SetRedeemFeeBasisPoints(newFeeBasisPoints *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.SetRedeemFeeBasisPoints(&_PulsarProtocol.TransactOpts, newFeeBasisPoints)
}

// SetRedeemFeeBasisPoints is a paid mutator transaction binding the contract method 0x99184c41.
//
// Solidity: function setRedeemFeeBasisPoints(uint256 newFeeBasisPoints) returns()
func (_PulsarProtocol *PulsarProtocolTransactorSession) SetRedeemFeeBasisPoints(newFeeBasisPoints *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.SetRedeemFeeBasisPoints(&_PulsarProtocol.TransactOpts, newFeeBasisPoints)
}

// SetTradeFeeBasisPoints is a paid mutator transaction binding the contract method 0x25786256.
//
// Solidity: function setTradeFeeBasisPoints(uint256 newFeeBasisPoints) returns()
func (_PulsarProtocol *PulsarProtocolTransactor) SetTradeFeeBasisPoints(opts *bind.TransactOpts, newFeeBasisPoints *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.contract.Transact(opts, "setTradeFeeBasisPoints", newFeeBasisPoints)
}

// SetTradeFeeBasisPoints is a paid mutator transaction binding the contract method 0x25786256.
//
// Solidity: function setTradeFeeBasisPoints(uint256 newFeeBasisPoints) returns()
func (_PulsarProtocol *PulsarProtocolSession) SetTradeFeeBasisPoints(newFeeBasisPoints *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.SetTradeFeeBasisPoints(&_PulsarProtocol.TransactOpts, newFeeBasisPoints)
}

// SetTradeFeeBasisPoints is a paid mutator transaction binding the contract method 0x25786256.
//
// Solidity: function setTradeFeeBasisPoints(uint256 newFeeBasisPoints) returns()
func (_PulsarProtocol *PulsarProtocolTransactorSession) SetTradeFeeBasisPoints(newFeeBasisPoints *big.Int) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.SetTradeFeeBasisPoints(&_PulsarProtocol.TransactOpts, newFeeBasisPoints)
}

// SetTreasury is a paid mutator transaction binding the contract method 0xf0f44260.
//
// Solidity: function setTreasury(address treasury_) returns()
func (_PulsarProtocol *PulsarProtocolTransactor) SetTreasury(opts *bind.TransactOpts, treasury_ common.Address) (*types.Transaction, error) {
	return _PulsarProtocol.contract.Transact(opts, "setTreasury", treasury_)
}

// SetTreasury is a paid mutator transaction binding the contract method 0xf0f44260.
//
// Solidity: function setTreasury(address treasury_) returns()
func (_PulsarProtocol *PulsarProtocolSession) SetTreasury(treasury_ common.Address) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.SetTreasury(&_PulsarProtocol.TransactOpts, treasury_)
}

// SetTreasury is a paid mutator transaction binding the contract method 0xf0f44260.
//
// Solidity: function setTreasury(address treasury_) returns()
func (_PulsarProtocol *PulsarProtocolTransactorSession) SetTreasury(treasury_ common.Address) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.SetTreasury(&_PulsarProtocol.TransactOpts, treasury_)
}

// Swap is a paid mutator transaction binding the contract method 0xf00f260d.
//
// Solidity: function swap(string ticker, uint256 amountIn, uint256 minimumAmountOut, bool buyStock) returns()
func (_PulsarProtocol *PulsarProtocolTransactor) Swap(opts *bind.TransactOpts, ticker string, amountIn *big.Int, minimumAmountOut *big.Int, buyStock bool) (*types.Transaction, error) {
	return _PulsarProtocol.contract.Transact(opts, "swap", ticker, amountIn, minimumAmountOut, buyStock)
}

// Swap is a paid mutator transaction binding the contract method 0xf00f260d.
//
// Solidity: function swap(string ticker, uint256 amountIn, uint256 minimumAmountOut, bool buyStock) returns()
func (_PulsarProtocol *PulsarProtocolSession) Swap(ticker string, amountIn *big.Int, minimumAmountOut *big.Int, buyStock bool) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.Swap(&_PulsarProtocol.TransactOpts, ticker, amountIn, minimumAmountOut, buyStock)
}

// Swap is a paid mutator transaction binding the contract method 0xf00f260d.
//
// Solidity: function swap(string ticker, uint256 amountIn, uint256 minimumAmountOut, bool buyStock) returns()
func (_PulsarProtocol *PulsarProtocolTransactorSession) Swap(ticker string, amountIn *big.Int, minimumAmountOut *big.Int, buyStock bool) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.Swap(&_PulsarProtocol.TransactOpts, ticker, amountIn, minimumAmountOut, buyStock)
}

// UnlockCallback is a paid mutator transaction binding the contract method 0x91dd7346.
//
// Solidity: function unlockCallback(bytes data) returns(bytes)
func (_PulsarProtocol *PulsarProtocolTransactor) UnlockCallback(opts *bind.TransactOpts, data []byte) (*types.Transaction, error) {
	return _PulsarProtocol.contract.Transact(opts, "unlockCallback", data)
}

// UnlockCallback is a paid mutator transaction binding the contract method 0x91dd7346.
//
// Solidity: function unlockCallback(bytes data) returns(bytes)
func (_PulsarProtocol *PulsarProtocolSession) UnlockCallback(data []byte) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.UnlockCallback(&_PulsarProtocol.TransactOpts, data)
}

// UnlockCallback is a paid mutator transaction binding the contract method 0x91dd7346.
//
// Solidity: function unlockCallback(bytes data) returns(bytes)
func (_PulsarProtocol *PulsarProtocolTransactorSession) UnlockCallback(data []byte) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.UnlockCallback(&_PulsarProtocol.TransactOpts, data)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_PulsarProtocol *PulsarProtocolTransactor) Unpause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _PulsarProtocol.contract.Transact(opts, "unpause")
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_PulsarProtocol *PulsarProtocolSession) Unpause() (*types.Transaction, error) {
	return _PulsarProtocol.Contract.Unpause(&_PulsarProtocol.TransactOpts)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_PulsarProtocol *PulsarProtocolTransactorSession) Unpause() (*types.Transaction, error) {
	return _PulsarProtocol.Contract.Unpause(&_PulsarProtocol.TransactOpts)
}

// UnpauseHook is a paid mutator transaction binding the contract method 0x4023966e.
//
// Solidity: function unpauseHook() returns()
func (_PulsarProtocol *PulsarProtocolTransactor) UnpauseHook(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _PulsarProtocol.contract.Transact(opts, "unpauseHook")
}

// UnpauseHook is a paid mutator transaction binding the contract method 0x4023966e.
//
// Solidity: function unpauseHook() returns()
func (_PulsarProtocol *PulsarProtocolSession) UnpauseHook() (*types.Transaction, error) {
	return _PulsarProtocol.Contract.UnpauseHook(&_PulsarProtocol.TransactOpts)
}

// UnpauseHook is a paid mutator transaction binding the contract method 0x4023966e.
//
// Solidity: function unpauseHook() returns()
func (_PulsarProtocol *PulsarProtocolTransactorSession) UnpauseHook() (*types.Transaction, error) {
	return _PulsarProtocol.Contract.UnpauseHook(&_PulsarProtocol.TransactOpts)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_PulsarProtocol *PulsarProtocolTransactor) UpgradeToAndCall(opts *bind.TransactOpts, newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _PulsarProtocol.contract.Transact(opts, "upgradeToAndCall", newImplementation, data)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_PulsarProtocol *PulsarProtocolSession) UpgradeToAndCall(newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.UpgradeToAndCall(&_PulsarProtocol.TransactOpts, newImplementation, data)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_PulsarProtocol *PulsarProtocolTransactorSession) UpgradeToAndCall(newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _PulsarProtocol.Contract.UpgradeToAndCall(&_PulsarProtocol.TransactOpts, newImplementation, data)
}

// PulsarProtocolCustodianRevokedIterator is returned from FilterCustodianRevoked and is used to iterate over the raw logs and unpacked data for CustodianRevoked events raised by the PulsarProtocol contract.
type PulsarProtocolCustodianRevokedIterator struct {
	Event *PulsarProtocolCustodianRevoked // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PulsarProtocolCustodianRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PulsarProtocolCustodianRevoked)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PulsarProtocolCustodianRevoked)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PulsarProtocolCustodianRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PulsarProtocolCustodianRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PulsarProtocolCustodianRevoked represents a CustodianRevoked event raised by the PulsarProtocol contract.
type PulsarProtocolCustodianRevoked struct {
	Custodian common.Address
	Guardian  common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterCustodianRevoked is a free log retrieval operation binding the contract event 0xe4bd508ea55682c2c7552050cad2c8c83ac4f4597d94bf702bda6438cfb9172f.
//
// Solidity: event CustodianRevoked(address indexed custodian, address indexed guardian)
func (_PulsarProtocol *PulsarProtocolFilterer) FilterCustodianRevoked(opts *bind.FilterOpts, custodian []common.Address, guardian []common.Address) (*PulsarProtocolCustodianRevokedIterator, error) {

	var custodianRule []interface{}
	for _, custodianItem := range custodian {
		custodianRule = append(custodianRule, custodianItem)
	}
	var guardianRule []interface{}
	for _, guardianItem := range guardian {
		guardianRule = append(guardianRule, guardianItem)
	}

	logs, sub, err := _PulsarProtocol.contract.FilterLogs(opts, "CustodianRevoked", custodianRule, guardianRule)
	if err != nil {
		return nil, err
	}
	return &PulsarProtocolCustodianRevokedIterator{contract: _PulsarProtocol.contract, event: "CustodianRevoked", logs: logs, sub: sub}, nil
}

// WatchCustodianRevoked is a free log subscription operation binding the contract event 0xe4bd508ea55682c2c7552050cad2c8c83ac4f4597d94bf702bda6438cfb9172f.
//
// Solidity: event CustodianRevoked(address indexed custodian, address indexed guardian)
func (_PulsarProtocol *PulsarProtocolFilterer) WatchCustodianRevoked(opts *bind.WatchOpts, sink chan<- *PulsarProtocolCustodianRevoked, custodian []common.Address, guardian []common.Address) (event.Subscription, error) {

	var custodianRule []interface{}
	for _, custodianItem := range custodian {
		custodianRule = append(custodianRule, custodianItem)
	}
	var guardianRule []interface{}
	for _, guardianItem := range guardian {
		guardianRule = append(guardianRule, guardianItem)
	}

	logs, sub, err := _PulsarProtocol.contract.WatchLogs(opts, "CustodianRevoked", custodianRule, guardianRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PulsarProtocolCustodianRevoked)
				if err := _PulsarProtocol.contract.UnpackLog(event, "CustodianRevoked", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseCustodianRevoked is a log parse operation binding the contract event 0xe4bd508ea55682c2c7552050cad2c8c83ac4f4597d94bf702bda6438cfb9172f.
//
// Solidity: event CustodianRevoked(address indexed custodian, address indexed guardian)
func (_PulsarProtocol *PulsarProtocolFilterer) ParseCustodianRevoked(log types.Log) (*PulsarProtocolCustodianRevoked, error) {
	event := new(PulsarProtocolCustodianRevoked)
	if err := _PulsarProtocol.contract.UnpackLog(event, "CustodianRevoked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PulsarProtocolEmergencyWithdrawnIterator is returned from FilterEmergencyWithdrawn and is used to iterate over the raw logs and unpacked data for EmergencyWithdrawn events raised by the PulsarProtocol contract.
type PulsarProtocolEmergencyWithdrawnIterator struct {
	Event *PulsarProtocolEmergencyWithdrawn // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PulsarProtocolEmergencyWithdrawnIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PulsarProtocolEmergencyWithdrawn)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PulsarProtocolEmergencyWithdrawn)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PulsarProtocolEmergencyWithdrawnIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PulsarProtocolEmergencyWithdrawnIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PulsarProtocolEmergencyWithdrawn represents a EmergencyWithdrawn event raised by the PulsarProtocol contract.
type PulsarProtocolEmergencyWithdrawn struct {
	Ticker         common.Hash
	IdrxRecovered  *big.Int
	StockRecovered *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterEmergencyWithdrawn is a free log retrieval operation binding the contract event 0x3968a793b67d6fce8cdb869ff1725bfa84b7d5db463db4855c88e07c1f12ed06.
//
// Solidity: event EmergencyWithdrawn(string indexed ticker, uint256 idrxRecovered, uint256 stockRecovered)
func (_PulsarProtocol *PulsarProtocolFilterer) FilterEmergencyWithdrawn(opts *bind.FilterOpts, ticker []string) (*PulsarProtocolEmergencyWithdrawnIterator, error) {

	var tickerRule []interface{}
	for _, tickerItem := range ticker {
		tickerRule = append(tickerRule, tickerItem)
	}

	logs, sub, err := _PulsarProtocol.contract.FilterLogs(opts, "EmergencyWithdrawn", tickerRule)
	if err != nil {
		return nil, err
	}
	return &PulsarProtocolEmergencyWithdrawnIterator{contract: _PulsarProtocol.contract, event: "EmergencyWithdrawn", logs: logs, sub: sub}, nil
}

// WatchEmergencyWithdrawn is a free log subscription operation binding the contract event 0x3968a793b67d6fce8cdb869ff1725bfa84b7d5db463db4855c88e07c1f12ed06.
//
// Solidity: event EmergencyWithdrawn(string indexed ticker, uint256 idrxRecovered, uint256 stockRecovered)
func (_PulsarProtocol *PulsarProtocolFilterer) WatchEmergencyWithdrawn(opts *bind.WatchOpts, sink chan<- *PulsarProtocolEmergencyWithdrawn, ticker []string) (event.Subscription, error) {

	var tickerRule []interface{}
	for _, tickerItem := range ticker {
		tickerRule = append(tickerRule, tickerItem)
	}

	logs, sub, err := _PulsarProtocol.contract.WatchLogs(opts, "EmergencyWithdrawn", tickerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PulsarProtocolEmergencyWithdrawn)
				if err := _PulsarProtocol.contract.UnpackLog(event, "EmergencyWithdrawn", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseEmergencyWithdrawn is a log parse operation binding the contract event 0x3968a793b67d6fce8cdb869ff1725bfa84b7d5db463db4855c88e07c1f12ed06.
//
// Solidity: event EmergencyWithdrawn(string indexed ticker, uint256 idrxRecovered, uint256 stockRecovered)
func (_PulsarProtocol *PulsarProtocolFilterer) ParseEmergencyWithdrawn(log types.Log) (*PulsarProtocolEmergencyWithdrawn, error) {
	event := new(PulsarProtocolEmergencyWithdrawn)
	if err := _PulsarProtocol.contract.UnpackLog(event, "EmergencyWithdrawn", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PulsarProtocolFeesCollectedIterator is returned from FilterFeesCollected and is used to iterate over the raw logs and unpacked data for FeesCollected events raised by the PulsarProtocol contract.
type PulsarProtocolFeesCollectedIterator struct {
	Event *PulsarProtocolFeesCollected // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PulsarProtocolFeesCollectedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PulsarProtocolFeesCollected)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PulsarProtocolFeesCollected)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PulsarProtocolFeesCollectedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PulsarProtocolFeesCollectedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PulsarProtocolFeesCollected represents a FeesCollected event raised by the PulsarProtocol contract.
type PulsarProtocolFeesCollected struct {
	TradeFees     *big.Int
	LiquidityFees *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterFeesCollected is a free log retrieval operation binding the contract event 0x49d512bf9cb224241c05691e73eb9fab078cf350c7dbcbcf66788f1fc0cc8b0b.
//
// Solidity: event FeesCollected(uint256 tradeFees, uint256 liquidityFees)
func (_PulsarProtocol *PulsarProtocolFilterer) FilterFeesCollected(opts *bind.FilterOpts) (*PulsarProtocolFeesCollectedIterator, error) {

	logs, sub, err := _PulsarProtocol.contract.FilterLogs(opts, "FeesCollected")
	if err != nil {
		return nil, err
	}
	return &PulsarProtocolFeesCollectedIterator{contract: _PulsarProtocol.contract, event: "FeesCollected", logs: logs, sub: sub}, nil
}

// WatchFeesCollected is a free log subscription operation binding the contract event 0x49d512bf9cb224241c05691e73eb9fab078cf350c7dbcbcf66788f1fc0cc8b0b.
//
// Solidity: event FeesCollected(uint256 tradeFees, uint256 liquidityFees)
func (_PulsarProtocol *PulsarProtocolFilterer) WatchFeesCollected(opts *bind.WatchOpts, sink chan<- *PulsarProtocolFeesCollected) (event.Subscription, error) {

	logs, sub, err := _PulsarProtocol.contract.WatchLogs(opts, "FeesCollected")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PulsarProtocolFeesCollected)
				if err := _PulsarProtocol.contract.UnpackLog(event, "FeesCollected", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseFeesCollected is a log parse operation binding the contract event 0x49d512bf9cb224241c05691e73eb9fab078cf350c7dbcbcf66788f1fc0cc8b0b.
//
// Solidity: event FeesCollected(uint256 tradeFees, uint256 liquidityFees)
func (_PulsarProtocol *PulsarProtocolFilterer) ParseFeesCollected(log types.Log) (*PulsarProtocolFeesCollected, error) {
	event := new(PulsarProtocolFeesCollected)
	if err := _PulsarProtocol.contract.UnpackLog(event, "FeesCollected", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PulsarProtocolFeesDistributedIterator is returned from FilterFeesDistributed and is used to iterate over the raw logs and unpacked data for FeesDistributed events raised by the PulsarProtocol contract.
type PulsarProtocolFeesDistributedIterator struct {
	Event *PulsarProtocolFeesDistributed // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PulsarProtocolFeesDistributedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PulsarProtocolFeesDistributed)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PulsarProtocolFeesDistributed)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PulsarProtocolFeesDistributedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PulsarProtocolFeesDistributedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PulsarProtocolFeesDistributed represents a FeesDistributed event raised by the PulsarProtocol contract.
type PulsarProtocolFeesDistributed struct {
	Period               *big.Int
	TradeFees            *big.Int
	LiquidityFees        *big.Int
	CarriedLiquidityFees *big.Int
	Raw                  types.Log // Blockchain specific contextual infos
}

// FilterFeesDistributed is a free log retrieval operation binding the contract event 0x78490b24a020086d2701460dc169a540280c517bef9cdcd742f751a9099922a3.
//
// Solidity: event FeesDistributed(uint256 indexed period, uint256 tradeFees, uint256 liquidityFees, uint256 carriedLiquidityFees)
func (_PulsarProtocol *PulsarProtocolFilterer) FilterFeesDistributed(opts *bind.FilterOpts, period []*big.Int) (*PulsarProtocolFeesDistributedIterator, error) {

	var periodRule []interface{}
	for _, periodItem := range period {
		periodRule = append(periodRule, periodItem)
	}

	logs, sub, err := _PulsarProtocol.contract.FilterLogs(opts, "FeesDistributed", periodRule)
	if err != nil {
		return nil, err
	}
	return &PulsarProtocolFeesDistributedIterator{contract: _PulsarProtocol.contract, event: "FeesDistributed", logs: logs, sub: sub}, nil
}

// WatchFeesDistributed is a free log subscription operation binding the contract event 0x78490b24a020086d2701460dc169a540280c517bef9cdcd742f751a9099922a3.
//
// Solidity: event FeesDistributed(uint256 indexed period, uint256 tradeFees, uint256 liquidityFees, uint256 carriedLiquidityFees)
func (_PulsarProtocol *PulsarProtocolFilterer) WatchFeesDistributed(opts *bind.WatchOpts, sink chan<- *PulsarProtocolFeesDistributed, period []*big.Int) (event.Subscription, error) {

	var periodRule []interface{}
	for _, periodItem := range period {
		periodRule = append(periodRule, periodItem)
	}

	logs, sub, err := _PulsarProtocol.contract.WatchLogs(opts, "FeesDistributed", periodRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PulsarProtocolFeesDistributed)
				if err := _PulsarProtocol.contract.UnpackLog(event, "FeesDistributed", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseFeesDistributed is a log parse operation binding the contract event 0x78490b24a020086d2701460dc169a540280c517bef9cdcd742f751a9099922a3.
//
// Solidity: event FeesDistributed(uint256 indexed period, uint256 tradeFees, uint256 liquidityFees, uint256 carriedLiquidityFees)
func (_PulsarProtocol *PulsarProtocolFilterer) ParseFeesDistributed(log types.Log) (*PulsarProtocolFeesDistributed, error) {
	event := new(PulsarProtocolFeesDistributed)
	if err := _PulsarProtocol.contract.UnpackLog(event, "FeesDistributed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PulsarProtocolInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the PulsarProtocol contract.
type PulsarProtocolInitializedIterator struct {
	Event *PulsarProtocolInitialized // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PulsarProtocolInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PulsarProtocolInitialized)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PulsarProtocolInitialized)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PulsarProtocolInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PulsarProtocolInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PulsarProtocolInitialized represents a Initialized event raised by the PulsarProtocol contract.
type PulsarProtocolInitialized struct {
	Version uint64
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_PulsarProtocol *PulsarProtocolFilterer) FilterInitialized(opts *bind.FilterOpts) (*PulsarProtocolInitializedIterator, error) {

	logs, sub, err := _PulsarProtocol.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &PulsarProtocolInitializedIterator{contract: _PulsarProtocol.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_PulsarProtocol *PulsarProtocolFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *PulsarProtocolInitialized) (event.Subscription, error) {

	logs, sub, err := _PulsarProtocol.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PulsarProtocolInitialized)
				if err := _PulsarProtocol.contract.UnpackLog(event, "Initialized", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseInitialized is a log parse operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_PulsarProtocol *PulsarProtocolFilterer) ParseInitialized(log types.Log) (*PulsarProtocolInitialized, error) {
	event := new(PulsarProtocolInitialized)
	if err := _PulsarProtocol.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PulsarProtocolKYCApprovedIterator is returned from FilterKYCApproved and is used to iterate over the raw logs and unpacked data for KYCApproved events raised by the PulsarProtocol contract.
type PulsarProtocolKYCApprovedIterator struct {
	Event *PulsarProtocolKYCApproved // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PulsarProtocolKYCApprovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PulsarProtocolKYCApproved)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PulsarProtocolKYCApproved)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PulsarProtocolKYCApprovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PulsarProtocolKYCApprovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PulsarProtocolKYCApproved represents a KYCApproved event raised by the PulsarProtocol contract.
type PulsarProtocolKYCApproved struct {
	Wallet common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterKYCApproved is a free log retrieval operation binding the contract event 0x333bb19eeef0621b32888db778cc7a481a89fc1d59adb2cecb59b40ef048941e.
//
// Solidity: event KYCApproved(address indexed wallet)
func (_PulsarProtocol *PulsarProtocolFilterer) FilterKYCApproved(opts *bind.FilterOpts, wallet []common.Address) (*PulsarProtocolKYCApprovedIterator, error) {

	var walletRule []interface{}
	for _, walletItem := range wallet {
		walletRule = append(walletRule, walletItem)
	}

	logs, sub, err := _PulsarProtocol.contract.FilterLogs(opts, "KYCApproved", walletRule)
	if err != nil {
		return nil, err
	}
	return &PulsarProtocolKYCApprovedIterator{contract: _PulsarProtocol.contract, event: "KYCApproved", logs: logs, sub: sub}, nil
}

// WatchKYCApproved is a free log subscription operation binding the contract event 0x333bb19eeef0621b32888db778cc7a481a89fc1d59adb2cecb59b40ef048941e.
//
// Solidity: event KYCApproved(address indexed wallet)
func (_PulsarProtocol *PulsarProtocolFilterer) WatchKYCApproved(opts *bind.WatchOpts, sink chan<- *PulsarProtocolKYCApproved, wallet []common.Address) (event.Subscription, error) {

	var walletRule []interface{}
	for _, walletItem := range wallet {
		walletRule = append(walletRule, walletItem)
	}

	logs, sub, err := _PulsarProtocol.contract.WatchLogs(opts, "KYCApproved", walletRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PulsarProtocolKYCApproved)
				if err := _PulsarProtocol.contract.UnpackLog(event, "KYCApproved", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseKYCApproved is a log parse operation binding the contract event 0x333bb19eeef0621b32888db778cc7a481a89fc1d59adb2cecb59b40ef048941e.
//
// Solidity: event KYCApproved(address indexed wallet)
func (_PulsarProtocol *PulsarProtocolFilterer) ParseKYCApproved(log types.Log) (*PulsarProtocolKYCApproved, error) {
	event := new(PulsarProtocolKYCApproved)
	if err := _PulsarProtocol.contract.UnpackLog(event, "KYCApproved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PulsarProtocolKYCRevokedIterator is returned from FilterKYCRevoked and is used to iterate over the raw logs and unpacked data for KYCRevoked events raised by the PulsarProtocol contract.
type PulsarProtocolKYCRevokedIterator struct {
	Event *PulsarProtocolKYCRevoked // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PulsarProtocolKYCRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PulsarProtocolKYCRevoked)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PulsarProtocolKYCRevoked)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PulsarProtocolKYCRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PulsarProtocolKYCRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PulsarProtocolKYCRevoked represents a KYCRevoked event raised by the PulsarProtocol contract.
type PulsarProtocolKYCRevoked struct {
	Wallet common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterKYCRevoked is a free log retrieval operation binding the contract event 0xfb4ca6a2470de95e9f648557fae63380f22c4b760bd27b0571caf5977a30278a.
//
// Solidity: event KYCRevoked(address indexed wallet)
func (_PulsarProtocol *PulsarProtocolFilterer) FilterKYCRevoked(opts *bind.FilterOpts, wallet []common.Address) (*PulsarProtocolKYCRevokedIterator, error) {

	var walletRule []interface{}
	for _, walletItem := range wallet {
		walletRule = append(walletRule, walletItem)
	}

	logs, sub, err := _PulsarProtocol.contract.FilterLogs(opts, "KYCRevoked", walletRule)
	if err != nil {
		return nil, err
	}
	return &PulsarProtocolKYCRevokedIterator{contract: _PulsarProtocol.contract, event: "KYCRevoked", logs: logs, sub: sub}, nil
}

// WatchKYCRevoked is a free log subscription operation binding the contract event 0xfb4ca6a2470de95e9f648557fae63380f22c4b760bd27b0571caf5977a30278a.
//
// Solidity: event KYCRevoked(address indexed wallet)
func (_PulsarProtocol *PulsarProtocolFilterer) WatchKYCRevoked(opts *bind.WatchOpts, sink chan<- *PulsarProtocolKYCRevoked, wallet []common.Address) (event.Subscription, error) {

	var walletRule []interface{}
	for _, walletItem := range wallet {
		walletRule = append(walletRule, walletItem)
	}

	logs, sub, err := _PulsarProtocol.contract.WatchLogs(opts, "KYCRevoked", walletRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PulsarProtocolKYCRevoked)
				if err := _PulsarProtocol.contract.UnpackLog(event, "KYCRevoked", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseKYCRevoked is a log parse operation binding the contract event 0xfb4ca6a2470de95e9f648557fae63380f22c4b760bd27b0571caf5977a30278a.
//
// Solidity: event KYCRevoked(address indexed wallet)
func (_PulsarProtocol *PulsarProtocolFilterer) ParseKYCRevoked(log types.Log) (*PulsarProtocolKYCRevoked, error) {
	event := new(PulsarProtocolKYCRevoked)
	if err := _PulsarProtocol.contract.UnpackLog(event, "KYCRevoked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PulsarProtocolLiquidityAddedIterator is returned from FilterLiquidityAdded and is used to iterate over the raw logs and unpacked data for LiquidityAdded events raised by the PulsarProtocol contract.
type PulsarProtocolLiquidityAddedIterator struct {
	Event *PulsarProtocolLiquidityAdded // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PulsarProtocolLiquidityAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PulsarProtocolLiquidityAdded)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PulsarProtocolLiquidityAdded)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PulsarProtocolLiquidityAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PulsarProtocolLiquidityAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PulsarProtocolLiquidityAdded represents a LiquidityAdded event raised by the PulsarProtocol contract.
type PulsarProtocolLiquidityAdded struct {
	Ticker      common.Hash
	IdrxAmount  *big.Int
	StockAmount *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterLiquidityAdded is a free log retrieval operation binding the contract event 0x3247e22dbc5cfa8c6da31c54e504592e38931683b51d4c2dcb316e21bc6921b9.
//
// Solidity: event LiquidityAdded(string indexed ticker, uint256 idrxAmount, uint256 stockAmount)
func (_PulsarProtocol *PulsarProtocolFilterer) FilterLiquidityAdded(opts *bind.FilterOpts, ticker []string) (*PulsarProtocolLiquidityAddedIterator, error) {

	var tickerRule []interface{}
	for _, tickerItem := range ticker {
		tickerRule = append(tickerRule, tickerItem)
	}

	logs, sub, err := _PulsarProtocol.contract.FilterLogs(opts, "LiquidityAdded", tickerRule)
	if err != nil {
		return nil, err
	}
	return &PulsarProtocolLiquidityAddedIterator{contract: _PulsarProtocol.contract, event: "LiquidityAdded", logs: logs, sub: sub}, nil
}

// WatchLiquidityAdded is a free log subscription operation binding the contract event 0x3247e22dbc5cfa8c6da31c54e504592e38931683b51d4c2dcb316e21bc6921b9.
//
// Solidity: event LiquidityAdded(string indexed ticker, uint256 idrxAmount, uint256 stockAmount)
func (_PulsarProtocol *PulsarProtocolFilterer) WatchLiquidityAdded(opts *bind.WatchOpts, sink chan<- *PulsarProtocolLiquidityAdded, ticker []string) (event.Subscription, error) {

	var tickerRule []interface{}
	for _, tickerItem := range ticker {
		tickerRule = append(tickerRule, tickerItem)
	}

	logs, sub, err := _PulsarProtocol.contract.WatchLogs(opts, "LiquidityAdded", tickerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PulsarProtocolLiquidityAdded)
				if err := _PulsarProtocol.contract.UnpackLog(event, "LiquidityAdded", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseLiquidityAdded is a log parse operation binding the contract event 0x3247e22dbc5cfa8c6da31c54e504592e38931683b51d4c2dcb316e21bc6921b9.
//
// Solidity: event LiquidityAdded(string indexed ticker, uint256 idrxAmount, uint256 stockAmount)
func (_PulsarProtocol *PulsarProtocolFilterer) ParseLiquidityAdded(log types.Log) (*PulsarProtocolLiquidityAdded, error) {
	event := new(PulsarProtocolLiquidityAdded)
	if err := _PulsarProtocol.contract.UnpackLog(event, "LiquidityAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PulsarProtocolLiquidityFeeBasisPointsUpdatedIterator is returned from FilterLiquidityFeeBasisPointsUpdated and is used to iterate over the raw logs and unpacked data for LiquidityFeeBasisPointsUpdated events raised by the PulsarProtocol contract.
type PulsarProtocolLiquidityFeeBasisPointsUpdatedIterator struct {
	Event *PulsarProtocolLiquidityFeeBasisPointsUpdated // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PulsarProtocolLiquidityFeeBasisPointsUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PulsarProtocolLiquidityFeeBasisPointsUpdated)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PulsarProtocolLiquidityFeeBasisPointsUpdated)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PulsarProtocolLiquidityFeeBasisPointsUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PulsarProtocolLiquidityFeeBasisPointsUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PulsarProtocolLiquidityFeeBasisPointsUpdated represents a LiquidityFeeBasisPointsUpdated event raised by the PulsarProtocol contract.
type PulsarProtocolLiquidityFeeBasisPointsUpdated struct {
	FeeBasisPoints *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterLiquidityFeeBasisPointsUpdated is a free log retrieval operation binding the contract event 0x2e17133358d479dd6b4f5637495bc159316ef125dab3fcc00203e31e1f6d66c8.
//
// Solidity: event LiquidityFeeBasisPointsUpdated(uint256 feeBasisPoints)
func (_PulsarProtocol *PulsarProtocolFilterer) FilterLiquidityFeeBasisPointsUpdated(opts *bind.FilterOpts) (*PulsarProtocolLiquidityFeeBasisPointsUpdatedIterator, error) {

	logs, sub, err := _PulsarProtocol.contract.FilterLogs(opts, "LiquidityFeeBasisPointsUpdated")
	if err != nil {
		return nil, err
	}
	return &PulsarProtocolLiquidityFeeBasisPointsUpdatedIterator{contract: _PulsarProtocol.contract, event: "LiquidityFeeBasisPointsUpdated", logs: logs, sub: sub}, nil
}

// WatchLiquidityFeeBasisPointsUpdated is a free log subscription operation binding the contract event 0x2e17133358d479dd6b4f5637495bc159316ef125dab3fcc00203e31e1f6d66c8.
//
// Solidity: event LiquidityFeeBasisPointsUpdated(uint256 feeBasisPoints)
func (_PulsarProtocol *PulsarProtocolFilterer) WatchLiquidityFeeBasisPointsUpdated(opts *bind.WatchOpts, sink chan<- *PulsarProtocolLiquidityFeeBasisPointsUpdated) (event.Subscription, error) {

	logs, sub, err := _PulsarProtocol.contract.WatchLogs(opts, "LiquidityFeeBasisPointsUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PulsarProtocolLiquidityFeeBasisPointsUpdated)
				if err := _PulsarProtocol.contract.UnpackLog(event, "LiquidityFeeBasisPointsUpdated", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseLiquidityFeeBasisPointsUpdated is a log parse operation binding the contract event 0x2e17133358d479dd6b4f5637495bc159316ef125dab3fcc00203e31e1f6d66c8.
//
// Solidity: event LiquidityFeeBasisPointsUpdated(uint256 feeBasisPoints)
func (_PulsarProtocol *PulsarProtocolFilterer) ParseLiquidityFeeBasisPointsUpdated(log types.Log) (*PulsarProtocolLiquidityFeeBasisPointsUpdated, error) {
	event := new(PulsarProtocolLiquidityFeeBasisPointsUpdated)
	if err := _PulsarProtocol.contract.UnpackLog(event, "LiquidityFeeBasisPointsUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PulsarProtocolMinimumDistributionThresholdUpdatedIterator is returned from FilterMinimumDistributionThresholdUpdated and is used to iterate over the raw logs and unpacked data for MinimumDistributionThresholdUpdated events raised by the PulsarProtocol contract.
type PulsarProtocolMinimumDistributionThresholdUpdatedIterator struct {
	Event *PulsarProtocolMinimumDistributionThresholdUpdated // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PulsarProtocolMinimumDistributionThresholdUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PulsarProtocolMinimumDistributionThresholdUpdated)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PulsarProtocolMinimumDistributionThresholdUpdated)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PulsarProtocolMinimumDistributionThresholdUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PulsarProtocolMinimumDistributionThresholdUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PulsarProtocolMinimumDistributionThresholdUpdated represents a MinimumDistributionThresholdUpdated event raised by the PulsarProtocol contract.
type PulsarProtocolMinimumDistributionThresholdUpdated struct {
	Threshold *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterMinimumDistributionThresholdUpdated is a free log retrieval operation binding the contract event 0x23e3b1fbf50c6be4168502cf9aa15341361828884eabd639f07695395c60bb88.
//
// Solidity: event MinimumDistributionThresholdUpdated(uint256 threshold)
func (_PulsarProtocol *PulsarProtocolFilterer) FilterMinimumDistributionThresholdUpdated(opts *bind.FilterOpts) (*PulsarProtocolMinimumDistributionThresholdUpdatedIterator, error) {

	logs, sub, err := _PulsarProtocol.contract.FilterLogs(opts, "MinimumDistributionThresholdUpdated")
	if err != nil {
		return nil, err
	}
	return &PulsarProtocolMinimumDistributionThresholdUpdatedIterator{contract: _PulsarProtocol.contract, event: "MinimumDistributionThresholdUpdated", logs: logs, sub: sub}, nil
}

// WatchMinimumDistributionThresholdUpdated is a free log subscription operation binding the contract event 0x23e3b1fbf50c6be4168502cf9aa15341361828884eabd639f07695395c60bb88.
//
// Solidity: event MinimumDistributionThresholdUpdated(uint256 threshold)
func (_PulsarProtocol *PulsarProtocolFilterer) WatchMinimumDistributionThresholdUpdated(opts *bind.WatchOpts, sink chan<- *PulsarProtocolMinimumDistributionThresholdUpdated) (event.Subscription, error) {

	logs, sub, err := _PulsarProtocol.contract.WatchLogs(opts, "MinimumDistributionThresholdUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PulsarProtocolMinimumDistributionThresholdUpdated)
				if err := _PulsarProtocol.contract.UnpackLog(event, "MinimumDistributionThresholdUpdated", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseMinimumDistributionThresholdUpdated is a log parse operation binding the contract event 0x23e3b1fbf50c6be4168502cf9aa15341361828884eabd639f07695395c60bb88.
//
// Solidity: event MinimumDistributionThresholdUpdated(uint256 threshold)
func (_PulsarProtocol *PulsarProtocolFilterer) ParseMinimumDistributionThresholdUpdated(log types.Log) (*PulsarProtocolMinimumDistributionThresholdUpdated, error) {
	event := new(PulsarProtocolMinimumDistributionThresholdUpdated)
	if err := _PulsarProtocol.contract.UnpackLog(event, "MinimumDistributionThresholdUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PulsarProtocolMintApprovedIterator is returned from FilterMintApproved and is used to iterate over the raw logs and unpacked data for MintApproved events raised by the PulsarProtocol contract.
type PulsarProtocolMintApprovedIterator struct {
	Event *PulsarProtocolMintApproved // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PulsarProtocolMintApprovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PulsarProtocolMintApproved)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PulsarProtocolMintApproved)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PulsarProtocolMintApprovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PulsarProtocolMintApprovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PulsarProtocolMintApproved represents a MintApproved event raised by the PulsarProtocol contract.
type PulsarProtocolMintApproved struct {
	ProposalId    *big.Int
	Approver      common.Address
	ApprovalCount uint8
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterMintApproved is a free log retrieval operation binding the contract event 0x2148cc078764fa7eda3b7340169c944aeedb89cb46a1462bfbe850ca6d79fc24.
//
// Solidity: event MintApproved(uint256 indexed proposalId, address indexed approver, uint8 approvalCount)
func (_PulsarProtocol *PulsarProtocolFilterer) FilterMintApproved(opts *bind.FilterOpts, proposalId []*big.Int, approver []common.Address) (*PulsarProtocolMintApprovedIterator, error) {

	var proposalIdRule []interface{}
	for _, proposalIdItem := range proposalId {
		proposalIdRule = append(proposalIdRule, proposalIdItem)
	}
	var approverRule []interface{}
	for _, approverItem := range approver {
		approverRule = append(approverRule, approverItem)
	}

	logs, sub, err := _PulsarProtocol.contract.FilterLogs(opts, "MintApproved", proposalIdRule, approverRule)
	if err != nil {
		return nil, err
	}
	return &PulsarProtocolMintApprovedIterator{contract: _PulsarProtocol.contract, event: "MintApproved", logs: logs, sub: sub}, nil
}

// WatchMintApproved is a free log subscription operation binding the contract event 0x2148cc078764fa7eda3b7340169c944aeedb89cb46a1462bfbe850ca6d79fc24.
//
// Solidity: event MintApproved(uint256 indexed proposalId, address indexed approver, uint8 approvalCount)
func (_PulsarProtocol *PulsarProtocolFilterer) WatchMintApproved(opts *bind.WatchOpts, sink chan<- *PulsarProtocolMintApproved, proposalId []*big.Int, approver []common.Address) (event.Subscription, error) {

	var proposalIdRule []interface{}
	for _, proposalIdItem := range proposalId {
		proposalIdRule = append(proposalIdRule, proposalIdItem)
	}
	var approverRule []interface{}
	for _, approverItem := range approver {
		approverRule = append(approverRule, approverItem)
	}

	logs, sub, err := _PulsarProtocol.contract.WatchLogs(opts, "MintApproved", proposalIdRule, approverRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PulsarProtocolMintApproved)
				if err := _PulsarProtocol.contract.UnpackLog(event, "MintApproved", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseMintApproved is a log parse operation binding the contract event 0x2148cc078764fa7eda3b7340169c944aeedb89cb46a1462bfbe850ca6d79fc24.
//
// Solidity: event MintApproved(uint256 indexed proposalId, address indexed approver, uint8 approvalCount)
func (_PulsarProtocol *PulsarProtocolFilterer) ParseMintApproved(log types.Log) (*PulsarProtocolMintApproved, error) {
	event := new(PulsarProtocolMintApproved)
	if err := _PulsarProtocol.contract.UnpackLog(event, "MintApproved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PulsarProtocolMintExecutedIterator is returned from FilterMintExecuted and is used to iterate over the raw logs and unpacked data for MintExecuted events raised by the PulsarProtocol contract.
type PulsarProtocolMintExecutedIterator struct {
	Event *PulsarProtocolMintExecuted // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PulsarProtocolMintExecutedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PulsarProtocolMintExecuted)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PulsarProtocolMintExecuted)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PulsarProtocolMintExecutedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PulsarProtocolMintExecutedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PulsarProtocolMintExecuted represents a MintExecuted event raised by the PulsarProtocol contract.
type PulsarProtocolMintExecuted struct {
	ProposalId *big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterMintExecuted is a free log retrieval operation binding the contract event 0xdef393f7c93434ad9f0d667df2c196dec5e0c95b0673b422f2417fa8e444e3be.
//
// Solidity: event MintExecuted(uint256 indexed proposalId)
func (_PulsarProtocol *PulsarProtocolFilterer) FilterMintExecuted(opts *bind.FilterOpts, proposalId []*big.Int) (*PulsarProtocolMintExecutedIterator, error) {

	var proposalIdRule []interface{}
	for _, proposalIdItem := range proposalId {
		proposalIdRule = append(proposalIdRule, proposalIdItem)
	}

	logs, sub, err := _PulsarProtocol.contract.FilterLogs(opts, "MintExecuted", proposalIdRule)
	if err != nil {
		return nil, err
	}
	return &PulsarProtocolMintExecutedIterator{contract: _PulsarProtocol.contract, event: "MintExecuted", logs: logs, sub: sub}, nil
}

// WatchMintExecuted is a free log subscription operation binding the contract event 0xdef393f7c93434ad9f0d667df2c196dec5e0c95b0673b422f2417fa8e444e3be.
//
// Solidity: event MintExecuted(uint256 indexed proposalId)
func (_PulsarProtocol *PulsarProtocolFilterer) WatchMintExecuted(opts *bind.WatchOpts, sink chan<- *PulsarProtocolMintExecuted, proposalId []*big.Int) (event.Subscription, error) {

	var proposalIdRule []interface{}
	for _, proposalIdItem := range proposalId {
		proposalIdRule = append(proposalIdRule, proposalIdItem)
	}

	logs, sub, err := _PulsarProtocol.contract.WatchLogs(opts, "MintExecuted", proposalIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PulsarProtocolMintExecuted)
				if err := _PulsarProtocol.contract.UnpackLog(event, "MintExecuted", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseMintExecuted is a log parse operation binding the contract event 0xdef393f7c93434ad9f0d667df2c196dec5e0c95b0673b422f2417fa8e444e3be.
//
// Solidity: event MintExecuted(uint256 indexed proposalId)
func (_PulsarProtocol *PulsarProtocolFilterer) ParseMintExecuted(log types.Log) (*PulsarProtocolMintExecuted, error) {
	event := new(PulsarProtocolMintExecuted)
	if err := _PulsarProtocol.contract.UnpackLog(event, "MintExecuted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PulsarProtocolMintExpiredIterator is returned from FilterMintExpired and is used to iterate over the raw logs and unpacked data for MintExpired events raised by the PulsarProtocol contract.
type PulsarProtocolMintExpiredIterator struct {
	Event *PulsarProtocolMintExpired // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PulsarProtocolMintExpiredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PulsarProtocolMintExpired)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PulsarProtocolMintExpired)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PulsarProtocolMintExpiredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PulsarProtocolMintExpiredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PulsarProtocolMintExpired represents a MintExpired event raised by the PulsarProtocol contract.
type PulsarProtocolMintExpired struct {
	ProposalId *big.Int
	Closer     common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterMintExpired is a free log retrieval operation binding the contract event 0x2ab7b20f9aacb11da8528fd2736abde7738bb7700454fd4fbf182c8ef4ed4b01.
//
// Solidity: event MintExpired(uint256 indexed proposalId, address indexed closer)
func (_PulsarProtocol *PulsarProtocolFilterer) FilterMintExpired(opts *bind.FilterOpts, proposalId []*big.Int, closer []common.Address) (*PulsarProtocolMintExpiredIterator, error) {

	var proposalIdRule []interface{}
	for _, proposalIdItem := range proposalId {
		proposalIdRule = append(proposalIdRule, proposalIdItem)
	}
	var closerRule []interface{}
	for _, closerItem := range closer {
		closerRule = append(closerRule, closerItem)
	}

	logs, sub, err := _PulsarProtocol.contract.FilterLogs(opts, "MintExpired", proposalIdRule, closerRule)
	if err != nil {
		return nil, err
	}
	return &PulsarProtocolMintExpiredIterator{contract: _PulsarProtocol.contract, event: "MintExpired", logs: logs, sub: sub}, nil
}

// WatchMintExpired is a free log subscription operation binding the contract event 0x2ab7b20f9aacb11da8528fd2736abde7738bb7700454fd4fbf182c8ef4ed4b01.
//
// Solidity: event MintExpired(uint256 indexed proposalId, address indexed closer)
func (_PulsarProtocol *PulsarProtocolFilterer) WatchMintExpired(opts *bind.WatchOpts, sink chan<- *PulsarProtocolMintExpired, proposalId []*big.Int, closer []common.Address) (event.Subscription, error) {

	var proposalIdRule []interface{}
	for _, proposalIdItem := range proposalId {
		proposalIdRule = append(proposalIdRule, proposalIdItem)
	}
	var closerRule []interface{}
	for _, closerItem := range closer {
		closerRule = append(closerRule, closerItem)
	}

	logs, sub, err := _PulsarProtocol.contract.WatchLogs(opts, "MintExpired", proposalIdRule, closerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PulsarProtocolMintExpired)
				if err := _PulsarProtocol.contract.UnpackLog(event, "MintExpired", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseMintExpired is a log parse operation binding the contract event 0x2ab7b20f9aacb11da8528fd2736abde7738bb7700454fd4fbf182c8ef4ed4b01.
//
// Solidity: event MintExpired(uint256 indexed proposalId, address indexed closer)
func (_PulsarProtocol *PulsarProtocolFilterer) ParseMintExpired(log types.Log) (*PulsarProtocolMintExpired, error) {
	event := new(PulsarProtocolMintExpired)
	if err := _PulsarProtocol.contract.UnpackLog(event, "MintExpired", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PulsarProtocolMintLeftoverReturnedIterator is returned from FilterMintLeftoverReturned and is used to iterate over the raw logs and unpacked data for MintLeftoverReturned events raised by the PulsarProtocol contract.
type PulsarProtocolMintLeftoverReturnedIterator struct {
	Event *PulsarProtocolMintLeftoverReturned // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PulsarProtocolMintLeftoverReturnedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PulsarProtocolMintLeftoverReturned)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PulsarProtocolMintLeftoverReturned)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PulsarProtocolMintLeftoverReturnedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PulsarProtocolMintLeftoverReturnedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PulsarProtocolMintLeftoverReturned represents a MintLeftoverReturned event raised by the PulsarProtocol contract.
type PulsarProtocolMintLeftoverReturned struct {
	ProposalId  *big.Int
	Executor    common.Address
	IdrxAmount  *big.Int
	StockAmount *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterMintLeftoverReturned is a free log retrieval operation binding the contract event 0xbfe3c70b860c5356a59e53130f109a02131c64180c90463bd8d2109d1ad3cb66.
//
// Solidity: event MintLeftoverReturned(uint256 indexed proposalId, address indexed executor, uint256 idrxAmount, uint256 stockAmount)
func (_PulsarProtocol *PulsarProtocolFilterer) FilterMintLeftoverReturned(opts *bind.FilterOpts, proposalId []*big.Int, executor []common.Address) (*PulsarProtocolMintLeftoverReturnedIterator, error) {

	var proposalIdRule []interface{}
	for _, proposalIdItem := range proposalId {
		proposalIdRule = append(proposalIdRule, proposalIdItem)
	}
	var executorRule []interface{}
	for _, executorItem := range executor {
		executorRule = append(executorRule, executorItem)
	}

	logs, sub, err := _PulsarProtocol.contract.FilterLogs(opts, "MintLeftoverReturned", proposalIdRule, executorRule)
	if err != nil {
		return nil, err
	}
	return &PulsarProtocolMintLeftoverReturnedIterator{contract: _PulsarProtocol.contract, event: "MintLeftoverReturned", logs: logs, sub: sub}, nil
}

// WatchMintLeftoverReturned is a free log subscription operation binding the contract event 0xbfe3c70b860c5356a59e53130f109a02131c64180c90463bd8d2109d1ad3cb66.
//
// Solidity: event MintLeftoverReturned(uint256 indexed proposalId, address indexed executor, uint256 idrxAmount, uint256 stockAmount)
func (_PulsarProtocol *PulsarProtocolFilterer) WatchMintLeftoverReturned(opts *bind.WatchOpts, sink chan<- *PulsarProtocolMintLeftoverReturned, proposalId []*big.Int, executor []common.Address) (event.Subscription, error) {

	var proposalIdRule []interface{}
	for _, proposalIdItem := range proposalId {
		proposalIdRule = append(proposalIdRule, proposalIdItem)
	}
	var executorRule []interface{}
	for _, executorItem := range executor {
		executorRule = append(executorRule, executorItem)
	}

	logs, sub, err := _PulsarProtocol.contract.WatchLogs(opts, "MintLeftoverReturned", proposalIdRule, executorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PulsarProtocolMintLeftoverReturned)
				if err := _PulsarProtocol.contract.UnpackLog(event, "MintLeftoverReturned", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseMintLeftoverReturned is a log parse operation binding the contract event 0xbfe3c70b860c5356a59e53130f109a02131c64180c90463bd8d2109d1ad3cb66.
//
// Solidity: event MintLeftoverReturned(uint256 indexed proposalId, address indexed executor, uint256 idrxAmount, uint256 stockAmount)
func (_PulsarProtocol *PulsarProtocolFilterer) ParseMintLeftoverReturned(log types.Log) (*PulsarProtocolMintLeftoverReturned, error) {
	event := new(PulsarProtocolMintLeftoverReturned)
	if err := _PulsarProtocol.contract.UnpackLog(event, "MintLeftoverReturned", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PulsarProtocolMintRejectedIterator is returned from FilterMintRejected and is used to iterate over the raw logs and unpacked data for MintRejected events raised by the PulsarProtocol contract.
type PulsarProtocolMintRejectedIterator struct {
	Event *PulsarProtocolMintRejected // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PulsarProtocolMintRejectedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PulsarProtocolMintRejected)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PulsarProtocolMintRejected)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PulsarProtocolMintRejectedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PulsarProtocolMintRejectedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PulsarProtocolMintRejected represents a MintRejected event raised by the PulsarProtocol contract.
type PulsarProtocolMintRejected struct {
	ProposalId *big.Int
	Executor   common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterMintRejected is a free log retrieval operation binding the contract event 0x575d3cda0bf86046fdc256049374e24ecc4d50e24b124db98ef098f98b28d4d4.
//
// Solidity: event MintRejected(uint256 indexed proposalId, address indexed executor)
func (_PulsarProtocol *PulsarProtocolFilterer) FilterMintRejected(opts *bind.FilterOpts, proposalId []*big.Int, executor []common.Address) (*PulsarProtocolMintRejectedIterator, error) {

	var proposalIdRule []interface{}
	for _, proposalIdItem := range proposalId {
		proposalIdRule = append(proposalIdRule, proposalIdItem)
	}
	var executorRule []interface{}
	for _, executorItem := range executor {
		executorRule = append(executorRule, executorItem)
	}

	logs, sub, err := _PulsarProtocol.contract.FilterLogs(opts, "MintRejected", proposalIdRule, executorRule)
	if err != nil {
		return nil, err
	}
	return &PulsarProtocolMintRejectedIterator{contract: _PulsarProtocol.contract, event: "MintRejected", logs: logs, sub: sub}, nil
}

// WatchMintRejected is a free log subscription operation binding the contract event 0x575d3cda0bf86046fdc256049374e24ecc4d50e24b124db98ef098f98b28d4d4.
//
// Solidity: event MintRejected(uint256 indexed proposalId, address indexed executor)
func (_PulsarProtocol *PulsarProtocolFilterer) WatchMintRejected(opts *bind.WatchOpts, sink chan<- *PulsarProtocolMintRejected, proposalId []*big.Int, executor []common.Address) (event.Subscription, error) {

	var proposalIdRule []interface{}
	for _, proposalIdItem := range proposalId {
		proposalIdRule = append(proposalIdRule, proposalIdItem)
	}
	var executorRule []interface{}
	for _, executorItem := range executor {
		executorRule = append(executorRule, executorItem)
	}

	logs, sub, err := _PulsarProtocol.contract.WatchLogs(opts, "MintRejected", proposalIdRule, executorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PulsarProtocolMintRejected)
				if err := _PulsarProtocol.contract.UnpackLog(event, "MintRejected", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseMintRejected is a log parse operation binding the contract event 0x575d3cda0bf86046fdc256049374e24ecc4d50e24b124db98ef098f98b28d4d4.
//
// Solidity: event MintRejected(uint256 indexed proposalId, address indexed executor)
func (_PulsarProtocol *PulsarProtocolFilterer) ParseMintRejected(log types.Log) (*PulsarProtocolMintRejected, error) {
	event := new(PulsarProtocolMintRejected)
	if err := _PulsarProtocol.contract.UnpackLog(event, "MintRejected", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PulsarProtocolMintRejectionVotedIterator is returned from FilterMintRejectionVoted and is used to iterate over the raw logs and unpacked data for MintRejectionVoted events raised by the PulsarProtocol contract.
type PulsarProtocolMintRejectionVotedIterator struct {
	Event *PulsarProtocolMintRejectionVoted // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PulsarProtocolMintRejectionVotedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PulsarProtocolMintRejectionVoted)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PulsarProtocolMintRejectionVoted)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PulsarProtocolMintRejectionVotedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PulsarProtocolMintRejectionVotedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PulsarProtocolMintRejectionVoted represents a MintRejectionVoted event raised by the PulsarProtocol contract.
type PulsarProtocolMintRejectionVoted struct {
	ProposalId  *big.Int
	Custodian   common.Address
	RejectCount uint8
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterMintRejectionVoted is a free log retrieval operation binding the contract event 0x311a8797bef3afe28f3b588f6f0ca8687cd82560b9c92d63fd05f55635ddb1d0.
//
// Solidity: event MintRejectionVoted(uint256 indexed proposalId, address indexed custodian, uint8 rejectCount)
func (_PulsarProtocol *PulsarProtocolFilterer) FilterMintRejectionVoted(opts *bind.FilterOpts, proposalId []*big.Int, custodian []common.Address) (*PulsarProtocolMintRejectionVotedIterator, error) {

	var proposalIdRule []interface{}
	for _, proposalIdItem := range proposalId {
		proposalIdRule = append(proposalIdRule, proposalIdItem)
	}
	var custodianRule []interface{}
	for _, custodianItem := range custodian {
		custodianRule = append(custodianRule, custodianItem)
	}

	logs, sub, err := _PulsarProtocol.contract.FilterLogs(opts, "MintRejectionVoted", proposalIdRule, custodianRule)
	if err != nil {
		return nil, err
	}
	return &PulsarProtocolMintRejectionVotedIterator{contract: _PulsarProtocol.contract, event: "MintRejectionVoted", logs: logs, sub: sub}, nil
}

// WatchMintRejectionVoted is a free log subscription operation binding the contract event 0x311a8797bef3afe28f3b588f6f0ca8687cd82560b9c92d63fd05f55635ddb1d0.
//
// Solidity: event MintRejectionVoted(uint256 indexed proposalId, address indexed custodian, uint8 rejectCount)
func (_PulsarProtocol *PulsarProtocolFilterer) WatchMintRejectionVoted(opts *bind.WatchOpts, sink chan<- *PulsarProtocolMintRejectionVoted, proposalId []*big.Int, custodian []common.Address) (event.Subscription, error) {

	var proposalIdRule []interface{}
	for _, proposalIdItem := range proposalId {
		proposalIdRule = append(proposalIdRule, proposalIdItem)
	}
	var custodianRule []interface{}
	for _, custodianItem := range custodian {
		custodianRule = append(custodianRule, custodianItem)
	}

	logs, sub, err := _PulsarProtocol.contract.WatchLogs(opts, "MintRejectionVoted", proposalIdRule, custodianRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PulsarProtocolMintRejectionVoted)
				if err := _PulsarProtocol.contract.UnpackLog(event, "MintRejectionVoted", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseMintRejectionVoted is a log parse operation binding the contract event 0x311a8797bef3afe28f3b588f6f0ca8687cd82560b9c92d63fd05f55635ddb1d0.
//
// Solidity: event MintRejectionVoted(uint256 indexed proposalId, address indexed custodian, uint8 rejectCount)
func (_PulsarProtocol *PulsarProtocolFilterer) ParseMintRejectionVoted(log types.Log) (*PulsarProtocolMintRejectionVoted, error) {
	event := new(PulsarProtocolMintRejectionVoted)
	if err := _PulsarProtocol.contract.UnpackLog(event, "MintRejectionVoted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PulsarProtocolMintRequestedIterator is returned from FilterMintRequested and is used to iterate over the raw logs and unpacked data for MintRequested events raised by the PulsarProtocol contract.
type PulsarProtocolMintRequestedIterator struct {
	Event *PulsarProtocolMintRequested // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PulsarProtocolMintRequestedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PulsarProtocolMintRequested)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PulsarProtocolMintRequested)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PulsarProtocolMintRequestedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PulsarProtocolMintRequestedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PulsarProtocolMintRequested represents a MintRequested event raised by the PulsarProtocol contract.
type PulsarProtocolMintRequested struct {
	ProposalId *big.Int
	Requester  common.Address
	Ticker     string
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterMintRequested is a free log retrieval operation binding the contract event 0x3dc405c2c9d39103960cc24d712d93b731783684accc7b87e135344b0ebc7206.
//
// Solidity: event MintRequested(uint256 indexed proposalId, address indexed requester, string ticker)
func (_PulsarProtocol *PulsarProtocolFilterer) FilterMintRequested(opts *bind.FilterOpts, proposalId []*big.Int, requester []common.Address) (*PulsarProtocolMintRequestedIterator, error) {

	var proposalIdRule []interface{}
	for _, proposalIdItem := range proposalId {
		proposalIdRule = append(proposalIdRule, proposalIdItem)
	}
	var requesterRule []interface{}
	for _, requesterItem := range requester {
		requesterRule = append(requesterRule, requesterItem)
	}

	logs, sub, err := _PulsarProtocol.contract.FilterLogs(opts, "MintRequested", proposalIdRule, requesterRule)
	if err != nil {
		return nil, err
	}
	return &PulsarProtocolMintRequestedIterator{contract: _PulsarProtocol.contract, event: "MintRequested", logs: logs, sub: sub}, nil
}

// WatchMintRequested is a free log subscription operation binding the contract event 0x3dc405c2c9d39103960cc24d712d93b731783684accc7b87e135344b0ebc7206.
//
// Solidity: event MintRequested(uint256 indexed proposalId, address indexed requester, string ticker)
func (_PulsarProtocol *PulsarProtocolFilterer) WatchMintRequested(opts *bind.WatchOpts, sink chan<- *PulsarProtocolMintRequested, proposalId []*big.Int, requester []common.Address) (event.Subscription, error) {

	var proposalIdRule []interface{}
	for _, proposalIdItem := range proposalId {
		proposalIdRule = append(proposalIdRule, proposalIdItem)
	}
	var requesterRule []interface{}
	for _, requesterItem := range requester {
		requesterRule = append(requesterRule, requesterItem)
	}

	logs, sub, err := _PulsarProtocol.contract.WatchLogs(opts, "MintRequested", proposalIdRule, requesterRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PulsarProtocolMintRequested)
				if err := _PulsarProtocol.contract.UnpackLog(event, "MintRequested", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseMintRequested is a log parse operation binding the contract event 0x3dc405c2c9d39103960cc24d712d93b731783684accc7b87e135344b0ebc7206.
//
// Solidity: event MintRequested(uint256 indexed proposalId, address indexed requester, string ticker)
func (_PulsarProtocol *PulsarProtocolFilterer) ParseMintRequested(log types.Log) (*PulsarProtocolMintRequested, error) {
	event := new(PulsarProtocolMintRequested)
	if err := _PulsarProtocol.contract.UnpackLog(event, "MintRequested", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PulsarProtocolOpsContractUpdatedIterator is returned from FilterOpsContractUpdated and is used to iterate over the raw logs and unpacked data for OpsContractUpdated events raised by the PulsarProtocol contract.
type PulsarProtocolOpsContractUpdatedIterator struct {
	Event *PulsarProtocolOpsContractUpdated // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PulsarProtocolOpsContractUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PulsarProtocolOpsContractUpdated)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PulsarProtocolOpsContractUpdated)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PulsarProtocolOpsContractUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PulsarProtocolOpsContractUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PulsarProtocolOpsContractUpdated represents a OpsContractUpdated event raised by the PulsarProtocol contract.
type PulsarProtocolOpsContractUpdated struct {
	OpsContract common.Address
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterOpsContractUpdated is a free log retrieval operation binding the contract event 0x6238b5815a78d7174afc2ab378f241eea03a6c7933516a7ac60f3eaab6e175f6.
//
// Solidity: event OpsContractUpdated(address indexed opsContract)
func (_PulsarProtocol *PulsarProtocolFilterer) FilterOpsContractUpdated(opts *bind.FilterOpts, opsContract []common.Address) (*PulsarProtocolOpsContractUpdatedIterator, error) {

	var opsContractRule []interface{}
	for _, opsContractItem := range opsContract {
		opsContractRule = append(opsContractRule, opsContractItem)
	}

	logs, sub, err := _PulsarProtocol.contract.FilterLogs(opts, "OpsContractUpdated", opsContractRule)
	if err != nil {
		return nil, err
	}
	return &PulsarProtocolOpsContractUpdatedIterator{contract: _PulsarProtocol.contract, event: "OpsContractUpdated", logs: logs, sub: sub}, nil
}

// WatchOpsContractUpdated is a free log subscription operation binding the contract event 0x6238b5815a78d7174afc2ab378f241eea03a6c7933516a7ac60f3eaab6e175f6.
//
// Solidity: event OpsContractUpdated(address indexed opsContract)
func (_PulsarProtocol *PulsarProtocolFilterer) WatchOpsContractUpdated(opts *bind.WatchOpts, sink chan<- *PulsarProtocolOpsContractUpdated, opsContract []common.Address) (event.Subscription, error) {

	var opsContractRule []interface{}
	for _, opsContractItem := range opsContract {
		opsContractRule = append(opsContractRule, opsContractItem)
	}

	logs, sub, err := _PulsarProtocol.contract.WatchLogs(opts, "OpsContractUpdated", opsContractRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PulsarProtocolOpsContractUpdated)
				if err := _PulsarProtocol.contract.UnpackLog(event, "OpsContractUpdated", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOpsContractUpdated is a log parse operation binding the contract event 0x6238b5815a78d7174afc2ab378f241eea03a6c7933516a7ac60f3eaab6e175f6.
//
// Solidity: event OpsContractUpdated(address indexed opsContract)
func (_PulsarProtocol *PulsarProtocolFilterer) ParseOpsContractUpdated(log types.Log) (*PulsarProtocolOpsContractUpdated, error) {
	event := new(PulsarProtocolOpsContractUpdated)
	if err := _PulsarProtocol.contract.UnpackLog(event, "OpsContractUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PulsarProtocolPausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the PulsarProtocol contract.
type PulsarProtocolPausedIterator struct {
	Event *PulsarProtocolPaused // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PulsarProtocolPausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PulsarProtocolPaused)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PulsarProtocolPaused)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PulsarProtocolPausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PulsarProtocolPausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PulsarProtocolPaused represents a Paused event raised by the PulsarProtocol contract.
type PulsarProtocolPaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_PulsarProtocol *PulsarProtocolFilterer) FilterPaused(opts *bind.FilterOpts) (*PulsarProtocolPausedIterator, error) {

	logs, sub, err := _PulsarProtocol.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &PulsarProtocolPausedIterator{contract: _PulsarProtocol.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_PulsarProtocol *PulsarProtocolFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *PulsarProtocolPaused) (event.Subscription, error) {

	logs, sub, err := _PulsarProtocol.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PulsarProtocolPaused)
				if err := _PulsarProtocol.contract.UnpackLog(event, "Paused", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParsePaused is a log parse operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_PulsarProtocol *PulsarProtocolFilterer) ParsePaused(log types.Log) (*PulsarProtocolPaused, error) {
	event := new(PulsarProtocolPaused)
	if err := _PulsarProtocol.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PulsarProtocolPoolCreatedIterator is returned from FilterPoolCreated and is used to iterate over the raw logs and unpacked data for PoolCreated events raised by the PulsarProtocol contract.
type PulsarProtocolPoolCreatedIterator struct {
	Event *PulsarProtocolPoolCreated // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PulsarProtocolPoolCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PulsarProtocolPoolCreated)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PulsarProtocolPoolCreated)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PulsarProtocolPoolCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PulsarProtocolPoolCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PulsarProtocolPoolCreated represents a PoolCreated event raised by the PulsarProtocol contract.
type PulsarProtocolPoolCreated struct {
	Ticker       common.Hash
	SqrtPriceX96 *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterPoolCreated is a free log retrieval operation binding the contract event 0xaf8df090e97426ddd3ffb0c32d835d23748919b251e36a28ce7dd8ed49713301.
//
// Solidity: event PoolCreated(string indexed ticker, uint160 sqrtPriceX96)
func (_PulsarProtocol *PulsarProtocolFilterer) FilterPoolCreated(opts *bind.FilterOpts, ticker []string) (*PulsarProtocolPoolCreatedIterator, error) {

	var tickerRule []interface{}
	for _, tickerItem := range ticker {
		tickerRule = append(tickerRule, tickerItem)
	}

	logs, sub, err := _PulsarProtocol.contract.FilterLogs(opts, "PoolCreated", tickerRule)
	if err != nil {
		return nil, err
	}
	return &PulsarProtocolPoolCreatedIterator{contract: _PulsarProtocol.contract, event: "PoolCreated", logs: logs, sub: sub}, nil
}

// WatchPoolCreated is a free log subscription operation binding the contract event 0xaf8df090e97426ddd3ffb0c32d835d23748919b251e36a28ce7dd8ed49713301.
//
// Solidity: event PoolCreated(string indexed ticker, uint160 sqrtPriceX96)
func (_PulsarProtocol *PulsarProtocolFilterer) WatchPoolCreated(opts *bind.WatchOpts, sink chan<- *PulsarProtocolPoolCreated, ticker []string) (event.Subscription, error) {

	var tickerRule []interface{}
	for _, tickerItem := range ticker {
		tickerRule = append(tickerRule, tickerItem)
	}

	logs, sub, err := _PulsarProtocol.contract.WatchLogs(opts, "PoolCreated", tickerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PulsarProtocolPoolCreated)
				if err := _PulsarProtocol.contract.UnpackLog(event, "PoolCreated", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParsePoolCreated is a log parse operation binding the contract event 0xaf8df090e97426ddd3ffb0c32d835d23748919b251e36a28ce7dd8ed49713301.
//
// Solidity: event PoolCreated(string indexed ticker, uint160 sqrtPriceX96)
func (_PulsarProtocol *PulsarProtocolFilterer) ParsePoolCreated(log types.Log) (*PulsarProtocolPoolCreated, error) {
	event := new(PulsarProtocolPoolCreated)
	if err := _PulsarProtocol.contract.UnpackLog(event, "PoolCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PulsarProtocolRedeemApprovedIterator is returned from FilterRedeemApproved and is used to iterate over the raw logs and unpacked data for RedeemApproved events raised by the PulsarProtocol contract.
type PulsarProtocolRedeemApprovedIterator struct {
	Event *PulsarProtocolRedeemApproved // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PulsarProtocolRedeemApprovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PulsarProtocolRedeemApproved)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PulsarProtocolRedeemApproved)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PulsarProtocolRedeemApprovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PulsarProtocolRedeemApprovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PulsarProtocolRedeemApproved represents a RedeemApproved event raised by the PulsarProtocol contract.
type PulsarProtocolRedeemApproved struct {
	RequestId     *big.Int
	Custodian     common.Address
	ApprovalCount uint8
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterRedeemApproved is a free log retrieval operation binding the contract event 0x5e52785d8cf30693852017ebeeac82ce0e83be0c83dbd4435b8f6973fd7d9aeb.
//
// Solidity: event RedeemApproved(uint256 indexed requestId, address indexed custodian, uint8 approvalCount)
func (_PulsarProtocol *PulsarProtocolFilterer) FilterRedeemApproved(opts *bind.FilterOpts, requestId []*big.Int, custodian []common.Address) (*PulsarProtocolRedeemApprovedIterator, error) {

	var requestIdRule []interface{}
	for _, requestIdItem := range requestId {
		requestIdRule = append(requestIdRule, requestIdItem)
	}
	var custodianRule []interface{}
	for _, custodianItem := range custodian {
		custodianRule = append(custodianRule, custodianItem)
	}

	logs, sub, err := _PulsarProtocol.contract.FilterLogs(opts, "RedeemApproved", requestIdRule, custodianRule)
	if err != nil {
		return nil, err
	}
	return &PulsarProtocolRedeemApprovedIterator{contract: _PulsarProtocol.contract, event: "RedeemApproved", logs: logs, sub: sub}, nil
}

// WatchRedeemApproved is a free log subscription operation binding the contract event 0x5e52785d8cf30693852017ebeeac82ce0e83be0c83dbd4435b8f6973fd7d9aeb.
//
// Solidity: event RedeemApproved(uint256 indexed requestId, address indexed custodian, uint8 approvalCount)
func (_PulsarProtocol *PulsarProtocolFilterer) WatchRedeemApproved(opts *bind.WatchOpts, sink chan<- *PulsarProtocolRedeemApproved, requestId []*big.Int, custodian []common.Address) (event.Subscription, error) {

	var requestIdRule []interface{}
	for _, requestIdItem := range requestId {
		requestIdRule = append(requestIdRule, requestIdItem)
	}
	var custodianRule []interface{}
	for _, custodianItem := range custodian {
		custodianRule = append(custodianRule, custodianItem)
	}

	logs, sub, err := _PulsarProtocol.contract.WatchLogs(opts, "RedeemApproved", requestIdRule, custodianRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PulsarProtocolRedeemApproved)
				if err := _PulsarProtocol.contract.UnpackLog(event, "RedeemApproved", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRedeemApproved is a log parse operation binding the contract event 0x5e52785d8cf30693852017ebeeac82ce0e83be0c83dbd4435b8f6973fd7d9aeb.
//
// Solidity: event RedeemApproved(uint256 indexed requestId, address indexed custodian, uint8 approvalCount)
func (_PulsarProtocol *PulsarProtocolFilterer) ParseRedeemApproved(log types.Log) (*PulsarProtocolRedeemApproved, error) {
	event := new(PulsarProtocolRedeemApproved)
	if err := _PulsarProtocol.contract.UnpackLog(event, "RedeemApproved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PulsarProtocolRedeemExecutedIterator is returned from FilterRedeemExecuted and is used to iterate over the raw logs and unpacked data for RedeemExecuted events raised by the PulsarProtocol contract.
type PulsarProtocolRedeemExecutedIterator struct {
	Event *PulsarProtocolRedeemExecuted // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PulsarProtocolRedeemExecutedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PulsarProtocolRedeemExecuted)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PulsarProtocolRedeemExecuted)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PulsarProtocolRedeemExecutedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PulsarProtocolRedeemExecutedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PulsarProtocolRedeemExecuted represents a RedeemExecuted event raised by the PulsarProtocol contract.
type PulsarProtocolRedeemExecuted struct {
	RequestId *big.Int
	Executor  common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterRedeemExecuted is a free log retrieval operation binding the contract event 0x363365c6b51a014916bb96cf844b21fdbe456e3f6621dbc1590819f7fd78c640.
//
// Solidity: event RedeemExecuted(uint256 indexed requestId, address indexed executor)
func (_PulsarProtocol *PulsarProtocolFilterer) FilterRedeemExecuted(opts *bind.FilterOpts, requestId []*big.Int, executor []common.Address) (*PulsarProtocolRedeemExecutedIterator, error) {

	var requestIdRule []interface{}
	for _, requestIdItem := range requestId {
		requestIdRule = append(requestIdRule, requestIdItem)
	}
	var executorRule []interface{}
	for _, executorItem := range executor {
		executorRule = append(executorRule, executorItem)
	}

	logs, sub, err := _PulsarProtocol.contract.FilterLogs(opts, "RedeemExecuted", requestIdRule, executorRule)
	if err != nil {
		return nil, err
	}
	return &PulsarProtocolRedeemExecutedIterator{contract: _PulsarProtocol.contract, event: "RedeemExecuted", logs: logs, sub: sub}, nil
}

// WatchRedeemExecuted is a free log subscription operation binding the contract event 0x363365c6b51a014916bb96cf844b21fdbe456e3f6621dbc1590819f7fd78c640.
//
// Solidity: event RedeemExecuted(uint256 indexed requestId, address indexed executor)
func (_PulsarProtocol *PulsarProtocolFilterer) WatchRedeemExecuted(opts *bind.WatchOpts, sink chan<- *PulsarProtocolRedeemExecuted, requestId []*big.Int, executor []common.Address) (event.Subscription, error) {

	var requestIdRule []interface{}
	for _, requestIdItem := range requestId {
		requestIdRule = append(requestIdRule, requestIdItem)
	}
	var executorRule []interface{}
	for _, executorItem := range executor {
		executorRule = append(executorRule, executorItem)
	}

	logs, sub, err := _PulsarProtocol.contract.WatchLogs(opts, "RedeemExecuted", requestIdRule, executorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PulsarProtocolRedeemExecuted)
				if err := _PulsarProtocol.contract.UnpackLog(event, "RedeemExecuted", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRedeemExecuted is a log parse operation binding the contract event 0x363365c6b51a014916bb96cf844b21fdbe456e3f6621dbc1590819f7fd78c640.
//
// Solidity: event RedeemExecuted(uint256 indexed requestId, address indexed executor)
func (_PulsarProtocol *PulsarProtocolFilterer) ParseRedeemExecuted(log types.Log) (*PulsarProtocolRedeemExecuted, error) {
	event := new(PulsarProtocolRedeemExecuted)
	if err := _PulsarProtocol.contract.UnpackLog(event, "RedeemExecuted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PulsarProtocolRedeemExpiredIterator is returned from FilterRedeemExpired and is used to iterate over the raw logs and unpacked data for RedeemExpired events raised by the PulsarProtocol contract.
type PulsarProtocolRedeemExpiredIterator struct {
	Event *PulsarProtocolRedeemExpired // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PulsarProtocolRedeemExpiredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PulsarProtocolRedeemExpired)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PulsarProtocolRedeemExpired)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PulsarProtocolRedeemExpiredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PulsarProtocolRedeemExpiredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PulsarProtocolRedeemExpired represents a RedeemExpired event raised by the PulsarProtocol contract.
type PulsarProtocolRedeemExpired struct {
	RequestId *big.Int
	Closer    common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterRedeemExpired is a free log retrieval operation binding the contract event 0xcc9ff5f0ebbaa1815362737068303b2f6f5f971859bee6ef324cd143c8015d27.
//
// Solidity: event RedeemExpired(uint256 indexed requestId, address indexed closer)
func (_PulsarProtocol *PulsarProtocolFilterer) FilterRedeemExpired(opts *bind.FilterOpts, requestId []*big.Int, closer []common.Address) (*PulsarProtocolRedeemExpiredIterator, error) {

	var requestIdRule []interface{}
	for _, requestIdItem := range requestId {
		requestIdRule = append(requestIdRule, requestIdItem)
	}
	var closerRule []interface{}
	for _, closerItem := range closer {
		closerRule = append(closerRule, closerItem)
	}

	logs, sub, err := _PulsarProtocol.contract.FilterLogs(opts, "RedeemExpired", requestIdRule, closerRule)
	if err != nil {
		return nil, err
	}
	return &PulsarProtocolRedeemExpiredIterator{contract: _PulsarProtocol.contract, event: "RedeemExpired", logs: logs, sub: sub}, nil
}

// WatchRedeemExpired is a free log subscription operation binding the contract event 0xcc9ff5f0ebbaa1815362737068303b2f6f5f971859bee6ef324cd143c8015d27.
//
// Solidity: event RedeemExpired(uint256 indexed requestId, address indexed closer)
func (_PulsarProtocol *PulsarProtocolFilterer) WatchRedeemExpired(opts *bind.WatchOpts, sink chan<- *PulsarProtocolRedeemExpired, requestId []*big.Int, closer []common.Address) (event.Subscription, error) {

	var requestIdRule []interface{}
	for _, requestIdItem := range requestId {
		requestIdRule = append(requestIdRule, requestIdItem)
	}
	var closerRule []interface{}
	for _, closerItem := range closer {
		closerRule = append(closerRule, closerItem)
	}

	logs, sub, err := _PulsarProtocol.contract.WatchLogs(opts, "RedeemExpired", requestIdRule, closerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PulsarProtocolRedeemExpired)
				if err := _PulsarProtocol.contract.UnpackLog(event, "RedeemExpired", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRedeemExpired is a log parse operation binding the contract event 0xcc9ff5f0ebbaa1815362737068303b2f6f5f971859bee6ef324cd143c8015d27.
//
// Solidity: event RedeemExpired(uint256 indexed requestId, address indexed closer)
func (_PulsarProtocol *PulsarProtocolFilterer) ParseRedeemExpired(log types.Log) (*PulsarProtocolRedeemExpired, error) {
	event := new(PulsarProtocolRedeemExpired)
	if err := _PulsarProtocol.contract.UnpackLog(event, "RedeemExpired", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PulsarProtocolRedeemFeeBasisPointsUpdatedIterator is returned from FilterRedeemFeeBasisPointsUpdated and is used to iterate over the raw logs and unpacked data for RedeemFeeBasisPointsUpdated events raised by the PulsarProtocol contract.
type PulsarProtocolRedeemFeeBasisPointsUpdatedIterator struct {
	Event *PulsarProtocolRedeemFeeBasisPointsUpdated // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PulsarProtocolRedeemFeeBasisPointsUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PulsarProtocolRedeemFeeBasisPointsUpdated)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PulsarProtocolRedeemFeeBasisPointsUpdated)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PulsarProtocolRedeemFeeBasisPointsUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PulsarProtocolRedeemFeeBasisPointsUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PulsarProtocolRedeemFeeBasisPointsUpdated represents a RedeemFeeBasisPointsUpdated event raised by the PulsarProtocol contract.
type PulsarProtocolRedeemFeeBasisPointsUpdated struct {
	FeeBasisPoints *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterRedeemFeeBasisPointsUpdated is a free log retrieval operation binding the contract event 0x369b45b38ae5885b9dc9b387f8aab2f6035cfa6e532a9a07d5b53bf648c3d115.
//
// Solidity: event RedeemFeeBasisPointsUpdated(uint256 feeBasisPoints)
func (_PulsarProtocol *PulsarProtocolFilterer) FilterRedeemFeeBasisPointsUpdated(opts *bind.FilterOpts) (*PulsarProtocolRedeemFeeBasisPointsUpdatedIterator, error) {

	logs, sub, err := _PulsarProtocol.contract.FilterLogs(opts, "RedeemFeeBasisPointsUpdated")
	if err != nil {
		return nil, err
	}
	return &PulsarProtocolRedeemFeeBasisPointsUpdatedIterator{contract: _PulsarProtocol.contract, event: "RedeemFeeBasisPointsUpdated", logs: logs, sub: sub}, nil
}

// WatchRedeemFeeBasisPointsUpdated is a free log subscription operation binding the contract event 0x369b45b38ae5885b9dc9b387f8aab2f6035cfa6e532a9a07d5b53bf648c3d115.
//
// Solidity: event RedeemFeeBasisPointsUpdated(uint256 feeBasisPoints)
func (_PulsarProtocol *PulsarProtocolFilterer) WatchRedeemFeeBasisPointsUpdated(opts *bind.WatchOpts, sink chan<- *PulsarProtocolRedeemFeeBasisPointsUpdated) (event.Subscription, error) {

	logs, sub, err := _PulsarProtocol.contract.WatchLogs(opts, "RedeemFeeBasisPointsUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PulsarProtocolRedeemFeeBasisPointsUpdated)
				if err := _PulsarProtocol.contract.UnpackLog(event, "RedeemFeeBasisPointsUpdated", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRedeemFeeBasisPointsUpdated is a log parse operation binding the contract event 0x369b45b38ae5885b9dc9b387f8aab2f6035cfa6e532a9a07d5b53bf648c3d115.
//
// Solidity: event RedeemFeeBasisPointsUpdated(uint256 feeBasisPoints)
func (_PulsarProtocol *PulsarProtocolFilterer) ParseRedeemFeeBasisPointsUpdated(log types.Log) (*PulsarProtocolRedeemFeeBasisPointsUpdated, error) {
	event := new(PulsarProtocolRedeemFeeBasisPointsUpdated)
	if err := _PulsarProtocol.contract.UnpackLog(event, "RedeemFeeBasisPointsUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PulsarProtocolRedeemRejectedIterator is returned from FilterRedeemRejected and is used to iterate over the raw logs and unpacked data for RedeemRejected events raised by the PulsarProtocol contract.
type PulsarProtocolRedeemRejectedIterator struct {
	Event *PulsarProtocolRedeemRejected // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PulsarProtocolRedeemRejectedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PulsarProtocolRedeemRejected)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PulsarProtocolRedeemRejected)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PulsarProtocolRedeemRejectedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PulsarProtocolRedeemRejectedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PulsarProtocolRedeemRejected represents a RedeemRejected event raised by the PulsarProtocol contract.
type PulsarProtocolRedeemRejected struct {
	RequestId *big.Int
	Executor  common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterRedeemRejected is a free log retrieval operation binding the contract event 0xa549549f59f5d611dabbef5c1ae3f767f27e70f70816ff76b8f2ef403efeab81.
//
// Solidity: event RedeemRejected(uint256 indexed requestId, address indexed executor)
func (_PulsarProtocol *PulsarProtocolFilterer) FilterRedeemRejected(opts *bind.FilterOpts, requestId []*big.Int, executor []common.Address) (*PulsarProtocolRedeemRejectedIterator, error) {

	var requestIdRule []interface{}
	for _, requestIdItem := range requestId {
		requestIdRule = append(requestIdRule, requestIdItem)
	}
	var executorRule []interface{}
	for _, executorItem := range executor {
		executorRule = append(executorRule, executorItem)
	}

	logs, sub, err := _PulsarProtocol.contract.FilterLogs(opts, "RedeemRejected", requestIdRule, executorRule)
	if err != nil {
		return nil, err
	}
	return &PulsarProtocolRedeemRejectedIterator{contract: _PulsarProtocol.contract, event: "RedeemRejected", logs: logs, sub: sub}, nil
}

// WatchRedeemRejected is a free log subscription operation binding the contract event 0xa549549f59f5d611dabbef5c1ae3f767f27e70f70816ff76b8f2ef403efeab81.
//
// Solidity: event RedeemRejected(uint256 indexed requestId, address indexed executor)
func (_PulsarProtocol *PulsarProtocolFilterer) WatchRedeemRejected(opts *bind.WatchOpts, sink chan<- *PulsarProtocolRedeemRejected, requestId []*big.Int, executor []common.Address) (event.Subscription, error) {

	var requestIdRule []interface{}
	for _, requestIdItem := range requestId {
		requestIdRule = append(requestIdRule, requestIdItem)
	}
	var executorRule []interface{}
	for _, executorItem := range executor {
		executorRule = append(executorRule, executorItem)
	}

	logs, sub, err := _PulsarProtocol.contract.WatchLogs(opts, "RedeemRejected", requestIdRule, executorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PulsarProtocolRedeemRejected)
				if err := _PulsarProtocol.contract.UnpackLog(event, "RedeemRejected", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRedeemRejected is a log parse operation binding the contract event 0xa549549f59f5d611dabbef5c1ae3f767f27e70f70816ff76b8f2ef403efeab81.
//
// Solidity: event RedeemRejected(uint256 indexed requestId, address indexed executor)
func (_PulsarProtocol *PulsarProtocolFilterer) ParseRedeemRejected(log types.Log) (*PulsarProtocolRedeemRejected, error) {
	event := new(PulsarProtocolRedeemRejected)
	if err := _PulsarProtocol.contract.UnpackLog(event, "RedeemRejected", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PulsarProtocolRedeemRejectionVotedIterator is returned from FilterRedeemRejectionVoted and is used to iterate over the raw logs and unpacked data for RedeemRejectionVoted events raised by the PulsarProtocol contract.
type PulsarProtocolRedeemRejectionVotedIterator struct {
	Event *PulsarProtocolRedeemRejectionVoted // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PulsarProtocolRedeemRejectionVotedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PulsarProtocolRedeemRejectionVoted)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PulsarProtocolRedeemRejectionVoted)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PulsarProtocolRedeemRejectionVotedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PulsarProtocolRedeemRejectionVotedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PulsarProtocolRedeemRejectionVoted represents a RedeemRejectionVoted event raised by the PulsarProtocol contract.
type PulsarProtocolRedeemRejectionVoted struct {
	RequestId   *big.Int
	Custodian   common.Address
	RejectCount uint8
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterRedeemRejectionVoted is a free log retrieval operation binding the contract event 0x58d58ddfdef9245aaf5f0922718236c837a38fa6e9f7bcd00fb570142930ca41.
//
// Solidity: event RedeemRejectionVoted(uint256 indexed requestId, address indexed custodian, uint8 rejectCount)
func (_PulsarProtocol *PulsarProtocolFilterer) FilterRedeemRejectionVoted(opts *bind.FilterOpts, requestId []*big.Int, custodian []common.Address) (*PulsarProtocolRedeemRejectionVotedIterator, error) {

	var requestIdRule []interface{}
	for _, requestIdItem := range requestId {
		requestIdRule = append(requestIdRule, requestIdItem)
	}
	var custodianRule []interface{}
	for _, custodianItem := range custodian {
		custodianRule = append(custodianRule, custodianItem)
	}

	logs, sub, err := _PulsarProtocol.contract.FilterLogs(opts, "RedeemRejectionVoted", requestIdRule, custodianRule)
	if err != nil {
		return nil, err
	}
	return &PulsarProtocolRedeemRejectionVotedIterator{contract: _PulsarProtocol.contract, event: "RedeemRejectionVoted", logs: logs, sub: sub}, nil
}

// WatchRedeemRejectionVoted is a free log subscription operation binding the contract event 0x58d58ddfdef9245aaf5f0922718236c837a38fa6e9f7bcd00fb570142930ca41.
//
// Solidity: event RedeemRejectionVoted(uint256 indexed requestId, address indexed custodian, uint8 rejectCount)
func (_PulsarProtocol *PulsarProtocolFilterer) WatchRedeemRejectionVoted(opts *bind.WatchOpts, sink chan<- *PulsarProtocolRedeemRejectionVoted, requestId []*big.Int, custodian []common.Address) (event.Subscription, error) {

	var requestIdRule []interface{}
	for _, requestIdItem := range requestId {
		requestIdRule = append(requestIdRule, requestIdItem)
	}
	var custodianRule []interface{}
	for _, custodianItem := range custodian {
		custodianRule = append(custodianRule, custodianItem)
	}

	logs, sub, err := _PulsarProtocol.contract.WatchLogs(opts, "RedeemRejectionVoted", requestIdRule, custodianRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PulsarProtocolRedeemRejectionVoted)
				if err := _PulsarProtocol.contract.UnpackLog(event, "RedeemRejectionVoted", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRedeemRejectionVoted is a log parse operation binding the contract event 0x58d58ddfdef9245aaf5f0922718236c837a38fa6e9f7bcd00fb570142930ca41.
//
// Solidity: event RedeemRejectionVoted(uint256 indexed requestId, address indexed custodian, uint8 rejectCount)
func (_PulsarProtocol *PulsarProtocolFilterer) ParseRedeemRejectionVoted(log types.Log) (*PulsarProtocolRedeemRejectionVoted, error) {
	event := new(PulsarProtocolRedeemRejectionVoted)
	if err := _PulsarProtocol.contract.UnpackLog(event, "RedeemRejectionVoted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PulsarProtocolRedeemRequestedIterator is returned from FilterRedeemRequested and is used to iterate over the raw logs and unpacked data for RedeemRequested events raised by the PulsarProtocol contract.
type PulsarProtocolRedeemRequestedIterator struct {
	Event *PulsarProtocolRedeemRequested // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PulsarProtocolRedeemRequestedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PulsarProtocolRedeemRequested)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PulsarProtocolRedeemRequested)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PulsarProtocolRedeemRequestedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PulsarProtocolRedeemRequestedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PulsarProtocolRedeemRequested represents a RedeemRequested event raised by the PulsarProtocol contract.
type PulsarProtocolRedeemRequested struct {
	RequestId   *big.Int
	User        common.Address
	Ticker      string
	TokenAmount *big.Int
	FeeIdrx     *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterRedeemRequested is a free log retrieval operation binding the contract event 0x0db1e0e76f8ffffdebc1942af0903e465ec413e476c756d8db8dde6d65b38189.
//
// Solidity: event RedeemRequested(uint256 indexed requestId, address indexed user, string ticker, uint256 tokenAmount, uint256 feeIdrx)
func (_PulsarProtocol *PulsarProtocolFilterer) FilterRedeemRequested(opts *bind.FilterOpts, requestId []*big.Int, user []common.Address) (*PulsarProtocolRedeemRequestedIterator, error) {

	var requestIdRule []interface{}
	for _, requestIdItem := range requestId {
		requestIdRule = append(requestIdRule, requestIdItem)
	}
	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _PulsarProtocol.contract.FilterLogs(opts, "RedeemRequested", requestIdRule, userRule)
	if err != nil {
		return nil, err
	}
	return &PulsarProtocolRedeemRequestedIterator{contract: _PulsarProtocol.contract, event: "RedeemRequested", logs: logs, sub: sub}, nil
}

// WatchRedeemRequested is a free log subscription operation binding the contract event 0x0db1e0e76f8ffffdebc1942af0903e465ec413e476c756d8db8dde6d65b38189.
//
// Solidity: event RedeemRequested(uint256 indexed requestId, address indexed user, string ticker, uint256 tokenAmount, uint256 feeIdrx)
func (_PulsarProtocol *PulsarProtocolFilterer) WatchRedeemRequested(opts *bind.WatchOpts, sink chan<- *PulsarProtocolRedeemRequested, requestId []*big.Int, user []common.Address) (event.Subscription, error) {

	var requestIdRule []interface{}
	for _, requestIdItem := range requestId {
		requestIdRule = append(requestIdRule, requestIdItem)
	}
	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _PulsarProtocol.contract.WatchLogs(opts, "RedeemRequested", requestIdRule, userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PulsarProtocolRedeemRequested)
				if err := _PulsarProtocol.contract.UnpackLog(event, "RedeemRequested", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRedeemRequested is a log parse operation binding the contract event 0x0db1e0e76f8ffffdebc1942af0903e465ec413e476c756d8db8dde6d65b38189.
//
// Solidity: event RedeemRequested(uint256 indexed requestId, address indexed user, string ticker, uint256 tokenAmount, uint256 feeIdrx)
func (_PulsarProtocol *PulsarProtocolFilterer) ParseRedeemRequested(log types.Log) (*PulsarProtocolRedeemRequested, error) {
	event := new(PulsarProtocolRedeemRequested)
	if err := _PulsarProtocol.contract.UnpackLog(event, "RedeemRequested", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PulsarProtocolRoleAdminChangedIterator is returned from FilterRoleAdminChanged and is used to iterate over the raw logs and unpacked data for RoleAdminChanged events raised by the PulsarProtocol contract.
type PulsarProtocolRoleAdminChangedIterator struct {
	Event *PulsarProtocolRoleAdminChanged // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PulsarProtocolRoleAdminChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PulsarProtocolRoleAdminChanged)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PulsarProtocolRoleAdminChanged)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PulsarProtocolRoleAdminChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PulsarProtocolRoleAdminChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PulsarProtocolRoleAdminChanged represents a RoleAdminChanged event raised by the PulsarProtocol contract.
type PulsarProtocolRoleAdminChanged struct {
	Role              [32]byte
	PreviousAdminRole [32]byte
	NewAdminRole      [32]byte
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterRoleAdminChanged is a free log retrieval operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_PulsarProtocol *PulsarProtocolFilterer) FilterRoleAdminChanged(opts *bind.FilterOpts, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (*PulsarProtocolRoleAdminChangedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var previousAdminRoleRule []interface{}
	for _, previousAdminRoleItem := range previousAdminRole {
		previousAdminRoleRule = append(previousAdminRoleRule, previousAdminRoleItem)
	}
	var newAdminRoleRule []interface{}
	for _, newAdminRoleItem := range newAdminRole {
		newAdminRoleRule = append(newAdminRoleRule, newAdminRoleItem)
	}

	logs, sub, err := _PulsarProtocol.contract.FilterLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return &PulsarProtocolRoleAdminChangedIterator{contract: _PulsarProtocol.contract, event: "RoleAdminChanged", logs: logs, sub: sub}, nil
}

// WatchRoleAdminChanged is a free log subscription operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_PulsarProtocol *PulsarProtocolFilterer) WatchRoleAdminChanged(opts *bind.WatchOpts, sink chan<- *PulsarProtocolRoleAdminChanged, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var previousAdminRoleRule []interface{}
	for _, previousAdminRoleItem := range previousAdminRole {
		previousAdminRoleRule = append(previousAdminRoleRule, previousAdminRoleItem)
	}
	var newAdminRoleRule []interface{}
	for _, newAdminRoleItem := range newAdminRole {
		newAdminRoleRule = append(newAdminRoleRule, newAdminRoleItem)
	}

	logs, sub, err := _PulsarProtocol.contract.WatchLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PulsarProtocolRoleAdminChanged)
				if err := _PulsarProtocol.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRoleAdminChanged is a log parse operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_PulsarProtocol *PulsarProtocolFilterer) ParseRoleAdminChanged(log types.Log) (*PulsarProtocolRoleAdminChanged, error) {
	event := new(PulsarProtocolRoleAdminChanged)
	if err := _PulsarProtocol.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PulsarProtocolRoleGrantedIterator is returned from FilterRoleGranted and is used to iterate over the raw logs and unpacked data for RoleGranted events raised by the PulsarProtocol contract.
type PulsarProtocolRoleGrantedIterator struct {
	Event *PulsarProtocolRoleGranted // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PulsarProtocolRoleGrantedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PulsarProtocolRoleGranted)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PulsarProtocolRoleGranted)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PulsarProtocolRoleGrantedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PulsarProtocolRoleGrantedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PulsarProtocolRoleGranted represents a RoleGranted event raised by the PulsarProtocol contract.
type PulsarProtocolRoleGranted struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleGranted is a free log retrieval operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_PulsarProtocol *PulsarProtocolFilterer) FilterRoleGranted(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*PulsarProtocolRoleGrantedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _PulsarProtocol.contract.FilterLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &PulsarProtocolRoleGrantedIterator{contract: _PulsarProtocol.contract, event: "RoleGranted", logs: logs, sub: sub}, nil
}

// WatchRoleGranted is a free log subscription operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_PulsarProtocol *PulsarProtocolFilterer) WatchRoleGranted(opts *bind.WatchOpts, sink chan<- *PulsarProtocolRoleGranted, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _PulsarProtocol.contract.WatchLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PulsarProtocolRoleGranted)
				if err := _PulsarProtocol.contract.UnpackLog(event, "RoleGranted", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRoleGranted is a log parse operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_PulsarProtocol *PulsarProtocolFilterer) ParseRoleGranted(log types.Log) (*PulsarProtocolRoleGranted, error) {
	event := new(PulsarProtocolRoleGranted)
	if err := _PulsarProtocol.contract.UnpackLog(event, "RoleGranted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PulsarProtocolRoleRevokedIterator is returned from FilterRoleRevoked and is used to iterate over the raw logs and unpacked data for RoleRevoked events raised by the PulsarProtocol contract.
type PulsarProtocolRoleRevokedIterator struct {
	Event *PulsarProtocolRoleRevoked // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PulsarProtocolRoleRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PulsarProtocolRoleRevoked)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PulsarProtocolRoleRevoked)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PulsarProtocolRoleRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PulsarProtocolRoleRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PulsarProtocolRoleRevoked represents a RoleRevoked event raised by the PulsarProtocol contract.
type PulsarProtocolRoleRevoked struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleRevoked is a free log retrieval operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_PulsarProtocol *PulsarProtocolFilterer) FilterRoleRevoked(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*PulsarProtocolRoleRevokedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _PulsarProtocol.contract.FilterLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &PulsarProtocolRoleRevokedIterator{contract: _PulsarProtocol.contract, event: "RoleRevoked", logs: logs, sub: sub}, nil
}

// WatchRoleRevoked is a free log subscription operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_PulsarProtocol *PulsarProtocolFilterer) WatchRoleRevoked(opts *bind.WatchOpts, sink chan<- *PulsarProtocolRoleRevoked, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _PulsarProtocol.contract.WatchLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PulsarProtocolRoleRevoked)
				if err := _PulsarProtocol.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRoleRevoked is a log parse operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_PulsarProtocol *PulsarProtocolFilterer) ParseRoleRevoked(log types.Log) (*PulsarProtocolRoleRevoked, error) {
	event := new(PulsarProtocolRoleRevoked)
	if err := _PulsarProtocol.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PulsarProtocolStockDeployedIterator is returned from FilterStockDeployed and is used to iterate over the raw logs and unpacked data for StockDeployed events raised by the PulsarProtocol contract.
type PulsarProtocolStockDeployedIterator struct {
	Event *PulsarProtocolStockDeployed // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PulsarProtocolStockDeployedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PulsarProtocolStockDeployed)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PulsarProtocolStockDeployed)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PulsarProtocolStockDeployedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PulsarProtocolStockDeployedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PulsarProtocolStockDeployed represents a StockDeployed event raised by the PulsarProtocol contract.
type PulsarProtocolStockDeployed struct {
	Ticker          common.Hash
	ContractAddress common.Address
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterStockDeployed is a free log retrieval operation binding the contract event 0x0e4d3b3eb3399551880740950069250571cdf165847efc56a1be56d6d4581ab1.
//
// Solidity: event StockDeployed(string indexed ticker, address contractAddress)
func (_PulsarProtocol *PulsarProtocolFilterer) FilterStockDeployed(opts *bind.FilterOpts, ticker []string) (*PulsarProtocolStockDeployedIterator, error) {

	var tickerRule []interface{}
	for _, tickerItem := range ticker {
		tickerRule = append(tickerRule, tickerItem)
	}

	logs, sub, err := _PulsarProtocol.contract.FilterLogs(opts, "StockDeployed", tickerRule)
	if err != nil {
		return nil, err
	}
	return &PulsarProtocolStockDeployedIterator{contract: _PulsarProtocol.contract, event: "StockDeployed", logs: logs, sub: sub}, nil
}

// WatchStockDeployed is a free log subscription operation binding the contract event 0x0e4d3b3eb3399551880740950069250571cdf165847efc56a1be56d6d4581ab1.
//
// Solidity: event StockDeployed(string indexed ticker, address contractAddress)
func (_PulsarProtocol *PulsarProtocolFilterer) WatchStockDeployed(opts *bind.WatchOpts, sink chan<- *PulsarProtocolStockDeployed, ticker []string) (event.Subscription, error) {

	var tickerRule []interface{}
	for _, tickerItem := range ticker {
		tickerRule = append(tickerRule, tickerItem)
	}

	logs, sub, err := _PulsarProtocol.contract.WatchLogs(opts, "StockDeployed", tickerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PulsarProtocolStockDeployed)
				if err := _PulsarProtocol.contract.UnpackLog(event, "StockDeployed", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseStockDeployed is a log parse operation binding the contract event 0x0e4d3b3eb3399551880740950069250571cdf165847efc56a1be56d6d4581ab1.
//
// Solidity: event StockDeployed(string indexed ticker, address contractAddress)
func (_PulsarProtocol *PulsarProtocolFilterer) ParseStockDeployed(log types.Log) (*PulsarProtocolStockDeployed, error) {
	event := new(PulsarProtocolStockDeployed)
	if err := _PulsarProtocol.contract.UnpackLog(event, "StockDeployed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PulsarProtocolSwappedIterator is returned from FilterSwapped and is used to iterate over the raw logs and unpacked data for Swapped events raised by the PulsarProtocol contract.
type PulsarProtocolSwappedIterator struct {
	Event *PulsarProtocolSwapped // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PulsarProtocolSwappedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PulsarProtocolSwapped)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PulsarProtocolSwapped)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PulsarProtocolSwappedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PulsarProtocolSwappedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PulsarProtocolSwapped represents a Swapped event raised by the PulsarProtocol contract.
type PulsarProtocolSwapped struct {
	Ticker    common.Hash
	User      common.Address
	BuyStock  bool
	AmountIn  *big.Int
	AmountOut *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterSwapped is a free log retrieval operation binding the contract event 0x56ee9d05506e9d6e1deb6ac911a58b7dadf81680590ea878f270034e24424c62.
//
// Solidity: event Swapped(string indexed ticker, address indexed user, bool buyStock, uint256 amountIn, uint256 amountOut)
func (_PulsarProtocol *PulsarProtocolFilterer) FilterSwapped(opts *bind.FilterOpts, ticker []string, user []common.Address) (*PulsarProtocolSwappedIterator, error) {

	var tickerRule []interface{}
	for _, tickerItem := range ticker {
		tickerRule = append(tickerRule, tickerItem)
	}
	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _PulsarProtocol.contract.FilterLogs(opts, "Swapped", tickerRule, userRule)
	if err != nil {
		return nil, err
	}
	return &PulsarProtocolSwappedIterator{contract: _PulsarProtocol.contract, event: "Swapped", logs: logs, sub: sub}, nil
}

// WatchSwapped is a free log subscription operation binding the contract event 0x56ee9d05506e9d6e1deb6ac911a58b7dadf81680590ea878f270034e24424c62.
//
// Solidity: event Swapped(string indexed ticker, address indexed user, bool buyStock, uint256 amountIn, uint256 amountOut)
func (_PulsarProtocol *PulsarProtocolFilterer) WatchSwapped(opts *bind.WatchOpts, sink chan<- *PulsarProtocolSwapped, ticker []string, user []common.Address) (event.Subscription, error) {

	var tickerRule []interface{}
	for _, tickerItem := range ticker {
		tickerRule = append(tickerRule, tickerItem)
	}
	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _PulsarProtocol.contract.WatchLogs(opts, "Swapped", tickerRule, userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PulsarProtocolSwapped)
				if err := _PulsarProtocol.contract.UnpackLog(event, "Swapped", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseSwapped is a log parse operation binding the contract event 0x56ee9d05506e9d6e1deb6ac911a58b7dadf81680590ea878f270034e24424c62.
//
// Solidity: event Swapped(string indexed ticker, address indexed user, bool buyStock, uint256 amountIn, uint256 amountOut)
func (_PulsarProtocol *PulsarProtocolFilterer) ParseSwapped(log types.Log) (*PulsarProtocolSwapped, error) {
	event := new(PulsarProtocolSwapped)
	if err := _PulsarProtocol.contract.UnpackLog(event, "Swapped", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PulsarProtocolTokensMintedIterator is returned from FilterTokensMinted and is used to iterate over the raw logs and unpacked data for TokensMinted events raised by the PulsarProtocol contract.
type PulsarProtocolTokensMintedIterator struct {
	Event *PulsarProtocolTokensMinted // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PulsarProtocolTokensMintedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PulsarProtocolTokensMinted)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PulsarProtocolTokensMinted)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PulsarProtocolTokensMintedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PulsarProtocolTokensMintedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PulsarProtocolTokensMinted represents a TokensMinted event raised by the PulsarProtocol contract.
type PulsarProtocolTokensMinted struct {
	Ticker          common.Hash
	To              common.Address
	Amount          *big.Int
	AttestationHash [32]byte
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterTokensMinted is a free log retrieval operation binding the contract event 0xca00e7956c32876d4adf15e24cc6170a313a81e2e087ec18211b71aacbe3d0b4.
//
// Solidity: event TokensMinted(string indexed ticker, address indexed to, uint256 amount, bytes32 attestationHash)
func (_PulsarProtocol *PulsarProtocolFilterer) FilterTokensMinted(opts *bind.FilterOpts, ticker []string, to []common.Address) (*PulsarProtocolTokensMintedIterator, error) {

	var tickerRule []interface{}
	for _, tickerItem := range ticker {
		tickerRule = append(tickerRule, tickerItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _PulsarProtocol.contract.FilterLogs(opts, "TokensMinted", tickerRule, toRule)
	if err != nil {
		return nil, err
	}
	return &PulsarProtocolTokensMintedIterator{contract: _PulsarProtocol.contract, event: "TokensMinted", logs: logs, sub: sub}, nil
}

// WatchTokensMinted is a free log subscription operation binding the contract event 0xca00e7956c32876d4adf15e24cc6170a313a81e2e087ec18211b71aacbe3d0b4.
//
// Solidity: event TokensMinted(string indexed ticker, address indexed to, uint256 amount, bytes32 attestationHash)
func (_PulsarProtocol *PulsarProtocolFilterer) WatchTokensMinted(opts *bind.WatchOpts, sink chan<- *PulsarProtocolTokensMinted, ticker []string, to []common.Address) (event.Subscription, error) {

	var tickerRule []interface{}
	for _, tickerItem := range ticker {
		tickerRule = append(tickerRule, tickerItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _PulsarProtocol.contract.WatchLogs(opts, "TokensMinted", tickerRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PulsarProtocolTokensMinted)
				if err := _PulsarProtocol.contract.UnpackLog(event, "TokensMinted", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseTokensMinted is a log parse operation binding the contract event 0xca00e7956c32876d4adf15e24cc6170a313a81e2e087ec18211b71aacbe3d0b4.
//
// Solidity: event TokensMinted(string indexed ticker, address indexed to, uint256 amount, bytes32 attestationHash)
func (_PulsarProtocol *PulsarProtocolFilterer) ParseTokensMinted(log types.Log) (*PulsarProtocolTokensMinted, error) {
	event := new(PulsarProtocolTokensMinted)
	if err := _PulsarProtocol.contract.UnpackLog(event, "TokensMinted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PulsarProtocolTokensRedeemedIterator is returned from FilterTokensRedeemed and is used to iterate over the raw logs and unpacked data for TokensRedeemed events raised by the PulsarProtocol contract.
type PulsarProtocolTokensRedeemedIterator struct {
	Event *PulsarProtocolTokensRedeemed // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PulsarProtocolTokensRedeemedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PulsarProtocolTokensRedeemed)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PulsarProtocolTokensRedeemed)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PulsarProtocolTokensRedeemedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PulsarProtocolTokensRedeemedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PulsarProtocolTokensRedeemed represents a TokensRedeemed event raised by the PulsarProtocol contract.
type PulsarProtocolTokensRedeemed struct {
	Ticker common.Hash
	From   common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterTokensRedeemed is a free log retrieval operation binding the contract event 0x45d75d7e8473569622c0d3e74bac7af7345fb762161bf7c6d5649c4430328dde.
//
// Solidity: event TokensRedeemed(string indexed ticker, address indexed from, uint256 amount)
func (_PulsarProtocol *PulsarProtocolFilterer) FilterTokensRedeemed(opts *bind.FilterOpts, ticker []string, from []common.Address) (*PulsarProtocolTokensRedeemedIterator, error) {

	var tickerRule []interface{}
	for _, tickerItem := range ticker {
		tickerRule = append(tickerRule, tickerItem)
	}
	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}

	logs, sub, err := _PulsarProtocol.contract.FilterLogs(opts, "TokensRedeemed", tickerRule, fromRule)
	if err != nil {
		return nil, err
	}
	return &PulsarProtocolTokensRedeemedIterator{contract: _PulsarProtocol.contract, event: "TokensRedeemed", logs: logs, sub: sub}, nil
}

// WatchTokensRedeemed is a free log subscription operation binding the contract event 0x45d75d7e8473569622c0d3e74bac7af7345fb762161bf7c6d5649c4430328dde.
//
// Solidity: event TokensRedeemed(string indexed ticker, address indexed from, uint256 amount)
func (_PulsarProtocol *PulsarProtocolFilterer) WatchTokensRedeemed(opts *bind.WatchOpts, sink chan<- *PulsarProtocolTokensRedeemed, ticker []string, from []common.Address) (event.Subscription, error) {

	var tickerRule []interface{}
	for _, tickerItem := range ticker {
		tickerRule = append(tickerRule, tickerItem)
	}
	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}

	logs, sub, err := _PulsarProtocol.contract.WatchLogs(opts, "TokensRedeemed", tickerRule, fromRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PulsarProtocolTokensRedeemed)
				if err := _PulsarProtocol.contract.UnpackLog(event, "TokensRedeemed", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseTokensRedeemed is a log parse operation binding the contract event 0x45d75d7e8473569622c0d3e74bac7af7345fb762161bf7c6d5649c4430328dde.
//
// Solidity: event TokensRedeemed(string indexed ticker, address indexed from, uint256 amount)
func (_PulsarProtocol *PulsarProtocolFilterer) ParseTokensRedeemed(log types.Log) (*PulsarProtocolTokensRedeemed, error) {
	event := new(PulsarProtocolTokensRedeemed)
	if err := _PulsarProtocol.contract.UnpackLog(event, "TokensRedeemed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PulsarProtocolTradeFeeBasisPointsUpdatedIterator is returned from FilterTradeFeeBasisPointsUpdated and is used to iterate over the raw logs and unpacked data for TradeFeeBasisPointsUpdated events raised by the PulsarProtocol contract.
type PulsarProtocolTradeFeeBasisPointsUpdatedIterator struct {
	Event *PulsarProtocolTradeFeeBasisPointsUpdated // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PulsarProtocolTradeFeeBasisPointsUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PulsarProtocolTradeFeeBasisPointsUpdated)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PulsarProtocolTradeFeeBasisPointsUpdated)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PulsarProtocolTradeFeeBasisPointsUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PulsarProtocolTradeFeeBasisPointsUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PulsarProtocolTradeFeeBasisPointsUpdated represents a TradeFeeBasisPointsUpdated event raised by the PulsarProtocol contract.
type PulsarProtocolTradeFeeBasisPointsUpdated struct {
	FeeBasisPoints *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterTradeFeeBasisPointsUpdated is a free log retrieval operation binding the contract event 0x5ededcf51150a0500441a3a5b1cf305d673e673fb7c4d42c5a377b1b817e5f83.
//
// Solidity: event TradeFeeBasisPointsUpdated(uint256 feeBasisPoints)
func (_PulsarProtocol *PulsarProtocolFilterer) FilterTradeFeeBasisPointsUpdated(opts *bind.FilterOpts) (*PulsarProtocolTradeFeeBasisPointsUpdatedIterator, error) {

	logs, sub, err := _PulsarProtocol.contract.FilterLogs(opts, "TradeFeeBasisPointsUpdated")
	if err != nil {
		return nil, err
	}
	return &PulsarProtocolTradeFeeBasisPointsUpdatedIterator{contract: _PulsarProtocol.contract, event: "TradeFeeBasisPointsUpdated", logs: logs, sub: sub}, nil
}

// WatchTradeFeeBasisPointsUpdated is a free log subscription operation binding the contract event 0x5ededcf51150a0500441a3a5b1cf305d673e673fb7c4d42c5a377b1b817e5f83.
//
// Solidity: event TradeFeeBasisPointsUpdated(uint256 feeBasisPoints)
func (_PulsarProtocol *PulsarProtocolFilterer) WatchTradeFeeBasisPointsUpdated(opts *bind.WatchOpts, sink chan<- *PulsarProtocolTradeFeeBasisPointsUpdated) (event.Subscription, error) {

	logs, sub, err := _PulsarProtocol.contract.WatchLogs(opts, "TradeFeeBasisPointsUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PulsarProtocolTradeFeeBasisPointsUpdated)
				if err := _PulsarProtocol.contract.UnpackLog(event, "TradeFeeBasisPointsUpdated", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseTradeFeeBasisPointsUpdated is a log parse operation binding the contract event 0x5ededcf51150a0500441a3a5b1cf305d673e673fb7c4d42c5a377b1b817e5f83.
//
// Solidity: event TradeFeeBasisPointsUpdated(uint256 feeBasisPoints)
func (_PulsarProtocol *PulsarProtocolFilterer) ParseTradeFeeBasisPointsUpdated(log types.Log) (*PulsarProtocolTradeFeeBasisPointsUpdated, error) {
	event := new(PulsarProtocolTradeFeeBasisPointsUpdated)
	if err := _PulsarProtocol.contract.UnpackLog(event, "TradeFeeBasisPointsUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PulsarProtocolTreasuryUpdatedIterator is returned from FilterTreasuryUpdated and is used to iterate over the raw logs and unpacked data for TreasuryUpdated events raised by the PulsarProtocol contract.
type PulsarProtocolTreasuryUpdatedIterator struct {
	Event *PulsarProtocolTreasuryUpdated // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PulsarProtocolTreasuryUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PulsarProtocolTreasuryUpdated)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PulsarProtocolTreasuryUpdated)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PulsarProtocolTreasuryUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PulsarProtocolTreasuryUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PulsarProtocolTreasuryUpdated represents a TreasuryUpdated event raised by the PulsarProtocol contract.
type PulsarProtocolTreasuryUpdated struct {
	Treasury common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterTreasuryUpdated is a free log retrieval operation binding the contract event 0x7dae230f18360d76a040c81f050aa14eb9d6dc7901b20fc5d855e2a20fe814d1.
//
// Solidity: event TreasuryUpdated(address indexed treasury)
func (_PulsarProtocol *PulsarProtocolFilterer) FilterTreasuryUpdated(opts *bind.FilterOpts, treasury []common.Address) (*PulsarProtocolTreasuryUpdatedIterator, error) {

	var treasuryRule []interface{}
	for _, treasuryItem := range treasury {
		treasuryRule = append(treasuryRule, treasuryItem)
	}

	logs, sub, err := _PulsarProtocol.contract.FilterLogs(opts, "TreasuryUpdated", treasuryRule)
	if err != nil {
		return nil, err
	}
	return &PulsarProtocolTreasuryUpdatedIterator{contract: _PulsarProtocol.contract, event: "TreasuryUpdated", logs: logs, sub: sub}, nil
}

// WatchTreasuryUpdated is a free log subscription operation binding the contract event 0x7dae230f18360d76a040c81f050aa14eb9d6dc7901b20fc5d855e2a20fe814d1.
//
// Solidity: event TreasuryUpdated(address indexed treasury)
func (_PulsarProtocol *PulsarProtocolFilterer) WatchTreasuryUpdated(opts *bind.WatchOpts, sink chan<- *PulsarProtocolTreasuryUpdated, treasury []common.Address) (event.Subscription, error) {

	var treasuryRule []interface{}
	for _, treasuryItem := range treasury {
		treasuryRule = append(treasuryRule, treasuryItem)
	}

	logs, sub, err := _PulsarProtocol.contract.WatchLogs(opts, "TreasuryUpdated", treasuryRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PulsarProtocolTreasuryUpdated)
				if err := _PulsarProtocol.contract.UnpackLog(event, "TreasuryUpdated", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseTreasuryUpdated is a log parse operation binding the contract event 0x7dae230f18360d76a040c81f050aa14eb9d6dc7901b20fc5d855e2a20fe814d1.
//
// Solidity: event TreasuryUpdated(address indexed treasury)
func (_PulsarProtocol *PulsarProtocolFilterer) ParseTreasuryUpdated(log types.Log) (*PulsarProtocolTreasuryUpdated, error) {
	event := new(PulsarProtocolTreasuryUpdated)
	if err := _PulsarProtocol.contract.UnpackLog(event, "TreasuryUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PulsarProtocolUnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the PulsarProtocol contract.
type PulsarProtocolUnpausedIterator struct {
	Event *PulsarProtocolUnpaused // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PulsarProtocolUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PulsarProtocolUnpaused)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PulsarProtocolUnpaused)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PulsarProtocolUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PulsarProtocolUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PulsarProtocolUnpaused represents a Unpaused event raised by the PulsarProtocol contract.
type PulsarProtocolUnpaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_PulsarProtocol *PulsarProtocolFilterer) FilterUnpaused(opts *bind.FilterOpts) (*PulsarProtocolUnpausedIterator, error) {

	logs, sub, err := _PulsarProtocol.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &PulsarProtocolUnpausedIterator{contract: _PulsarProtocol.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_PulsarProtocol *PulsarProtocolFilterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *PulsarProtocolUnpaused) (event.Subscription, error) {

	logs, sub, err := _PulsarProtocol.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PulsarProtocolUnpaused)
				if err := _PulsarProtocol.contract.UnpackLog(event, "Unpaused", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseUnpaused is a log parse operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_PulsarProtocol *PulsarProtocolFilterer) ParseUnpaused(log types.Log) (*PulsarProtocolUnpaused, error) {
	event := new(PulsarProtocolUnpaused)
	if err := _PulsarProtocol.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PulsarProtocolUpgradedIterator is returned from FilterUpgraded and is used to iterate over the raw logs and unpacked data for Upgraded events raised by the PulsarProtocol contract.
type PulsarProtocolUpgradedIterator struct {
	Event *PulsarProtocolUpgraded // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PulsarProtocolUpgradedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PulsarProtocolUpgraded)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PulsarProtocolUpgraded)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PulsarProtocolUpgradedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PulsarProtocolUpgradedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PulsarProtocolUpgraded represents a Upgraded event raised by the PulsarProtocol contract.
type PulsarProtocolUpgraded struct {
	Implementation common.Address
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterUpgraded is a free log retrieval operation binding the contract event 0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b.
//
// Solidity: event Upgraded(address indexed implementation)
func (_PulsarProtocol *PulsarProtocolFilterer) FilterUpgraded(opts *bind.FilterOpts, implementation []common.Address) (*PulsarProtocolUpgradedIterator, error) {

	var implementationRule []interface{}
	for _, implementationItem := range implementation {
		implementationRule = append(implementationRule, implementationItem)
	}

	logs, sub, err := _PulsarProtocol.contract.FilterLogs(opts, "Upgraded", implementationRule)
	if err != nil {
		return nil, err
	}
	return &PulsarProtocolUpgradedIterator{contract: _PulsarProtocol.contract, event: "Upgraded", logs: logs, sub: sub}, nil
}

// WatchUpgraded is a free log subscription operation binding the contract event 0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b.
//
// Solidity: event Upgraded(address indexed implementation)
func (_PulsarProtocol *PulsarProtocolFilterer) WatchUpgraded(opts *bind.WatchOpts, sink chan<- *PulsarProtocolUpgraded, implementation []common.Address) (event.Subscription, error) {

	var implementationRule []interface{}
	for _, implementationItem := range implementation {
		implementationRule = append(implementationRule, implementationItem)
	}

	logs, sub, err := _PulsarProtocol.contract.WatchLogs(opts, "Upgraded", implementationRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PulsarProtocolUpgraded)
				if err := _PulsarProtocol.contract.UnpackLog(event, "Upgraded", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseUpgraded is a log parse operation binding the contract event 0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b.
//
// Solidity: event Upgraded(address indexed implementation)
func (_PulsarProtocol *PulsarProtocolFilterer) ParseUpgraded(log types.Log) (*PulsarProtocolUpgraded, error) {
	event := new(PulsarProtocolUpgraded)
	if err := _PulsarProtocol.contract.UnpackLog(event, "Upgraded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
