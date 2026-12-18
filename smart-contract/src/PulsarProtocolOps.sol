// SPDX-License-Identifier: MIT
pragma solidity ^0.8.26;

import {IERC20} from "@openzeppelin/contracts/token/ERC20/IERC20.sol";
import {SafeERC20} from "@openzeppelin/contracts/token/ERC20/utils/SafeERC20.sol";
import {PulsarStock} from "./PulsarStock.sol";
import {PulsarProtocolStorage} from "./PulsarProtocolStorage.sol";
import {IPulsarSwapHookControl} from "./PulsarProtocol.sol";
import {TickMath} from "@uniswap/v4-core/src/libraries/TickMath.sol";

contract PulsarProtocolOps is PulsarProtocolStorage {
    using SafeERC20 for IERC20;

    error NotUpgradeable();

    function approveMint(uint256 proposalId) external onlyRole(CUSTODIAN_ROLE) {
        MintProposal storage proposal = _requireLiveProposal(proposalId);
        _requireNotVotedOnMint(proposalId);

        hasApprovedMint[proposalId][msg.sender] = true;
        proposal.approvalCount++;
        _addToRoster(msg.sender);

        emit MintApproved(proposalId, msg.sender, proposal.approvalCount);
    }

    function rejectMint(uint256 proposalId) external onlyRole(CUSTODIAN_ROLE) {
        MintProposal storage proposal = _requireLiveProposal(proposalId);
        _requireNotVotedOnMint(proposalId);

        hasRejectedMint[proposalId][msg.sender] = true;
        proposal.rejectCount++;
        _addToRoster(msg.sender);

        emit MintRejectionVoted(proposalId, msg.sender, proposal.rejectCount);
    }

    function executeRejectMint(uint256 proposalId) external onlyRole(CUSTODIAN_ROLE) {
        MintProposal storage proposal = _requireOpenProposal(proposalId);
        uint8 rejects = _tallyAndReward(hasRejectedMint, proposalId);
        if (rejects < THRESHOLD) revert ThresholdNotMet(proposalId, rejects, THRESHOLD);

        proposal.rejected = true;
        hasPendingRequest[proposal.ticker] = false;

        emit MintRejected(proposalId, msg.sender);
    }

    function closeExpiredMint(uint256 proposalId) external onlyRole(CUSTODIAN_ROLE) {
        MintProposal storage proposal = _requireOpenProposal(proposalId);
        if (block.timestamp <= proposal.createdAt + MINT_PROPOSAL_LIFETIME) revert ProposalNotExpired(proposalId);

        proposal.rejected = true;
        hasPendingRequest[proposal.ticker] = false;

        emit MintExpired(proposalId, msg.sender);
    }

    function requestRedeem(string calldata ticker, uint256 tokenAmount, uint256 maximumFeeIdrx) external {
        if (!kycApproved[msg.sender]) revert KYCRequired(msg.sender);
        address stockAddress = stocks[ticker];
        if (stockAddress == address(0)) revert StockNotFound(ticker);

        uint256 feeIdrx = 0;
        if (redeemFeeBasisPoints > 0) {
            feeIdrx = _quoteStockToIdrx(ticker, tokenAmount) * redeemFeeBasisPoints / BASIS_POINTS;
        }
        if (feeIdrx > maximumFeeIdrx) revert RedeemFeeTooHigh(feeIdrx, maximumFeeIdrx);

        IERC20(stockAddress).safeTransferFrom(msg.sender, address(this), tokenAmount);
        if (feeIdrx > 0) {
            IERC20(idrx).safeTransferFrom(msg.sender, address(this), feeIdrx);
        }

        uint256 requestId = redeemRequestCount++;
        RedeemRequest storage request = redeemRequests[requestId];
        request.ticker = ticker;
        request.user = msg.sender;
        request.tokenAmount = tokenAmount;
        request.feeIdrx = feeIdrx;
        request.createdAt = uint64(block.timestamp);

        emit RedeemRequested(requestId, msg.sender, ticker, tokenAmount, feeIdrx);
    }

    function closeExpiredRedeem(uint256 requestId) external {
        RedeemRequest storage request = _requireOpenRedeemRequest(requestId);
        if (block.timestamp <= request.createdAt + REDEEM_REQUEST_LIFETIME) revert RedeemRequestNotExpired(requestId);

        request.processed = true;

        IERC20(stocks[request.ticker]).safeTransfer(request.user, request.tokenAmount);
        if (request.feeIdrx > 0) {
            IERC20(idrx).safeTransfer(request.user, request.feeIdrx);
        }

        emit RedeemExpired(requestId, msg.sender);
    }

    function approveRedeem(uint256 requestId) external onlyRole(CUSTODIAN_ROLE) {
        RedeemRequest storage request = _requireOpenRedeemRequest(requestId);
        _requireNotVotedOnRedeem(requestId);

        hasApprovedRedeem[requestId][msg.sender] = true;
        request.approvalCount++;
        _addToRoster(msg.sender);

        emit RedeemApproved(requestId, msg.sender, request.approvalCount);
    }

    function rejectRedeem(uint256 requestId) external onlyRole(CUSTODIAN_ROLE) {
        RedeemRequest storage request = _requireOpenRedeemRequest(requestId);
        _requireNotVotedOnRedeem(requestId);

        hasRejectedRedeem[requestId][msg.sender] = true;
        request.rejectCount++;
        _addToRoster(msg.sender);

        emit RedeemRejectionVoted(requestId, msg.sender, request.rejectCount);
    }

    function executeRedeem(uint256 requestId) external onlyRole(CUSTODIAN_ROLE) {
        RedeemRequest storage request = _requireOpenRedeemRequest(requestId);
        uint8 approvals = _tallyAndReward(hasApprovedRedeem, requestId);
        if (approvals < THRESHOLD) revert RedeemThresholdNotMet(requestId, approvals, THRESHOLD);

        request.processed = true;
        request.approved = true;
        accumulatedTradeFees += request.feeIdrx;

        PulsarStock(stocks[request.ticker]).burn(address(this), request.tokenAmount, bytes32(0));

        emit RedeemExecuted(requestId, msg.sender);
        emit TokensRedeemed(request.ticker, request.user, request.tokenAmount);
    }

    function executeReject(uint256 requestId) external onlyRole(CUSTODIAN_ROLE) {
        RedeemRequest storage request = _requireOpenRedeemRequest(requestId);
        uint8 rejects = _tallyAndReward(hasRejectedRedeem, requestId);
        if (rejects < THRESHOLD) revert RedeemThresholdNotMet(requestId, rejects, THRESHOLD);

        request.processed = true;

        IERC20(stocks[request.ticker]).safeTransfer(request.user, request.tokenAmount);
        if (request.feeIdrx > 0) {
            IERC20(idrx).safeTransfer(request.user, request.feeIdrx);
        }

        emit RedeemRejected(requestId, msg.sender);
    }

    function addLiquidity(
        string calldata ticker,
        uint256 idrxAmount,
        uint256 stockAmount,
        uint160 sqrtPriceLowerX96,
        uint160 sqrtPriceUpperX96
    ) external onlyRole(CUSTODIAN_ROLE) whenNotPaused {
        if (address(poolKeys[ticker].hooks) == address(0)) revert PoolNotFound(ticker);
        if (idrxAmount == 0 || stockAmount == 0) revert InvalidAmount();
        if (
            sqrtPriceLowerX96 < TickMath.MIN_SQRT_PRICE || sqrtPriceUpperX96 >= TickMath.MAX_SQRT_PRICE
                || sqrtPriceLowerX96 > sqrtPriceUpperX96
        ) {
            revert InvalidSqrtPrice(sqrtPriceLowerX96 > sqrtPriceUpperX96 ? sqrtPriceLowerX96 : sqrtPriceUpperX96);
        }

        address stockAddress = stocks[ticker];
        IERC20(idrx).safeTransferFrom(msg.sender, address(this), idrxAmount);
        IERC20(stockAddress).safeTransferFrom(msg.sender, address(this), stockAmount);

        bytes memory result = poolManager.unlock(
            abi.encode(
                CallbackData({
                    action: CallbackAction.AddLiquidity,
                    ticker: ticker,
                    idrxAmount: idrxAmount,
                    stockAmount: stockAmount,
                    sqrtPriceLowerX96: sqrtPriceLowerX96,
                    sqrtPriceUpperX96: sqrtPriceUpperX96,
                    buyStock: false,
                    recipient: address(this)
                })
            )
        );
        (uint256 idrxUsed, uint256 stockUsed) = abi.decode(result, (uint256, uint256));

        _refund(idrx, msg.sender, idrxAmount - idrxUsed);
        _refund(stockAddress, msg.sender, stockAmount - stockUsed);

        emit LiquidityAdded(ticker, idrxUsed, stockUsed);
    }

    function emergencyWithdraw(string calldata ticker) external onlyRole(CUSTODIAN_ROLE) {
        if (address(poolKeys[ticker].hooks) == address(0)) revert PoolNotFound(ticker);

        IPulsarSwapHookControl hook = IPulsarSwapHookControl(swapHook);
        if (!hook.paused()) hook.pause();

        bytes memory result = poolManager.unlock(
            abi.encode(
                CallbackData({
                    action: CallbackAction.RemoveAllLiquidity,
                    ticker: ticker,
                    idrxAmount: 0,
                    stockAmount: 0,
                    sqrtPriceLowerX96: 0,
                    sqrtPriceUpperX96: 0,
                    buyStock: false,
                    recipient: address(this)
                })
            )
        );
        (uint256 idrxRecovered, uint256 stockRecovered) = abi.decode(result, (uint256, uint256));

        hook.lockPool(poolKeys[ticker]);

        _refund(idrx, treasury, idrxRecovered);
        _refund(stocks[ticker], treasury, stockRecovered);

        emit EmergencyWithdrawn(ticker, idrxRecovered, stockRecovered);
    }

    function collectFees() external {
        (uint256 tradeFees, uint256 liquidityFees) = IPulsarSwapHookControl(swapHook).withdrawFees();
        uint256 total = tradeFees + liquidityFees;
        if (total == 0) return;

        poolManager.unlock(
            abi.encode(
                CallbackData({
                    action: CallbackAction.CollectFees,
                    ticker: "",
                    idrxAmount: total,
                    stockAmount: 0,
                    sqrtPriceLowerX96: 0,
                    sqrtPriceUpperX96: 0,
                    buyStock: false,
                    recipient: address(this)
                })
            )
        );

        accumulatedTradeFees += tradeFees;
        accumulatedLiquidityFees += liquidityFees;

        emit FeesCollected(tradeFees, liquidityFees);
    }

    function distributeFees() external onlyRole(GUARDIAN_ROLE) {
        uint256 tradeFees = accumulatedTradeFees;
        uint256 liquidityFees = accumulatedLiquidityFees;
        uint256 carriedFees = carriedLiquidityFees;

        if (tradeFees + liquidityFees + carriedFees < minimumDistributionThreshold) {
            revert BelowDistributionThreshold(tradeFees + liquidityFees + carriedFees, minimumDistributionThreshold);
        }

        accumulatedTradeFees = 0;
        accumulatedLiquidityFees = 0;

        uint256 period = activityPeriod;
        activityPeriod = period + 1;

        uint256 tradeTreasuryShare = tradeFees * TRADE_FEE_TREASURY_SHARE_BASIS_POINTS / BASIS_POINTS;
        uint256 liquidityTreasuryShare = liquidityFees * LIQUIDITY_FEE_TREASURY_SHARE_BASIS_POINTS / BASIS_POINTS;

        uint256 tradeRemainder = _payTradeFeesEqually(tradeFees - tradeTreasuryShare);
        uint256 liquidityRemainder =
            _payLiquidityFeesByActivity(liquidityFees - liquidityTreasuryShare + carriedFees, period);

        carriedLiquidityFees = liquidityRemainder;
        _refund(idrx, treasury, tradeTreasuryShare + liquidityTreasuryShare + tradeRemainder);

        emit FeesDistributed(period, tradeFees, liquidityFees, liquidityRemainder);
    }

    function approveKYC(address wallet) external onlyRole(CUSTODIAN_ROLE) {
        kycApproved[wallet] = true;
        emit KYCApproved(wallet);
    }

    function revokeKYC(address wallet) external onlyRole(CUSTODIAN_ROLE) {
        kycApproved[wallet] = false;
        emit KYCRevoked(wallet);
    }

    function revokeCustodian(address custodian) external onlyRole(GUARDIAN_ROLE) {
        if (!hasRole(CUSTODIAN_ROLE, custodian)) revert NotCustodian(custodian);

        _revokeRole(CUSTODIAN_ROLE, custodian);
        emit CustodianRevoked(custodian, msg.sender);
    }

    function setTreasury(address treasury_) external onlyRole(DEFAULT_ADMIN_ROLE) {
        if (treasury_ == address(0)) revert InvalidAddress();

        treasury = treasury_;
        emit TreasuryUpdated(treasury_);
    }

    function setRedeemFeeBasisPoints(uint256 newFeeBasisPoints) external {
        _requireFeeChangeAllowed(redeemFeeBasisPoints, newFeeBasisPoints);
        if (newFeeBasisPoints > MAXIMUM_TOTAL_FEE_BASIS_POINTS) revert FeeAboveMaximum(newFeeBasisPoints);

        redeemFeeBasisPoints = newFeeBasisPoints;
        emit RedeemFeeBasisPointsUpdated(newFeeBasisPoints);
    }

    function setTradeFeeBasisPoints(uint256 newFeeBasisPoints) external {
        _requireFeeChangeAllowed(tradeFeeBasisPoints, newFeeBasisPoints);
        if (newFeeBasisPoints + liquidityFeeBasisPoints > MAXIMUM_TOTAL_FEE_BASIS_POINTS) {
            revert FeeAboveMaximum(newFeeBasisPoints + liquidityFeeBasisPoints);
        }

        tradeFeeBasisPoints = newFeeBasisPoints;
        emit TradeFeeBasisPointsUpdated(newFeeBasisPoints);
    }

    function setLiquidityFeeBasisPoints(uint256 newFeeBasisPoints) external {
        _requireFeeChangeAllowed(liquidityFeeBasisPoints, newFeeBasisPoints);
        if (tradeFeeBasisPoints + newFeeBasisPoints > MAXIMUM_TOTAL_FEE_BASIS_POINTS) {
            revert FeeAboveMaximum(tradeFeeBasisPoints + newFeeBasisPoints);
        }

        liquidityFeeBasisPoints = newFeeBasisPoints;
        emit LiquidityFeeBasisPointsUpdated(newFeeBasisPoints);
    }

    function setMinimumDistributionThreshold(uint256 threshold) external onlyRole(DEFAULT_ADMIN_ROLE) {
        minimumDistributionThreshold = threshold;
        emit MinimumDistributionThresholdUpdated(threshold);
    }

    function _payTradeFeesEqually(uint256 amount) internal returns (uint256 remainder) {
        uint256 rosterLength = _activeCustodians.length;
        uint256 eligibleCount = 0;

        for (uint256 index = 0; index < rosterLength; index++) {
            if (hasRole(CUSTODIAN_ROLE, _activeCustodians[index])) eligibleCount++;
        }
        if (eligibleCount == 0) return amount;

        uint256 share = amount / eligibleCount;
        for (uint256 index = 0; index < rosterLength; index++) {
            address custodian = _activeCustodians[index];
            if (hasRole(CUSTODIAN_ROLE, custodian)) _refund(idrx, custodian, share);
        }

        remainder = amount - share * eligibleCount;
    }

    function _payLiquidityFeesByActivity(uint256 amount, uint256 period) internal returns (uint256 remainder) {
        uint256 rosterLength = _activeCustodians.length;
        uint256 eligiblePoints = 0;

        for (uint256 index = 0; index < rosterLength; index++) {
            address custodian = _activeCustodians[index];
            if (hasRole(CUSTODIAN_ROLE, custodian)) eligiblePoints += activityPoints[period][custodian];
        }
        if (eligiblePoints == 0) return amount;

        uint256 paid = 0;
        for (uint256 index = 0; index < rosterLength; index++) {
            address custodian = _activeCustodians[index];
            if (!hasRole(CUSTODIAN_ROLE, custodian)) continue;

            uint256 share = amount * activityPoints[period][custodian] / eligiblePoints;
            paid += share;
            _refund(idrx, custodian, share);
        }

        remainder = amount - paid;
    }

    function _requireFeeChangeAllowed(uint256 currentFeeBasisPoints, uint256 newFeeBasisPoints) internal view {
        if (hasRole(DEFAULT_ADMIN_ROLE, msg.sender)) return;
        if (hasRole(GUARDIAN_ROLE, msg.sender) && newFeeBasisPoints < currentFeeBasisPoints) return;

        revert FeeChangeNotAllowed(msg.sender);
    }

    function _requireOpenProposal(uint256 proposalId) internal view returns (MintProposal storage proposal) {
        proposal = proposals[proposalId];
        if (proposal.requester == address(0)) revert ProposalNotFound(proposalId);
        if (proposal.executed || proposal.rejected) revert ProposalClosed(proposalId);
    }

    function _requireLiveProposal(uint256 proposalId) internal view returns (MintProposal storage proposal) {
        proposal = _requireOpenProposal(proposalId);
        if (block.timestamp > proposal.createdAt + MINT_PROPOSAL_LIFETIME) revert ProposalExpired(proposalId);
    }

    function _requireOpenRedeemRequest(uint256 requestId) internal view returns (RedeemRequest storage request) {
        request = redeemRequests[requestId];
        if (request.user == address(0)) revert RedeemRequestNotFound(requestId);
        if (request.processed) revert RedeemRequestAlreadyProcessed(requestId);
    }

    function _requireNotVotedOnMint(uint256 proposalId) internal view {
        if (hasApprovedMint[proposalId][msg.sender] || hasRejectedMint[proposalId][msg.sender]) {
            revert AlreadyVoted(proposalId, msg.sender);
        }
    }

    function _requireNotVotedOnRedeem(uint256 requestId) internal view {
        if (hasApprovedRedeem[requestId][msg.sender] || hasRejectedRedeem[requestId][msg.sender]) {
            revert AlreadyVoted(requestId, msg.sender);
        }
    }

    function _refund(address token, address recipient, uint256 amount) internal {
        if (amount > 0) IERC20(token).safeTransfer(recipient, amount);
    }

    function _authorizeUpgrade(address) internal pure override {
        revert NotUpgradeable();
    }
}
