// SPDX-License-Identifier: MIT
pragma solidity ^0.8.26;

import {Test} from "forge-std/Test.sol";
import {IDRX} from "../../src/mocks/IDRX.sol";
import {PulsarProtocol} from "../../src/PulsarProtocol.sol";
import {PulsarStock} from "../../src/PulsarStock.sol";
import {PulsarFixture} from "../utils/PulsarFixture.sol";

contract PulsarProtocolHandler is Test {
    PulsarProtocol internal protocol;
    IDRX internal idrxToken;
    PulsarStock internal stock;
    address[] internal custodians;
    address internal trader;
    string internal ticker;

    uint256[] internal openRequestIds;
    uint256 public pendingRedeemTokens;
    uint256 public pendingRedeemFees;

    constructor(
        PulsarProtocol protocol_,
        IDRX idrxToken_,
        PulsarStock stock_,
        address[] memory custodians_,
        address trader_,
        string memory ticker_
    ) {
        protocol = protocol_;
        idrxToken = idrxToken_;
        stock = stock_;
        custodians = custodians_;
        trader = trader_;
        ticker = ticker_;
    }

    function buy(uint256 amount) external {
        amount = bound(amount, 10_000, 100_000_000);
        idrxToken.mint(trader, amount);

        vm.startPrank(trader);
        idrxToken.approve(address(protocol), amount);
        protocol.swap(ticker, amount, 1, true);
        vm.stopPrank();
    }

    function sell(uint256 amount) external {
        uint256 balance = stock.balanceOf(trader);
        if (balance < 1e15) return;
        amount = bound(amount, 1e15, balance);

        vm.startPrank(trader);
        stock.approve(address(protocol), amount);
        protocol.swap(ticker, amount, 1, false);
        vm.stopPrank();
    }

    function collectFees() external {
        protocol.collectFees();
    }

    function distributeFees() external {
        protocol.distributeFees();
    }

    function requestRedeem(uint256 amount) external {
        uint256 balance = stock.balanceOf(trader);
        if (balance < 1e15) return;
        amount = bound(amount, 1e15, balance);

        uint256 fee = protocol.quoteStockToIdrx(ticker, amount) * protocol.redeemFeeBasisPoints() / 10_000;
        idrxToken.mint(trader, fee);

        vm.startPrank(trader);
        stock.approve(address(protocol), amount);
        idrxToken.approve(address(protocol), fee);
        protocol.requestRedeem(ticker, amount, fee);
        vm.stopPrank();

        openRequestIds.push(protocol.redeemRequestCount() - 1);
        pendingRedeemTokens += amount;
        pendingRedeemFees += fee;
    }

    function settleRedeem(uint256 seed, bool approve) external {
        if (openRequestIds.length == 0) return;

        uint256 position = seed % openRequestIds.length;
        uint256 requestId = openRequestIds[position];
        (,, uint256 tokenAmount, uint256 feeIdrx,,,,,) = protocol.redeemRequests(requestId);

        for (uint256 index = 0; index < 3; index++) {
            vm.prank(custodians[index]);
            if (approve) protocol.approveRedeem(requestId);
            else protocol.rejectRedeem(requestId);
        }

        vm.prank(custodians[3]);
        if (approve) protocol.executeRedeem(requestId);
        else protocol.executeReject(requestId);

        openRequestIds[position] = openRequestIds[openRequestIds.length - 1];
        openRequestIds.pop();
        pendingRedeemTokens -= tokenAmount;
        pendingRedeemFees -= feeIdrx;
    }
}

contract PulsarProtocolInvariantTest is PulsarFixture {
    PulsarProtocolHandler internal handler;

    function setUp() public override {
        super.setUp();
        _mintTicker(MINT_TOKEN_AMOUNT, PRICE_IDR);

        vm.prank(custodians[0]);
        protocol.approveKYC(trader);

        handler = new PulsarProtocolHandler(protocol, idrxToken, _stock(), custodians, trader, TICKER);
        idrxToken.transferOwnership(address(handler));
        targetContract(address(handler));
    }

    function invariant_protocolIdrxBalanceCoversEscrowAndFees() public view {
        uint256 owed = protocol.accumulatedTradeFees() + protocol.accumulatedLiquidityFees()
            + protocol.carriedLiquidityFees() + handler.pendingRedeemFees();
        assertGe(idrxToken.balanceOf(address(protocol)), owed);
    }

    function invariant_protocolStockBalanceCoversEscrow() public view {
        assertGe(_stock().balanceOf(address(protocol)), handler.pendingRedeemTokens());
    }
}
