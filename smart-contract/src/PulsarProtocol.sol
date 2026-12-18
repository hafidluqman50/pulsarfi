// SPDX-License-Identifier: MIT
pragma solidity ^0.8.26;

import {IERC20} from "@openzeppelin/contracts/token/ERC20/IERC20.sol";
import {SafeERC20} from "@openzeppelin/contracts/token/ERC20/utils/SafeERC20.sol";
import {SafeCast} from "@openzeppelin/contracts/utils/math/SafeCast.sol";
import {PulsarStock} from "./PulsarStock.sol";
import {PulsarProtocolStorage} from "./PulsarProtocolStorage.sol";
import {IPoolManager} from "@uniswap/v4-core/src/interfaces/IPoolManager.sol";
import {IUnlockCallback} from "@uniswap/v4-core/src/interfaces/callback/IUnlockCallback.sol";
import {IHooks} from "@uniswap/v4-core/src/interfaces/IHooks.sol";
import {PoolKey} from "@uniswap/v4-core/src/types/PoolKey.sol";
import {PoolIdLibrary} from "@uniswap/v4-core/src/types/PoolId.sol";
import {Currency, CurrencyLibrary} from "@uniswap/v4-core/src/types/Currency.sol";
import {BalanceDelta} from "@uniswap/v4-core/src/types/BalanceDelta.sol";
import {SwapParams, ModifyLiquidityParams} from "@uniswap/v4-core/src/types/PoolOperation.sol";
import {StateLibrary} from "@uniswap/v4-core/src/libraries/StateLibrary.sol";
import {TickMath} from "@uniswap/v4-core/src/libraries/TickMath.sol";
import {FullMath} from "@uniswap/v4-core/src/libraries/FullMath.sol";
import {FixedPoint96} from "@uniswap/v4-core/src/libraries/FixedPoint96.sol";
import {CurrencySettler} from "@openzeppelin/uniswap-hooks/utils/CurrencySettler.sol";
import {LiquidityAmounts} from "@uniswap/v4-periphery/src/libraries/LiquidityAmounts.sol";

interface IPulsarSwapHookControl {
    function pause() external;
    function unpause() external;
    function paused() external view returns (bool);
    function registerPool(PoolKey calldata key, string calldata ticker) external;
    function lockPool(PoolKey calldata key) external;
    function withdrawFees() external returns (uint256 tradeFees, uint256 liquidityFees);
}

contract PulsarProtocol is PulsarProtocolStorage, IUnlockCallback {
    using SafeERC20 for IERC20;
    using StateLibrary for IPoolManager;
    using CurrencySettler for Currency;
    using CurrencyLibrary for Currency;
    using PoolIdLibrary for PoolKey;

    constructor() {
        _disableInitializers();
    }

    function initialize(
        address admin_,
        address guardian_,
        address idrx_,
        address treasury_,
        IPoolManager poolManager_,
        address swapHook_,
        address opsContract_,
        address[] calldata custodians_
    ) external initializer {
        if (admin_ == address(0) || guardian_ == address(0) || idrx_ == address(0) || treasury_ == address(0)) {
            revert InvalidAddress();
        }
        if (address(poolManager_) == address(0) || swapHook_ == address(0) || opsContract_ == address(0)) {
            revert InvalidAddress();
        }

        __Pausable_init();
        _grantRole(DEFAULT_ADMIN_ROLE, admin_);
        _grantRole(GUARDIAN_ROLE, guardian_);

        for (uint256 index = 0; index < custodians_.length; index++) {
            if (custodians_[index] == address(0)) revert InvalidAddress();
            _grantRole(CUSTODIAN_ROLE, custodians_[index]);
        }

        idrx = idrx_;
        treasury = treasury_;
        poolManager = poolManager_;
        swapHook = swapHook_;
        opsContract = opsContract_;
        redeemFeeBasisPoints = INITIAL_REDEEM_FEE_BASIS_POINTS;
        tradeFeeBasisPoints = INITIAL_TRADE_FEE_BASIS_POINTS;
        liquidityFeeBasisPoints = INITIAL_LIQUIDITY_FEE_BASIS_POINTS;
    }

    function approveMint(uint256 proposalId) external {
        _delegateToOps();
    }

    function rejectMint(uint256 proposalId) external {
        _delegateToOps();
    }

    function executeRejectMint(uint256 proposalId) external {
        _delegateToOps();
    }

    function approveRedeem(uint256 requestId) external {
        _delegateToOps();
    }

    function rejectRedeem(uint256 requestId) external {
        _delegateToOps();
    }

    function executeRedeem(uint256 requestId) external {
        _delegateToOps();
    }

    function executeReject(uint256 requestId) external {
        _delegateToOps();
    }

    function addLiquidity(
        string calldata ticker,
        uint256 idrxAmount,
        uint256 stockAmount,
        uint160 sqrtPriceLowerX96,
        uint160 sqrtPriceUpperX96
    ) external {
        _delegateToOps();
    }

    function emergencyWithdraw(string calldata ticker) external {
        _delegateToOps();
    }

    function collectFees() external {
        _delegateToOps();
    }

    function distributeFees() external {
        _delegateToOps();
    }

    function approveKYC(address wallet) external {
        _delegateToOps();
    }

    function revokeKYC(address wallet) external {
        _delegateToOps();
    }

    function revokeCustodian(address custodian) external {
        _delegateToOps();
    }

    function setTreasury(address treasury_) external {
        _delegateToOps();
    }

    function setRedeemFeeBasisPoints(uint256 newFeeBasisPoints) external {
        _delegateToOps();
    }

    function setTradeFeeBasisPoints(uint256 newFeeBasisPoints) external {
        _delegateToOps();
    }

    function setLiquidityFeeBasisPoints(uint256 newFeeBasisPoints) external {
        _delegateToOps();
    }

    function setMinimumDistributionThreshold(uint256 threshold) external {
        _delegateToOps();
    }

    function closeExpiredMint(uint256 proposalId) external {
        _delegateToOps();
    }

    function closeExpiredRedeem(uint256 requestId) external {
        _delegateToOps();
    }

    function setOpsContract(address opsContract_) external onlyRole(DEFAULT_ADMIN_ROLE) {
        if (opsContract_ == address(0)) revert InvalidAddress();
        opsContract = opsContract_;
        emit OpsContractUpdated(opsContract_);
    }

    function requestMint(
        string calldata ticker,
        string calldata stockName,
        string calldata idxTicker,
        uint256 tokenAmount,
        uint256 idrxAmount,
        bytes32 attestationHash,
        uint160 initialSqrtPriceX96,
        uint160 sqrtPriceLowerX96,
        uint160 sqrtPriceUpperX96
    ) external onlyRole(CUSTODIAN_ROLE) returns (uint256 proposalId) {
        if (hasPendingRequest[ticker]) revert MintRequestPending(ticker);
        if (tokenAmount == 0 || idrxAmount == 0) revert InvalidAmount();

        _requireMatchingMetadata(ticker, stockName, idxTicker);
        _requireValidSqrtPrice(initialSqrtPriceX96);
        _requireValidSqrtPrice(sqrtPriceLowerX96);
        _requireValidSqrtPrice(sqrtPriceUpperX96);
        if (initialSqrtPriceX96 < sqrtPriceLowerX96 || initialSqrtPriceX96 > sqrtPriceUpperX96) {
            revert PoolPriceOutOfBounds(initialSqrtPriceX96, sqrtPriceLowerX96, sqrtPriceUpperX96);
        }

        proposalId = proposalCount++;
        hasPendingRequest[ticker] = true;

        MintProposal storage proposal = proposals[proposalId];
        proposal.ticker = ticker;
        proposal.stockName = stockName;
        proposal.idxTicker = idxTicker;
        proposal.tokenAmount = tokenAmount;
        proposal.idrxAmount = idrxAmount;
        proposal.attestationHash = attestationHash;
        proposal.initialSqrtPriceX96 = initialSqrtPriceX96;
        proposal.sqrtPriceLowerX96 = sqrtPriceLowerX96;
        proposal.sqrtPriceUpperX96 = sqrtPriceUpperX96;
        proposal.requester = msg.sender;
        proposal.approvalCount = 1;
        proposal.createdAt = uint64(block.timestamp);

        hasApprovedMint[proposalId][msg.sender] = true;
        _addToRoster(msg.sender);

        emit MintRequested(proposalId, msg.sender, ticker);
        emit MintApproved(proposalId, msg.sender, 1);
    }

    function executeMint(uint256 proposalId) external onlyRole(CUSTODIAN_ROLE) whenNotPaused {
        MintProposal storage proposal = proposals[proposalId];
        if (proposal.requester == address(0)) revert ProposalNotFound(proposalId);
        if (proposal.executed || proposal.rejected) revert ProposalClosed(proposalId);
        if (block.timestamp > proposal.createdAt + MINT_PROPOSAL_LIFETIME) revert ProposalExpired(proposalId);
        uint8 approvals = _tallyAndReward(hasApprovedMint, proposalId);
        if (approvals < THRESHOLD) revert ThresholdNotMet(proposalId, approvals, THRESHOLD);

        proposal.executed = true;
        hasPendingRequest[proposal.ticker] = false;

        address stockAddress = _ensureStock(proposal.ticker, proposal.stockName, proposal.idxTicker);
        PulsarStock(stockAddress).mint(address(this), proposal.tokenAmount, proposal.attestationHash);
        emit TokensMinted(proposal.ticker, address(this), proposal.tokenAmount, proposal.attestationHash);
        IERC20(idrx).safeTransferFrom(msg.sender, address(this), proposal.idrxAmount);

        (uint256 idrxUsed, uint256 stockUsed) = _provideMintLiquidity(proposal, stockAddress);

        uint256 idrxLeftover = proposal.idrxAmount - idrxUsed;
        uint256 stockLeftover = proposal.tokenAmount - stockUsed;
        _refund(idrx, msg.sender, idrxLeftover);
        _refund(stockAddress, msg.sender, stockLeftover);
        if (idrxLeftover + stockLeftover > 0) {
            emit MintLeftoverReturned(proposalId, msg.sender, idrxLeftover, stockLeftover);
        }

        emit MintExecuted(proposalId);
    }

    function requestRedeem(string calldata ticker, uint256 tokenAmount, uint256 maximumFeeIdrx) external {
        _delegateToOps();
    }

    function swap(string calldata ticker, uint256 amountIn, uint256 minimumAmountOut, bool buyStock)
        external
        whenNotPaused
    {
        if (address(poolKeys[ticker].hooks) == address(0)) revert PoolNotFound(ticker);
        if (amountIn == 0) revert InvalidAmount();

        address tokenIn = buyStock ? idrx : stocks[ticker];
        IERC20(tokenIn).safeTransferFrom(msg.sender, address(this), amountIn);

        bytes memory result = poolManager.unlock(
            abi.encode(
                CallbackData({
                    action: CallbackAction.Swap,
                    ticker: ticker,
                    idrxAmount: amountIn,
                    stockAmount: 0,
                    sqrtPriceLowerX96: 0,
                    sqrtPriceUpperX96: 0,
                    buyStock: buyStock,
                    recipient: msg.sender
                })
            )
        );
        uint256 amountOut = abi.decode(result, (uint256));

        if (amountOut < minimumAmountOut) revert SlippageExceeded(amountOut, minimumAmountOut);
        emit Swapped(ticker, msg.sender, buyStock, amountIn, amountOut);
    }

    function unlockCallback(bytes calldata data) external returns (bytes memory) {
        if (msg.sender != address(poolManager)) revert NotPoolManager();

        CallbackData memory callbackData = abi.decode(data, (CallbackData));

        if (callbackData.action == CallbackAction.CollectFees) {
            _collectFees(callbackData.idrxAmount);
            return "";
        }

        PoolKey memory key = poolKeys[callbackData.ticker];

        if (callbackData.action == CallbackAction.AddLiquidity) {
            (uint256 idrxUsed, uint256 stockUsed) = _addLiquidity(key, callbackData);
            return abi.encode(idrxUsed, stockUsed);
        }
        if (callbackData.action == CallbackAction.Swap) {
            return abi.encode(_swap(key, callbackData));
        }

        (uint256 idrxRecovered, uint256 stockRecovered) = _removeAllLiquidity(key);
        return abi.encode(idrxRecovered, stockRecovered);
    }

    function pause() external onlyRole(CUSTODIAN_ROLE) {
        _pause();
    }

    function unpause() external onlyRole(GUARDIAN_ROLE) {
        _unpause();
    }

    function pauseHook() external onlyRole(CUSTODIAN_ROLE) {
        IPulsarSwapHookControl(swapHook).pause();
    }

    function unpauseHook() external onlyRole(GUARDIAN_ROLE) {
        IPulsarSwapHookControl(swapHook).unpause();
    }

    function getTickers() external view returns (string[] memory) {
        return _tickers;
    }

    function quoteStockToIdrx(string calldata ticker, uint256 tokenAmount) external view returns (uint256) {
        return _quoteStockToIdrx(ticker, tokenAmount);
    }

    function _delegateToOps() internal {
        address operations = opsContract;
        if (operations == address(0)) revert OpsNotConfigured();

        (bool success, bytes memory result) = operations.delegatecall(msg.data);
        if (!success) {
            assembly {
                revert(add(result, 32), mload(result))
            }
        }
        assembly {
            return(add(result, 32), mload(result))
        }
    }

    function _provideMintLiquidity(MintProposal storage proposal, address stockAddress)
        internal
        returns (uint256 idrxUsed, uint256 stockUsed)
    {
        string memory ticker = proposal.ticker;

        if (address(poolKeys[ticker].hooks) == address(0)) {
            _createPool(ticker, stockAddress, proposal.initialSqrtPriceX96);
        }

        bytes memory result = poolManager.unlock(
            abi.encode(
                CallbackData({
                    action: CallbackAction.AddLiquidity,
                    ticker: ticker,
                    idrxAmount: proposal.idrxAmount,
                    stockAmount: proposal.tokenAmount,
                    sqrtPriceLowerX96: proposal.sqrtPriceLowerX96,
                    sqrtPriceUpperX96: proposal.sqrtPriceUpperX96,
                    buyStock: false,
                    recipient: address(this)
                })
            )
        );
        (idrxUsed, stockUsed) = abi.decode(result, (uint256, uint256));

        emit LiquidityAdded(ticker, idrxUsed, stockUsed);
    }

    function _createPool(string memory ticker, address stockAddress, uint160 canonicalSqrtPriceX96) internal {
        bool idrxIsCurrency0 = idrx < stockAddress;
        PoolKey memory key = PoolKey({
            currency0: Currency.wrap(idrxIsCurrency0 ? idrx : stockAddress),
            currency1: Currency.wrap(idrxIsCurrency0 ? stockAddress : idrx),
            fee: POOL_LIQUIDITY_FEE,
            tickSpacing: MINT_TICK_SPACING,
            hooks: IHooks(swapHook)
        });
        uint160 sqrtPriceX96 = _orientSqrtPrice(canonicalSqrtPriceX96, idrxIsCurrency0);

        poolKeys[ticker] = key;
        emit PoolCreated(ticker, sqrtPriceX96);

        poolManager.initialize(key, sqrtPriceX96);
        IPulsarSwapHookControl(swapHook).registerPool(key, ticker);
    }

    function _addLiquidity(PoolKey memory key, CallbackData memory callbackData)
        internal
        returns (uint256 idrxUsed, uint256 stockUsed)
    {
        bool idrxIsCurrency0 = Currency.unwrap(key.currency0) == idrx;
        (uint160 sqrtPriceX96,,,) = poolManager.getSlot0(key.toId());

        uint160 sqrtPriceLowerX96 = idrxIsCurrency0
            ? _orientSqrtPrice(callbackData.sqrtPriceUpperX96, true)
            : callbackData.sqrtPriceLowerX96;
        uint160 sqrtPriceUpperX96 = idrxIsCurrency0
            ? _orientSqrtPrice(callbackData.sqrtPriceLowerX96, true)
            : callbackData.sqrtPriceUpperX96;

        if (sqrtPriceX96 < sqrtPriceLowerX96 || sqrtPriceX96 > sqrtPriceUpperX96) {
            revert PoolPriceOutOfBounds(sqrtPriceX96, sqrtPriceLowerX96, sqrtPriceUpperX96);
        }

        (int24 tickLower, int24 tickUpper) = _fullRangeTicks(key.tickSpacing);
        (uint256 amount0, uint256 amount1) = idrxIsCurrency0
            ? (callbackData.idrxAmount, callbackData.stockAmount)
            : (callbackData.stockAmount, callbackData.idrxAmount);

        uint128 liquidity = LiquidityAmounts.getLiquidityForAmounts(
            sqrtPriceX96,
            TickMath.getSqrtPriceAtTick(tickLower),
            TickMath.getSqrtPriceAtTick(tickUpper),
            amount0,
            amount1
        );

        (BalanceDelta callerDelta,) = poolManager.modifyLiquidity(
            key,
            ModifyLiquidityParams({
                tickLower: tickLower,
                tickUpper: tickUpper,
                liquidityDelta: SafeCast.toInt256(uint256(liquidity)),
                salt: bytes32(0)
            }),
            ""
        );

        _settleDelta(key, callerDelta, address(this));

        uint256 amount0Used = _absolute(callerDelta.amount0());
        uint256 amount1Used = _absolute(callerDelta.amount1());
        (idrxUsed, stockUsed) = idrxIsCurrency0 ? (amount0Used, amount1Used) : (amount1Used, amount0Used);
    }

    function _swap(PoolKey memory key, CallbackData memory callbackData) internal returns (uint256 amountOut) {
        bool idrxIsCurrency0 = Currency.unwrap(key.currency0) == idrx;
        bool zeroForOne = callbackData.buyStock == idrxIsCurrency0;

        BalanceDelta delta = poolManager.swap(
            key,
            SwapParams({
                zeroForOne: zeroForOne,
                amountSpecified: -SafeCast.toInt256(callbackData.idrxAmount),
                sqrtPriceLimitX96: zeroForOne ? TickMath.MIN_SQRT_PRICE + 1 : TickMath.MAX_SQRT_PRICE - 1
            }),
            ""
        );

        int128 outputDelta = zeroForOne ? delta.amount1() : delta.amount0();
        amountOut = _absolute(outputDelta);

        _settleDelta(key, delta, callbackData.recipient);
    }

    function _removeAllLiquidity(PoolKey memory key) internal returns (uint256 idrxRecovered, uint256 stockRecovered) {
        (int24 tickLower, int24 tickUpper) = _fullRangeTicks(key.tickSpacing);
        bytes32 positionId = keccak256(abi.encodePacked(address(this), tickLower, tickUpper, bytes32(0)));
        uint128 liquidity = poolManager.getPositionLiquidity(key.toId(), positionId);
        if (liquidity == 0) return (0, 0);

        (BalanceDelta callerDelta,) = poolManager.modifyLiquidity(
            key,
            ModifyLiquidityParams({
                tickLower: tickLower,
                tickUpper: tickUpper,
                liquidityDelta: -SafeCast.toInt256(uint256(liquidity)),
                salt: bytes32(0)
            }),
            ""
        );

        _settleDelta(key, callerDelta, address(this));

        uint256 amount0 = _absolute(callerDelta.amount0());
        uint256 amount1 = _absolute(callerDelta.amount1());
        (idrxRecovered, stockRecovered) =
            Currency.unwrap(key.currency0) == idrx ? (amount0, amount1) : (amount1, amount0);
    }

    function _collectFees(uint256 amount) internal {
        Currency idrxCurrency = Currency.wrap(idrx);
        idrxCurrency.take(poolManager, address(this), amount, false);
        idrxCurrency.settle(poolManager, address(this), amount, true);
    }

    function _settleDelta(PoolKey memory key, BalanceDelta delta, address recipient) internal {
        int128 amount0Delta = delta.amount0();
        int128 amount1Delta = delta.amount1();

        if (amount0Delta < 0) key.currency0.settle(poolManager, address(this), _absolute(amount0Delta), false);
        if (amount1Delta < 0) key.currency1.settle(poolManager, address(this), _absolute(amount1Delta), false);
        if (amount0Delta > 0) key.currency0.take(poolManager, recipient, _absolute(amount0Delta), false);
        if (amount1Delta > 0) key.currency1.take(poolManager, recipient, _absolute(amount1Delta), false);
    }

    function _ensureStock(string memory ticker, string memory stockName, string memory idxTicker)
        internal
        returns (address stockAddress)
    {
        stockAddress = stocks[ticker];
        if (stockAddress != address(0)) return stockAddress;

        stockAddress = address(new PulsarStock{salt: keccak256(bytes(ticker))}(stockName, ticker, idxTicker, address(this)));
        stocks[ticker] = stockAddress;
        _tickers.push(ticker);

        emit StockDeployed(ticker, stockAddress);
    }

    function _requireMatchingMetadata(string calldata ticker, string calldata stockName, string calldata idxTicker)
        internal
        view
    {
        address stockAddress = stocks[ticker];
        if (stockAddress == address(0)) return;

        PulsarStock stock = PulsarStock(stockAddress);
        if (
            keccak256(bytes(stock.name())) != keccak256(bytes(stockName))
                || keccak256(bytes(stock.idxTicker())) != keccak256(bytes(idxTicker))
        ) {
            revert StockMetadataMismatch(ticker);
        }
    }

    function _requireValidSqrtPrice(uint160 sqrtPriceX96) internal pure {
        if (sqrtPriceX96 < TickMath.MIN_SQRT_PRICE || sqrtPriceX96 >= TickMath.MAX_SQRT_PRICE) {
            revert InvalidSqrtPrice(sqrtPriceX96);
        }
    }

    function _orientSqrtPrice(uint160 canonicalSqrtPriceX96, bool idrxIsCurrency0) internal pure returns (uint160) {
        if (!idrxIsCurrency0) return canonicalSqrtPriceX96;

        return SafeCast.toUint160(FullMath.mulDiv(FixedPoint96.Q96, FixedPoint96.Q96, canonicalSqrtPriceX96));
    }

    function _refund(address token, address recipient, uint256 amount) internal {
        if (amount > 0) IERC20(token).safeTransfer(recipient, amount);
    }

    function _fullRangeTicks(int24 tickSpacing) internal pure returns (int24 tickLower, int24 tickUpper) {
        tickLower = (TickMath.MIN_TICK / tickSpacing) * tickSpacing;
        tickUpper = (TickMath.MAX_TICK / tickSpacing) * tickSpacing;
    }

    function _absolute(int128 value) internal pure returns (uint256) {
        return uint256(uint128(value < 0 ? -value : value));
    }

    function _authorizeUpgrade(address) internal override onlyRole(DEFAULT_ADMIN_ROLE) {}
}
