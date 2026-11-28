// SPDX-License-Identifier: MIT
pragma solidity 0.8.34;

import {IERC20} from "@openzeppelin/contracts/token/ERC20/IERC20.sol";

struct UmaFixedPointUnsigned {
    uint256 rawValue;
}

interface IUmaFinder {
    function changeImplementationAddress(bytes32 interfaceName, address implementationAddress) external;
    function getImplementationAddress(bytes32 interfaceName) external view returns (address);
    function owner() external view returns (address);
    function transferOwnership(address newOwner) external;
}

interface IUmaRegistry {
    function addMember(uint256 roleId, address newMember) external;
    function removeMember(uint256 roleId, address memberToRemove) external;
    function resetMember(uint256 roleId, address newMember) external;
    function registerContract(address[] calldata parties, address contractAddress) external;
    function isContractRegistered(address contractAddress) external view returns (bool);
    function getMember(uint256 roleId) external view returns (address);
    function holdsRole(uint256 roleId, address memberToCheck) external view returns (bool);
}

interface IUmaVotingToken {
    function addMinter(address account) external;
    function removeMember(uint256 roleId, address memberToRemove) external;
    function resetMember(uint256 roleId, address newMember) external;
    function mint(address recipient, uint256 value) external returns (bool);
    function approve(address spender, uint256 amount) external returns (bool);
    function transfer(address to, uint256 amount) external returns (bool);
    function balanceOf(address account) external view returns (uint256);
    function totalSupply() external view returns (uint256);
    function getMember(uint256 roleId) external view returns (address);
    function holdsRole(uint256 roleId, address memberToCheck) external view returns (bool);
}

interface IUmaIdentifierWhitelist {
    function addSupportedIdentifier(bytes32 identifier) external;
    function isIdentifierSupported(bytes32 identifier) external view returns (bool);
    function owner() external view returns (address);
    function transferOwnership(address newOwner) external;
}

interface IUmaCollateralWhitelist {
    function addToWhitelist(address newElement) external;
    function isOnWhitelist(address elementToCheck) external view returns (bool);
    function owner() external view returns (address);
    function transferOwnership(address newOwner) external;
}

interface IUmaStore {
    function setFinalFee(address currency, UmaFixedPointUnsigned calldata newFinalFee) external;
    function resetMember(uint256 roleId, address newMember) external;
    function getMember(uint256 roleId) external view returns (address);
    function holdsRole(uint256 roleId, address memberToCheck) external view returns (bool);
}

interface IUmaVotingV2 {
    function commitVote(bytes32 identifier, uint256 time, bytes memory ancillaryData, bytes32 hash) external;
    function revealVote(bytes32 identifier, uint256 time, int256 price, bytes memory ancillaryData, int256 salt)
        external;
    function processResolvablePriceRequests() external;
    function getPrice(bytes32 identifier, uint256 time, bytes memory ancillaryData) external view returns (int256);
    function getCurrentRoundId() external view returns (uint32);
    function getVotePhase() external view returns (uint8);
    function stake(uint128 amount) external;
    function stakeTo(address recipient, uint128 amount) external;
    function owner() external view returns (address);
    function transferOwnership(address newOwner) external;
    function gat() external view returns (uint128);
    function spat() external view returns (uint64);
    function cumulativeStake() external view returns (uint128);
}

struct UmaOORequestSettings {
    bool eventBased;
    bool refundOnDispute;
    bool callbackOnPriceProposed;
    bool callbackOnPriceDisputed;
    bool callbackOnPriceSettled;
    uint256 bond;
    uint256 customLiveness;
}

struct UmaOORequest {
    address proposer;
    address disputer;
    IERC20 currency;
    bool settled;
    UmaOORequestSettings requestSettings;
    int256 proposedPrice;
    int256 resolvedPrice;
    uint256 expirationTime;
    uint256 reward;
    uint256 finalFee;
}

interface IOptimisticOracleV2 {
    function requestPrice(
        bytes32 identifier,
        uint256 timestamp,
        bytes memory ancillaryData,
        IERC20 currency,
        uint256 reward
    ) external returns (uint256);
    function setEventBased(bytes32 identifier, uint256 timestamp, bytes memory ancillaryData) external;
    function setCallbacks(
        bytes32 identifier,
        uint256 timestamp,
        bytes memory ancillaryData,
        bool onPriceProposed,
        bool onPriceDisputed,
        bool onPriceSettled
    ) external;
    function setBond(bytes32 identifier, uint256 timestamp, bytes memory ancillaryData, uint256 bond)
        external
        returns (uint256);
    function setCustomLiveness(bytes32 identifier, uint256 timestamp, bytes memory ancillaryData, uint256 liveness)
        external;
    function proposePrice(
        address requester,
        bytes32 identifier,
        uint256 timestamp,
        bytes memory ancillaryData,
        int256 proposedPrice
    ) external returns (uint256);
    function disputePrice(address requester, bytes32 identifier, uint256 timestamp, bytes memory ancillaryData)
        external
        returns (uint256);
    function settle(address requester, bytes32 identifier, uint256 timestamp, bytes memory ancillaryData)
        external
        returns (uint256);
    function settleAndGetPrice(bytes32 identifier, uint256 timestamp, bytes memory ancillaryData)
        external
        returns (int256);
    function getRequest(address requester, bytes32 identifier, uint256 timestamp, bytes memory ancillaryData)
        external
        view
        returns (UmaOORequest memory);
    function getState(address requester, bytes32 identifier, uint256 timestamp, bytes memory ancillaryData)
        external
        view
        returns (uint8);
    function hasPrice(address requester, bytes32 identifier, uint256 timestamp, bytes memory ancillaryData)
        external
        view
        returns (bool);
    function stampAncillaryData(bytes memory ancillaryData, address requester) external pure returns (bytes memory);
    function defaultLiveness() external view returns (uint256);
}
