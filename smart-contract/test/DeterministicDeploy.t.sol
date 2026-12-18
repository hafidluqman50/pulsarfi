// SPDX-License-Identifier: MIT
pragma solidity ^0.8.26;

import {Test} from "forge-std/Test.sol";
import {TimelockController} from "@openzeppelin/contracts/governance/TimelockController.sol";
import {IDRX} from "../src/mocks/IDRX.sol";
import {PulsarProtocol} from "../src/PulsarProtocol.sol";
import {AgentTaskManager} from "../src/AgentTaskManager.sol";
import {PulsarSwapHook} from "../src/hooks/PulsarSwapHook.sol";
import {DeployScript} from "../script/Deploy.s.sol";

interface ISafeView {
    function getOwners() external view returns (address[] memory);
    function getThreshold() external view returns (uint256);
}

contract DeterministicDeployTest is Test {
    uint256 internal constant DEPLOYER_KEY = 0xD3B10E;
    address internal constant ARBITRUM_SEPOLIA_POOL_MANAGER = 0xFB3e0C6F74eB1a21CC1Da29aeC80D2Dfe6C9a317;
    address internal constant ARBITRUM_SEPOLIA_IDRX = 0x03b53A71C5517907006EAb512A31C1eD5a56Ae64;
    address internal constant ETHEREUM_SEPOLIA_POOL_MANAGER = 0xE03A1074c86CFeDd5C142C4F04F1a1536e203543;

    string internal arbitrumRpc;
    string internal secondChainRpc;

    function setUp() public {
        arbitrumRpc = vm.envOr("RPC_URL", string(""));
        secondChainRpc = vm.envOr("SECOND_CHAIN_RPC_URL", string("https://ethereum-sepolia-rpc.publicnode.com"));

        vm.setEnv("PRIVATE_KEY", vm.toString(bytes32(DEPLOYER_KEY)));
        for (uint256 index = 1; index <= 3; index++) {
            vm.setEnv(
                string.concat("SAFE_ADMIN_OWNER_", vm.toString(index)),
                vm.toString(makeAddr(string.concat("admin", vm.toString(index))))
            );
            vm.setEnv(
                string.concat("SAFE_TREASURY_OWNER_", vm.toString(index)),
                vm.toString(makeAddr(string.concat("treasury", vm.toString(index))))
            );
        }
        for (uint256 index = 1; index <= 5; index++) {
            vm.setEnv(
                string.concat("CUSTODIAN_", vm.toString(index)),
                vm.toString(makeAddr(string.concat("custodian", vm.toString(index))))
            );
        }
        vm.setEnv("AGENT_WALLET", vm.toString(makeAddr("agent")));
    }

    function test_deploy_sameAddressesOnTwoForks() public {
        vm.skip(bytes(arbitrumRpc).length == 0);

        DeployScript.Deployment memory arbitrum = _deployOnArbitrum();

        vm.createSelectFork(secondChainRpc);
        vm.deal(vm.addr(DEPLOYER_KEY), 1 ether);
        IDRX secondChainIdrx = new IDRX(address(this));
        vm.setEnv("IDRX", vm.toString(address(secondChainIdrx)));
        vm.setEnv("POOL_MANAGER", vm.toString(ETHEREUM_SEPOLIA_POOL_MANAGER));
        DeployScript.Deployment memory second = new DeployScript().run();

        assertEq(second.adminSafe, arbitrum.adminSafe, "admin Safe");
        assertEq(second.treasurySafe, arbitrum.treasurySafe, "treasury Safe");
        assertEq(second.timelock, arbitrum.timelock, "timelock");
        assertEq(second.implementation, arbitrum.implementation, "implementation");
        assertEq(second.operations, arbitrum.operations, "operations");
        assertEq(second.proxy, arbitrum.proxy, "proxy");
        assertEq(second.agentTaskManager, arbitrum.agentTaskManager, "agent task manager");
        assertTrue(second.hook != arbitrum.hook, "hook differs per chain");
    }

    function test_deploy_rolesAndWallets() public {
        vm.skip(bytes(arbitrumRpc).length == 0);

        DeployScript.Deployment memory deployment = _deployOnArbitrum();
        PulsarProtocol protocol = PulsarProtocol(deployment.proxy);
        AgentTaskManager manager = AgentTaskManager(deployment.agentTaskManager);
        PulsarSwapHook hook = PulsarSwapHook(deployment.hook);
        TimelockController timelock = TimelockController(payable(deployment.timelock));
        address deployer = vm.addr(DEPLOYER_KEY);

        assertTrue(protocol.hasRole(protocol.DEFAULT_ADMIN_ROLE(), deployment.timelock));
        assertTrue(protocol.hasRole(protocol.GUARDIAN_ROLE(), deployment.adminSafe));
        assertTrue(manager.hasRole(manager.DEFAULT_ADMIN_ROLE(), deployment.timelock));
        assertTrue(manager.hasRole(manager.GUARDIAN_ROLE(), deployment.adminSafe));
        assertTrue(hook.hasRole(hook.DEFAULT_ADMIN_ROLE(), deployment.timelock));
        assertTrue(hook.hasRole(hook.PAUSER_ROLE(), deployment.proxy));

        assertFalse(protocol.hasRole(protocol.DEFAULT_ADMIN_ROLE(), deployer), "deployer holds no proxy role");
        assertFalse(manager.hasRole(manager.DEFAULT_ADMIN_ROLE(), deployer), "deployer holds no manager role");
        assertFalse(hook.hasRole(hook.DEFAULT_ADMIN_ROLE(), deployer), "deployer holds no hook role");

        assertEq(protocol.treasury(), deployment.treasurySafe);
        assertEq(timelock.getMinDelay(), 86_400);
        assertTrue(timelock.hasRole(timelock.PROPOSER_ROLE(), deployment.adminSafe));
        assertTrue(timelock.hasRole(timelock.EXECUTOR_ROLE(), deployment.adminSafe));
        assertEq(ISafeView(deployment.adminSafe).getThreshold(), 2);
        assertEq(ISafeView(deployment.adminSafe).getOwners().length, 3);
        assertEq(ISafeView(deployment.treasurySafe).getThreshold(), 2);
    }

    function test_timelock_upgradeNeedsDelay() public {
        vm.skip(bytes(arbitrumRpc).length == 0);

        DeployScript.Deployment memory deployment = _deployOnArbitrum();
        TimelockController timelock = TimelockController(payable(deployment.timelock));
        address newImplementation = address(new PulsarProtocol());
        bytes memory upgradeCall =
            abi.encodeCall(PulsarProtocol(deployment.proxy).upgradeToAndCall, (newImplementation, ""));

        vm.prank(deployment.adminSafe);
        vm.expectRevert(abi.encodeWithSelector(TimelockController.TimelockInsufficientDelay.selector, 3_600, 86_400));
        timelock.schedule(deployment.proxy, 0, upgradeCall, bytes32(0), bytes32(0), 3_600);

        vm.prank(deployment.adminSafe);
        timelock.schedule(deployment.proxy, 0, upgradeCall, bytes32(0), bytes32(0), 86_400);

        vm.prank(deployment.adminSafe);
        vm.expectRevert();
        timelock.execute(deployment.proxy, 0, upgradeCall, bytes32(0), bytes32(0));

        vm.warp(block.timestamp + 86_400);
        vm.prank(deployment.adminSafe);
        timelock.execute(deployment.proxy, 0, upgradeCall, bytes32(0), bytes32(0));

        bytes32 implementationSlot = 0x360894a13ba1a3210667c828492db98dca3e2076cc3735a920a3ca505d382bbc;
        assertEq(address(uint160(uint256(vm.load(deployment.proxy, implementationSlot)))), newImplementation);
    }

    function _deployOnArbitrum() internal returns (DeployScript.Deployment memory) {
        vm.createSelectFork(arbitrumRpc);
        vm.deal(vm.addr(DEPLOYER_KEY), 1 ether);
        vm.setEnv("IDRX", vm.toString(ARBITRUM_SEPOLIA_IDRX));
        vm.setEnv("POOL_MANAGER", vm.toString(ARBITRUM_SEPOLIA_POOL_MANAGER));
        return new DeployScript().run();
    }
}
