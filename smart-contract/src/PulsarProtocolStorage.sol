// SPDX-License-Identifier: MIT
pragma solidity ^0.8.26;

import {Initializable} from "@openzeppelin/contracts/proxy/utils/Initializable.sol";
import {UUPSUpgradeable} from "@openzeppelin/contracts/proxy/utils/UUPSUpgradeable.sol";
import {AccessControl} from "@openzeppelin/contracts/access/AccessControl.sol";
import {PausableUpgradeable} from "@openzeppelin/contracts-upgradeable/utils/PausableUpgradeable.sol";
import {Context} from "@openzeppelin/contracts/utils/Context.sol";
import {ContextUpgradeable} from "@openzeppelin/contracts-upgradeable/utils/ContextUpgradeable.sol";
import {IPoolManager} from "@uniswap/v4-core/src/interfaces/IPoolManager.sol";
import {PoolKey} from "@uniswap/v4-core/src/types/PoolKey.sol";
import {PoolIdLibrary} from "@uniswap/v4-core/src/types/PoolId.sol";
import {Currency} from "@uniswap/v4-core/src/types/Currency.sol";
import {StateLibrary} from "@uniswap/v4-core/src/libraries/StateLibrary.sol";
import {FullMath} from "@uniswap/v4-core/src/libraries/FullMath.sol";
import {FixedPoint96} from "@uniswap/v4-core/src/libraries/FixedPoint96.sol";

abstract contract PulsarProtocolStorage is Initializable, UUPSUpgradeable, AccessControl, PausableUpgradeable {
    using StateLibrary for IPoolManager;
    using PoolIdLibrary for PoolKey;

    bytes32 public constant CUSTODIAN_ROLE = keccak256("CUSTODIAN_ROLE");
    bytes32 public constant GUARDIAN_ROLE = keccak256("GUARDIAN_ROLE");
    uint8 public constant THRESHOLD = 3;
    int24 internal constant MINT_TICK_SPACING = 60;
    uint24 internal constant POOL_LIQUIDITY_FEE = 0;
    uint256 internal constant BASIS_POINTS = 10_000;
    uint256 internal constant MAXIMUM_TOTAL_FEE_BASIS_POINTS = 1_000;
    uint256 internal constant TRADE_FEE_TREASURY_SHARE_BASIS_POINTS = 3_000;
    uint256 internal constant LIQUIDITY_FEE_TREASURY_SHARE_BASIS_POINTS = 2_000;
    uint256 internal constant INITIAL_REDEEM_FEE_BASIS_POINTS = 50;
    uint256 internal constant INITIAL_TRADE_FEE_BASIS_POINTS = 20;
    uint256 internal constant INITIAL_LIQUIDITY_FEE_BASIS_POINTS = 30;
    uint256 internal constant MINT_PROPOSAL_LIFETIME = 7 days;
    uint256 internal constant REDEEM_REQUEST_LIFETIME = 7 days;

    enum CallbackAction {
        AddLiquidity,
        Swap,
        RemoveAllLiquidity,
        CollectFees
    }

    struct CallbackData {
        CallbackAction action;
        string ticker;
        uint256 idrxAmount;
        uint256 stockAmount;
        uint160 sqrtPriceLowerX96;
        uint160 sqrtPriceUpperX96;
        bool buyStock;
        address recipient;
    }

    struct MintProposal {
        string ticker;
        string stockName;
        string idxTicker;
        uint256 tokenAmount;
        uint256 idrxAmount;
        bytes32 attestationHash;
        uint160 initialSqrtPriceX96;
        uint160 sqrtPriceLowerX96;
        uint160 sqrtPriceUpperX96;
        address requester;
        uint8 approvalCount;
        uint8 rejectCount;
        bool executed;
        bool rejected;
        uint64 createdAt;
    }

    struct RedeemRequest {
        string ticker;
        address user;
        uint256 tokenAmount;
        uint256 feeIdrx;
        uint8 approvalCount;
        uint8 rejectCount;
        bool processed;
        bool approved;
        uint64 createdAt;
    }

    address public idrx;
    address public treasury;
    uint256 public redeemFeeBasisPoints;
    uint256 public tradeFeeBasisPoints;
    uint256 public liquidityFeeBasisPoints;
    uint256 public minimumDistributionThreshold;
    uint256 public accumulatedTradeFees;
    uint256 public accumulatedLiquidityFees;
    uint256 public carriedLiquidityFees;
    uint256 public activityPeriod;
    uint256 public proposalCount;
    uint256 public redeemRequestCount;
    IPoolManager public poolManager;
    address public swapHook;
    address public opsContract;
    string[] internal _tickers;
    address[] internal _activeCustodians;

    mapping(string ticker => address stock) public stocks;
    mapping(string ticker => PoolKey key) public poolKeys;
    mapping(address wallet => bool approved) public kycApproved;
    mapping(address custodian => bool active) public isActiveCustodian;
    mapping(string ticker => bool pending) public hasPendingRequest;
    mapping(uint256 proposalId => MintProposal proposal) public proposals;
    mapping(uint256 proposalId => mapping(address custodian => bool voted)) public hasApprovedMint;
    mapping(uint256 proposalId => mapping(address custodian => bool voted)) public hasRejectedMint;
    mapping(uint256 requestId => RedeemRequest request) public redeemRequests;
    mapping(uint256 requestId => mapping(address custodian => bool voted)) public hasApprovedRedeem;
    mapping(uint256 requestId => mapping(address custodian => bool voted)) public hasRejectedRedeem;
    mapping(uint256 period => mapping(address custodian => uint256 points)) public activityPoints;
    mapping(uint256 period => uint256 points) public totalActivityPoints;

    event StockDeployed(string indexed ticker, address contractAddress);
    event TokensMinted(string indexed ticker, address indexed to, uint256 amount, bytes32 attestationHash);
    event TokensRedeemed(string indexed ticker, address indexed from, uint256 amount);
    event KYCApproved(address indexed wallet);
    event KYCRevoked(address indexed wallet);
    event MintRequested(uint256 indexed proposalId, address indexed requester, string ticker);
    event MintApproved(uint256 indexed proposalId, address indexed approver, uint8 approvalCount);
    event MintExecuted(uint256 indexed proposalId);
    event MintRejectionVoted(uint256 indexed proposalId, address indexed custodian, uint8 rejectCount);
    event MintRejected(uint256 indexed proposalId, address indexed executor);
    event RedeemRequested(
        uint256 indexed requestId, address indexed user, string ticker, uint256 tokenAmount, uint256 feeIdrx
    );
    event RedeemApproved(uint256 indexed requestId, address indexed custodian, uint8 approvalCount);
    event RedeemRejectionVoted(uint256 indexed requestId, address indexed custodian, uint8 rejectCount);
    event RedeemExecuted(uint256 indexed requestId, address indexed executor);
    event RedeemRejected(uint256 indexed requestId, address indexed executor);
    event TreasuryUpdated(address indexed treasury);
    event RedeemFeeBasisPointsUpdated(uint256 feeBasisPoints);
    event TradeFeeBasisPointsUpdated(uint256 feeBasisPoints);
    event LiquidityFeeBasisPointsUpdated(uint256 feeBasisPoints);
    event MinimumDistributionThresholdUpdated(uint256 threshold);
    event FeesDistributed(uint256 indexed period, uint256 tradeFees, uint256 liquidityFees, uint256 carriedLiquidityFees);
    event OpsContractUpdated(address indexed opsContract);
    event PoolCreated(string indexed ticker, uint160 sqrtPriceX96);
    event LiquidityAdded(string indexed ticker, uint256 idrxAmount, uint256 stockAmount);
    event Swapped(string indexed ticker, address indexed user, bool buyStock, uint256 amountIn, uint256 amountOut);
    event EmergencyWithdrawn(string indexed ticker, uint256 idrxRecovered, uint256 stockRecovered);
    event FeesCollected(uint256 tradeFees, uint256 liquidityFees);
    event CustodianRevoked(address indexed custodian, address indexed guardian);
    event MintExpired(uint256 indexed proposalId, address indexed closer);
    event RedeemExpired(uint256 indexed requestId, address indexed closer);
    event MintLeftoverReturned(
        uint256 indexed proposalId, address indexed executor, uint256 idrxAmount, uint256 stockAmount
    );

    error StockNotFound(string ticker);
    error StockMetadataMismatch(string ticker);
    error KYCRequired(address wallet);
    error ProposalNotFound(uint256 proposalId);
    error ProposalClosed(uint256 proposalId);
    error AlreadyVoted(uint256 id, address custodian);
    error MintRequestPending(string ticker);
    error ThresholdNotMet(uint256 proposalId, uint8 current, uint8 required);
    error RedeemRequestNotFound(uint256 requestId);
    error RedeemRequestAlreadyProcessed(uint256 requestId);
    error RedeemRequestNotExpired(uint256 requestId);
    error RedeemThresholdNotMet(uint256 requestId, uint8 current, uint8 required);
    error RedeemFeeTooHigh(uint256 feeIdrx, uint256 maximumFeeIdrx);
    error InvalidAddress();
    error InvalidAmount();
    error InvalidSqrtPrice(uint160 sqrtPriceX96);
    error PoolPriceOutOfBounds(uint160 sqrtPriceX96, uint160 sqrtPriceLowerX96, uint160 sqrtPriceUpperX96);
    error BelowDistributionThreshold(uint256 balance, uint256 threshold);
    error FeeAboveMaximum(uint256 feeBasisPoints);
    error FeeChangeNotAllowed(address caller);
    error NotCustodian(address account);
    error PoolExists(string ticker);
    error PoolNotFound(string ticker);
    error NotPoolManager();
    error SlippageExceeded(uint256 amountOut, uint256 minimumAmountOut);
    error OpsNotConfigured();
    error ProposalExpired(uint256 proposalId);
    error ProposalNotExpired(uint256 proposalId);

    function _addToRoster(address custodian) internal {
        if (!isActiveCustodian[custodian]) {
            isActiveCustodian[custodian] = true;
            _activeCustodians.push(custodian);
        }
    }

    function _tallyAndReward(mapping(uint256 => mapping(address => bool)) storage votes, uint256 id)
        internal
        returns (uint8 count)
    {
        uint256 period = activityPeriod;
        uint256 length = _activeCustodians.length;
        for (uint256 index = 0; index < length; index++) {
            address custodian = _activeCustodians[index];
            if (votes[id][custodian] && hasRole(CUSTODIAN_ROLE, custodian)) {
                count++;
                activityPoints[period][custodian]++;
            }
        }
        totalActivityPoints[period] += count;
    }

    function _msgSender() internal view virtual override(Context, ContextUpgradeable) returns (address) {
        return msg.sender;
    }

    function _msgData() internal view virtual override(Context, ContextUpgradeable) returns (bytes calldata) {
        return msg.data;
    }

    function _contextSuffixLength() internal view virtual override(Context, ContextUpgradeable) returns (uint256) {
        return 0;
    }

    function _quoteStockToIdrx(string calldata ticker, uint256 tokenAmount) internal view returns (uint256) {
        PoolKey memory key = poolKeys[ticker];
        if (address(key.hooks) == address(0)) revert PoolNotFound(ticker);

        (uint160 sqrtPriceX96,,,) = poolManager.getSlot0(key.toId());

        if (Currency.unwrap(key.currency0) == idrx) {
            uint256 intermediate = FullMath.mulDiv(tokenAmount, FixedPoint96.Q96, sqrtPriceX96);
            return FullMath.mulDiv(intermediate, FixedPoint96.Q96, sqrtPriceX96);
        }

        uint256 scaled = FullMath.mulDiv(tokenAmount, sqrtPriceX96, FixedPoint96.Q96);
        return FullMath.mulDiv(scaled, sqrtPriceX96, FixedPoint96.Q96);
    }
}
