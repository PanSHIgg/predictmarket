// SPDX-License-Identifier: MIT
pragma solidity 0.8.34;

import {IERC20} from "@openzeppelin/contracts/token/ERC20/IERC20.sol";
import {SafeERC20} from "@openzeppelin/contracts/token/ERC20/utils/SafeERC20.sol";
import {ERC1155Holder} from "@openzeppelin/contracts/token/ERC1155/utils/ERC1155Holder.sol";
import {ReentrancyGuard} from "@openzeppelin/contracts/security/ReentrancyGuard.sol";
import {Math} from "@openzeppelin/contracts/utils/math/Math.sol";
import {EIP712} from "@openzeppelin/contracts/utils/cryptography/EIP712.sol";
import {SignatureChecker} from "@openzeppelin/contracts/utils/cryptography/SignatureChecker.sol";
import {IConditionalTokens} from "./ctf/IConditionalTokens.sol";
import {IDemoExchange} from "./interfaces/IDemoExchange.sol";
import {IMarketRegistry} from "./interfaces/IMarketRegistry.sol";
import {INegRiskAdapter} from "./interfaces/INegRiskAdapter.sol";
import {ISmartAccountRegistry} from "./interfaces/ISmartAccountRegistry.sol";

/// @notice Settles operator-submitted matches; it does not implement the order book.
contract DemoExchange is IDemoExchange, EIP712, ERC1155Holder, ReentrancyGuard {
    using SafeERC20 for IERC20;

    enum MatchKind {
        Complementary,
        Mint,
        Merge
    }

    struct Market {
        uint256 yesTokenId;
        uint256 noTokenId;
        uint64 closeTime;
        uint16 feeRateBps;
        address feeReceiver;
    }

    struct VerifiedOrder {
        bytes32 orderHash;
        address account;
        uint256 tokenId;
        uint256 totalShares;
        uint8 side;
        uint8 limitTick;
    }

    struct Execution {
        MatchKind kind;
        uint256 shares;
        uint256 takerQuote;
        uint256 fee;
    }

    error Unauthorized();
    error InvalidConfiguration();
    error MarketAlreadyRegistered();
    error UnknownMarket();
    error MarketClosed();
    error InvalidBatchSize();
    error InvalidOrder();
    error OrderExpired();
    error InvalidSignature();
    error OrderIsCancelled();
    error InvalidFill();
    error IncompatibleOrders();
    error PriceOutsideLimit();
    error FeeExceedsLimit();
    error Overfill();

    event MarketRegistered(
        bytes32 indexed conditionId,
        bytes32 indexed questionId,
        uint256 yesTokenId,
        uint256 noTokenId,
        uint64 closeTime,
        uint16 feeRateBps,
        address feeReceiver
    );
    event OrderCancelled(bytes32 indexed orderHash, address indexed maker);

    bytes32 public constant ORDER_TYPEHASH = keccak256(
        "Order(uint256 salt,address maker,uint256 tokenId,uint8 side,uint256 makerAmount,uint256 takerAmount,uint256 deadline,uint16 maxFeeRateBps)"
    );
    uint256 public constant SIZE_STEP = 10_000;
    uint256 public constant MAX_FILLS = 16;
    uint16 public constant MAX_FEE_RATE_BPS = 10_000;
    uint8 private constant BUY = 0;
    uint8 private constant SELL = 1;
    uint8 private constant PRICE_SCALE = 100;
    uint256 private constant FEE_DENOMINATOR = 100_000_000;

    IMarketRegistry public immutable marketRegistry;
    IConditionalTokens public immutable ctf;
    IERC20 public immutable collateral;
    INegRiskAdapter public immutable negRiskAdapter;
    ISmartAccountRegistry public immutable smartAccounts;
    address public immutable marketAdmin;
    address public immutable operator;

    mapping(bytes32 conditionId => Market) public markets;
    mapping(bytes32 orderHash => uint256) public filledShares;
    mapping(bytes32 orderHash => bool) public cancelled;

    constructor(
        IMarketRegistry marketRegistry_,
        address marketAdmin_,
        address operator_,
        ISmartAccountRegistry smartAccounts_
    ) EIP712("PredictMarket CTF Exchange", "2") {
        if (
            address(marketRegistry_).code.length == 0 || marketAdmin_ == address(0) || operator_ == address(0)
                || (address(smartAccounts_) != address(0) && address(smartAccounts_).code.length == 0)
        ) revert InvalidConfiguration();
        marketRegistry = marketRegistry_;
        ctf = marketRegistry_.ctf();
        collateral = IERC20(marketRegistry_.collateral());
        negRiskAdapter = marketRegistry_.negRiskAdapter();
        marketAdmin = marketAdmin_;
        operator = operator_;
        smartAccounts = smartAccounts_;

        if (address(negRiskAdapter) == address(0)) {
            collateral.forceApprove(address(ctf), type(uint256).max);
        } else {
            if (negRiskAdapter.ctf() != ctf || negRiskAdapter.col() != address(collateral)) {
                revert InvalidConfiguration();
            }
            collateral.forceApprove(address(negRiskAdapter), type(uint256).max);
            ctf.setApprovalForAll(address(negRiskAdapter), true);
        }
    }

    function registerMarket(bytes32 questionId, uint16 feeRateBps, address feeReceiver)
        external
        returns (bytes32 conditionId)
    {
        if (msg.sender != marketAdmin) revert Unauthorized();
        if (
            feeRateBps > MAX_FEE_RATE_BPS || (feeRateBps != 0 && feeReceiver == address(0))
                || feeReceiver == address(this)
        ) revert InvalidConfiguration();

        uint256 yesTokenId;
        uint256 noTokenId;
        (conditionId, yesTokenId, noTokenId) = marketRegistry.getMarketIds(questionId);
        if (isMarketRegistered(conditionId)) revert MarketAlreadyRegistered();
        uint64 closeTime = marketRegistry.getMarketCloseTime(questionId);
        if (closeTime <= block.timestamp || ctf.payoutDenominator(conditionId) != 0) revert MarketClosed();
        if (yesTokenId == noTokenId || ctf.getOutcomeSlotCount(conditionId) != 2) revert InvalidConfiguration();

        markets[conditionId] = Market(yesTokenId, noTokenId, closeTime, feeRateBps, feeReceiver);
        emit MarketRegistered(conditionId, questionId, yesTokenId, noTokenId, closeTime, feeRateBps, feeReceiver);
    }

    function isMarketRegistered(bytes32 conditionId) public view returns (bool) {
        return markets[conditionId].closeTime != 0;
    }

    function positionCollateral() external view returns (address) {
        return address(negRiskAdapter) == address(0) ? address(collateral) : negRiskAdapter.wcol();
    }

    function hashOrder(Order calldata order) public view returns (bytes32) {
        return _hashTypedDataV4(keccak256(abi.encode(ORDER_TYPEHASH, order)));
    }

    function cancelOrder(Order calldata order) external nonReentrant returns (bytes32 orderHash) {
        if (msg.sender != order.maker) revert Unauthorized();
        orderHash = hashOrder(order);
        if (!cancelled[orderHash]) {
            cancelled[orderHash] = true;
            emit OrderCancelled(orderHash, order.maker);
        }
    }

    function matchOrders(
        bytes32 conditionId,
        Order calldata taker,
        bytes calldata takerSignature,
        MakerFill[] calldata fills
    ) external nonReentrant {
        if (msg.sender != operator) revert Unauthorized();
        if (fills.length == 0 || fills.length > MAX_FILLS) revert InvalidBatchSize();
        Market memory market = markets[conditionId];
        if (market.closeTime == 0) revert UnknownMarket();
        if (block.timestamp >= market.closeTime || ctf.payoutDenominator(conditionId) != 0) revert MarketClosed();
        if (market.feeRateBps > taker.maxFeeRateBps) revert FeeExceedsLimit();

        VerifiedOrder memory verifiedTaker = _verifyOrder(market, taker, takerSignature);
        for (uint256 i; i < fills.length; ++i) {
            _matchFill(conditionId, market, verifiedTaker, fills[i]);
        }
    }

    function _verifyOrder(Market memory market, Order calldata order, bytes calldata signature)
        private
        view
        returns (VerifiedOrder memory)
    {
        if (
            order.maker == address(0) || order.side > SELL || order.deadline > market.closeTime
                || order.maxFeeRateBps > MAX_FEE_RATE_BPS
                || (order.tokenId != market.yesTokenId && order.tokenId != market.noTokenId)
        ) revert InvalidOrder();
        if (block.timestamp >= order.deadline) revert OrderExpired();

        uint256 shares = order.side == BUY ? order.takerAmount : order.makerAmount;
        uint256 quote = order.side == BUY ? order.makerAmount : order.takerAmount;
        if (shares == 0 || shares % SIZE_STEP != 0) revert InvalidOrder();
        uint256 quotePerTick = shares / PRICE_SCALE;
        uint256 limitTick = quote / quotePerTick;
        if (limitTick == 0 || limitTick >= PRICE_SCALE || quote % quotePerTick != 0) revert InvalidOrder();

        bytes32 orderHash = hashOrder(order);
        if (cancelled[orderHash]) revert OrderIsCancelled();
        if (
            order.maker.code.length != 0
                && (address(smartAccounts) == address(0) || !smartAccounts.isAccount(order.maker))
        ) revert InvalidSignature();
        if (!SignatureChecker.isValidSignatureNow(order.maker, orderHash, signature)) revert InvalidSignature();

        // forge-lint: disable-next-line(unsafe-typecast)
        return VerifiedOrder(orderHash, order.maker, order.tokenId, shares, order.side, uint8(limitTick));
    }

    function _matchFill(bytes32 conditionId, Market memory market, VerifiedOrder memory taker, MakerFill calldata fill)
        private
    {
        uint8 yesTick = fill.yesPriceTick;
        uint256 shares = fill.shares;
        if (shares == 0 || shares % SIZE_STEP != 0 || yesTick == 0 || yesTick >= PRICE_SCALE) revert InvalidFill();

        VerifiedOrder memory maker = _verifyOrder(market, fill.maker, fill.signature);
        MatchKind kind = _matchKind(taker, maker);
        uint8 takerTick = taker.tokenId == market.yesTokenId ? yesTick : PRICE_SCALE - yesTick;
        uint8 makerTick = maker.tokenId == market.yesTokenId ? yesTick : PRICE_SCALE - yesTick;
        if (
            makerTick != maker.limitTick
                || (taker.side == BUY ? takerTick > taker.limitTick : takerTick < taker.limitTick)
        ) {
            revert PriceOutsideLimit();
        }

        uint256 quote = (shares / PRICE_SCALE) * takerTick;
        uint256 fee =
            Math.mulDiv(shares, uint256(market.feeRateBps) * takerTick * (PRICE_SCALE - takerTick), FEE_DENOMINATOR);
        _recordFill(taker, shares);
        _recordFill(maker, shares);
        emit OrderFill(conditionId, taker.orderHash, maker.orderHash, uint8(kind), yesTick, shares, fee);

        _settle(conditionId, market.feeReceiver, taker, maker, Execution(kind, shares, quote, fee));
    }

    function _matchKind(VerifiedOrder memory taker, VerifiedOrder memory maker) private pure returns (MatchKind) {
        bool sameToken = taker.tokenId == maker.tokenId;
        if (taker.side != maker.side) {
            if (!sameToken) revert IncompatibleOrders();
            return MatchKind.Complementary;
        }
        if (sameToken) revert IncompatibleOrders();
        return taker.side == BUY ? MatchKind.Mint : MatchKind.Merge;
    }

    function _recordFill(VerifiedOrder memory order, uint256 shares) private {
        uint256 previous = filledShares[order.orderHash];
        if (shares > order.totalShares - previous) revert Overfill();
        filledShares[order.orderHash] = previous + shares;
    }

    function _settle(
        bytes32 conditionId,
        address feeReceiver,
        VerifiedOrder memory taker,
        VerifiedOrder memory maker,
        Execution memory execution
    ) private {
        uint256 shares = execution.shares;
        uint256 quote = execution.takerQuote;
        uint256 fee = execution.fee;

        if (execution.kind == MatchKind.Complementary) {
            bool takerBuys = taker.side == BUY;
            address buyer = takerBuys ? taker.account : maker.account;
            address seller = takerBuys ? maker.account : taker.account;
            collateral.safeTransferFrom(buyer, seller, takerBuys ? quote : quote - fee);
            if (fee != 0) collateral.safeTransferFrom(buyer, feeReceiver, fee);
            ctf.safeTransferFrom(seller, buyer, taker.tokenId, shares, "");
        } else if (execution.kind == MatchKind.Mint) {
            collateral.safeTransferFrom(maker.account, address(this), shares - quote);
            collateral.safeTransferFrom(taker.account, address(this), quote);
            if (fee != 0) collateral.safeTransferFrom(taker.account, feeReceiver, fee);

            if (address(negRiskAdapter) == address(0)) {
                ctf.splitPosition(address(collateral), bytes32(0), conditionId, _binaryPartition(), shares);
            } else {
                negRiskAdapter.splitPosition(conditionId, shares);
            }
            ctf.safeTransferFrom(address(this), taker.account, taker.tokenId, shares, "");
            ctf.safeTransferFrom(address(this), maker.account, maker.tokenId, shares, "");
        } else {
            ctf.safeTransferFrom(taker.account, address(this), taker.tokenId, shares, "");
            ctf.safeTransferFrom(maker.account, address(this), maker.tokenId, shares, "");
            if (address(negRiskAdapter) == address(0)) {
                ctf.mergePositions(address(collateral), bytes32(0), conditionId, _binaryPartition(), shares);
            } else {
                negRiskAdapter.mergePositions(conditionId, shares);
            }
            collateral.safeTransfer(maker.account, shares - quote);
            collateral.safeTransfer(taker.account, quote - fee);
            if (fee != 0) collateral.safeTransfer(feeReceiver, fee);
        }
    }

    function _binaryPartition() private pure returns (uint256[] memory partition) {
        partition = new uint256[](2);
        partition[0] = 1;
        partition[1] = 2;
    }
}
