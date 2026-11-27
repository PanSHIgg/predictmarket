// SPDX-License-Identifier: MIT
pragma solidity 0.8.34;

import {IERC20} from "@openzeppelin/contracts/token/ERC20/IERC20.sol";
import {SafeERC20} from "@openzeppelin/contracts/token/ERC20/utils/SafeERC20.sol";
import {IConditionalTokens} from "./ctf/IConditionalTokens.sol";
import {IMarketRegistry} from "./interfaces/IMarketRegistry.sol";
import {INegRiskAdapter} from "./interfaces/INegRiskAdapter.sol";
import {INegRiskOperator} from "./interfaces/INegRiskOperator.sol";
import {IUmaCtfAdapter} from "./interfaces/IUmaCtfAdapter.sol";
import {UmaAncillaryData} from "./uma/UmaAncillaryData.sol";

/// @notice Fixed-option NegRisk event registry. Every option is an independent UMA question whose ancillary
/// data instructs voters to select exactly one winner; the operator then writes each boolean result into NegRisk.
contract FixedEventRegistry is IMarketRegistry {
    using SafeERC20 for IERC20;

    struct OptionInput {
        string question;
        string resolutionSource;
        bytes32 rulesHash;
    }

    struct EventData {
        bytes32 eventKey;
        bytes32 rulesHash;
        bytes32 optionsHash;
        uint64 closeTime;
        uint8 optionCount;
    }

    struct OptionData {
        bytes32 questionId;
        bytes32 requestId;
        bytes32 rulesHash;
    }

    struct EventContext {
        bytes32 eventKey;
        bytes32 rulesHash;
        uint64 closeTime;
        bytes32 marketId;
    }

    error Unauthorized();
    error InvalidConfiguration();
    error EventAlreadyExists();
    error UnknownEvent();
    error UnknownQuestion();
    error UnknownRequest();

    event EventCreated(
        bytes32 indexed marketId,
        bytes32 indexed eventKey,
        bytes32 rulesHash,
        bytes32 optionsHash,
        uint64 closeTime,
        uint8 optionCount
    );
    event OptionCreated(
        bytes32 indexed marketId,
        bytes32 indexed questionId,
        bytes32 indexed requestId,
        uint8 optionIndex,
        bytes32 optionRulesHash
    );

    uint8 public constant MAX_OPTIONS = 8;

    IConditionalTokens public immutable override ctf;
    address public immutable override collateral;
    INegRiskAdapter public immutable override negRiskAdapter;
    INegRiskOperator public immutable negRiskOperator;
    IUmaCtfAdapter public immutable umaCtfAdapter;
    address public immutable marketAdmin;
    uint256 public immutable reward;
    uint256 public immutable proposalBond;
    uint256 public immutable liveness;

    mapping(bytes32 eventKey => bytes32 marketId) public marketForEventKey;
    mapping(bytes32 marketId => EventData) private _events;
    mapping(bytes32 marketId => OptionData[]) private _options;
    mapping(bytes32 questionId => bytes32 marketId) private _marketForQuestion;
    mapping(bytes32 questionId => uint8 optionIndex) private _optionIndexForQuestion;
    mapping(bytes32 requestId => bytes32 questionId) private _questionForRequest;

    constructor(
        INegRiskAdapter adapter_,
        INegRiskOperator operator_,
        IUmaCtfAdapter umaCtfAdapter_,
        address marketAdmin_,
        uint256 reward_,
        uint256 proposalBond_,
        uint256 liveness_
    ) {
        if (
            address(adapter_).code.length == 0 || address(operator_).code.length == 0
                || address(umaCtfAdapter_).code.length == 0 || marketAdmin_ == address(0)
                || operator_.nrAdapter() != address(adapter_) || operator_.oracle() != address(umaCtfAdapter_)
                || umaCtfAdapter_.ctf() != address(operator_) || liveness_ == 0
        ) revert InvalidConfiguration();
        negRiskAdapter = adapter_;
        ctf = adapter_.ctf();
        collateral = adapter_.col();
        negRiskOperator = operator_;
        umaCtfAdapter = umaCtfAdapter_;
        marketAdmin = marketAdmin_;
        reward = reward_;
        proposalBond = proposalBond_;
        liveness = liveness_;
    }

    /// @notice Atomically prepares the NegRisk market, initializes every UMA option question, and freezes the set.
    /// @dev The admin must first approve this registry for `reward * options.length` collateral. One exact temporary
    /// adapter allowance covers all initialization rewards in this transaction and is reset before return. A revert in
    /// any option rolls back the whole market preparation, preserving the frozen-option invariant. `closeTime` is
    /// encoded for UMA voters and enforced for trading by the exchange; the OO does not itself reject early proposals.
    function createEvent(bytes32 eventKey, bytes32 rulesHash, uint64 closeTime, OptionInput[] calldata options)
        external
        returns (bytes32 marketId)
    {
        if (msg.sender != marketAdmin) revert Unauthorized();
        if (eventKey == bytes32(0) || rulesHash == bytes32(0) || closeTime <= block.timestamp) {
            revert InvalidConfiguration();
        }
        if (marketForEventKey[eventKey] != bytes32(0)) revert EventAlreadyExists();
        uint8 count = _validateOptions(options);

        bytes32[] memory optionRulesHashes = new bytes32[](count);
        for (uint256 i; i < count; ++i) {
            optionRulesHashes[i] = options[i].rulesHash;
        }
        bytes32 optionsHash = keccak256(abi.encode(optionRulesHashes));

        marketId = negRiskOperator.prepareMarket(0, abi.encode(eventKey, rulesHash, optionsHash, closeTime));
        if (marketId == bytes32(0)) revert InvalidConfiguration();
        marketForEventKey[eventKey] = marketId;
        _events[marketId] = EventData(eventKey, rulesHash, optionsHash, closeTime, count);
        emit EventCreated(marketId, eventKey, rulesHash, optionsHash, closeTime, count);

        _initializeOptions(EventContext(eventKey, rulesHash, closeTime, marketId), options, msg.sender);
    }

    function getEvent(bytes32 marketId) external view returns (EventData memory) {
        return _getEvent(marketId);
    }

    function getOptions(bytes32 marketId) external view returns (OptionData[] memory) {
        _getEvent(marketId);
        return _options[marketId];
    }

    function getQuestionIds(bytes32 marketId) external view returns (bytes32[] memory questionIds) {
        _getEvent(marketId);
        OptionData[] memory options = _options[marketId];
        questionIds = new bytes32[](options.length);
        for (uint256 i; i < options.length; ++i) {
            questionIds[i] = options[i].questionId;
        }
    }

    function getRequestIds(bytes32 marketId) external view returns (bytes32[] memory requestIds) {
        OptionData[] memory options = _options[marketId];
        _getEvent(marketId);
        requestIds = new bytes32[](options.length);
        for (uint256 i; i < options.length; ++i) {
            requestIds[i] = options[i].requestId;
        }
    }

    function getOptionCount(bytes32 marketId) external view returns (uint8) {
        return _events[marketId].optionCount;
    }

    function getEventId(bytes32 questionId) public view returns (bytes32 marketId) {
        marketId = _marketForQuestion[questionId];
        if (marketId == bytes32(0)) revert UnknownQuestion();
    }

    function getRequestId(bytes32 questionId) external view returns (bytes32) {
        bytes32 marketId = getEventId(questionId);
        return _options[marketId][_optionIndexForQuestion[questionId]].requestId;
    }

    function getQuestionIdForRequest(bytes32 requestId) external view returns (bytes32 questionId) {
        questionId = _questionForRequest[requestId];
        if (questionId == bytes32(0)) revert UnknownRequest();
    }

    function getOptionByQuestion(bytes32 questionId)
        external
        view
        returns (bytes32 marketId, uint8 optionIndex, bytes32 requestId, bytes32 rulesHash)
    {
        marketId = getEventId(questionId);
        optionIndex = _optionIndexForQuestion[questionId];
        OptionData memory option = _options[marketId][optionIndex];
        return (marketId, optionIndex, option.requestId, option.rulesHash);
    }

    function getMarketCloseTime(bytes32 questionId) external view returns (uint64) {
        return _events[getEventId(questionId)].closeTime;
    }

    function getMarketIds(bytes32 questionId)
        external
        view
        returns (bytes32 conditionId, uint256 yesTokenId, uint256 noTokenId)
    {
        getEventId(questionId);
        conditionId = negRiskAdapter.getConditionId(questionId);
        yesTokenId = negRiskAdapter.getPositionId(questionId, true);
        noTokenId = negRiskAdapter.getPositionId(questionId, false);
    }

    /// @notice Returns refunded per-question creation rewards held by this registry after final adapter resolution.
    function sweepRewardToken(address to, uint256 amount) external {
        if (msg.sender != marketAdmin) revert Unauthorized();
        if (to == address(0)) revert InvalidConfiguration();
        IERC20(collateral).safeTransfer(to, amount);
    }

    function _initializeOptions(EventContext memory context, OptionInput[] calldata options, address payer) private {
        uint256 count = options.length;
        IERC20 rewardToken = IERC20(collateral);
        uint256 totalReward = reward * count;
        if (totalReward != 0) {
            rewardToken.safeTransferFrom(payer, address(this), totalReward);
            rewardToken.forceApprove(address(umaCtfAdapter), totalReward);
        }

        for (uint8 i; i < count; ++i) {
            (bytes32 questionId, bytes32 requestId) = _initializeOption(context, i, options[i]);
            _options[context.marketId].push(OptionData(questionId, requestId, options[i].rulesHash));
            _marketForQuestion[questionId] = context.marketId;
            _optionIndexForQuestion[questionId] = i;
            _questionForRequest[requestId] = questionId;
            emit OptionCreated(context.marketId, questionId, requestId, i, options[i].rulesHash);
        }

        if (totalReward != 0) rewardToken.forceApprove(address(umaCtfAdapter), 0);
    }

    function _initializeOption(EventContext memory context, uint8 optionIndex, OptionInput calldata option)
        private
        returns (bytes32 questionId, bytes32 requestId)
    {
        bytes memory ancillaryData = UmaAncillaryData.negRiskOption(
            context.eventKey,
            optionIndex,
            option.question,
            option.resolutionSource,
            context.rulesHash,
            option.rulesHash,
            context.closeTime
        );
        requestId = umaCtfAdapter.initialize(ancillaryData, collateral, reward, proposalBond, liveness);
        questionId = negRiskOperator.prepareQuestion(
            context.marketId,
            abi.encode(context.eventKey, context.rulesHash, option.rulesHash, optionIndex, requestId),
            requestId
        );
        if (questionId == bytes32(0) || requestId == bytes32(0) || (uint256(questionId) & 0xff) != optionIndex) {
            revert InvalidConfiguration();
        }
    }

    function _getEvent(bytes32 marketId) private view returns (EventData storage data) {
        data = _events[marketId];
        if (data.eventKey == bytes32(0)) revert UnknownEvent();
    }

    function _validateOptions(OptionInput[] calldata options) private pure returns (uint8) {
        if (options.length < 2 || options.length > MAX_OPTIONS) revert InvalidConfiguration();
        for (uint256 i; i < options.length; ++i) {
            if (
                bytes(options[i].question).length == 0 || bytes(options[i].resolutionSource).length == 0
                    || options[i].rulesHash == bytes32(0)
            ) revert InvalidConfiguration();
            for (uint256 j; j < i; ++j) {
                if (options[j].rulesHash == options[i].rulesHash) revert InvalidConfiguration();
            }
        }
        // forge-lint: disable-next-line(unsafe-typecast)
        return uint8(options.length);
    }
}
