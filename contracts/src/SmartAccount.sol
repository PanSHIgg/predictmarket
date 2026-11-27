// SPDX-License-Identifier: MIT
pragma solidity 0.8.34;

import {IERC1271} from "@openzeppelin/contracts/interfaces/IERC1271.sol";
import {ERC1155Holder} from "@openzeppelin/contracts/token/ERC1155/utils/ERC1155Holder.sol";
import {ReentrancyGuard} from "@openzeppelin/contracts/security/ReentrancyGuard.sol";
import {ECDSA} from "@openzeppelin/contracts/utils/cryptography/ECDSA.sol";
import {EIP712} from "@openzeppelin/contracts/utils/cryptography/EIP712.sol";

interface IRelayCallPolicy {
    function validateRelayCall(address target, bytes calldata data) external view;
}

/// @notice Immutable EOA-owned account with a separate, value-free sponsored call path.
contract SmartAccount is IERC1271, EIP712, ERC1155Holder, ReentrancyGuard {
    error Unauthorized();
    error WrongRelayer();
    error InvalidNonce();
    error ExpiredAuthorization();
    error InvalidSignature();

    event RelayedCall(uint256 indexed nonce, address indexed relayer, address indexed target, bytes32 dataHash);
    event RelayNonceInvalidated(uint256 previousNonce, uint256 newNonce);

    bytes32 public constant WALLET_CALL_TYPEHASH =
        keccak256("WalletCall(address target,bytes32 dataHash,uint256 nonce,uint256 deadline,address relayer)");

    address public immutable owner;
    IRelayCallPolicy public immutable factory;
    uint256 public relayNonce;

    constructor(address owner_) EIP712("PredictMarket Smart Account", "1") {
        if (owner_ == address(0)) revert Unauthorized();
        owner = owner_;
        factory = IRelayCallPolicy(msg.sender);
    }

    modifier onlyOwner() {
        if (msg.sender != owner) revert Unauthorized();
        _;
    }

    receive() external payable {}

    function execute(address target, uint256 value, bytes calldata data)
        external
        payable
        onlyOwner
        nonReentrant
        returns (bytes memory)
    {
        return _execute(target, value, data);
    }

    function invalidateRelayNonce(uint256 newNonce) external onlyOwner {
        uint256 previous = relayNonce;
        if (newNonce <= previous) revert InvalidNonce();
        relayNonce = newNonce;
        emit RelayNonceInvalidated(previous, newNonce);
    }

    function isValidSignature(bytes32 digest, bytes calldata signature) external view returns (bytes4) {
        return _isOwnerSignature(digest, signature) ? IERC1271.isValidSignature.selector : bytes4(0xffffffff);
    }

    function hashWalletCall(address target, bytes32 dataHash, uint256 nonce, uint256 deadline, address relayer)
        public
        view
        returns (bytes32)
    {
        return _hashTypedDataV4(keccak256(abi.encode(WALLET_CALL_TYPEHASH, target, dataHash, nonce, deadline, relayer)));
    }

    function executeRelayed(
        address target,
        bytes calldata data,
        uint256 nonce,
        uint256 deadline,
        address relayer,
        bytes calldata signature
    ) external nonReentrant returns (bytes memory) {
        if (msg.sender != relayer) revert WrongRelayer();
        if (block.timestamp >= deadline) revert ExpiredAuthorization();
        if (nonce != relayNonce) revert InvalidNonce();
        bytes32 dataHash = keccak256(data);
        if (!_isOwnerSignature(hashWalletCall(target, dataHash, nonce, deadline, relayer), signature)) {
            revert InvalidSignature();
        }
        factory.validateRelayCall(target, data);

        relayNonce = nonce + 1;
        emit RelayedCall(nonce, relayer, target, dataHash);
        return _execute(target, 0, data);
    }

    function _isOwnerSignature(bytes32 digest, bytes calldata signature) private view returns (bool) {
        (address signer, ECDSA.RecoverError error) = ECDSA.tryRecover(digest, signature);
        return error == ECDSA.RecoverError.NoError && signer == owner;
    }

    function _execute(address target, uint256 value, bytes calldata data) private returns (bytes memory result) {
        bool success;
        (success, result) = target.call{value: value}(data);
        if (!success) {
            assembly ("memory-safe") {
                revert(add(result, 0x20), mload(result))
            }
        }
    }
}
