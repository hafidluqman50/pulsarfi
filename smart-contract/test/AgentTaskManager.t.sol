// SPDX-License-Identifier: MIT
pragma solidity ^0.8.26;

import {IAccessControl} from "@openzeppelin/contracts/access/IAccessControl.sol";
import {IERC1271} from "@openzeppelin/contracts/interfaces/IERC1271.sol";
import {Pausable} from "@openzeppelin/contracts/utils/Pausable.sol";
import {AgentTaskManager} from "../src/AgentTaskManager.sol";
import {PulsarFixture} from "./utils/PulsarFixture.sol";

contract SmartWalletOwner is IERC1271 {
    bytes32 public approvedDigest;

    function approve(bytes32 digest) external {
        approvedDigest = digest;
    }

    function isValidSignature(bytes32 digest, bytes memory) external view returns (bytes4) {
        return digest == approvedDigest ? IERC1271.isValidSignature.selector : bytes4(0);
    }
}

contract AgentTaskManagerTest is PulsarFixture {
    AgentTaskManager internal manager;
    address internal agent = makeAddr("agent");
    uint256 internal ownerKey = 0xA11CE;
    address internal owner;

    function setUp() public override {
        super.setUp();
        _mintTicker(MINT_TOKEN_AMOUNT, PRICE_IDR);

        owner = vm.addr(ownerKey);
        manager = new AgentTaskManager(address(protocol), timelock, guardian, agent);

        idrxToken.mint(owner, 100_000_000);
        vm.prank(owner);
        idrxToken.approve(address(manager), type(uint256).max);
    }

    function test_constructor_grantsRoles() public view {
        assertTrue(manager.hasRole(manager.DEFAULT_ADMIN_ROLE(), timelock));
        assertTrue(manager.hasRole(manager.GUARDIAN_ROLE(), guardian));
        assertTrue(manager.hasRole(manager.AGENT_ROLE(), agent));
    }

    function test_executeTrade_buyWithinSignedPermission() public {
        uint256 taskId = _armedTask(AgentTaskManager.TradeSide.Buy, TICKER, 10_000_000);
        uint256 subTaskId = _recordDecision(taskId, AgentTaskManager.SubTaskStatus.Done);

        vm.prank(agent);
        manager.executeTrade(
            taskId, subTaskId, TICKER, AgentTaskManager.TradeSide.Buy, 1_000_000, 1, "buy", bytes32(0)
        );

        assertGt(_stock().balanceOf(owner), 0);
        (,, uint256 totalBudget, uint256 usedBudget,,,,) = manager.tradePermissions(taskId);
        assertEq(totalBudget, 10_000_000);
        assertEq(usedBudget, 1_000_000);
    }

    function test_grantTradePermission_revertsWithoutOwnerSignature() public {
        uint256 taskId = _createTask();
        AgentTaskManager.TradePermissionTerms memory terms =
            _terms(AgentTaskManager.TradeSide.Buy, TICKER, 10_000_000);
        bytes memory signature = _sign(0xBAD, taskId, terms, 0, block.timestamp + 1 hours);

        vm.prank(agent);
        vm.expectRevert(abi.encodeWithSelector(AgentTaskManager.InvalidOwnerSignature.selector, taskId, owner));
        manager.grantTradePermission(taskId, terms, block.timestamp + 1 hours, signature);
    }

    function test_grantTradePermission_revertsOnReplayedSignature() public {
        uint256 firstTask = _createTask();
        uint256 secondTask = _createTask();
        AgentTaskManager.TradePermissionTerms memory terms =
            _terms(AgentTaskManager.TradeSide.Buy, TICKER, 10_000_000);
        uint256 deadline = block.timestamp + 1 hours;
        bytes memory signature = _sign(ownerKey, firstTask, terms, 0, deadline);

        vm.startPrank(agent);
        manager.grantTradePermission(firstTask, terms, deadline, signature);
        vm.expectRevert(abi.encodeWithSelector(AgentTaskManager.InvalidOwnerSignature.selector, secondTask, owner));
        manager.grantTradePermission(secondTask, terms, deadline, signature);
        vm.stopPrank();
    }

    function test_grantTradePermission_revertsAfterDeadline() public {
        uint256 taskId = _createTask();
        AgentTaskManager.TradePermissionTerms memory terms =
            _terms(AgentTaskManager.TradeSide.Buy, TICKER, 10_000_000);
        uint256 deadline = block.timestamp + 1 hours;
        bytes memory signature = _sign(ownerKey, taskId, terms, 0, deadline);

        vm.warp(deadline + 1);
        vm.prank(agent);
        vm.expectRevert(abi.encodeWithSelector(AgentTaskManager.SignatureExpired.selector, deadline));
        manager.grantTradePermission(taskId, terms, deadline, signature);
    }

    function test_grantTradePermission_acceptsErc1271Owner() public {
        SmartWalletOwner wallet = new SmartWalletOwner();
        vm.prank(agent);
        uint256 taskId = manager.createTask(address(wallet), true, "smart wallet task", bytes32(0));

        AgentTaskManager.TradePermissionTerms memory terms =
            _terms(AgentTaskManager.TradeSide.Buy, TICKER, 10_000_000);
        uint256 deadline = block.timestamp + 1 hours;
        wallet.approve(_digest(taskId, terms, 0, deadline));

        vm.prank(agent);
        manager.grantTradePermission(taskId, terms, deadline, "");

        (,, uint256 totalBudget,,,,,) = manager.tradePermissions(taskId);
        assertEq(totalBudget, 10_000_000);
    }

    function test_executeTrade_revertsOnSideMismatch() public {
        uint256 taskId = _armedTask(AgentTaskManager.TradeSide.Buy, TICKER, 10_000_000);
        uint256 subTaskId = _recordDecision(taskId, AgentTaskManager.SubTaskStatus.Done);

        vm.prank(agent);
        vm.expectRevert(
            abi.encodeWithSelector(
                AgentTaskManager.SideMismatch.selector, AgentTaskManager.TradeSide.Buy, AgentTaskManager.TradeSide.Sell
            )
        );
        manager.executeTrade(taskId, subTaskId, TICKER, AgentTaskManager.TradeSide.Sell, 1e18, 1, "", bytes32(0));
    }

    function test_executeTrade_revertsOnTickerMismatch() public {
        uint256 taskId = _armedTask(AgentTaskManager.TradeSide.Buy, TICKER, 10_000_000);
        uint256 subTaskId = _recordDecision(taskId, AgentTaskManager.SubTaskStatus.Done);

        vm.prank(agent);
        vm.expectRevert(abi.encodeWithSelector(AgentTaskManager.TickerMismatch.selector, "OTHER"));
        manager.executeTrade(taskId, subTaskId, "OTHER", AgentTaskManager.TradeSide.Buy, 1_000_000, 1, "", bytes32(0));
    }

    function test_executeTrade_revertsOnZeroMinimumOutput() public {
        uint256 taskId = _armedTask(AgentTaskManager.TradeSide.Buy, TICKER, 10_000_000);
        uint256 subTaskId = _recordDecision(taskId, AgentTaskManager.SubTaskStatus.Done);

        vm.prank(agent);
        vm.expectRevert(AgentTaskManager.ZeroMinimumOutput.selector);
        manager.executeTrade(taskId, subTaskId, TICKER, AgentTaskManager.TradeSide.Buy, 1_000_000, 0, "", bytes32(0));
    }

    function test_executeTrade_revertsOnFailedSubTask() public {
        uint256 taskId = _armedTask(AgentTaskManager.TradeSide.Buy, TICKER, 10_000_000);
        uint256 subTaskId = _recordDecision(taskId, AgentTaskManager.SubTaskStatus.Failed);

        vm.prank(agent);
        vm.expectRevert(abi.encodeWithSelector(AgentTaskManager.SubTaskNotDone.selector, subTaskId));
        manager.executeTrade(taskId, subTaskId, TICKER, AgentTaskManager.TradeSide.Buy, 1_000_000, 1, "", bytes32(0));
    }

    function test_recordSubTasks_revertsOnForeignTaskId() public {
        uint256 taskId = _createTask();
        uint256 otherTaskId = _createTask();
        AgentTaskManager.SubTaskRecord[] memory records = new AgentTaskManager.SubTaskRecord[](1);
        records[0] = _record(otherTaskId, AgentTaskManager.SubTaskStatus.Done);

        vm.prank(agent);
        vm.expectRevert(abi.encodeWithSelector(AgentTaskManager.RecordTaskMismatch.selector, otherTaskId, taskId));
        manager.recordSubTasks(taskId, records);
    }

    function test_agentTaskManager_pauseBlocksExecuteTrade() public {
        uint256 taskId = _armedTask(AgentTaskManager.TradeSide.Buy, TICKER, 10_000_000);
        uint256 subTaskId = _recordDecision(taskId, AgentTaskManager.SubTaskStatus.Done);

        vm.prank(guardian);
        manager.pause();

        vm.prank(agent);
        vm.expectRevert(Pausable.EnforcedPause.selector);
        manager.executeTrade(taskId, subTaskId, TICKER, AgentTaskManager.TradeSide.Buy, 1_000_000, 1, "", bytes32(0));
    }

    function test_agentTaskManager_cancelTaskWorksWhilePaused() public {
        uint256 taskId = _createTask();
        vm.prank(guardian);
        manager.pause();

        vm.prank(owner);
        manager.cancelTask(taskId);

        assertFalse(manager.isActive(taskId));
    }

    function test_revokeAgent_removesRoleOnly() public {
        bytes32 agentRole = manager.AGENT_ROLE();
        bytes32 adminRole = manager.DEFAULT_ADMIN_ROLE();

        vm.prank(guardian);
        manager.revokeAgent(agent);
        assertFalse(manager.hasRole(agentRole, agent));

        vm.prank(guardian);
        vm.expectRevert(
            abi.encodeWithSelector(IAccessControl.AccessControlUnauthorizedAccount.selector, guardian, adminRole)
        );
        manager.grantRole(agentRole, makeAddr("newAgent"));
    }

    function test_pause_revertsForAgent() public {
        bytes32 guardianRole = manager.GUARDIAN_ROLE();
        vm.prank(agent);
        vm.expectRevert(
            abi.encodeWithSelector(IAccessControl.AccessControlUnauthorizedAccount.selector, agent, guardianRole)
        );
        manager.pause();
    }

    function _createTask() internal returns (uint256 taskId) {
        vm.prank(agent);
        taskId = manager.createTask(owner, true, "task", keccak256("prompt"));
    }

    function _armedTask(AgentTaskManager.TradeSide side, string memory ticker, uint256 totalBudget)
        internal
        returns (uint256 taskId)
    {
        taskId = _createTask();
        AgentTaskManager.TradePermissionTerms memory terms = _terms(side, ticker, totalBudget);
        uint256 deadline = block.timestamp + 1 hours;
        bytes memory signature = _sign(ownerKey, taskId, terms, manager.nonces(owner), deadline);

        vm.prank(agent);
        manager.grantTradePermission(taskId, terms, deadline, signature);
    }

    function _recordDecision(uint256 taskId, AgentTaskManager.SubTaskStatus status)
        internal
        returns (uint256 subTaskId)
    {
        AgentTaskManager.SubTaskRecord[] memory records = new AgentTaskManager.SubTaskRecord[](1);
        records[0] = _record(taskId, status);

        vm.prank(agent);
        subTaskId = manager.recordSubTasks(taskId, records)[0];
    }

    function _record(uint256 taskId, AgentTaskManager.SubTaskStatus status)
        internal
        pure
        returns (AgentTaskManager.SubTaskRecord memory)
    {
        return AgentTaskManager.SubTaskRecord({
            taskId: taskId,
            agent: AgentTaskManager.TaskAgent.Executor,
            stepName: "decide",
            status: status,
            routingTarget: "",
            summary: "decision",
            reasoningHash: bytes32(0),
            outputHash: bytes32(0),
            decisionHash: bytes32(0),
            previousDecisionHash: bytes32(0)
        });
    }

    function _terms(AgentTaskManager.TradeSide side, string memory ticker, uint256 totalBudget)
        internal
        pure
        returns (AgentTaskManager.TradePermissionTerms memory)
    {
        return AgentTaskManager.TradePermissionTerms({
            side: side,
            ticker: ticker,
            totalBudget: totalBudget,
            duration: 7 days,
            maxAmountPerTrade: 0,
            cooldownInterval: 0
        });
    }

    function _digest(uint256 taskId, AgentTaskManager.TradePermissionTerms memory terms, uint256 nonce, uint256 deadline)
        internal
        view
        returns (bytes32)
    {
        bytes32 structHash = keccak256(
            abi.encode(
                manager.TRADE_PERMISSION_TYPEHASH(),
                taskId,
                uint8(terms.side),
                keccak256(bytes(terms.ticker)),
                terms.totalBudget,
                terms.duration,
                terms.maxAmountPerTrade,
                terms.cooldownInterval,
                nonce,
                deadline
            )
        );
        return keccak256(abi.encodePacked("\x19\x01", manager.domainSeparator(), structHash));
    }

    function _sign(
        uint256 privateKey,
        uint256 taskId,
        AgentTaskManager.TradePermissionTerms memory terms,
        uint256 nonce,
        uint256 deadline
    ) internal view returns (bytes memory) {
        (uint8 v, bytes32 r, bytes32 s) = vm.sign(privateKey, _digest(taskId, terms, nonce, deadline));
        return abi.encodePacked(r, s, v);
    }
}
