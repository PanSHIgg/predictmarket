// SPDX-License-Identifier: MIT
pragma solidity 0.8.34;

import {IERC20} from "@openzeppelin/contracts/token/ERC20/IERC20.sol";
import {SafeERC20} from "@openzeppelin/contracts/token/ERC20/utils/SafeERC20.sol";
import {IConditionalTokens} from "./ctf/IConditionalTokens.sol";
import {IMarketRegistry} from "./interfaces/IMarketRegistry.sol";
import {INegRiskAdapter} from "./interfaces/INegRiskAdapter.sol";
import {IUmaCtfAdapter} from "./interfaces/IUmaCtfAdapter.sol";
import {UmaAncillaryData} from "./uma/UmaAncillaryData.sol";

/// @notice Binary-market registry. Resolution is owned by UMA's Optimistic Oracle through the UmaCtfAdapter;
/// this contract only anchors market metadata and derives the CTF identifiers used by the exchange.
contract BinaryMarketRegistry is IMarketRegistry {
    using SafeERC20 for IERC20;

    struct Market {
        bytes32 marketKey;
        bytes32 rulesHash;
        uint64 closeTime;
    }

    error Unauthorized();
    error InvalidConfiguration();
    error UnknownMarket();
    error MarketAlreadyExists();

    event MarketCreated(
        bytes32 indexed questionId,
        bytes32 indexed marketKey,
        bytes32 indexed conditionId,
        bytes32 rulesHash,
        uint64 closeTime,
        bytes ancillaryData
    );

    uint256 private constant OUTCOME_SLOT_COUNT = 2;
    uint256 private constant YES_INDEX_SET = 1;
    uint256 private constant NO_INDEX_SET = 2;

    IConditionalTokens public immutable override ctf;
    address public immutable override collateral;
    IUmaCtfAdapter public immutable umaCtfAdapter;
    address public immutable marketAdmin;
    uint256 public immutable reward;
    uint256 public immutable proposalBond;
    uint256 public immutable liveness;

    mapping(bytes32 questionId => Market) private _markets;
    mapping(bytes32 marketKey => bytes32 questionId) public marketForKey;

    constructor(
        IConditionalTokens ctf_,
        address collateral_,
        IUmaCtfAdapter umaCtfAdapter_,
        address marketAdmin_,
        uint256 reward_,
        uint256 proposalBond_,
        uint256 liveness_
    ) {
        if (
            address(ctf_).code.length == 0 || collateral_.code.length == 0 || address(umaCtfAdapter_).code.length == 0
                || marketAdmin_ == address(0) || umaCtfAdapter_.ctf() != address(ctf_) || liveness_ == 0
        ) revert InvalidConfiguration();
        ctf = ctf_;
        collateral = collateral_;
        umaCtfAdapter = umaCtfAdapter_;
        marketAdmin = marketAdmin_;
        reward = reward_;
        proposalBond = proposalBond_;
        liveness = liveness_;
    }

    /// @notice Initializes one UMA YES_OR_NO_QUERY and its CTF condition atomically.
    /// @dev The admin must first approve this registry to spend `reward` collateral. The reward is pulled in this
    /// transaction; the registry grants the adapter only the exact allowance needed and then resets it to zero.
    /// Proposer/disputer bonds are paid directly to the OO by those participants and are not part of market creation.
    /// `closeTime` is encoded for UMA voters and enforced for trading by the exchange; the OO does not itself
    /// reject an early proposal, so the ancillary text instructs voters/proposers to treat it as premature.
    function createMarket(
        bytes32 marketKey,
        string calldata question,
        string calldata resolutionSource,
        bytes32 rulesHash,
        uint64 closeTime
    ) external returns (bytes32 questionId, bytes32 conditionId) {
        if (msg.sender != marketAdmin) revert Unauthorized();
        if (
            marketKey == bytes32(0) || bytes(question).length == 0 || bytes(resolutionSource).length == 0
                || rulesHash == bytes32(0) || closeTime <= block.timestamp
        ) revert InvalidConfiguration();
        if (marketForKey[marketKey] != bytes32(0)) revert MarketAlreadyExists();

        bytes memory ancillaryData =
            UmaAncillaryData.binaryMarket(marketKey, question, resolutionSource, rulesHash, closeTime);
        IERC20 rewardToken = IERC20(collateral);
        if (reward != 0) {
            rewardToken.safeTransferFrom(msg.sender, address(this), reward);
            rewardToken.forceApprove(address(umaCtfAdapter), reward);
        }

        questionId = umaCtfAdapter.initialize(ancillaryData, collateral, reward, proposalBond, liveness);

        if (reward != 0) rewardToken.forceApprove(address(umaCtfAdapter), 0);
        if (questionId == bytes32(0) || _markets[questionId].marketKey != bytes32(0)) revert InvalidConfiguration();

        _markets[questionId] = Market(marketKey, rulesHash, closeTime);
        marketForKey[marketKey] = questionId;
        conditionId = ctf.getConditionId(address(umaCtfAdapter), questionId, OUTCOME_SLOT_COUNT);
        emit MarketCreated(questionId, marketKey, conditionId, rulesHash, closeTime, ancillaryData);
    }

    function getMarket(bytes32 questionId) external view returns (Market memory) {
        return _getMarket(questionId);
    }

    function getMarketCloseTime(bytes32 questionId) external view returns (uint64) {
        return _getMarket(questionId).closeTime;
    }

    function negRiskAdapter() external pure returns (INegRiskAdapter) {
        return INegRiskAdapter(address(0));
    }

    /// @notice The CTF oracle is the UmaCtfAdapter, not this registry.
    function getMarketIds(bytes32 questionId)
        external
        view
        returns (bytes32 conditionId, uint256 yesTokenId, uint256 noTokenId)
    {
        _getMarket(questionId);
        conditionId = ctf.getConditionId(address(umaCtfAdapter), questionId, OUTCOME_SLOT_COUNT);
        yesTokenId = ctf.getPositionId(collateral, ctf.getCollectionId(bytes32(0), conditionId, YES_INDEX_SET));
        noTokenId = ctf.getPositionId(collateral, ctf.getCollectionId(bytes32(0), conditionId, NO_INDEX_SET));
    }

    /// @notice Returns refunded creation rewards held by this registry after final adapter resolution.
    /// @dev No user collateral or position is ever custodied here; this only handles UMA reward refunds whose
    /// adapter-recorded creator is necessarily this registry.
    function sweepRewardToken(address to, uint256 amount) external {
        if (msg.sender != marketAdmin) revert Unauthorized();
        if (to == address(0)) revert InvalidConfiguration();
        IERC20(collateral).safeTransfer(to, amount);
    }

    function _getMarket(bytes32 questionId) private view returns (Market storage market) {
        market = _markets[questionId];
        if (market.marketKey == bytes32(0)) revert UnknownMarket();
    }
}
