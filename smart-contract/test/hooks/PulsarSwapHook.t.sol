// SPDX-License-Identifier: MIT
pragma solidity ^0.8.26;

import {PoolKey} from "@uniswap/v4-core/src/types/PoolKey.sol";
import {SwapParams} from "@uniswap/v4-core/src/types/PoolOperation.sol";
import {TickMath} from "@uniswap/v4-core/src/libraries/TickMath.sol";
import {PoolSwapTest} from "@uniswap/v4-core/src/test/PoolSwapTest.sol";
import {IDRX} from "../../src/mocks/IDRX.sol";
import {PulsarStock} from "../../src/PulsarStock.sol";
import {PulsarSwapHook} from "../../src/hooks/PulsarSwapHook.sol";
import {PulsarFixture} from "../utils/PulsarFixture.sol";

abstract contract PulsarSwapHookTestBase is PulsarFixture {
    uint256 internal constant TOTAL_FEE_BASIS_POINTS = 50;
    uint256 internal constant TRADE_FEE_BASIS_POINTS = 20;

    function setUp() public override {
        super.setUp();
        _mintTicker(MINT_TOKEN_AMOUNT, PRICE_IDR);

        idrxToken.mint(trader, 1_000_000_000);
        PulsarStock stock = _stock();
        vm.prank(address(protocol));
        stock.mint(trader, 10_000e18, bytes32(0));

        vm.startPrank(trader);
        idrxToken.approve(address(swapRouter), type(uint256).max);
        stock.approve(address(swapRouter), type(uint256).max);
        idrxToken.approve(address(protocol), type(uint256).max);
        vm.stopPrank();
    }

    function test_swap_buyExactInputPaysFeeOnIdrxIn() public {
        (uint256 idrxSpent,, uint256 fee) = _directSwap(true, -int256(1_000_000));

        assertEq(idrxSpent, 1_000_000);
        assertEq(fee, 1_000_000 * TOTAL_FEE_BASIS_POINTS / 10_000);
    }

    function test_swap_buyExactOutputPaysFeeOnIdrxIn() public {
        (uint256 idrxSpent, uint256 stockMoved, uint256 fee) = _directSwap(true, int256(10e18));

        assertEq(stockMoved, 10e18);
        assertApproxEqAbs(fee, (idrxSpent - fee) * TOTAL_FEE_BASIS_POINTS / 10_000, 1);
    }

    function test_swap_sellExactInputPaysFeeOnIdrxOut() public {
        (uint256 idrxReceived, uint256 stockMoved, uint256 fee) = _directSwap(false, -int256(10e18));

        assertEq(stockMoved, 10e18);
        assertApproxEqAbs(fee, (idrxReceived + fee) * TOTAL_FEE_BASIS_POINTS / 10_000, 1);
    }

    function test_swap_sellExactOutputPaysFeeOnIdrxOut() public {
        (uint256 idrxReceived,, uint256 fee) = _directSwap(false, int256(1_000_000));

        assertEq(idrxReceived, 1_000_000);
        assertEq(fee, 1_000_000 * TOTAL_FEE_BASIS_POINTS / 10_000);
    }

    function test_swap_feesSplitTradeAndLiquidity() public {
        _directSwap(true, -int256(1_000_000));

        assertEq(hook.accruedTradeFees(), 1_000_000 * TRADE_FEE_BASIS_POINTS / 10_000);
        assertEq(hook.accruedLiquidityFees(), 1_000_000 * (TOTAL_FEE_BASIS_POINTS - TRADE_FEE_BASIS_POINTS) / 10_000);
    }

    function test_swap_directPoolManagerSwapPaysSameAsProtocolSwap() public {
        uint256 snapshot = vm.snapshotState();
        (uint256 directSpent, uint256 directStock, uint256 directFee) = _directSwap(true, -int256(1_000_000));
        vm.revertToState(snapshot);

        PulsarStock stock = _stock();
        uint256 stockBefore = stock.balanceOf(trader);
        vm.prank(trader);
        protocol.swap(TICKER, 1_000_000, 1, true);

        assertEq(directSpent, 1_000_000);
        assertEq(stock.balanceOf(trader) - stockBefore, directStock, "same output on both venues");
        assertEq(hook.accruedTradeFees() + hook.accruedLiquidityFees(), directFee, "same fee on both venues");
    }

    function test_swap_revertsWhenHookPaused() public {
        vm.prank(custodians[0]);
        protocol.pauseHook();

        PoolKey memory key = _poolKey();
        bool zeroForOne = _idrxIsCurrency0();
        SwapParams memory parameters = SwapParams({
            zeroForOne: zeroForOne,
            amountSpecified: -int256(1_000_000),
            sqrtPriceLimitX96: zeroForOne ? TickMath.MIN_SQRT_PRICE + 1 : TickMath.MAX_SQRT_PRICE - 1
        });
        PoolSwapTest.TestSettings memory settings = PoolSwapTest.TestSettings({takeClaims: false, settleUsingBurn: false});

        vm.prank(trader);
        vm.expectRevert();
        swapRouter.swap(key, parameters, settings, "");
    }

    function test_withdrawFees_returnsTradeAndLiquiditySeparately() public {
        _directSwap(true, -int256(1_000_000));
        uint256 tradeFees = hook.accruedTradeFees();
        uint256 liquidityFees = hook.accruedLiquidityFees();

        protocol.collectFees();

        assertEq(protocol.accumulatedTradeFees(), tradeFees);
        assertEq(protocol.accumulatedLiquidityFees(), liquidityFees);
        assertEq(hook.accruedTradeFees(), 0);
        assertEq(idrxToken.balanceOf(address(protocol)), tradeFees + liquidityFees, "claims redeemed for IDRX");
    }

    function test_withdrawFees_onlyFeeConfig() public {
        vm.expectRevert(abi.encodeWithSelector(PulsarSwapHook.NotFeeConfig.selector, address(this)));
        hook.withdrawFees();
    }

    function test_registerPool_onlyFeeConfig() public {
        PoolKey memory key = _poolKey();
        vm.expectRevert(abi.encodeWithSelector(PulsarSwapHook.NotFeeConfig.selector, address(this)));
        hook.registerPool(key, "FAKE");
    }

    function _directSwap(bool buyStock, int256 amountSpecified)
        internal
        returns (uint256 idrxMoved, uint256 stockMoved, uint256 fee)
    {
        PoolKey memory key = _poolKey();
        bool zeroForOne = buyStock == _idrxIsCurrency0();
        PulsarStock stock = _stock();

        uint256 idrxBefore = idrxToken.balanceOf(trader);
        uint256 stockBefore = stock.balanceOf(trader);
        uint256 feesBefore = hook.accruedTradeFees() + hook.accruedLiquidityFees();

        vm.prank(trader);
        swapRouter.swap(
            key,
            SwapParams({
                zeroForOne: zeroForOne,
                amountSpecified: amountSpecified,
                sqrtPriceLimitX96: zeroForOne ? TickMath.MIN_SQRT_PRICE + 1 : TickMath.MAX_SQRT_PRICE - 1
            }),
            PoolSwapTest.TestSettings({takeClaims: false, settleUsingBurn: false}),
            ""
        );

        uint256 idrxAfter = idrxToken.balanceOf(trader);
        uint256 stockAfter = stock.balanceOf(trader);
        idrxMoved = buyStock ? idrxBefore - idrxAfter : idrxAfter - idrxBefore;
        stockMoved = buyStock ? stockAfter - stockBefore : stockBefore - stockAfter;
        fee = hook.accruedTradeFees() + hook.accruedLiquidityFees() - feesBefore;
    }
}

contract PulsarSwapHookIdrxCurrency0Test is PulsarSwapHookTestBase {
    function _deployIdrx() internal override returns (IDRX) {
        address target = address(0x0000000000000000000000000000000000001000);
        deployCodeTo("IDRX.sol:IDRX", abi.encode(address(this)), target);
        return IDRX(target);
    }

    function test_tokenOrder() public view {
        assertTrue(_idrxIsCurrency0());
    }
}

contract PulsarSwapHookIdrxCurrency1Test is PulsarSwapHookTestBase {
    function _deployIdrx() internal override returns (IDRX) {
        address target = address(0xfFfffFFFfffFFfFFFFffFFFFffffFfFFFFff0000);
        deployCodeTo("IDRX.sol:IDRX", abi.encode(address(this)), target);
        return IDRX(target);
    }

    function test_tokenOrder() public view {
        assertFalse(_idrxIsCurrency0());
    }
}
