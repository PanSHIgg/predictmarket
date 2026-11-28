// SPDX-License-Identifier: MIT
pragma solidity 0.8.34;

import {INegRiskAdapter} from "./interfaces/INegRiskAdapter.sol";
import {INegRiskOperator} from "./interfaces/INegRiskOperator.sol";
import {IUmaCtfAdapter} from "./interfaces/IUmaCtfAdapter.sol";

/// @notice Stages individual UMA answers and writes CTF payouts only for a complete, single-winner event.
contract NegRiskEventOperator is INegRiskOperator {
    struct EventState {
        uint64 closeTime;
        uint8 optionCount;
        uint8 emergencyWinner;
        bool finalized;
        uint256 emergencyReadyAt;
    }

    event QuestionReported(
        bytes32 indexed marketId, bytes32 indexed questionId, bytes32 indexed requestId, bool result
    );
    event EventFinalized(bytes32 indexed marketId, uint8 indexed winner, bool emergency);
    event EmergencyResolutionScheduled(bytes32 indexed marketId, uint8 indexed winner, uint256 readyAt);
    event EmergencyResolutionCancelled(bytes32 indexed marketId);

    uint256 public constant override EMERGENCY_SAFETY_PERIOD = 2 days;
    uint256 public immutable override DELAY_PERIOD;
    INegRiskAdapter public immutable override nrAdapter;
    address public immutable override emergencyAdmin;
    address private immutable _initializer;
    address public override oracle;
    address public override registry;

    mapping(bytes32 marketId => EventState) public events;
    mapping(bytes32 marketId => bytes32[]) private _questions;
    mapping(bytes32 questionId => bytes32) private _marketForQuestion;
    mapping(bytes32 requestId => bytes32) public override questionIds;
    mapping(bytes32 questionId => bool) public override results;
    mapping(bytes32 questionId => uint256) public override reportedAt;

    constructor(INegRiskAdapter adapter, address emergencyAdmin_, uint256 delay) {
        if (address(adapter).code.length == 0 || emergencyAdmin_ == address(0) || delay == 0) {
            revert InvalidConfiguration();
        }
        nrAdapter = adapter;
        emergencyAdmin = emergencyAdmin_;
        DELAY_PERIOD = delay;
        _initializer = msg.sender;
    }

    modifier onlyRegistry() {
        if (msg.sender != registry) revert Unauthorized();
        _;
    }

    modifier onlyEmergencyAdmin() {
        if (msg.sender != emergencyAdmin) revert Unauthorized();
        _;
    }

    function setOracle(address oracle_) external override {
        if (msg.sender != _initializer) revert Unauthorized();
        if (
            oracle != address(0) || oracle_.code.length == 0 || IUmaCtfAdapter(oracle_).ctf() != address(this)
                || !IUmaCtfAdapter(oracle_).negativeRisk()
        ) revert InvalidConfiguration();
        oracle = oracle_;
    }

    function setRegistry(address registry_) external override {
        if (msg.sender != _initializer) revert Unauthorized();
        if (registry != address(0) || registry_.code.length == 0 || oracle == address(0)) {
            revert InvalidConfiguration();
        }
        registry = registry_;
    }

    function prepareMarket(uint64 closeTime, uint8 optionCount, bytes calldata data)
        external
        override
        onlyRegistry
        returns (bytes32 marketId)
    {
        if (closeTime <= block.timestamp || optionCount < 2 || optionCount > 8) {
            revert InvalidConfiguration();
        }
        marketId = nrAdapter.prepareMarket(0, data);
        if (marketId == bytes32(0)) revert InvalidConfiguration();
        events[marketId] = EventState(closeTime, optionCount, 0, false, 0);
    }

    function prepareQuestion(bytes32 marketId, bytes calldata data, bytes32 requestId)
        external
        override
        onlyRegistry
        returns (bytes32 questionId)
    {
        EventState storage state = events[marketId];
        if (state.closeTime == 0) revert UnknownEvent();
        if (_questions[marketId].length >= state.optionCount || requestId == bytes32(0)) revert InvalidConfiguration();
        if (questionIds[requestId] != bytes32(0)) revert QuestionWithRequestIdAlreadyPrepared();

        questionId = nrAdapter.prepareQuestion(marketId, data);
        _questions[marketId].push(questionId);
        _marketForQuestion[questionId] = marketId;
        questionIds[requestId] = questionId;
    }

    function reportPayouts(bytes32 requestId, uint256[] calldata payouts) external override {
        if (msg.sender != oracle) revert OnlyOracle();
        if (payouts.length != 2 || payouts[0] > 1 || payouts[1] != 1 - payouts[0]) revert InvalidPayouts();
        bytes32 questionId = questionIds[requestId];
        if (questionId == bytes32(0)) revert InvalidRequestId();
        bytes32 marketId = _marketForQuestion[questionId];
        EventState storage state = events[marketId];
        if (block.timestamp < state.closeTime) revert MarketOpen();
        // After an emergency, allow outstanding OO requests to settle their rewards without changing CTF payouts.
        if (state.finalized) return;
        if (reportedAt[questionId] != 0) revert QuestionAlreadyReported();
        bool result = payouts[0] == 1;
        reportedAt[questionId] = block.timestamp;
        results[questionId] = result;
        emit QuestionReported(marketId, questionId, requestId, result);
    }

    function finalizeEvent(bytes32 marketId) external override {
        EventState storage state = _pendingEvent(marketId);
        if (state.emergencyReadyAt != 0) revert EmergencyScheduled();
        bytes32[] storage questions = _questions[marketId];
        uint256 latestReport;
        uint8 winners;
        uint8 winner;
        for (uint8 i; i < state.optionCount; ++i) {
            bytes32 questionId = questions[i];
            uint256 timestamp = reportedAt[questionId];
            if (timestamp == 0) revert ResultNotAvailable();
            if (timestamp > latestReport) latestReport = timestamp;
            if (results[questionId]) {
                ++winners;
                winner = i;
            }
        }
        if (winners != 1) revert InvalidWinnerCount();
        if (block.timestamp < latestReport + DELAY_PERIOD) revert DelayPeriodNotOver();
        _finalize(marketId, state, winner, false);
    }

    function scheduleEmergencyResolution(bytes32 marketId, uint8 winner) external override onlyEmergencyAdmin {
        EventState storage state = _pendingEvent(marketId);
        if (state.emergencyReadyAt != 0) revert EmergencyScheduled();
        if (winner >= state.optionCount) revert InvalidWinner();
        state.emergencyWinner = winner;
        state.emergencyReadyAt = block.timestamp + EMERGENCY_SAFETY_PERIOD;
        emit EmergencyResolutionScheduled(marketId, winner, state.emergencyReadyAt);
    }

    function cancelEmergencyResolution(bytes32 marketId) external override onlyEmergencyAdmin {
        EventState storage state = _pendingEvent(marketId);
        if (state.emergencyReadyAt == 0) revert NoEmergencyScheduled();
        state.emergencyReadyAt = 0;
        state.emergencyWinner = 0;
        emit EmergencyResolutionCancelled(marketId);
    }

    function finalizeEmergencyResolution(bytes32 marketId) external override {
        EventState storage state = _pendingEvent(marketId);
        uint256 readyAt = state.emergencyReadyAt;
        if (readyAt == 0) revert NoEmergencyScheduled();
        if (block.timestamp < readyAt) revert DelayPeriodNotOver();
        _finalize(marketId, state, state.emergencyWinner, true);
    }

    function _pendingEvent(bytes32 marketId) private view returns (EventState storage state) {
        state = events[marketId];
        if (state.closeTime == 0 || _questions[marketId].length != state.optionCount) revert UnknownEvent();
        if (state.finalized) revert EventAlreadyFinalized();
        if (block.timestamp < state.closeTime) revert MarketOpen();
    }

    function _finalize(bytes32 marketId, EventState storage state, uint8 winner, bool emergency) private {
        state.finalized = true;
        state.emergencyReadyAt = 0;
        bytes32[] storage questions = _questions[marketId];
        for (uint8 i; i < state.optionCount; ++i) {
            nrAdapter.reportOutcome(questions[i], i == winner);
        }
        emit EventFinalized(marketId, winner, emergency);
    }
}
