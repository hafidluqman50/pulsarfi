// SPDX-License-Identifier: MIT
pragma solidity ^0.8.26;

import {AccessControl} from "@openzeppelin/contracts/access/AccessControl.sol";
import {Pausable} from "@openzeppelin/contracts/utils/Pausable.sol";
import {BaseHook} from "@openzeppelin/uniswap-hooks/base/BaseHook.sol";
import {CurrencySettler} from "@openzeppelin/uniswap-hooks/utils/CurrencySettler.sol";
import {IPoolManager} from "@uniswap/v4-core/src/interfaces/IPoolManager.sol";
import {Hooks} from "@uniswap/v4-core/src/libraries/Hooks.sol";
import {SafeCast} from "@uniswap/v4-core/src/libraries/SafeCast.sol";
import {FullMath} from "@uniswap/v4-core/src/libraries/FullMath.sol";
import {PoolKey} from "@uniswap/v4-core/src/types/PoolKey.sol";
import {PoolId} from "@uniswap/v4-core/src/types/PoolId.sol";
import {Currency, CurrencyLibrary} from "@uniswap/v4-core/src/types/Currency.sol";
import {BalanceDelta} from "@uniswap/v4-core/src/types/BalanceDelta.sol";
import {BeforeSwapDelta, BeforeSwapDeltaLibrary, toBeforeSwapDelta} from
    "@uniswap/v4-core/src/types/BeforeSwapDelta.sol";
import {SwapParams, ModifyLiquidityParams} from "@uniswap/v4-core/src/types/PoolOperation.sol";

interface IPulsarFeeConfig {
    function tradeFeeBasisPoints() external view returns (uint256);
    function liquidityFeeBasisPoints() external view returns (uint256);
}

contract PulsarSwapHook is BaseHook, AccessControl, Pausable {
    using CurrencySettler for Currency;
    using CurrencyLibrary for Currency;
    using SafeCast for uint256;

    bytes32 public constant PAUSER_ROLE = keccak256("PAUSER_ROLE");
    uint256 internal constant BASIS_POINTS = 10_000;

    Currency public immutable idrx;
    IPulsarFeeConfig public immutable feeConfig;

    uint256 public accruedTradeFees;
    uint256 public accruedLiquidityFees;

    mapping(PoolId poolId => string ticker) public poolTicker;
    mapping(PoolId poolId => bool locked) public poolLocked;

    event PoolRegistered(PoolId indexed poolId, string ticker);
    event FeesAccrued(PoolId indexed poolId, address indexed sender, uint256 tradeFee, uint256 liquidityFee);
    event FeesWithdrawn(address indexed recipient, uint256 tradeFees, uint256 liquidityFees);
    event PoolLockChanged(PoolId indexed poolId, bool locked);

    error ZeroAddress();
    error NotFeeConfig(address caller);
    error UnauthorizedPoolInitializer(address sender);
    error UnauthorizedLiquidityProvider(address sender);
    error DonationsDisabled();
    error PoolLocked(PoolId poolId);

    constructor(IPoolManager poolManager_, address feeConfig_, address idrx_, address admin_, address pauser_)
        BaseHook(poolManager_)
    {
        if (feeConfig_ == address(0) || idrx_ == address(0) || admin_ == address(0) || pauser_ == address(0)) {
            revert ZeroAddress();
        }

        feeConfig = IPulsarFeeConfig(feeConfig_);
        idrx = Currency.wrap(idrx_);

        _grantRole(DEFAULT_ADMIN_ROLE, admin_);
        _grantRole(DEFAULT_ADMIN_ROLE, feeConfig_);
        _grantRole(PAUSER_ROLE, pauser_);
    }

    function pause() external onlyRole(PAUSER_ROLE) {
        _pause();
    }

    function unpause() external onlyRole(DEFAULT_ADMIN_ROLE) {
        _unpause();
    }

    function registerPool(PoolKey calldata key, string calldata ticker) external {
        if (msg.sender != address(feeConfig)) revert NotFeeConfig(msg.sender);

        PoolId poolId = key.toId();
        poolTicker[poolId] = ticker;
        emit PoolRegistered(poolId, ticker);
    }

    function lockPool(PoolKey calldata key) external {
        if (msg.sender != address(feeConfig)) revert NotFeeConfig(msg.sender);

        PoolId poolId = key.toId();
        poolLocked[poolId] = true;
        emit PoolLockChanged(poolId, true);
    }

    function withdrawFees() external returns (uint256 tradeFees, uint256 liquidityFees) {
        if (msg.sender != address(feeConfig)) revert NotFeeConfig(msg.sender);

        tradeFees = accruedTradeFees;
        liquidityFees = accruedLiquidityFees;
        accruedTradeFees = 0;
        accruedLiquidityFees = 0;

        uint256 total = tradeFees + liquidityFees;
        if (total > 0) poolManager.transfer(msg.sender, idrx.toId(), total);

        emit FeesWithdrawn(msg.sender, tradeFees, liquidityFees);
    }

    function getHookPermissions() public pure override returns (Hooks.Permissions memory) {
        return Hooks.Permissions({
            beforeInitialize: true,
            afterInitialize: false,
            beforeAddLiquidity: true,
            afterAddLiquidity: false,
            beforeRemoveLiquidity: false,
            afterRemoveLiquidity: false,
            beforeSwap: true,
            afterSwap: true,
            beforeDonate: true,
            afterDonate: false,
            beforeSwapReturnDelta: true,
            afterSwapReturnDelta: true,
            afterAddLiquidityReturnDelta: false,
            afterRemoveLiquidityReturnDelta: false
        });
    }

    function _beforeInitialize(address sender, PoolKey calldata, uint160) internal view override returns (bytes4) {
        if (sender != address(feeConfig)) revert UnauthorizedPoolInitializer(sender);

        return this.beforeInitialize.selector;
    }

    function _beforeAddLiquidity(address sender, PoolKey calldata key, ModifyLiquidityParams calldata, bytes calldata)
        internal
        override
        returns (bytes4)
    {
        if (sender != address(feeConfig)) revert UnauthorizedLiquidityProvider(sender);

        PoolId poolId = key.toId();
        if (poolLocked[poolId]) {
            poolLocked[poolId] = false;
            emit PoolLockChanged(poolId, false);
        }

        return this.beforeAddLiquidity.selector;
    }

    function _beforeDonate(address, PoolKey calldata, uint256, uint256, bytes calldata)
        internal
        pure
        override
        returns (bytes4)
    {
        revert DonationsDisabled();
    }

    function _beforeSwap(address sender, PoolKey calldata key, SwapParams calldata parameters, bytes calldata)
        internal
        override
        whenNotPaused
        returns (bytes4, BeforeSwapDelta, uint24)
    {
        PoolId poolId = key.toId();
        if (poolLocked[poolId]) revert PoolLocked(poolId);

        if (!_idrxIsSpecified(key, parameters)) {
            return (this.beforeSwap.selector, BeforeSwapDeltaLibrary.ZERO_DELTA, 0);
        }

        uint256 fee = _takeFee(key, sender, _absolute(parameters.amountSpecified));

        return (this.beforeSwap.selector, toBeforeSwapDelta(fee.toInt128(), 0), 0);
    }

    function _afterSwap(
        address sender,
        PoolKey calldata key,
        SwapParams calldata parameters,
        BalanceDelta delta,
        bytes calldata
    ) internal override returns (bytes4, int128) {
        if (_idrxIsSpecified(key, parameters)) return (this.afterSwap.selector, 0);

        int128 unspecifiedAmount = (parameters.amountSpecified < 0 == parameters.zeroForOne)
            ? delta.amount1()
            : delta.amount0();

        uint256 fee = _takeFee(key, sender, _absolute(unspecifiedAmount));

        return (this.afterSwap.selector, fee.toInt128());
    }

    function _takeFee(PoolKey calldata key, address sender, uint256 idrxAmount) internal returns (uint256 fee) {
        uint256 tradeFeeBasisPoints = feeConfig.tradeFeeBasisPoints();
        uint256 liquidityFeeBasisPoints = feeConfig.liquidityFeeBasisPoints();

        fee = FullMath.mulDiv(idrxAmount, tradeFeeBasisPoints + liquidityFeeBasisPoints, BASIS_POINTS);
        if (fee == 0) return 0;

        uint256 tradeFee = FullMath.mulDiv(idrxAmount, tradeFeeBasisPoints, BASIS_POINTS);
        uint256 liquidityFee = fee - tradeFee;

        accruedTradeFees += tradeFee;
        accruedLiquidityFees += liquidityFee;
        idrx.take(poolManager, address(this), fee, true);

        emit FeesAccrued(key.toId(), sender, tradeFee, liquidityFee);
    }

    function _idrxIsSpecified(PoolKey calldata key, SwapParams calldata parameters) internal view returns (bool) {
        Currency specified = (parameters.amountSpecified < 0 == parameters.zeroForOne) ? key.currency0 : key.currency1;
        return Currency.unwrap(specified) == Currency.unwrap(idrx);
    }

    function _absolute(int256 value) internal pure returns (uint256) {
        return uint256(value < 0 ? -value : value);
    }
}
