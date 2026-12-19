// SPDX-License-Identifier: MIT
pragma solidity ^0.8.26;

import {console} from "forge-std/Script.sol";
import {TimelockController} from "@openzeppelin/contracts/governance/TimelockController.sol";
import {IPoolManager} from "@uniswap/v4-core/src/interfaces/IPoolManager.sol";
import {Hooks} from "@uniswap/v4-core/src/libraries/Hooks.sol";
import {HookMiner} from "@uniswap/v4-periphery/src/utils/HookMiner.sol";
import {PulsarProtocol} from "../src/PulsarProtocol.sol";
import {PulsarProxy} from "../src/PulsarProxy.sol";
import {PulsarProtocolOps} from "../src/PulsarProtocolOps.sol";
import {PulsarSwapHook} from "../src/hooks/PulsarSwapHook.sol";
import {AgentTaskManager} from "../src/AgentTaskManager.sol";
import {DeterministicDeployer, ICreateX} from "./DeterministicDeployer.sol";

contract DeployScript is DeterministicDeployer {
    uint256 internal constant TIMELOCK_MINIMUM_DELAY = 86_400;
    uint160 internal constant HOOK_FLAGS = uint160(
        Hooks.BEFORE_INITIALIZE_FLAG | Hooks.BEFORE_ADD_LIQUIDITY_FLAG | Hooks.BEFORE_SWAP_FLAG | Hooks.AFTER_SWAP_FLAG
            | Hooks.BEFORE_DONATE_FLAG
            | Hooks.BEFORE_SWAP_RETURNS_DELTA_FLAG | Hooks.AFTER_SWAP_RETURNS_DELTA_FLAG
    );

    struct DeployConfig {
        address deployer;
        address idrx;
        IPoolManager poolManager;
        address agent;
        address[] adminOwners;
        address[] treasuryOwners;
        address[] custodians;
    }

    struct Deployment {
        address adminSafe;
        address treasurySafe;
        address timelock;
        address implementation;
        address operations;
        address proxy;
        address hook;
        address agentTaskManager;
    }

    error HookDeployFailed(address expected);

    function run() external returns (Deployment memory deployment) {
        uint256 deployerKey = vm.envUint("PRIVATE_KEY");
        DeployConfig memory config = DeployConfig({
            deployer: vm.addr(deployerKey),
            idrx: vm.envAddress("IDRX"),
            poolManager: IPoolManager(vm.envAddress("POOL_MANAGER")),
            agent: vm.envAddress("AGENT_WALLET"),
            adminOwners: _addressesFromEnvironment("SAFE_ADMIN_OWNER_", 3),
            treasuryOwners: _addressesFromEnvironment("SAFE_TREASURY_OWNER_", 3),
            custodians: _addressesFromEnvironment("CUSTODIAN_", 5)
        });

        _requireCode(address(CREATE_X), "CreateX");
        _requireCode(ARACHNID_DEPLOYER, "Arachnid deployer");
        _requireCode(address(SAFE_PROXY_FACTORY), "SafeProxyFactory");
        _requireCode(SAFE_L2_SINGLETON, "SafeL2 singleton");
        _requireCode(SAFE_FALLBACK_HANDLER, "Safe fallback handler");
        _requireCode(address(config.poolManager), "PoolManager");
        _requireCode(config.idrx, "IDRX");

        vm.startBroadcast(deployerKey);
        deployment = deploy(config);
        vm.stopBroadcast();

        console.log("adminSafe        ", deployment.adminSafe);
        console.log("treasurySafe     ", deployment.treasurySafe);
        console.log("timelock         ", deployment.timelock);
        console.log("implementation   ", deployment.implementation);
        console.log("operations       ", deployment.operations);
        console.log("proxy            ", deployment.proxy);
        console.log("hook             ", deployment.hook);
        console.log("agentTaskManager ", deployment.agentTaskManager);
    }

    function deploy(DeployConfig memory config) public returns (Deployment memory deployment) {
        deployment.adminSafe = _deploySafe(config.adminOwners, uint256(keccak256("pulsar.safe.admin")));
        deployment.treasurySafe = _deploySafe(config.treasuryOwners, uint256(keccak256("pulsar.safe.treasury")));

        address[] memory governors = new address[](1);
        governors[0] = deployment.adminSafe;
        deployment.timelock = _deployCreate2(
            config.deployer,
            "pulsar.timelock",
            abi.encodePacked(
                type(TimelockController).creationCode,
                abi.encode(TIMELOCK_MINIMUM_DELAY, governors, governors, address(0))
            )
        );

        deployment.implementation =
            _deployCreate2(config.deployer, "pulsar.implementation", type(PulsarProtocol).creationCode);
        deployment.operations = _deployCreate2(config.deployer, "pulsar.ops", type(PulsarProtocolOps).creationCode);

        bytes memory proxyInitCode =
            abi.encodePacked(type(PulsarProxy).creationCode, abi.encode(deployment.implementation));
        bytes32 proxySalt = _salt(config.deployer, "pulsar.proxy.v2");
        address predictedProxy = _predictCreate2(config.deployer, proxySalt, proxyInitCode);

        deployment.hook = _deployHook(config, deployment.timelock, predictedProxy);
        deployment.proxy = _deployProxy(config, deployment, proxySalt, proxyInitCode, predictedProxy);

        deployment.agentTaskManager = _deployCreate2(
            config.deployer,
            "pulsar.agent-task-manager",
            abi.encodePacked(
                type(AgentTaskManager).creationCode,
                abi.encode(deployment.proxy, deployment.timelock, deployment.adminSafe, config.agent)
            )
        );
    }

    function _deployHook(DeployConfig memory config, address timelock, address proxy) internal returns (address hook) {
        bytes memory constructorArguments = abi.encode(address(config.poolManager), proxy, config.idrx, timelock, proxy);
        (address predicted, bytes32 salt) =
            HookMiner.find(ARACHNID_DEPLOYER, HOOK_FLAGS, type(PulsarSwapHook).creationCode, constructorArguments);
        if (predicted.code.length > 0) return predicted;

        (bool success,) =
            ARACHNID_DEPLOYER.call(abi.encodePacked(salt, type(PulsarSwapHook).creationCode, constructorArguments));
        if (!success || predicted.code.length == 0) revert HookDeployFailed(predicted);

        hook = predicted;
    }

    function _deployProxy(
        DeployConfig memory config,
        Deployment memory deployment,
        bytes32 proxySalt,
        bytes memory proxyInitCode,
        address predictedProxy
    ) internal returns (address proxy) {
        if (predictedProxy.code.length > 0) return predictedProxy;

        bytes memory initializeCall = abi.encodeCall(
            PulsarProtocol.initialize,
            (
                deployment.timelock,
                deployment.adminSafe,
                config.idrx,
                deployment.treasurySafe,
                config.poolManager,
                deployment.hook,
                deployment.operations,
                config.custodians
            )
        );

        proxy = CREATE_X.deployCreate2AndInit(
            proxySalt, proxyInitCode, initializeCall, ICreateX.Values({constructorAmount: 0, initCallAmount: 0})
        );
        if (proxy != predictedProxy) revert UnexpectedAddress(predictedProxy, proxy);
    }

    function _addressesFromEnvironment(string memory prefix, uint256 count)
        internal
        view
        returns (address[] memory addresses)
    {
        addresses = new address[](count);
        for (uint256 index = 0; index < count; index++) {
            addresses[index] = vm.envAddress(string.concat(prefix, vm.toString(index + 1)));
        }
    }
}
