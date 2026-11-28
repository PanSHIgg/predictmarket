// SPDX-License-Identifier: MIT
pragma solidity 0.8.34;

import {IERC20} from "@openzeppelin/contracts/token/ERC20/IERC20.sol";
import {SafeERC20} from "@openzeppelin/contracts/token/ERC20/utils/SafeERC20.sol";
import {ReentrancyGuard} from "@openzeppelin/contracts/security/ReentrancyGuard.sol";
import {Strings} from "@openzeppelin/contracts/utils/Strings.sol";
import {IConditionalTokens} from "../ctf/IConditionalTokens.sol";
import {INegRiskOperator} from "../interfaces/INegRiskOperator.sol";
import {IUmaCtfAdapter, UmaQuestionData} from "../interfaces/IUmaCtfAdapter.sol";
import {IOptimisticOracleV2, IUmaCollateralWhitelist, IUmaFinder, UmaOORequest} from "../interfaces/IUmaProtocol.sol";
import {UmaAncillaryData} from "./UmaAncillaryData.sol";

/// @notice An OO V2 requester that enforces the market close time and its accepted outcome prices.
contract MarketUmaCtfAdapter is IUmaCtfAdapter, ReentrancyGuard {
    using SafeERC20 for IERC20;

    event QuestionInitialized(bytes32 indexed questionId, uint256 indexed requestTimestamp, address indexed creator);
    event QuestionReset(bytes32 indexed questionId, uint256 indexed requestTimestamp);
    event InvalidPriceRetried(bytes32 indexed questionId, int256 price);
    event QuestionResolved(bytes32 indexed questionId, int256 price, uint256[] payouts);
    event QuestionFlagged(bytes32 indexed questionId, uint256 emergencyResolutionTimestamp);
    event QuestionUnflagged(bytes32 indexed questionId);
    event QuestionEmergencyResolved(bytes32 indexed questionId, uint256[] payouts);

    uint256 public constant override EMERGENCY_SAFETY_PERIOD = 2 days;
    bytes32 public constant override YES_OR_NO_IDENTIFIER = "YES_OR_NO_QUERY";
    uint256 public constant MAX_ANCILLARY_DATA = UmaAncillaryData.MAX_ADAPTER_ANCILLARY_DATA;

    address public immutable override ctf;
    bool public immutable override negativeRisk;
    IOptimisticOracleV2 public immutable override optimisticOracle;
    IUmaCollateralWhitelist public immutable collateralWhitelist;
    address public immutable emergencyAdmin;

    mapping(bytes32 questionId => UmaQuestionData) private _questions;
    mapping(bytes32 questionId => uint64) public override closeTimes;

    constructor(address ctf_, IUmaFinder finder, address emergencyAdmin_, bool negativeRisk_) {
        address oo = finder.getImplementationAddress("OptimisticOracleV2");
        address whitelist = finder.getImplementationAddress("CollateralWhitelist");
        if (
            ctf_.code.length == 0 || oo.code.length == 0 || whitelist.code.length == 0
                || negativeRisk_ != (emergencyAdmin_ == address(0))
        ) revert InvalidConfiguration();
        ctf = ctf_;
        optimisticOracle = IOptimisticOracleV2(oo);
        collateralWhitelist = IUmaCollateralWhitelist(whitelist);
        emergencyAdmin = emergencyAdmin_;
        negativeRisk = negativeRisk_;
    }

    modifier onlyOracle() {
        if (msg.sender != address(optimisticOracle)) revert NotOptimisticOracle();
        _;
    }

    modifier onlyEmergencyAdmin() {
        if (!isAdmin(msg.sender)) revert Unauthorized();
        _;
    }

    function initialize(
        bytes memory ancillaryData,
        address rewardToken,
        uint256 reward,
        uint256 proposalBond,
        uint256 liveness,
        uint64 closeTime
    ) external override nonReentrant returns (bytes32 questionId) {
        if (negativeRisk && msg.sender != INegRiskOperator(ctf).registry()) revert Unauthorized();
        if (closeTime <= block.timestamp || liveness == 0) revert InvalidConfiguration();
        if (!collateralWhitelist.isOnWhitelist(rewardToken)) revert UnsupportedToken();
        if (ancillaryData.length == 0 || ancillaryData.length > UmaAncillaryData.MAX_REGISTRY_ANCILLARY_DATA) {
            revert InvalidAncillaryData();
        }
        bytes memory data = _appendInitializer(ancillaryData);
        questionId = keccak256(data);
        if (isInitialized(questionId)) revert Initialized();

        if (!negativeRisk) {
            IConditionalTokens conditionalTokens = IConditionalTokens(ctf);
            bytes32 conditionId = conditionalTokens.getConditionId(address(this), questionId, 2);
            uint256 slots = conditionalTokens.getOutcomeSlotCount(conditionId);
            if (slots == 0) {
                conditionalTokens.prepareCondition(address(this), questionId, 2);
            } else if (slots != 2 || conditionalTokens.payoutDenominator(conditionId) != 0) {
                revert InvalidConfiguration();
            }
        }

        closeTimes[questionId] = closeTime;
        UmaQuestionData storage question = _questions[questionId];
        question.reward = reward;
        question.proposalBond = proposalBond;
        question.liveness = liveness;
        question.rewardToken = rewardToken;
        question.creator = msg.sender;
        question.ancillaryData = data;
        if (reward != 0) IERC20(rewardToken).safeTransferFrom(msg.sender, address(this), reward);
        _requestPrice(question, reward);
        emit QuestionInitialized(questionId, question.requestTimestamp, msg.sender);
    }

    // OO V2 calls this on every proposal for our requests. A revert rolls back both the proposal and its bond.
    function priceProposed(bytes32 identifier, uint256 timestamp, bytes calldata ancillaryData)
        external
        view
        onlyOracle
    {
        bytes32 questionId = keccak256(ancillaryData);
        _requireCurrentRequest(questionId, identifier, timestamp);
        if (block.timestamp < closeTimes[questionId]) revert MarketOpen();
        if (!_isValidPrice(
                optimisticOracle.getRequest(address(this), identifier, timestamp, ancillaryData).proposedPrice
            )) {
            revert InvalidOOPrice();
        }
    }

    function priceDisputed(bytes32 identifier, uint256 timestamp, bytes calldata ancillaryData, uint256 refundedReward)
        external
        onlyOracle
        nonReentrant
    {
        bytes32 questionId = keccak256(ancillaryData);
        UmaQuestionData storage question = _requireCurrentRequest(questionId, identifier, timestamp);
        if (question.resolved) {
            if (refundedReward != 0) IERC20(question.rewardToken).safeTransfer(question.creator, refundedReward);
        } else if (!question.reset && !question.paused && block.timestamp > timestamp) {
            _retry(questionId, question, refundedReward);
        } else {
            question.refund = refundedReward != 0;
        }
    }

    function resolve(bytes32 questionId) external override nonReentrant {
        UmaQuestionData storage question = _unresolvedQuestion(questionId);
        if (question.paused) revert Paused();
        if (block.timestamp < closeTimes[questionId]) revert MarketOpen();
        if (!_hasPrice(question)) revert NotReadyToResolve();
        int256 price =
            optimisticOracle.settleAndGetPrice(YES_OR_NO_IDENTIFIER, question.requestTimestamp, question.ancillaryData);

        // A DVM vote is not constrained by the proposal callback. Retry with this request's refunded reward only.
        if (!_isValidPrice(price)) {
            _retry(questionId, question, question.refund ? question.reward : 0);
            emit InvalidPriceRetried(questionId, price);
            return;
        }

        uint256[] memory payouts = _payouts(price);
        _writePayouts(questionId, question, payouts);
        emit QuestionResolved(questionId, price, payouts);
    }

    function ready(bytes32 questionId) public view override returns (bool) {
        UmaQuestionData storage question = _questions[questionId];
        return isInitialized(questionId) && !question.paused && !question.resolved
            && block.timestamp >= closeTimes[questionId] && _hasPrice(question);
    }

    function getExpectedPayouts(bytes32 questionId) external view override returns (uint256[] memory) {
        if (!ready(questionId)) revert PriceNotAvailable();
        UmaQuestionData storage question = _questions[questionId];
        UmaOORequest memory request = optimisticOracle.getRequest(
            address(this), YES_OR_NO_IDENTIFIER, question.requestTimestamp, question.ancillaryData
        );
        if (!request.settled && request.disputer != address(0)) revert PriceNotAvailable();
        int256 price = request.settled ? request.resolvedPrice : request.proposedPrice;
        if (!_isValidPrice(price)) revert InvalidOOPrice();
        return _payouts(price);
    }

    function isInitialized(bytes32 questionId) public view override returns (bool) {
        return closeTimes[questionId] != 0;
    }

    function isFlagged(bytes32 questionId) external view override returns (bool) {
        return _questions[questionId].paused;
    }

    function getQuestion(bytes32 questionId) external view override returns (UmaQuestionData memory) {
        return _questions[questionId];
    }

    function isAdmin(address account) public view override returns (bool) {
        return account != address(0) && account == emergencyAdmin;
    }

    function flag(bytes32 questionId) external override onlyEmergencyAdmin {
        UmaQuestionData storage question = _unresolvedQuestion(questionId);
        if (question.paused) revert Flagged();
        uint256 closeTime = closeTimes[questionId];
        uint256 start = block.timestamp < closeTime ? closeTime : block.timestamp;
        question.emergencyResolutionTimestamp = start + EMERGENCY_SAFETY_PERIOD;
        question.paused = true;
        emit QuestionFlagged(questionId, question.emergencyResolutionTimestamp);
    }

    function unflag(bytes32 questionId) external override onlyEmergencyAdmin {
        UmaQuestionData storage question = _unresolvedQuestion(questionId);
        if (!question.paused) revert NotFlagged();
        question.paused = false;
        question.emergencyResolutionTimestamp = 0;
        emit QuestionUnflagged(questionId);
    }

    function emergencyResolve(bytes32 questionId, uint256[] calldata payouts)
        external
        override
        onlyEmergencyAdmin
        nonReentrant
    {
        UmaQuestionData storage question = _unresolvedQuestion(questionId);
        if (!question.paused) revert NotFlagged();
        if (block.timestamp < question.emergencyResolutionTimestamp) revert SafetyPeriodNotPassed();
        if (payouts.length != 2 || payouts[0] > 1 || payouts[1] > 1 || payouts[0] + payouts[1] == 0) {
            revert InvalidPayouts();
        }
        _writePayouts(questionId, question, payouts);
        emit QuestionEmergencyResolved(questionId, payouts);
    }

    function _requestPrice(UmaQuestionData storage question, uint256 requestReward) private {
        uint256 timestamp = block.timestamp;
        bytes memory data = question.ancillaryData;
        IERC20 token = IERC20(question.rewardToken);
        question.requestTimestamp = timestamp;
        if (requestReward != 0) token.forceApprove(address(optimisticOracle), requestReward);
        optimisticOracle.requestPrice(YES_OR_NO_IDENTIFIER, timestamp, data, token, requestReward);
        if (requestReward != 0) token.forceApprove(address(optimisticOracle), 0);
        optimisticOracle.setEventBased(YES_OR_NO_IDENTIFIER, timestamp, data);
        optimisticOracle.setCallbacks(YES_OR_NO_IDENTIFIER, timestamp, data, true, true, false);
        if (question.proposalBond != 0) {
            optimisticOracle.setBond(YES_OR_NO_IDENTIFIER, timestamp, data, question.proposalBond);
        }
        optimisticOracle.setCustomLiveness(YES_OR_NO_IDENTIFIER, timestamp, data, question.liveness);
    }

    function _retry(bytes32 questionId, UmaQuestionData storage question, uint256 requestReward) private {
        question.reset = true;
        question.refund = false;
        _requestPrice(question, requestReward);
        emit QuestionReset(questionId, question.requestTimestamp);
    }

    function _writePayouts(bytes32 questionId, UmaQuestionData storage question, uint256[] memory payouts) private {
        question.resolved = true;
        if (question.refund) {
            question.refund = false;
            IERC20(question.rewardToken).safeTransfer(question.creator, question.reward);
        }
        IConditionalTokens(ctf).reportPayouts(questionId, payouts);
    }

    function _requireCurrentRequest(bytes32 questionId, bytes32 identifier, uint256 timestamp)
        private
        view
        returns (UmaQuestionData storage question)
    {
        question = _questions[questionId];
        if (!isInitialized(questionId) || identifier != YES_OR_NO_IDENTIFIER || timestamp != question.requestTimestamp)
        {
            revert InvalidOracleRequest();
        }
    }

    function _unresolvedQuestion(bytes32 questionId) private view returns (UmaQuestionData storage question) {
        if (!isInitialized(questionId)) revert NotInitialized();
        question = _questions[questionId];
        if (question.resolved) revert Resolved();
    }

    function _hasPrice(UmaQuestionData storage question) private view returns (bool) {
        return optimisticOracle.hasPrice(
            address(this), YES_OR_NO_IDENTIFIER, question.requestTimestamp, question.ancillaryData
        );
    }

    function _isValidPrice(int256 price) private view returns (bool) {
        return price == 0 || price == 1 ether || (!negativeRisk && price == 0.5 ether);
    }

    function _payouts(int256 price) private pure returns (uint256[] memory payouts) {
        payouts = new uint256[](2);
        payouts[0] = price > 0 ? 1 : 0;
        payouts[1] = price < 1 ether ? 1 : 0;
    }

    function _appendInitializer(bytes memory ancillaryData) private view returns (bytes memory) {
        bytes memory encoded = bytes(Strings.toHexString(msg.sender));
        bytes memory initializer = new bytes(40);
        for (uint256 i; i < 40; ++i) {
            initializer[i] = encoded[i + 2];
        }
        return abi.encodePacked(ancillaryData, ",initializer:", initializer);
    }
}
