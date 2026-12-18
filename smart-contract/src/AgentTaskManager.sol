// SPDX-License-Identifier: MIT
pragma solidity ^0.8.26;

import {AccessControl} from "@openzeppelin/contracts/access/AccessControl.sol";
import {ReentrancyGuard} from "@openzeppelin/contracts/utils/ReentrancyGuard.sol";
import {Pausable} from "@openzeppelin/contracts/utils/Pausable.sol";
import {EIP712} from "@openzeppelin/contracts/utils/cryptography/EIP712.sol";
import {SignatureChecker} from "@openzeppelin/contracts/utils/cryptography/SignatureChecker.sol";
import {SafeCast} from "@openzeppelin/contracts/utils/math/SafeCast.sol";
import {IERC20} from "@openzeppelin/contracts/token/ERC20/IERC20.sol";
import {SafeERC20} from "@openzeppelin/contracts/token/ERC20/utils/SafeERC20.sol";

interface IPulsarProtocolForAgent {
    function stocks(string calldata ticker) external view returns (address);
    function idrx() external view returns (address);
    function swap(string calldata ticker, uint256 amountIn, uint256 minimumAmountOut, bool buyStock) external;
}

contract AgentTaskManager is AccessControl, ReentrancyGuard, Pausable, EIP712 {
    using SafeERC20 for IERC20;

    bytes32 public constant AGENT_ROLE = keccak256("AGENT_ROLE");
    bytes32 public constant GUARDIAN_ROLE = keccak256("GUARDIAN_ROLE");
    bytes32 public constant TRADE_PERMISSION_TYPEHASH = keccak256(
        "TradePermission(uint256 taskId,uint8 side,bytes32 tickerHash,uint256 totalBudget,uint256 duration,uint256 maxAmountPerTrade,uint256 cooldownInterval,uint256 nonce,uint256 deadline)"
    );

    enum TaskAgent {
        Supervisor,
        Analyzer,
        Executor
    }

    enum SubTaskStatus {
        Done,
        Failed,
        NeedsInput
    }

    enum TradeSide {
        Buy,
        Sell
    }

    enum TaskStatus {
        Active,
        Cancelled
    }

    struct Task {
        address owner;
        bool isActionable;
        TaskStatus status;
        string summary;
        bytes32 promptHash;
    }

    struct TradePermission {
        TradeSide side;
        bytes32 tickerHash;
        uint256 totalBudget;
        uint256 usedBudget;
        uint64 expiresAt;
        uint256 maxAmountPerTrade;
        uint256 cooldownInterval;
        uint256 lastExecutedAt;
    }

    struct TradePermissionTerms {
        TradeSide side;
        string ticker;
        uint256 totalBudget;
        uint256 duration;
        uint256 maxAmountPerTrade;
        uint256 cooldownInterval;
    }

    struct SubTaskRecord {
        uint256 taskId;
        TaskAgent agent;
        string stepName;
        SubTaskStatus status;
        string routingTarget;
        string summary;
        bytes32 reasoningHash;
        bytes32 outputHash;
        bytes32 decisionHash;
        bytes32 previousDecisionHash;
    }

    struct TradeRecord {
        uint256 taskId;
        uint256 subTaskId;
        string ticker;
        TradeSide side;
        uint256 amount;
        uint256 receivedAmount;
        string summary;
        bytes32 reasoningHash;
        uint256 executedAt;
    }

    IPulsarProtocolForAgent public immutable protocol;
    IERC20 public immutable idrx;

    mapping(uint256 taskId => Task task) public tasks;
    uint256 public taskCount;

    mapping(uint256 taskId => TradePermission permission) public tradePermissions;
    mapping(address owner => uint256 nonce) public nonces;

    mapping(uint256 subTaskId => SubTaskRecord record) public subTasks;
    mapping(uint256 taskId => uint256[] subTaskIds) public subTaskIdsByTaskId;
    uint256 public subTaskCount;

    mapping(uint256 tradeId => TradeRecord record) public trades;
    mapping(uint256 taskId => uint256[] tradeIds) public tradeIdsByTaskId;
    uint256 public tradeCount;

    event TaskCreated(uint256 indexed taskId, address indexed owner, bool isActionable, string summary);
    event TradePermissionGranted(
        uint256 indexed taskId, TradeSide side, string ticker, uint256 totalBudget, uint64 expiresAt
    );
    event SubTaskRecorded(
        uint256 indexed taskId, uint256 subTaskId, TaskAgent indexed agent, string stepName, string summary
    );
    event TradeExecuted(
        uint256 indexed taskId, uint256 indexed tradeId, string ticker, TradeSide side, uint256 amount, string summary
    );
    event TaskCancelled(uint256 indexed taskId, address indexed cancelledBy);
    event AgentRevoked(address indexed agent, address indexed guardian);

    error ZeroAddress();
    error TaskNotFound(uint256 taskId);
    error TaskNotActive(uint256 taskId);
    error TaskNotActionable(uint256 taskId);
    error TradePermissionAlreadyGranted(uint256 taskId);
    error NoTradePermission(uint256 taskId);
    error TradePermissionExpired(uint256 taskId, uint64 expiresAt);
    error SignatureExpired(uint256 deadline);
    error InvalidOwnerSignature(uint256 taskId, address owner);
    error SideMismatch(TradeSide expected, TradeSide actual);
    error TickerMismatch(string ticker);
    error ZeroMinimumOutput();
    error BudgetExceeded(uint256 amount, uint256 remaining);
    error MaxAmountPerTradeExceeded(uint256 amount, uint256 maxAmount);
    error CooldownActive(uint256 currentTime, uint256 readyTime);
    error AllowanceExceeded(uint256 amount, uint256 allowance);
    error SubTaskNotFound(uint256 subTaskId);
    error SubTaskTaskMismatch(uint256 subTaskId, uint256 expectedTaskId);
    error SubTaskNotDone(uint256 subTaskId);
    error RecordTaskMismatch(uint256 recordTaskId, uint256 taskId);
    error StockNotFound(string ticker);
    error NotOwnerOrAgent(uint256 taskId, address caller);
    error NotAgent(address account);

    constructor(address protocol_, address admin_, address guardian_, address agent_)
        EIP712("PulsarFi AgentTaskManager", "1")
    {
        if (protocol_ == address(0) || admin_ == address(0) || guardian_ == address(0) || agent_ == address(0)) {
            revert ZeroAddress();
        }

        protocol = IPulsarProtocolForAgent(protocol_);
        idrx = IERC20(protocol.idrx());

        _grantRole(DEFAULT_ADMIN_ROLE, admin_);
        _grantRole(GUARDIAN_ROLE, guardian_);
        _grantRole(AGENT_ROLE, agent_);
    }

    function pause() external onlyRole(GUARDIAN_ROLE) {
        _pause();
    }

    function unpause() external onlyRole(GUARDIAN_ROLE) {
        _unpause();
    }

    function revokeAgent(address agent) external onlyRole(GUARDIAN_ROLE) {
        if (!hasRole(AGENT_ROLE, agent)) revert NotAgent(agent);

        _revokeRole(AGENT_ROLE, agent);
        emit AgentRevoked(agent, msg.sender);
    }

    function createTask(address owner, bool isActionable, string calldata summary, bytes32 promptHash)
        external
        onlyRole(AGENT_ROLE)
        whenNotPaused
        returns (uint256 taskId)
    {
        if (owner == address(0)) revert ZeroAddress();

        taskId = taskCount++;
        tasks[taskId] = Task({
            owner: owner,
            isActionable: isActionable,
            status: TaskStatus.Active,
            summary: summary,
            promptHash: promptHash
        });

        emit TaskCreated(taskId, owner, isActionable, summary);
    }

    function markActionable(uint256 taskId) external onlyRole(AGENT_ROLE) whenNotPaused {
        Task storage task = tasks[taskId];
        if (task.owner == address(0)) revert TaskNotFound(taskId);

        task.isActionable = true;
    }

    function grantTradePermission(
        uint256 taskId,
        TradePermissionTerms calldata terms,
        uint256 deadline,
        bytes calldata ownerSignature
    ) external onlyRole(AGENT_ROLE) whenNotPaused {
        Task storage task = tasks[taskId];
        if (task.owner == address(0)) revert TaskNotFound(taskId);
        if (task.status != TaskStatus.Active) revert TaskNotActive(taskId);
        if (!task.isActionable) revert TaskNotActionable(taskId);
        if (tradePermissions[taskId].expiresAt != 0) revert TradePermissionAlreadyGranted(taskId);
        if (block.timestamp > deadline) revert SignatureExpired(deadline);

        bytes32 tickerHash = keccak256(bytes(terms.ticker));
        bytes32 digest = _hashTypedDataV4(
            keccak256(
                abi.encode(
                    TRADE_PERMISSION_TYPEHASH,
                    taskId,
                    uint8(terms.side),
                    tickerHash,
                    terms.totalBudget,
                    terms.duration,
                    terms.maxAmountPerTrade,
                    terms.cooldownInterval,
                    nonces[task.owner],
                    deadline
                )
            )
        );
        if (!SignatureChecker.isValidSignatureNow(task.owner, digest, ownerSignature)) {
            revert InvalidOwnerSignature(taskId, task.owner);
        }
        nonces[task.owner]++;

        uint64 expiresAt = SafeCast.toUint64(block.timestamp + terms.duration);
        tradePermissions[taskId] = TradePermission({
            side: terms.side,
            tickerHash: tickerHash,
            totalBudget: terms.totalBudget,
            usedBudget: 0,
            expiresAt: expiresAt,
            maxAmountPerTrade: terms.maxAmountPerTrade,
            cooldownInterval: terms.cooldownInterval,
            lastExecutedAt: 0
        });

        emit TradePermissionGranted(taskId, terms.side, terms.ticker, terms.totalBudget, expiresAt);
    }

    function recordSubTasks(uint256 taskId, SubTaskRecord[] calldata subTaskRecords)
        external
        onlyRole(AGENT_ROLE)
        whenNotPaused
        returns (uint256[] memory subTaskIds)
    {
        if (tasks[taskId].owner == address(0)) revert TaskNotFound(taskId);

        subTaskIds = new uint256[](subTaskRecords.length);
        for (uint256 index = 0; index < subTaskRecords.length; index++) {
            SubTaskRecord calldata record = subTaskRecords[index];
            if (record.taskId != taskId) revert RecordTaskMismatch(record.taskId, taskId);

            uint256 subTaskId = subTaskCount++;
            subTasks[subTaskId] = record;
            subTaskIdsByTaskId[taskId].push(subTaskId);
            subTaskIds[index] = subTaskId;

            emit SubTaskRecorded(taskId, subTaskId, record.agent, record.stepName, record.summary);
        }
    }

    function executeTrade(
        uint256 taskId,
        uint256 subTaskId,
        string calldata ticker,
        TradeSide side,
        uint256 amount,
        uint256 minimumOutputAmount,
        string calldata summary,
        bytes32 reasoningHash
    ) external onlyRole(AGENT_ROLE) whenNotPaused nonReentrant returns (uint256 tradeId) {
        Task storage task = tasks[taskId];
        if (task.owner == address(0)) revert TaskNotFound(taskId);
        if (task.status != TaskStatus.Active) revert TaskNotActive(taskId);
        if (minimumOutputAmount == 0) revert ZeroMinimumOutput();

        _requireDoneSubTask(taskId, subTaskId);

        TradePermission storage permission = tradePermissions[taskId];
        _requireTradeAllowed(taskId, permission, ticker, side, amount);

        address stockToken = protocol.stocks(ticker);
        if (stockToken == address(0)) revert StockNotFound(ticker);

        IERC20 inputToken = side == TradeSide.Buy ? idrx : IERC20(stockToken);
        IERC20 outputToken = side == TradeSide.Buy ? IERC20(stockToken) : idrx;

        uint256 allowance = inputToken.allowance(task.owner, address(this));
        if (amount > allowance) revert AllowanceExceeded(amount, allowance);

        permission.lastExecutedAt = block.timestamp;
        permission.usedBudget += amount;

        inputToken.safeTransferFrom(task.owner, address(this), amount);
        inputToken.forceApprove(address(protocol), amount);

        uint256 outputBefore = outputToken.balanceOf(address(this));
        protocol.swap(ticker, amount, minimumOutputAmount, side == TradeSide.Buy);
        uint256 receivedAmount = outputToken.balanceOf(address(this)) - outputBefore;

        outputToken.safeTransfer(task.owner, receivedAmount);

        tradeId = tradeCount++;
        trades[tradeId] = TradeRecord({
            taskId: taskId,
            subTaskId: subTaskId,
            ticker: ticker,
            side: side,
            amount: amount,
            receivedAmount: receivedAmount,
            summary: summary,
            reasoningHash: reasoningHash,
            executedAt: block.timestamp
        });
        tradeIdsByTaskId[taskId].push(tradeId);

        emit TradeExecuted(taskId, tradeId, ticker, side, amount, summary);
    }

    function cancelTask(uint256 taskId) external {
        Task storage task = tasks[taskId];
        if (task.owner == address(0)) revert TaskNotFound(taskId);
        if (task.status != TaskStatus.Active) revert TaskNotActive(taskId);
        if (msg.sender != task.owner && !hasRole(AGENT_ROLE, msg.sender)) {
            revert NotOwnerOrAgent(taskId, msg.sender);
        }

        task.status = TaskStatus.Cancelled;
        emit TaskCancelled(taskId, msg.sender);
    }

    function isActive(uint256 taskId) external view returns (bool) {
        Task storage task = tasks[taskId];
        if (task.owner == address(0)) return false;
        if (task.status != TaskStatus.Active) return false;
        if (!task.isActionable) return true;

        TradePermission storage permission = tradePermissions[taskId];
        if (permission.expiresAt == 0) return false;

        return block.timestamp <= permission.expiresAt && permission.usedBudget < permission.totalBudget;
    }

    function subTaskIdsForTask(uint256 taskId) external view returns (uint256[] memory) {
        return subTaskIdsByTaskId[taskId];
    }

    function tradeIdsForTask(uint256 taskId) external view returns (uint256[] memory) {
        return tradeIdsByTaskId[taskId];
    }

    function domainSeparator() external view returns (bytes32) {
        return _domainSeparatorV4();
    }

    function _requireDoneSubTask(uint256 taskId, uint256 subTaskId) internal view {
        if (subTaskId >= subTaskCount) revert SubTaskNotFound(subTaskId);

        SubTaskRecord storage record = subTasks[subTaskId];
        if (record.taskId != taskId) revert SubTaskTaskMismatch(subTaskId, taskId);
        if (record.status != SubTaskStatus.Done) revert SubTaskNotDone(subTaskId);
    }

    function _requireTradeAllowed(
        uint256 taskId,
        TradePermission storage permission,
        string calldata ticker,
        TradeSide side,
        uint256 amount
    ) internal view {
        if (permission.expiresAt == 0) revert NoTradePermission(taskId);
        if (block.timestamp > permission.expiresAt) revert TradePermissionExpired(taskId, permission.expiresAt);
        if (side != permission.side) revert SideMismatch(permission.side, side);
        if (keccak256(bytes(ticker)) != permission.tickerHash) revert TickerMismatch(ticker);

        if (permission.maxAmountPerTrade > 0 && amount > permission.maxAmountPerTrade) {
            revert MaxAmountPerTradeExceeded(amount, permission.maxAmountPerTrade);
        }

        if (permission.cooldownInterval > 0 && permission.lastExecutedAt > 0) {
            uint256 readyTime = permission.lastExecutedAt + permission.cooldownInterval;
            if (block.timestamp < readyTime) revert CooldownActive(block.timestamp, readyTime);
        }

        uint256 remaining = permission.totalBudget - permission.usedBudget;
        if (amount == 0 || amount > remaining) revert BudgetExceeded(amount, remaining);
    }
}
