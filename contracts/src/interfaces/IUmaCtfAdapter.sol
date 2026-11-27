// SPDX-License-Identifier: MIT
pragma solidity 0.8.34;

/// @notice ABI-compatible view of the pinned Polymarket UmaCtfAdapter implementation.
struct UmaQuestionData {
    uint256 requestTimestamp;
    uint256 reward;
    uint256 proposalBond;
    uint256 liveness;
    uint256 emergencyResolutionTimestamp;
    bool resolved;
    bool paused;
    bool reset;
    bool refund;
    address rewardToken;
    address creator;
    bytes ancillaryData;
}

interface IUmaCtfAdapter {
    error NotInitialized();
    error NotFlagged();
    error NotReadyToResolve();
    error Resolved();
    error Initialized();
    error UnsupportedToken();
    error Flagged();
    error Paused();
    error SafetyPeriodPassed();
    error SafetyPeriodNotPassed();
    error PriceNotAvailable();
    error InvalidAncillaryData();
    error NotOptimisticOracle();
    error InvalidOOPrice();
    error InvalidPayouts();

    function initialize(
        bytes memory ancillaryData,
        address rewardToken,
        uint256 reward,
        uint256 proposalBond,
        uint256 liveness
    ) external returns (bytes32);
    function ready(bytes32 questionID) external view returns (bool);
    function resolve(bytes32 questionID) external;
    function getExpectedPayouts(bytes32 questionID) external view returns (uint256[] memory);
    function isInitialized(bytes32 questionID) external view returns (bool);
    function isFlagged(bytes32 questionID) external view returns (bool);
    function getQuestion(bytes32 questionID) external view returns (UmaQuestionData memory);

    function flag(bytes32 questionID) external;
    function unflag(bytes32 questionID) external;
    function reset(bytes32 questionID) external;
    function emergencyResolve(bytes32 questionID, uint256[] calldata payouts) external;
    function pause(bytes32 questionID) external;
    function unpause(bytes32 questionID) external;

    function ctf() external view returns (address);
    function optimisticOracle() external view returns (address);
    function EMERGENCY_SAFETY_PERIOD() external view returns (uint256);
    function YES_OR_NO_IDENTIFIER() external view returns (bytes32);

    function addAdmin(address admin) external;
    function removeAdmin(address admin) external;
    function renounceAdmin() external;
    function isAdmin(address account) external view returns (bool);
}
