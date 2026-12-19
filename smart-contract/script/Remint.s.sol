// SPDX-License-Identifier: MIT
pragma solidity ^0.8.26;

import {Script, console} from "forge-std/Script.sol";
import {IERC20} from "@openzeppelin/contracts/token/ERC20/IERC20.sol";
import {Math} from "@openzeppelin/contracts/utils/math/Math.sol";
import {FullMath} from "@uniswap/v4-core/src/libraries/FullMath.sol";
import {PulsarProtocol} from "../src/PulsarProtocol.sol";

contract RemintScript is Script {
    string internal constant SNAPSHOT_PATH = "script/remint-snapshot.json";
    uint256 internal constant LOWER_BOUND_FACTOR = 994_987;
    uint256 internal constant UPPER_BOUND_FACTOR = 1_004_987;
    uint256 internal constant BOUND_DENOMINATOR = 1_000_000;
    uint256 internal constant LOT_SIZE = 100;
    uint256 internal constant IDRX_UNIT = 100;

    struct MintPlan {
        string ticker;
        string stockName;
        string idxTicker;
        uint256 tokenAmount;
        uint256 idrxAmount;
        uint160 sqrtPriceX96;
        uint160 sqrtPriceLowerX96;
        uint160 sqrtPriceUpperX96;
    }

    error InsufficientIdrx(uint256 balance, uint256 required);

    function quote() external view returns (MintPlan[] memory plans, uint256 totalIdrx) {
        plans = _readSnapshot();
        for (uint256 index = 0; index < plans.length; index++) {
            totalIdrx += plans[index].idrxAmount;
            console.log(plans[index].ticker, plans[index].tokenAmount, plans[index].idrxAmount);
        }
        console.log("total IDRX (2 decimals)", totalIdrx);
    }

    function run() external {
        PulsarProtocol protocol = PulsarProtocol(vm.envAddress("PULSAR_PROTOCOL_PROXY"));
        uint256 requesterKey = vm.envUint("CUSTODIAN_1_PRIVATE_KEY");
        uint256 firstApproverKey = vm.envUint("CUSTODIAN_2_PRIVATE_KEY");
        uint256 secondApproverKey = vm.envUint("CUSTODIAN_3_PRIVATE_KEY");
        address requester = vm.addr(requesterKey);

        MintPlan[] memory plans = _readSnapshot();
        uint256 totalIdrx = 0;
        for (uint256 index = 0; index < plans.length; index++) {
            totalIdrx += plans[index].idrxAmount;
        }

        IERC20 idrx = IERC20(protocol.idrx());
        uint256 balance = idrx.balanceOf(requester);
        if (balance < totalIdrx) revert InsufficientIdrx(balance, totalIdrx);

        for (uint256 index = 0; index < plans.length; index++) {
            MintPlan memory plan = plans[index];

            vm.startBroadcast(requesterKey);
            uint256 proposalId = protocol.requestMint(
                plan.ticker,
                plan.stockName,
                plan.idxTicker,
                plan.tokenAmount,
                plan.idrxAmount,
                keccak256(abi.encode("remint", plan.ticker, plan.tokenAmount)),
                plan.sqrtPriceX96,
                plan.sqrtPriceLowerX96,
                plan.sqrtPriceUpperX96
            );
            vm.stopBroadcast();

            vm.broadcast(firstApproverKey);
            protocol.approveMint(proposalId);
            vm.broadcast(secondApproverKey);
            protocol.approveMint(proposalId);

            vm.startBroadcast(requesterKey);
            idrx.approve(address(protocol), plan.idrxAmount);
            protocol.executeMint(proposalId);
            vm.stopBroadcast();

            console.log("reminted", plan.ticker, protocol.stocks(plan.ticker));
        }
    }

    function _readSnapshot() internal view returns (MintPlan[] memory plans) {
        string memory json = vm.readFile(SNAPSHOT_PATH);

        uint256 count = 0;
        while (vm.keyExistsJson(json, string.concat(".tickers[", vm.toString(count), "]"))) {
            count++;
        }

        plans = new MintPlan[](count);
        for (uint256 index = 0; index < count; index++) {
            string memory path = string.concat(".tickers[", vm.toString(index), "]");
            uint256 tokenAmount = vm.parseJsonUint(json, string.concat(path, ".totalSupply"));
            uint256 priceIdr = vm.parseJsonUint(json, string.concat(path, ".priceIdr"));
            uint256 idrxAmount = tokenAmount * priceIdr * LOT_SIZE * IDRX_UNIT / 1e18;
            uint160 sqrtPriceX96 = uint160(Math.sqrt(FullMath.mulDiv(idrxAmount, 1 << 192, tokenAmount)));

            plans[index] = MintPlan({
                ticker: vm.parseJsonString(json, string.concat(path, ".ticker")),
                stockName: vm.parseJsonString(json, string.concat(path, ".stockName")),
                idxTicker: vm.parseJsonString(json, string.concat(path, ".idxTicker")),
                tokenAmount: tokenAmount,
                idrxAmount: idrxAmount,
                sqrtPriceX96: sqrtPriceX96,
                sqrtPriceLowerX96: uint160(uint256(sqrtPriceX96) * LOWER_BOUND_FACTOR / BOUND_DENOMINATOR),
                sqrtPriceUpperX96: uint160(uint256(sqrtPriceX96) * UPPER_BOUND_FACTOR / BOUND_DENOMINATOR)
            });
        }
    }
}
