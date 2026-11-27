// SPDX-License-Identifier: MIT
pragma solidity 0.8.34;

/// @notice ABI-compatible view of the pinned Polymarket NegRiskOperator implementation.
interface INegRiskOperator {
    error OnlyOracle();
    error OracleAlreadyInitialized();
    error InvalidPayouts();
    error OnlyFlagged();
    error OnlyNotFlagged();
    error DelayPeriodNotOver();
    error ResultNotAvailable();
    error QuestionWithRequestIdAlreadyPrepared();
    error InvalidRequestId();
    error QuestionAlreadyReported();

    function nrAdapter() external view returns (address);
    function oracle() external view returns (address);
    function DELAY_PERIOD() external view returns (uint256);
    function questionIds(bytes32 requestId) external view returns (bytes32);
    function results(bytes32 questionId) external view returns (bool);
    function flaggedAt(bytes32 questionId) external view returns (uint256);
    function reportedAt(bytes32 questionId) external view returns (uint256);

    function setOracle(address oracle_) external;
    function prepareMarket(uint256 feeBips, bytes calldata data) external returns (bytes32);
    function prepareQuestion(bytes32 marketId, bytes calldata data, bytes32 requestId) external returns (bytes32);
    function reportPayouts(bytes32 requestId, uint256[] calldata payouts) external;
    function resolveQuestion(bytes32 questionId) external;
    function flagQuestion(bytes32 questionId) external;
    function unflagQuestion(bytes32 questionId) external;
    function emergencyResolveQuestion(bytes32 questionId, bool result) external;
    function prepareCondition(address oracle_, bytes32 questionId, uint256 outcomeSlotCount) external;

    function addAdmin(address admin) external;
    function removeAdmin(address admin) external;
    function renounceAdmin() external;
    function isAdmin(address account) external view returns (bool);
}
