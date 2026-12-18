// SPDX-License-Identifier: MIT
pragma solidity ^0.8.26;

import {IAccessControl} from "@openzeppelin/contracts/access/IAccessControl.sol";
import {PausableUpgradeable} from "@openzeppelin/contracts-upgradeable/utils/PausableUpgradeable.sol";
import {IPoolManager} from "@uniswap/v4-core/src/interfaces/IPoolManager.sol";
import {PoolKey} from "@uniswap/v4-core/src/types/PoolKey.sol";
import {PoolIdLibrary} from "@uniswap/v4-core/src/types/PoolId.sol";
import {StateLibrary} from "@uniswap/v4-core/src/libraries/StateLibrary.sol";
import {ModifyLiquidityParams} from "@uniswap/v4-core/src/types/PoolOperation.sol";
import {PoolModifyLiquidityTest} from "@uniswap/v4-core/src/test/PoolModifyLiquidityTest.sol";
import {PoolDonateTest} from "@uniswap/v4-core/src/test/PoolDonateTest.sol";
import {IHooks} from "@uniswap/v4-core/src/interfaces/IHooks.sol";
import {Hooks} from "@uniswap/v4-core/src/libraries/Hooks.sol";
import {CustomRevert} from "@uniswap/v4-core/src/libraries/CustomRevert.sol";
import {PoolId} from "@uniswap/v4-core/src/types/PoolId.sol";
import {PulsarSwapHook} from "../src/hooks/PulsarSwapHook.sol";
import {PulsarProtocol} from "../src/PulsarProtocol.sol";
import {PulsarProtocolStorage} from "../src/PulsarProtocolStorage.sol";
import {PulsarStock} from "../src/PulsarStock.sol";
import {PulsarFixture} from "./utils/PulsarFixture.sol";

contract PulsarProtocolTest is PulsarFixture {
    using PoolIdLibrary for PoolKey;
    using StateLibrary for IPoolManager;

    function test_initialize_setsRolesAndInitialFees() public view {
        assertTrue(protocol.hasRole(protocol.DEFAULT_ADMIN_ROLE(), timelock));
        assertTrue(protocol.hasRole(protocol.GUARDIAN_ROLE(), guardian));
        assertTrue(protocol.hasRole(protocol.CUSTODIAN_ROLE(), custodians[4]));
        assertFalse(protocol.hasRole(protocol.DEFAULT_ADMIN_ROLE(), address(this)));
        assertEq(protocol.tradeFeeBasisPoints(), 20);
        assertEq(protocol.liquidityFeeBasisPoints(), 30);
        assertEq(protocol.redeemFeeBasisPoints(), 50);
        assertEq(protocol.treasury(), treasury);
    }

    function test_executeMint_createsPoolWithZeroLiquidityFeeAndGate() public {
        _mintTicker(MINT_TOKEN_AMOUNT, PRICE_IDR);

        PoolKey memory key = _poolKey();
        assertEq(key.fee, 0, "pool LP fee is 0");
        assertEq(address(key.hooks), address(hook));
        (uint160 sqrtPriceX96,,,) = IPoolManager(address(poolManager)).getSlot0(key.toId());
        assertGt(sqrtPriceX96, 0);
        assertEq(protocol.quoteStockToIdrx(TICKER, 1e18), PRICE_IDR * 100 - 1, "spot price matches 184 IDR");
    }

    function test_executeMint_refundsUnusedIdrxAndStock() public {
        uint256 proposalId = _requestMint(MINT_TOKEN_AMOUNT, PRICE_IDR);
        _approveBy(proposalId, 1);
        _approveBy(proposalId, 2);
        _executeMint(proposalId, custodians[0]);

        PulsarStock stock = _stock();
        uint256 poolIdrx = idrxToken.balanceOf(address(poolManager));
        uint256 poolStock = stock.balanceOf(address(poolManager));

        assertEq(poolIdrx + idrxToken.balanceOf(custodians[0]), _idrxFor(MINT_TOKEN_AMOUNT, PRICE_IDR));
        assertEq(poolStock + stock.balanceOf(custodians[0]), MINT_TOKEN_AMOUNT);
        assertEq(idrxToken.balanceOf(address(protocol)), 0, "proxy keeps no IDRX");
        assertEq(stock.balanceOf(address(protocol)), 0, "proxy keeps no stock");
    }

    function test_executeMint_burnsNothing() public {
        _mintTicker(MINT_TOKEN_AMOUNT, PRICE_IDR);
        assertEq(_stock().totalSupply(), MINT_TOKEN_AMOUNT);

        _mintTicker(MINT_TOKEN_AMOUNT, PRICE_IDR);
        assertEq(_stock().totalSupply(), 2 * MINT_TOKEN_AMOUNT);
    }

    function test_executeMint_byNonRequesterAfterThreshold() public {
        uint256 proposalId = _requestMint(MINT_TOKEN_AMOUNT, PRICE_IDR);
        _approveBy(proposalId, 1);
        _approveBy(proposalId, 2);

        _executeMint(proposalId, custodians[3]);
        (,,,,,,,,,,,, bool executed,,) = protocol.proposals(proposalId);
        assertTrue(executed);
    }

    function test_executeMint_revertsBelowThreshold() public {
        uint256 proposalId = _requestMint(MINT_TOKEN_AMOUNT, PRICE_IDR);
        _approveBy(proposalId, 1);

        vm.prank(custodians[0]);
        vm.expectRevert(abi.encodeWithSelector(PulsarProtocolStorage.ThresholdNotMet.selector, proposalId, 2, 3));
        protocol.executeMint(proposalId);
    }

    function test_executeMint_revertsWhenPriceMoved() public {
        _mintTicker(MINT_TOKEN_AMOUNT, PRICE_IDR);

        uint256 proposalId = _requestMint(MINT_TOKEN_AMOUNT, 200);
        _approveBy(proposalId, 1);
        _approveBy(proposalId, 2);

        (,,,, uint256 idrxAmount,,,,,,,,,,) = protocol.proposals(proposalId);
        idrxToken.mint(custodians[0], idrxAmount);
        vm.startPrank(custodians[0]);
        idrxToken.approve(address(protocol), idrxAmount);
        vm.expectPartialRevert(PulsarProtocolStorage.PoolPriceOutOfBounds.selector);
        protocol.executeMint(proposalId);
        vm.stopPrank();
    }

    function test_requestMint_revertsOnMetadataMismatch() public {
        _mintTicker(MINT_TOKEN_AMOUNT, PRICE_IDR);

        vm.prank(custodians[0]);
        vm.expectRevert(abi.encodeWithSelector(PulsarProtocolStorage.StockMetadataMismatch.selector, TICKER));
        protocol.requestMint(TICKER, "Other Name", IDX_TICKER, 1e18, 18400, bytes32(0), 2 ** 96, 2 ** 95, 2 ** 97);
    }

    function test_requestMint_revertsOnInvalidSqrtPrice() public {
        vm.prank(custodians[0]);
        vm.expectRevert(abi.encodeWithSelector(PulsarProtocolStorage.InvalidSqrtPrice.selector, uint160(1)));
        protocol.requestMint(TICKER, STOCK_NAME, IDX_TICKER, 1e18, 18400, bytes32(0), 1, 1, 2 ** 97);
    }

    function test_stockAddress_isCreate2FromTicker() public {
        _mintTicker(MINT_TOKEN_AMOUNT, PRICE_IDR);

        bytes memory initCode = abi.encodePacked(
            type(PulsarStock).creationCode, abi.encode(STOCK_NAME, TICKER, IDX_TICKER, address(protocol))
        );
        address expected = vm.computeCreate2Address(keccak256(bytes(TICKER)), keccak256(initCode), address(protocol));
        assertEq(protocol.stocks(TICKER), expected);
    }

    function test_rejectMint_revertsAfterApprove() public {
        uint256 proposalId = _requestMint(MINT_TOKEN_AMOUNT, PRICE_IDR);
        _approveBy(proposalId, 1);

        vm.prank(custodians[1]);
        vm.expectRevert(abi.encodeWithSelector(PulsarProtocolStorage.AlreadyVoted.selector, proposalId, custodians[1]));
        protocol.rejectMint(proposalId);
    }

    function test_approveMint_revertsAfterReject() public {
        uint256 proposalId = _requestMint(MINT_TOKEN_AMOUNT, PRICE_IDR);
        vm.prank(custodians[1]);
        protocol.rejectMint(proposalId);

        vm.prank(custodians[1]);
        vm.expectRevert(abi.encodeWithSelector(PulsarProtocolStorage.AlreadyVoted.selector, proposalId, custodians[1]));
        protocol.approveMint(proposalId);
    }

    function test_executeRejectMint_byAnyCustodian() public {
        uint256 proposalId = _requestMint(MINT_TOKEN_AMOUNT, PRICE_IDR);
        for (uint256 index = 1; index <= 3; index++) {
            vm.prank(custodians[index]);
            protocol.rejectMint(proposalId);
        }

        vm.prank(custodians[4]);
        protocol.executeRejectMint(proposalId);

        (,,,,,,,,,,,,, bool rejected,) = protocol.proposals(proposalId);
        assertTrue(rejected);
        assertFalse(protocol.hasPendingRequest(TICKER));

        vm.prank(custodians[0]);
        vm.expectRevert(abi.encodeWithSelector(PulsarProtocolStorage.ProposalClosed.selector, proposalId));
        protocol.executeMint(proposalId);
    }

    function test_requestRedeem_revertsWhenFeeAboveMaximum() public {
        _mintTicker(MINT_TOKEN_AMOUNT, PRICE_IDR);
        _giveTraderStock(10e18);
        vm.prank(custodians[0]);
        protocol.approveKYC(trader);

        uint256 fee = protocol.quoteStockToIdrx(TICKER, 10e18) * 50 / 10_000;
        PulsarStock stock = _stock();
        vm.startPrank(trader);
        stock.approve(address(protocol), 10e18);
        idrxToken.approve(address(protocol), fee);
        vm.expectRevert(abi.encodeWithSelector(PulsarProtocolStorage.RedeemFeeTooHigh.selector, fee, fee - 1));
        protocol.requestRedeem(TICKER, 10e18, fee - 1);
        vm.stopPrank();
    }

    function test_executeRedeem_byNonInitiatorAfterThreshold() public {
        _mintTicker(MINT_TOKEN_AMOUNT, PRICE_IDR);
        uint256 requestId = _requestRedeem(10e18);
        uint256 supplyBefore = _stock().totalSupply();

        for (uint256 index = 0; index < 3; index++) {
            vm.prank(custodians[index]);
            protocol.approveRedeem(requestId);
        }
        vm.prank(custodians[4]);
        protocol.executeRedeem(requestId);

        assertEq(_stock().totalSupply(), supplyBefore - 10e18);
        (,,, uint256 feeIdrx,,,,,) = protocol.redeemRequests(requestId);
        assertEq(protocol.accumulatedTradeFees(), feeIdrx);
    }

    function test_rejectRedeem_revertsAfterApprove() public {
        _mintTicker(MINT_TOKEN_AMOUNT, PRICE_IDR);
        uint256 requestId = _requestRedeem(10e18);

        vm.startPrank(custodians[0]);
        protocol.approveRedeem(requestId);
        vm.expectRevert(abi.encodeWithSelector(PulsarProtocolStorage.AlreadyVoted.selector, requestId, custodians[0]));
        protocol.rejectRedeem(requestId);
        vm.stopPrank();
    }

    function test_executeReject_returnsStockAndFee() public {
        _mintTicker(MINT_TOKEN_AMOUNT, PRICE_IDR);
        uint256 requestId = _requestRedeem(10e18);
        uint256 stockBefore = _stock().balanceOf(trader);
        uint256 idrxBefore = idrxToken.balanceOf(trader);

        for (uint256 index = 0; index < 3; index++) {
            vm.prank(custodians[index]);
            protocol.rejectRedeem(requestId);
        }
        vm.prank(custodians[3]);
        protocol.executeReject(requestId);

        assertEq(_stock().balanceOf(trader), stockBefore + 10e18);
        assertEq(idrxToken.balanceOf(trader), idrxBefore + _lastRedeemFee(requestId));
    }

    function test_swap_throughProtocolPaysFeesInIdrx() public {
        _mintTicker(MINT_TOKEN_AMOUNT, PRICE_IDR);
        idrxToken.mint(trader, 1_000_000);

        vm.startPrank(trader);
        idrxToken.approve(address(protocol), 1_000_000);
        protocol.swap(TICKER, 1_000_000, 1, true);
        vm.stopPrank();

        assertEq(hook.accruedTradeFees(), 2_000);
        assertEq(hook.accruedLiquidityFees(), 3_000);
        assertGt(_stock().balanceOf(trader), 0);
    }

    function test_addLiquidity_revertsForNonProtocolSender() public {
        _mintTicker(MINT_TOKEN_AMOUNT, PRICE_IDR);
        PoolKey memory key = _poolKey();
        PoolModifyLiquidityTest liquidityRouter = new PoolModifyLiquidityTest(IPoolManager(address(poolManager)));

        vm.expectRevert();
        liquidityRouter.modifyLiquidity(
            key, ModifyLiquidityParams({tickLower: -600, tickUpper: 600, liquidityDelta: 1e18, salt: 0}), ""
        );
    }

    function test_initialize_revertsForNonProtocolSender() public {
        _mintTicker(MINT_TOKEN_AMOUNT, PRICE_IDR);
        PoolKey memory key = _poolKey();
        key.tickSpacing = 10;

        vm.expectRevert();
        poolManager.initialize(key, 2 ** 96);
    }

    function test_addLiquidity_revertsOutsideBounds() public {
        _mintTicker(MINT_TOKEN_AMOUNT, PRICE_IDR);
        uint160 farPrice = _canonicalSqrtPrice(_idrxFor(1e18, 300), 1e18);
        _fundCustodian(custodians[0], 1_000_000, 1e18);

        vm.prank(custodians[0]);
        vm.expectPartialRevert(PulsarProtocolStorage.PoolPriceOutOfBounds.selector);
        protocol.addLiquidity(TICKER, 1_000_000, 1e18, farPrice, farPrice + 1);
    }

    function test_addLiquidity_accruesNoFeeAfterSwaps() public {
        _mintTicker(MINT_TOKEN_AMOUNT, PRICE_IDR);
        idrxToken.mint(trader, 10_000_000);
        vm.startPrank(trader);
        idrxToken.approve(address(protocol), 10_000_000);
        protocol.swap(TICKER, 10_000_000, 1, true);
        vm.stopPrank();

        uint256 poolIdrxBefore = idrxToken.balanceOf(address(poolManager));
        vm.prank(custodians[0]);
        protocol.emergencyWithdraw(TICKER);
        uint256 recovered = idrxToken.balanceOf(treasury);

        assertLe(poolIdrxBefore - recovered, hook.accruedTradeFees() + hook.accruedLiquidityFees() + 1);
    }

    function test_emergencyWithdraw_succeedsWhenHookAlreadyPaused() public {
        _mintTicker(MINT_TOKEN_AMOUNT, PRICE_IDR);

        vm.prank(custodians[1]);
        protocol.pauseHook();
        vm.prank(custodians[2]);
        protocol.emergencyWithdraw(TICKER);

        assertGt(idrxToken.balanceOf(treasury), 0, "recovered IDRX goes to treasury");
        assertGt(_stock().balanceOf(treasury), 0, "recovered stock goes to treasury");
    }

    function test_distributeFees_tradeFeesSplitEqually() public {
        _mintTicker(MINT_TOKEN_AMOUNT, PRICE_IDR);
        vm.prank(guardian);
        protocol.setLiquidityFeeBasisPoints(0);
        _swapAndCollect(10_000_000);

        uint256 tradeFees = protocol.accumulatedTradeFees();
        uint256 custodianPart = tradeFees - tradeFees * 3_000 / 10_000;
        uint256 share = custodianPart / 3;
        uint256[5] memory before = _custodianBalances();

        _distribute();

        for (uint256 index = 0; index < 3; index++) {
            assertEq(_idrx(custodians[index]) - before[index], share, "voters share equally");
        }
        assertEq(_idrx(custodians[3]), before[3], "never voted: not on the roster");
        assertEq(_idrx(treasury), tradeFees - share * 3);
    }

    function test_distributeFees_liquidityFeesSplitByPoints() public {
        _mintTicker(MINT_TOKEN_AMOUNT, PRICE_IDR);
        uint256 secondProposal = _requestMint(MINT_TOKEN_AMOUNT, PRICE_IDR);
        _approveBy(secondProposal, 1);
        _approveBy(secondProposal, 3);
        _executeMint(secondProposal, custodians[0]);

        assertEq(protocol.activityPoints(0, custodians[0]), 2);
        assertEq(protocol.activityPoints(0, custodians[1]), 2);
        assertEq(protocol.activityPoints(0, custodians[2]), 1);
        assertEq(protocol.activityPoints(0, custodians[3]), 1);
        assertEq(protocol.totalActivityPoints(0), 6);

        _swapAndCollect(10_000_000);
        uint256 tradeFees = protocol.accumulatedTradeFees();
        uint256 liquidityFees = protocol.accumulatedLiquidityFees();
        uint256 tradeShare = (tradeFees - tradeFees * 3_000 / 10_000) / 4;
        uint256 liquidityPart = liquidityFees - liquidityFees * 2_000 / 10_000;
        uint256[5] memory before = _custodianBalances();

        _distribute();

        assertEq(_idrx(custodians[0]) - before[0], tradeShare + liquidityPart * 2 / 6);
        assertEq(_idrx(custodians[1]) - before[1], tradeShare + liquidityPart * 2 / 6);
        assertEq(_idrx(custodians[2]) - before[2], tradeShare + liquidityPart * 1 / 6);
        assertEq(_idrx(custodians[3]) - before[3], tradeShare + liquidityPart * 1 / 6);
        assertEq(protocol.activityPeriod(), 1);
    }

    function test_distributeFees_carriesLiquidityFeesWithoutPoints() public {
        _mintTicker(MINT_TOKEN_AMOUNT, PRICE_IDR);
        _swapAndCollect(10_000_000);
        _distribute();

        _swapAndCollect(10_000_000);
        uint256 liquidityFees = protocol.accumulatedLiquidityFees();
        uint256 custodianPart = liquidityFees - liquidityFees * 2_000 / 10_000;
        uint256 treasuryBefore = _idrx(treasury);

        _distribute();

        assertEq(protocol.carriedLiquidityFees(), custodianPart, "no points this period: custodian part carried");
        assertGe(_idrx(treasury) - treasuryBefore, liquidityFees * 2_000 / 10_000);
    }

    function test_distributeFees_revokedCustodianGetsNothing() public {
        _mintTicker(MINT_TOKEN_AMOUNT, PRICE_IDR);
        _swapAndCollect(10_000_000);

        vm.prank(guardian);
        protocol.revokeCustodian(custodians[2]);

        uint256 before = _idrx(custodians[2]);
        _distribute();
        assertEq(_idrx(custodians[2]), before);
    }

    function test_distributeFees_tradeFeesGoToTreasuryWhenNoCustodianHoldsRole() public {
        _mintTicker(MINT_TOKEN_AMOUNT, PRICE_IDR);
        _swapAndCollect(10_000_000);

        vm.startPrank(guardian);
        for (uint256 index = 0; index < 5; index++) {
            protocol.revokeCustodian(custodians[index]);
        }
        vm.stopPrank();

        uint256 tradeFees = protocol.accumulatedTradeFees();
        uint256 liquidityFees = protocol.accumulatedLiquidityFees();
        _distribute();

        assertEq(_idrx(treasury), tradeFees + liquidityFees * 2_000 / 10_000);
        assertEq(protocol.carriedLiquidityFees(), liquidityFees - liquidityFees * 2_000 / 10_000);
    }

    function testFuzz_distributeFees_paysOutOrCarriesEveryUnit(uint256 swapAmount) public {
        swapAmount = bound(swapAmount, 10_000, 1_000_000_000);
        _mintTicker(MINT_TOKEN_AMOUNT, PRICE_IDR);
        _swapAndCollect(swapAmount);

        uint256 total = protocol.accumulatedTradeFees() + protocol.accumulatedLiquidityFees();
        uint256 protocolBefore = _idrx(address(protocol));
        _distribute();

        assertEq(protocolBefore - _idrx(address(protocol)) + protocol.carriedLiquidityFees(), total);
        assertEq(_idrx(address(protocol)), protocol.carriedLiquidityFees());
    }

    function test_guardian_unpausesWithoutDelay() public {
        vm.prank(custodians[0]);
        protocol.pause();
        vm.prank(guardian);
        protocol.unpause();
        assertFalse(protocol.paused());

        vm.prank(custodians[0]);
        protocol.pauseHook();
        vm.prank(guardian);
        protocol.unpauseHook();
        assertFalse(hook.paused());
    }

    function test_guardian_revokesCustodianWithoutDelay() public {
        vm.prank(guardian);
        protocol.revokeCustodian(custodians[1]);
        assertFalse(protocol.hasRole(protocol.CUSTODIAN_ROLE(), custodians[1]));

        vm.prank(guardian);
        vm.expectRevert(abi.encodeWithSelector(PulsarProtocolStorage.NotCustodian.selector, custodians[1]));
        protocol.revokeCustodian(custodians[1]);
    }

    function test_guardian_cannotGrantRole() public {
        bytes32 custodianRole = protocol.CUSTODIAN_ROLE();
        bytes32 adminRole = protocol.DEFAULT_ADMIN_ROLE();
        vm.prank(guardian);
        vm.expectRevert(
            abi.encodeWithSelector(IAccessControl.AccessControlUnauthorizedAccount.selector, guardian, adminRole)
        );
        protocol.grantRole(custodianRole, guardian);
    }

    function test_guardian_cannotUpgrade() public {
        address newImplementation = address(new PulsarProtocol());
        bytes32 adminRole = protocol.DEFAULT_ADMIN_ROLE();
        vm.prank(guardian);
        vm.expectRevert(
            abi.encodeWithSelector(IAccessControl.AccessControlUnauthorizedAccount.selector, guardian, adminRole)
        );
        protocol.upgradeToAndCall(newImplementation, "");
    }

    function test_guardian_cannotRaiseFees() public {
        vm.prank(guardian);
        vm.expectRevert(abi.encodeWithSelector(PulsarProtocolStorage.FeeChangeNotAllowed.selector, guardian));
        protocol.setTradeFeeBasisPoints(21);
    }

    function test_guardian_lowersFeesWithoutDelay() public {
        vm.startPrank(guardian);
        protocol.setTradeFeeBasisPoints(10);
        protocol.setLiquidityFeeBasisPoints(25);
        protocol.setRedeemFeeBasisPoints(40);
        vm.stopPrank();

        assertEq(protocol.tradeFeeBasisPoints(), 10);
        assertEq(protocol.liquidityFeeBasisPoints(), 25);
        assertEq(protocol.redeemFeeBasisPoints(), 40);
    }

    function test_admin_raisesFeesWithinCap() public {
        vm.startPrank(timelock);
        protocol.setLiquidityFeeBasisPoints(50);
        vm.expectRevert(abi.encodeWithSelector(PulsarProtocolStorage.FeeAboveMaximum.selector, uint256(1_001)));
        protocol.setTradeFeeBasisPoints(951);
        vm.stopPrank();

        assertEq(protocol.liquidityFeeBasisPoints(), 50);
    }

    function test_custodian_cannotChangeFees() public {
        vm.prank(custodians[0]);
        vm.expectRevert(abi.encodeWithSelector(PulsarProtocolStorage.FeeChangeNotAllowed.selector, custodians[0]));
        protocol.setTradeFeeBasisPoints(10);
    }

    function test_setTreasury_revertsOnZero() public {
        vm.prank(timelock);
        vm.expectRevert(PulsarProtocolStorage.InvalidAddress.selector);
        protocol.setTreasury(address(0));
    }

    function test_unpause_revertsForCustodian() public {
        vm.startPrank(custodians[0]);
        protocol.pause();
        vm.expectRevert();
        protocol.unpause();
        vm.stopPrank();
        assertTrue(PausableUpgradeable(address(protocol)).paused());
    }

    function test_requestMint_givesNoActivityPoint() public {
        _requestMint(MINT_TOKEN_AMOUNT, PRICE_IDR);

        assertEq(protocol.activityPoints(0, custodians[0]), 0);
        assertEq(protocol.totalActivityPoints(0), 0);
    }

    function test_requestMint_addsRequesterToRoster() public {
        _requestMint(MINT_TOKEN_AMOUNT, PRICE_IDR);

        assertTrue(protocol.isActiveCustodian(custodians[0]));
    }

    function test_distributeFees_revertsForNonGuardian() public {
        _mintTicker(MINT_TOKEN_AMOUNT, PRICE_IDR);
        _swapAndCollect(10_000_000);
        bytes32 guardianRole = protocol.GUARDIAN_ROLE();

        vm.prank(custodians[0]);
        vm.expectRevert(
            abi.encodeWithSelector(IAccessControl.AccessControlUnauthorizedAccount.selector, custodians[0], guardianRole)
        );
        protocol.distributeFees();
    }

    function test_distributeFees_byGuardian() public {
        _mintTicker(MINT_TOKEN_AMOUNT, PRICE_IDR);
        _swapAndCollect(10_000_000);

        _distribute();

        assertEq(protocol.activityPeriod(), 1);
        assertEq(protocol.accumulatedTradeFees(), 0);
        assertEq(protocol.accumulatedLiquidityFees(), 0);
    }

    function test_donate_reverts() public {
        _mintTicker(MINT_TOKEN_AMOUNT, PRICE_IDR);
        PoolDonateTest donateRouter = new PoolDonateTest(IPoolManager(address(poolManager)));
        PoolKey memory key = _poolKey();

        vm.expectRevert(
            abi.encodeWithSelector(
                CustomRevert.WrappedError.selector,
                address(hook),
                IHooks.beforeDonate.selector,
                abi.encodeWithSelector(PulsarSwapHook.DonationsDisabled.selector),
                abi.encodePacked(Hooks.HookCallFailed.selector)
            )
        );
        donateRouter.donate(key, 1_000, 1_000, "");
    }

    function test_emergencyWithdraw_locksPool() public {
        _mintTicker(MINT_TOKEN_AMOUNT, PRICE_IDR);

        vm.prank(custodians[0]);
        protocol.emergencyWithdraw(TICKER);

        assertTrue(hook.poolLocked(_poolKey().toId()));
    }

    function test_swap_revertsOnLockedPoolAfterUnpause() public {
        _mintTicker(MINT_TOKEN_AMOUNT, PRICE_IDR);
        vm.prank(custodians[0]);
        protocol.emergencyWithdraw(TICKER);
        vm.prank(guardian);
        protocol.unpauseHook();

        PoolId poolId = _poolKey().toId();
        idrxToken.mint(trader, 1_000_000);
        vm.startPrank(trader);
        idrxToken.approve(address(protocol), 1_000_000);
        vm.expectRevert(
            abi.encodeWithSelector(
                CustomRevert.WrappedError.selector,
                address(hook),
                IHooks.beforeSwap.selector,
                abi.encodeWithSelector(PulsarSwapHook.PoolLocked.selector, poolId),
                abi.encodePacked(Hooks.HookCallFailed.selector)
            )
        );
        protocol.swap(TICKER, 1_000_000, 1, true);
        vm.stopPrank();
    }

    function test_addLiquidity_unlocksPool() public {
        _mintTicker(MINT_TOKEN_AMOUNT, PRICE_IDR);
        vm.prank(custodians[0]);
        protocol.emergencyWithdraw(TICKER);
        vm.prank(guardian);
        protocol.unpauseHook();

        PoolKey memory key = _poolKey();
        (uint160 sqrtPriceX96,,,) = IPoolManager(address(poolManager)).getSlot0(key.toId());
        uint256 stockAmount = 1_000e18;
        uint256 idrxAmount = _idrxFor(stockAmount, PRICE_IDR) * 2;
        idrxToken.mint(custodians[1], idrxAmount);
        PulsarStock stock = _stock();
        vm.prank(address(protocol));
        stock.mint(custodians[1], stockAmount, bytes32(0));

        vm.startPrank(custodians[1]);
        idrxToken.approve(address(protocol), idrxAmount);
        stock.approve(address(protocol), stockAmount);
        protocol.addLiquidity(
            TICKER,
            idrxAmount,
            stockAmount,
            uint160(uint256(sqrtPriceX96) * 99 / 100),
            uint160(uint256(sqrtPriceX96) * 101 / 100)
        );
        vm.stopPrank();

        assertFalse(hook.poolLocked(key.toId()));

        idrxToken.mint(trader, 1_000_000);
        vm.startPrank(trader);
        idrxToken.approve(address(protocol), 1_000_000);
        protocol.swap(TICKER, 1_000_000, 1, true);
        vm.stopPrank();
        assertGt(stock.balanceOf(trader), 0, "pool trades again");
    }

    function test_lockPool_onlyFeeConfig() public {
        _mintTicker(MINT_TOKEN_AMOUNT, PRICE_IDR);
        PoolKey memory key = _poolKey();

        vm.prank(trader);
        vm.expectRevert(abi.encodeWithSelector(PulsarSwapHook.NotFeeConfig.selector, trader));
        hook.lockPool(key);
    }

    function test_executeMint_emitsLeftoverReturned() public {
        _mintTicker(MINT_TOKEN_AMOUNT, PRICE_IDR);
        idrxToken.mint(trader, 1_000_000);
        vm.startPrank(trader);
        idrxToken.approve(address(protocol), 1_000_000);
        protocol.swap(TICKER, 1_000_000, 1, true);
        vm.stopPrank();

        uint256 proposalId = _requestMint(MINT_TOKEN_AMOUNT, PRICE_IDR);
        _approveBy(proposalId, 1);
        _approveBy(proposalId, 2);
        (,,,, uint256 idrxAmount,,,,,,,,,,) = protocol.proposals(proposalId);
        idrxToken.mint(custodians[0], idrxAmount);
        uint256 executorStockBefore = _stock().balanceOf(custodians[0]);

        vm.startPrank(custodians[0]);
        idrxToken.approve(address(protocol), idrxAmount);
        vm.expectEmit(true, true, false, false, address(protocol));
        emit PulsarProtocolStorage.MintLeftoverReturned(proposalId, custodians[0], 0, 0);
        protocol.executeMint(proposalId);
        vm.stopPrank();

        assertGt(_stock().balanceOf(custodians[0]), executorStockBefore, "price moved up: leftover stock returned");
    }

    function test_approveMint_revertsAfterExpiry() public {
        uint256 proposalId = _requestMint(MINT_TOKEN_AMOUNT, PRICE_IDR);
        vm.warp(block.timestamp + 7 days + 1);

        vm.prank(custodians[1]);
        vm.expectRevert(abi.encodeWithSelector(PulsarProtocolStorage.ProposalExpired.selector, proposalId));
        protocol.approveMint(proposalId);
    }

    function test_executeMint_revertsAfterExpiry() public {
        uint256 proposalId = _requestMint(MINT_TOKEN_AMOUNT, PRICE_IDR);
        _approveBy(proposalId, 1);
        _approveBy(proposalId, 2);
        vm.warp(block.timestamp + 7 days + 1);

        vm.prank(custodians[0]);
        vm.expectRevert(abi.encodeWithSelector(PulsarProtocolStorage.ProposalExpired.selector, proposalId));
        protocol.executeMint(proposalId);
    }

    function test_closeExpiredMint_freesTicker() public {
        uint256 proposalId = _requestMint(MINT_TOKEN_AMOUNT, PRICE_IDR);
        vm.warp(block.timestamp + 7 days + 1);

        vm.expectEmit(true, true, false, false, address(protocol));
        emit PulsarProtocolStorage.MintExpired(proposalId, custodians[4]);
        vm.prank(custodians[4]);
        protocol.closeExpiredMint(proposalId);

        (,,,,,,,,,,,,, bool rejected,) = protocol.proposals(proposalId);
        assertTrue(rejected);
        assertFalse(protocol.hasPendingRequest(TICKER));
        assertEq(_requestMint(MINT_TOKEN_AMOUNT, PRICE_IDR), proposalId + 1, "ticker is free again");
    }

    function test_closeExpiredMint_revertsBeforeExpiry() public {
        uint256 proposalId = _requestMint(MINT_TOKEN_AMOUNT, PRICE_IDR);
        vm.warp(block.timestamp + 7 days);

        vm.prank(custodians[4]);
        vm.expectRevert(abi.encodeWithSelector(PulsarProtocolStorage.ProposalNotExpired.selector, proposalId));
        protocol.closeExpiredMint(proposalId);
    }

    function test_requestRedeem_setsCreatedAt() public {
        _mintTicker(MINT_TOKEN_AMOUNT, PRICE_IDR);
        uint256 requestId = _requestRedeem(10e18);

        (,,,,,,,, uint64 createdAt) = protocol.redeemRequests(requestId);
        assertEq(createdAt, block.timestamp);
    }

    function test_closeExpiredRedeem_refundsUser() public {
        _mintTicker(MINT_TOKEN_AMOUNT, PRICE_IDR);
        uint256 requestId = _requestRedeem(10e18);
        uint256 stockBefore = _stock().balanceOf(trader);
        uint256 idrxBefore = idrxToken.balanceOf(trader);
        uint256 fee = _lastRedeemFee(requestId);
        vm.warp(block.timestamp + 7 days + 1);

        vm.expectEmit(true, true, false, false, address(protocol));
        emit PulsarProtocolStorage.RedeemExpired(requestId, trader);
        vm.prank(trader);
        protocol.closeExpiredRedeem(requestId);

        assertEq(_stock().balanceOf(trader), stockBefore + 10e18);
        assertEq(idrxToken.balanceOf(trader), idrxBefore + fee);
        (,,,,,, bool processed,,) = protocol.redeemRequests(requestId);
        assertTrue(processed);

        vm.prank(custodians[0]);
        vm.expectRevert(abi.encodeWithSelector(PulsarProtocolStorage.RedeemRequestAlreadyProcessed.selector, requestId));
        protocol.approveRedeem(requestId);
    }

    function test_closeExpiredRedeem_revertsBeforeExpiry() public {
        _mintTicker(MINT_TOKEN_AMOUNT, PRICE_IDR);
        uint256 requestId = _requestRedeem(10e18);
        vm.warp(block.timestamp + 7 days);

        vm.prank(trader);
        vm.expectRevert(abi.encodeWithSelector(PulsarProtocolStorage.RedeemRequestNotExpired.selector, requestId));
        protocol.closeExpiredRedeem(requestId);
    }

    function test_closeExpiredRedeem_byAnyone() public {
        _mintTicker(MINT_TOKEN_AMOUNT, PRICE_IDR);
        uint256 requestId = _requestRedeem(10e18);
        uint256 stockBefore = _stock().balanceOf(trader);
        vm.warp(block.timestamp + 7 days + 1);

        vm.prank(makeAddr("stranger"));
        protocol.closeExpiredRedeem(requestId);

        assertEq(_stock().balanceOf(trader), stockBefore + 10e18, "refund goes to the user, not the caller");
    }

    function test_closeExpiredRedeem_afterSplitVoteAndRevoke() public {
        _mintTicker(MINT_TOKEN_AMOUNT, PRICE_IDR);
        uint256 requestId = _requestRedeem(10e18);
        uint256 stockBefore = _stock().balanceOf(trader);
        vm.prank(custodians[0]);
        protocol.approveRedeem(requestId);
        vm.prank(custodians[1]);
        protocol.approveRedeem(requestId);
        vm.prank(custodians[2]);
        protocol.rejectRedeem(requestId);
        vm.prank(custodians[3]);
        protocol.rejectRedeem(requestId);
        vm.prank(guardian);
        protocol.revokeCustodian(custodians[4]);

        vm.prank(custodians[0]);
        vm.expectRevert(abi.encodeWithSelector(PulsarProtocolStorage.RedeemThresholdNotMet.selector, requestId, 2, 3));
        protocol.executeRedeem(requestId);
        vm.prank(custodians[0]);
        vm.expectRevert(abi.encodeWithSelector(PulsarProtocolStorage.RedeemThresholdNotMet.selector, requestId, 2, 3));
        protocol.executeReject(requestId);

        vm.warp(block.timestamp + 7 days + 1);
        vm.prank(trader);
        protocol.closeExpiredRedeem(requestId);
        assertEq(_stock().balanceOf(trader), stockBefore + 10e18);
    }

    function test_executeMint_ignoresRevokedApproval() public {
        uint256 proposalId = _requestMint(MINT_TOKEN_AMOUNT, PRICE_IDR);
        _approveBy(proposalId, 1);
        _approveBy(proposalId, 2);
        vm.prank(guardian);
        protocol.revokeCustodian(custodians[2]);

        vm.prank(custodians[0]);
        vm.expectRevert(abi.encodeWithSelector(PulsarProtocolStorage.ThresholdNotMet.selector, proposalId, 2, 3));
        protocol.executeMint(proposalId);
    }

    function test_executeRedeem_ignoresRevokedApproval() public {
        _mintTicker(MINT_TOKEN_AMOUNT, PRICE_IDR);
        uint256 requestId = _requestRedeem(10e18);
        for (uint256 index = 0; index < 3; index++) {
            vm.prank(custodians[index]);
            protocol.approveRedeem(requestId);
        }
        vm.prank(guardian);
        protocol.revokeCustodian(custodians[1]);

        vm.prank(custodians[0]);
        vm.expectRevert(abi.encodeWithSelector(PulsarProtocolStorage.RedeemThresholdNotMet.selector, requestId, 2, 3));
        protocol.executeRedeem(requestId);
    }

    function test_executeRejectMint_ignoresRevokedReject() public {
        uint256 proposalId = _requestMint(MINT_TOKEN_AMOUNT, PRICE_IDR);
        for (uint256 index = 1; index <= 3; index++) {
            vm.prank(custodians[index]);
            protocol.rejectMint(proposalId);
        }
        vm.prank(guardian);
        protocol.revokeCustodian(custodians[3]);

        vm.prank(custodians[4]);
        vm.expectRevert(abi.encodeWithSelector(PulsarProtocolStorage.ThresholdNotMet.selector, proposalId, 2, 3));
        protocol.executeRejectMint(proposalId);
    }

    function test_approveMint_givesNoPoint() public {
        uint256 proposalId = _requestMint(MINT_TOKEN_AMOUNT, PRICE_IDR);
        _approveBy(proposalId, 1);

        assertEq(protocol.activityPoints(0, custodians[1]), 0);
        assertEq(protocol.totalActivityPoints(0), 0);
        assertTrue(protocol.isActiveCustodian(custodians[1]));
    }

    function test_executeMint_pointsToWinningApprovers() public {
        uint256 proposalId = _requestMint(MINT_TOKEN_AMOUNT, PRICE_IDR);
        _approveBy(proposalId, 1);
        vm.prank(custodians[3]);
        protocol.rejectMint(proposalId);
        _approveBy(proposalId, 2);
        _executeMint(proposalId, custodians[4]);

        assertEq(protocol.activityPoints(0, custodians[0]), 1);
        assertEq(protocol.activityPoints(0, custodians[1]), 1);
        assertEq(protocol.activityPoints(0, custodians[2]), 1);
        assertEq(protocol.activityPoints(0, custodians[3]), 0, "losing side gets nothing");
        assertEq(protocol.activityPoints(0, custodians[4]), 0, "executing alone gets nothing");
        assertEq(protocol.totalActivityPoints(0), 3);
    }

    function test_executeRejectMint_pointsToRejecters() public {
        uint256 proposalId = _requestMint(MINT_TOKEN_AMOUNT, PRICE_IDR);
        for (uint256 index = 1; index <= 3; index++) {
            vm.prank(custodians[index]);
            protocol.rejectMint(proposalId);
        }
        vm.prank(custodians[4]);
        protocol.executeRejectMint(proposalId);

        assertEq(protocol.activityPoints(0, custodians[0]), 0, "requester on the losing side");
        for (uint256 index = 1; index <= 3; index++) {
            assertEq(protocol.activityPoints(0, custodians[index]), 1);
        }
        assertEq(protocol.totalActivityPoints(0), 3);
    }

    function test_executeRedeem_pointsToApprovers() public {
        _mintTicker(MINT_TOKEN_AMOUNT, PRICE_IDR);
        uint256 requestId = _requestRedeem(10e18);
        vm.prank(custodians[0]);
        protocol.approveRedeem(requestId);
        vm.prank(custodians[1]);
        protocol.approveRedeem(requestId);
        vm.prank(custodians[3]);
        protocol.approveRedeem(requestId);
        vm.prank(custodians[4]);
        protocol.executeRedeem(requestId);

        assertEq(protocol.activityPoints(0, custodians[0]), 2);
        assertEq(protocol.activityPoints(0, custodians[2]), 1, "mint point only");
        assertEq(protocol.activityPoints(0, custodians[3]), 1);
        assertEq(protocol.totalActivityPoints(0), 6);
    }

    function test_closeExpiredMint_givesNoPoint() public {
        uint256 proposalId = _requestMint(MINT_TOKEN_AMOUNT, PRICE_IDR);
        _approveBy(proposalId, 1);
        vm.warp(block.timestamp + 7 days + 1);
        vm.prank(custodians[4]);
        protocol.closeExpiredMint(proposalId);

        assertEq(protocol.totalActivityPoints(0), 0);
    }

    function test_executeMint_belowThresholdKeepsNoPoint() public {
        uint256 proposalId = _requestMint(MINT_TOKEN_AMOUNT, PRICE_IDR);
        _approveBy(proposalId, 1);

        vm.prank(custodians[0]);
        vm.expectRevert(abi.encodeWithSelector(PulsarProtocolStorage.ThresholdNotMet.selector, proposalId, 2, 3));
        protocol.executeMint(proposalId);

        assertEq(protocol.activityPoints(0, custodians[0]), 0);
        assertEq(protocol.totalActivityPoints(0), 0);
    }

    function test_everyOpsStubExistsInOps() public view {
        string memory source = vm.readFile("src/PulsarProtocol.sol");
        string[] memory opsSignatures = vm.parseJsonKeys(
            vm.readFile("out/PulsarProtocolOps.sol/PulsarProtocolOps.json"), ".methodIdentifiers"
        );
        string[] memory chunks = vm.split(source, "    function ");
        uint256 stubCount = 0;

        for (uint256 index = 1; index < chunks.length; index++) {
            string memory chunk = chunks[index];
            uint256 bodyEnd = vm.indexOf(chunk, "}");
            uint256 delegateAt = vm.indexOf(chunk, "_delegateToOps();");
            if (delegateAt == type(uint256).max || delegateAt > bodyEnd) continue;
            if (vm.indexOf(chunk, "_delegateToOps() internal") != type(uint256).max) continue;

            string memory signature = _signatureOf(chunk);
            assertTrue(_contains(opsSignatures, signature), string.concat("missing in Ops: ", signature));
            stubCount++;
        }

        assertEq(stubCount, 22, "stub count");
    }

    function _signatureOf(string memory chunk) internal pure returns (string memory signature) {
        string[] memory nameAndRest = vm.split(chunk, "(");
        string memory parameters = vm.split(nameAndRest[1], ")")[0];
        parameters = vm.replace(parameters, "\n", " ");
        signature = string.concat(nameAndRest[0], "(");

        if (bytes(vm.trim(parameters)).length > 0) {
            string[] memory items = vm.split(parameters, ",");
            for (uint256 index = 0; index < items.length; index++) {
                string memory parameterType = vm.split(vm.trim(items[index]), " ")[0];
                signature = string.concat(signature, index == 0 ? "" : ",", parameterType);
            }
        }

        signature = string.concat(signature, ")");
    }

    function _contains(string[] memory list, string memory item) internal pure returns (bool) {
        for (uint256 index = 0; index < list.length; index++) {
            if (keccak256(bytes(list[index])) == keccak256(bytes(item))) return true;
        }
        return false;
    }

    function _giveTraderStock(uint256 amount) internal {
        uint256 idrxAmount = protocol.quoteStockToIdrx(TICKER, amount) * 2;
        idrxToken.mint(trader, idrxAmount);
        vm.startPrank(trader);
        idrxToken.approve(address(protocol), idrxAmount);
        protocol.swap(TICKER, idrxAmount, amount, true);
        vm.stopPrank();
    }

    function _requestRedeem(uint256 tokenAmount) internal returns (uint256 requestId) {
        _giveTraderStock(tokenAmount);
        vm.prank(custodians[0]);
        protocol.approveKYC(trader);

        uint256 fee = protocol.quoteStockToIdrx(TICKER, tokenAmount) * 50 / 10_000;
        idrxToken.mint(trader, fee);
        PulsarStock stock = _stock();
        vm.startPrank(trader);
        stock.approve(address(protocol), tokenAmount);
        idrxToken.approve(address(protocol), fee);
        protocol.requestRedeem(TICKER, tokenAmount, fee);
        vm.stopPrank();

        requestId = protocol.redeemRequestCount() - 1;
    }

    function _lastRedeemFee(uint256 requestId) internal view returns (uint256 feeIdrx) {
        (,,, feeIdrx,,,,,) = protocol.redeemRequests(requestId);
    }

    function _swapAndCollect(uint256 idrxAmount) internal {
        idrxToken.mint(trader, idrxAmount);
        vm.startPrank(trader);
        idrxToken.approve(address(protocol), idrxAmount);
        protocol.swap(TICKER, idrxAmount, 1, true);
        vm.stopPrank();
        protocol.collectFees();
    }

    function _fundCustodian(address custodian, uint256 idrxAmount, uint256 stockAmount) internal {
        idrxToken.mint(custodian, idrxAmount);
        _giveTraderStock(stockAmount);
        PulsarStock stock = _stock();
        vm.prank(trader);
        stock.transfer(custodian, stockAmount);

        vm.startPrank(custodian);
        idrxToken.approve(address(protocol), idrxAmount);
        stock.approve(address(protocol), stockAmount);
        vm.stopPrank();
    }

    function _distribute() internal {
        vm.prank(guardian);
        protocol.distributeFees();
    }

    function _custodianBalances() internal view returns (uint256[5] memory balances) {
        for (uint256 index = 0; index < 5; index++) {
            balances[index] = _idrx(custodians[index]);
        }
    }

    function _idrx(address account) internal view returns (uint256) {
        return idrxToken.balanceOf(account);
    }
}
