// SPDX-License-Identifier: MIT
pragma solidity ^0.8.26;

import {Test} from "forge-std/Test.sol";
import {ERC1967Proxy} from "@openzeppelin/contracts/proxy/ERC1967/ERC1967Proxy.sol";
import {Math} from "@openzeppelin/contracts/utils/math/Math.sol";
import {PoolManager} from "@uniswap/v4-core/src/PoolManager.sol";
import {IPoolManager} from "@uniswap/v4-core/src/interfaces/IPoolManager.sol";
import {Hooks} from "@uniswap/v4-core/src/libraries/Hooks.sol";
import {FullMath} from "@uniswap/v4-core/src/libraries/FullMath.sol";
import {PoolKey} from "@uniswap/v4-core/src/types/PoolKey.sol";
import {PoolSwapTest} from "@uniswap/v4-core/src/test/PoolSwapTest.sol";
import {HookMiner} from "@uniswap/v4-periphery/src/utils/HookMiner.sol";
import {IDRX} from "../../src/mocks/IDRX.sol";
import {PulsarProtocol} from "../../src/PulsarProtocol.sol";
import {PulsarProtocolOps} from "../../src/PulsarProtocolOps.sol";
import {PulsarStock} from "../../src/PulsarStock.sol";
import {PulsarSwapHook} from "../../src/hooks/PulsarSwapHook.sol";

abstract contract PulsarFixture is Test {
    uint160 internal constant HOOK_FLAGS = uint160(
        Hooks.BEFORE_INITIALIZE_FLAG | Hooks.BEFORE_ADD_LIQUIDITY_FLAG | Hooks.BEFORE_SWAP_FLAG
            | Hooks.AFTER_SWAP_FLAG | Hooks.BEFORE_SWAP_RETURNS_DELTA_FLAG | Hooks.AFTER_SWAP_RETURNS_DELTA_FLAG
            | Hooks.BEFORE_DONATE_FLAG
    );
    string internal constant TICKER = "BRPTP";
    string internal constant STOCK_NAME = "Pulsar Barito Pacific";
    string internal constant IDX_TICKER = "BRPT";
    uint256 internal constant MINT_TOKEN_AMOUNT = 1_000_000e18;
    uint256 internal constant PRICE_IDR = 184;

    PoolManager internal poolManager;
    IDRX internal idrxToken;
    PulsarProtocol internal protocol;
    PulsarProtocolOps internal operations;
    PulsarSwapHook internal hook;
    PoolSwapTest internal swapRouter;

    address internal timelock = makeAddr("timelock");
    address internal guardian = makeAddr("guardian");
    address internal treasury = makeAddr("treasury");
    address internal trader = makeAddr("trader");
    address[] internal custodians;

    function setUp() public virtual {
        for (uint256 index = 0; index < 5; index++) {
            custodians.push(makeAddr(string.concat("custodian", vm.toString(index + 1))));
        }

        poolManager = new PoolManager(address(this));
        idrxToken = _deployIdrx();
        PulsarProtocol implementation = new PulsarProtocol();
        operations = new PulsarProtocolOps();

        address predictedProxy = vm.computeCreateAddress(address(this), vm.getNonce(address(this)) + 1);
        bytes memory hookArguments =
            abi.encode(address(poolManager), predictedProxy, address(idrxToken), timelock, predictedProxy);
        (, bytes32 salt) = HookMiner.find(address(this), HOOK_FLAGS, type(PulsarSwapHook).creationCode, hookArguments);
        hook = new PulsarSwapHook{salt: salt}(
            IPoolManager(address(poolManager)), predictedProxy, address(idrxToken), timelock, predictedProxy
        );

        ERC1967Proxy proxy = new ERC1967Proxy(
            address(implementation),
            abi.encodeCall(
                PulsarProtocol.initialize,
                (
                    timelock,
                    guardian,
                    address(idrxToken),
                    treasury,
                    IPoolManager(address(poolManager)),
                    address(hook),
                    address(operations),
                    custodians
                )
            )
        );
        assertEq(address(proxy), predictedProxy, "proxy address prediction");
        protocol = PulsarProtocol(address(proxy));

        swapRouter = new PoolSwapTest(IPoolManager(address(poolManager)));
    }

    function _deployIdrx() internal virtual returns (IDRX) {
        return new IDRX(address(this));
    }

    function _canonicalSqrtPrice(uint256 idrxAmount, uint256 tokenAmount) internal pure returns (uint160) {
        return uint160(Math.sqrt(FullMath.mulDiv(idrxAmount, 1 << 192, tokenAmount)));
    }

    function _idrxFor(uint256 tokenAmount, uint256 priceIdr) internal pure returns (uint256) {
        return tokenAmount * priceIdr * 100 / 1e18;
    }

    function _requestMint(uint256 tokenAmount, uint256 priceIdr) internal returns (uint256 proposalId) {
        uint256 idrxAmount = _idrxFor(tokenAmount, priceIdr);
        uint160 sqrtPriceX96 = _canonicalSqrtPrice(idrxAmount, tokenAmount);

        vm.prank(custodians[0]);
        proposalId = protocol.requestMint(
            TICKER,
            STOCK_NAME,
            IDX_TICKER,
            tokenAmount,
            idrxAmount,
            keccak256("attestation"),
            sqrtPriceX96,
            uint160(uint256(sqrtPriceX96) * 995 / 1000),
            uint160(uint256(sqrtPriceX96) * 1005 / 1000)
        );
    }

    function _approveBy(uint256 proposalId, uint256 custodianIndex) internal {
        vm.prank(custodians[custodianIndex]);
        protocol.approveMint(proposalId);
    }

    function _mintTicker(uint256 tokenAmount, uint256 priceIdr) internal returns (uint256 proposalId) {
        proposalId = _requestMint(tokenAmount, priceIdr);
        _approveBy(proposalId, 1);
        _approveBy(proposalId, 2);
        _executeMint(proposalId, custodians[0]);
    }

    function _executeMint(uint256 proposalId, address executor) internal {
        (,,,, uint256 idrxAmount,,,,,,,,,,) = protocol.proposals(proposalId);
        idrxToken.mint(executor, idrxAmount);

        vm.startPrank(executor);
        idrxToken.approve(address(protocol), idrxAmount);
        protocol.executeMint(proposalId);
        vm.stopPrank();
    }

    function _poolKey() internal view returns (PoolKey memory key) {
        (key.currency0, key.currency1, key.fee, key.tickSpacing, key.hooks) = protocol.poolKeys(TICKER);
    }

    function _stock() internal view returns (PulsarStock) {
        return PulsarStock(protocol.stocks(TICKER));
    }

    function _idrxIsCurrency0() internal view returns (bool) {
        return address(idrxToken) < address(_stock());
    }
}
