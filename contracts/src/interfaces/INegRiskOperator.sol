// SPDX-License-Identifier: MIT
pragma solidity 0.8.34;

import {INegRiskAdapter} from "./INegRiskAdapter.sol";

/// @notice Event-level payout coordinator for the pinned NegRiskAdapter.
interface INegRiskOperator {
    error Unauthorized();
    error InvalidConfiguration();
    error OnlyOracle();
    error InvalidPayouts();
    error MarketOpen();
    error UnknownEvent();
    error EventAlreadyFinalized();
    error InvalidWinnerCount();
    error InvalidWinner();
    error EmergencyScheduled();
    error NoEmergencyScheduled();
    error DelayPeriodNotOver();
    error ResultNotAvailable();
    error QuestionWithRequestIdAlreadyPrepared();
    error InvalidRequestId();
    error QuestionAlreadyReported();

    function nrAdapter() external view returns (INegRiskAdapter);
    function oracle() external view returns (address);
    function registry() external view returns (address);
    function emergencyAdmin() external view returns (address);
    function DELAY_PERIOD() external view returns (uint256);
    function EMERGENCY_SAFETY_PERIOD() external view returns (uint256);
    function questionIds(bytes32 requestId) external view returns (bytes32);
    function results(bytes32 questionId) external view returns (bool);
    function reportedAt(bytes32 questionId) external view returns (uint256);

    function setOracle(address oracle_) external;
    function setRegistry(address registry_) external;
    function prepareMarket(uint64 closeTime, uint8 optionCount, bytes calldata data) external returns (bytes32);
    function prepareQuestion(bytes32 marketId, bytes calldata data, bytes32 requestId) external returns (bytes32);
    function reportPayouts(bytes32 requestId, uint256[] calldata payouts) external;
    function finalizeEvent(bytes32 marketId) external;
    function scheduleEmergencyResolution(bytes32 marketId, uint8 winner) external;
    function cancelEmergencyResolution(bytes32 marketId) external;
    function finalizeEmergencyResolution(bytes32 marketId) external;
}
