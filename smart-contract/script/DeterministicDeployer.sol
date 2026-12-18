// SPDX-License-Identifier: MIT
pragma solidity ^0.8.26;

import {Script} from "forge-std/Script.sol";

interface ICreateX {
    struct Values {
        uint256 constructorAmount;
        uint256 initCallAmount;
    }

    function deployCreate2(bytes32 salt, bytes memory initCode) external payable returns (address newContract);

    function deployCreate2AndInit(bytes32 salt, bytes memory initCode, bytes memory data, Values memory values)
        external
        payable
        returns (address newContract);

    function computeCreate2Address(bytes32 salt, bytes32 initCodeHash) external view returns (address computedAddress);
}

interface ISafeProxyFactory {
    function createProxyWithNonce(address singleton, bytes memory initializer, uint256 saltNonce)
        external
        returns (address proxy);

    function proxyCreationCode() external pure returns (bytes memory);
}

interface ISafeSetup {
    function setup(
        address[] calldata owners,
        uint256 threshold,
        address to,
        bytes calldata data,
        address fallbackHandler,
        address paymentToken,
        uint256 payment,
        address payable paymentReceiver
    ) external;
}

abstract contract DeterministicDeployer is Script {
    ICreateX internal constant CREATE_X = ICreateX(0xba5Ed099633D3B313e4D5F7bdc1305d3c28ba5Ed);
    address internal constant ARACHNID_DEPLOYER = 0x4e59b44847b379578588920cA78FbF26c0B4956C;
    ISafeProxyFactory internal constant SAFE_PROXY_FACTORY =
        ISafeProxyFactory(0x4e1DCf7AD4e460CfD30791CCC4F9c8a4f820ec67);
    address internal constant SAFE_L2_SINGLETON = 0x29fcB43b46531BcA003ddC8FCB67FFE91900C762;
    address internal constant SAFE_FALLBACK_HANDLER = 0xfd0732Dc9E303f09fCEf3a7388Ad10A83459Ec99;
    uint256 internal constant SAFE_THRESHOLD = 2;

    error MissingCode(address target, string name);
    error UnexpectedAddress(address expected, address actual);

    function _salt(address deployer, string memory label) internal pure returns (bytes32) {
        return bytes32(abi.encodePacked(deployer, bytes1(0x00), bytes11(keccak256(bytes(label)))));
    }

    function _predictCreate2(address deployer, bytes32 salt, bytes memory initCode) internal view returns (address) {
        bytes32 guardedSalt = keccak256(abi.encodePacked(bytes32(uint256(uint160(deployer))), salt));
        return CREATE_X.computeCreate2Address(guardedSalt, keccak256(initCode));
    }

    function _requireCode(address target, string memory name) internal view {
        if (target.code.length == 0) revert MissingCode(target, name);
    }

    function _deployCreate2(address deployer, string memory label, bytes memory initCode)
        internal
        returns (address deployed)
    {
        bytes32 salt = _salt(deployer, label);
        address predicted = _predictCreate2(deployer, salt, initCode);
        if (predicted.code.length > 0) return predicted;

        deployed = CREATE_X.deployCreate2(salt, initCode);
        if (deployed != predicted) revert UnexpectedAddress(predicted, deployed);
    }

    function _safeInitializer(address[] memory owners) internal pure returns (bytes memory) {
        return abi.encodeCall(
            ISafeSetup.setup,
            (owners, SAFE_THRESHOLD, address(0), "", SAFE_FALLBACK_HANDLER, address(0), 0, payable(address(0)))
        );
    }

    function _predictSafe(address[] memory owners, uint256 saltNonce) internal view returns (address) {
        bytes32 salt = keccak256(abi.encodePacked(keccak256(_safeInitializer(owners)), saltNonce));
        bytes memory deploymentData =
            abi.encodePacked(SAFE_PROXY_FACTORY.proxyCreationCode(), uint256(uint160(SAFE_L2_SINGLETON)));
        return vm.computeCreate2Address(salt, keccak256(deploymentData), address(SAFE_PROXY_FACTORY));
    }

    function _deploySafe(address[] memory owners, uint256 saltNonce) internal returns (address safe) {
        address predicted = _predictSafe(owners, saltNonce);
        if (predicted.code.length > 0) return predicted;

        safe = SAFE_PROXY_FACTORY.createProxyWithNonce(SAFE_L2_SINGLETON, _safeInitializer(owners), saltNonce);
        if (safe != predicted) revert UnexpectedAddress(predicted, safe);
    }
}
