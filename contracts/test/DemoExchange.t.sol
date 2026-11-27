// SPDX-License-Identifier: MIT
pragma solidity 0.8.34;

import {BinaryMarketRegistry} from "../src/BinaryMarketRegistry.sol";
import {DemoExchange} from "../src/DemoExchange.sol";
import {MockUSD} from "../src/MockUSD.sol";
import {IConditionalTokens} from "../src/ctf/IConditionalTokens.sol";
import {IDemoExchange} from "../src/interfaces/IDemoExchange.sol";
import {ISmartAccountRegistry} from "../src/interfaces/ISmartAccountRegistry.sol";
import {OrderTest} from "./helpers/OrderTest.sol";

contract DemoExchangeTest is OrderTest {
    uint256 private constant ALICE_KEY = 0xA11CE;
    uint256 private constant BOB_KEY = 0xB0B;
    uint256 private constant CAROL_KEY = 0xCA201;
    address private constant OPERATOR = address(0x1010);
    address private constant FEE_RECEIVER = address(0x1011);
    uint16 private constant FEE_RATE = 500;
    bytes32 private constant QUESTION = keccak256("exchange-binary");

    struct MintInvariantCase {
        bytes32 condition;
        uint256 yesToken;
        uint256 noToken;
        uint256 shares;
        uint8 yesTick;
        uint16 feeRate;
    }

    struct MirrorCase {
        uint256 tokenId;
        uint8 takerSide;
        uint8 takerLimitTick;
        uint8 makerLimitTick;
    }

    IConditionalTokens private ctf;
    MockUSD private usd;
    BinaryMarketRegistry private oracle;
    bytes32 private questionId;
    DemoExchange private exchange;
    address private alice;
    address private bob;
    address private carol;
    bytes32 private conditionId;
    uint256 private yesId;
    uint256 private noId;
    uint64 private closeTime;

    function setUp() public {
        alice = vm.addr(ALICE_KEY);
        bob = vm.addr(BOB_KEY);
        carol = vm.addr(CAROL_KEY);
        ctf = IConditionalTokens(deployCode("ConditionalTokens.sol:ConditionalTokens"));
        usd = new MockUSD(address(this));
        UmaCore memory core = _deployUmaCore(address(usd));
        BinaryStack memory stack = _deployBinaryStack(core, ctf, usd, address(this));
        oracle = stack.registry;
        usd.mint(address(this), 100e6);
        usd.approve(address(oracle), type(uint256).max);
        exchange = new DemoExchange(oracle, address(this), OPERATOR, ISmartAccountRegistry(address(0)));
        closeTime = uint64(block.timestamp + 1 days);
        (questionId, conditionId) = oracle.createMarket(
            keccak256("exchange-binary-market-key"),
            "Will the exchange binary event occur?",
            "https://example.com/source",
            keccak256("rules"),
            closeTime
        );
        (, yesId, noId) = oracle.getMarketIds(questionId);
        exchange.registerMarket(questionId, FEE_RATE, FEE_RECEIVER);
        _fund(alice, true);
        _fund(bob, true);
    }

    function test_MintMatchesMakerPriceAndChargesOnlyTakerForPartialFill() public {
        (IDemoExchange.Order memory maker, IDemoExchange.Order memory taker) = _mintOrders(10e6, 6e6);
        IDemoExchange.MakerFill[] memory fills = _oneFill(exchange, maker, ALICE_KEY, 6e6, 60);
        bytes memory sig = _sign(exchange, taker, BOB_KEY);
        bytes32 makerHash = exchange.hashOrder(maker);
        bytes32 takerHash = exchange.hashOrder(taker);

        vm.expectEmit(true, true, true, true, address(exchange));
        emit IDemoExchange.OrderFill(conditionId, takerHash, makerHash, 1, 60, 6e6, 72_000);
        vm.prank(OPERATOR);
        exchange.matchOrders(conditionId, taker, sig, fills);

        assertEq(exchange.filledShares(makerHash), 6e6);
        assertEq(exchange.filledShares(takerHash), 6e6);
        assertEq(ctf.balanceOf(alice, yesId), 6e6);
        assertEq(ctf.balanceOf(bob, noId), 6e6);
        assertEq(usd.balanceOf(alice), 16_400_000);
        assertEq(usd.balanceOf(bob), 17_528_000);
        assertEq(usd.balanceOf(FEE_RECEIVER), 72_000);
        assertEq(usd.balanceOf(address(ctf)), 6e6);
        _assertNoInventory();
    }

    function test_DirectBuyMovesPositionsWithoutChangingCtfCollateral() public {
        _split(alice, 6e6);
        IDemoExchange.Order memory maker = _order(alice, yesId, SELL, 6e6, 60, closeTime, 0, 1);
        IDemoExchange.Order memory taker = _order(bob, yesId, BUY, 6e6, 62, closeTime, FEE_RATE, 2);
        IDemoExchange.MakerFill[] memory fills = _oneFill(exchange, maker, ALICE_KEY, 6e6, 60);
        bytes memory sig = _sign(exchange, taker, BOB_KEY);
        vm.prank(OPERATOR);
        exchange.matchOrders(conditionId, taker, sig, fills);

        assertEq(usd.balanceOf(alice), 17_600_000);
        assertEq(usd.balanceOf(bob), 16_328_000);
        assertEq(usd.balanceOf(FEE_RECEIVER), 72_000);
        assertEq(usd.balanceOf(address(ctf)), 6e6);
        assertEq(ctf.balanceOf(alice, yesId), 0);
        assertEq(ctf.balanceOf(alice, noId), 6e6);
        assertEq(ctf.balanceOf(bob, yesId), 6e6);
        _assertNoInventory();
    }

    function test_DirectSellWithholdsFeeWithoutCollateralAllowanceFromSeller() public {
        _split(alice, 6e6);
        vm.prank(alice);
        usd.approve(address(exchange), 0);
        IDemoExchange.Order memory maker = _order(bob, yesId, BUY, 6e6, 60, closeTime, 0, 1);
        IDemoExchange.Order memory taker = _order(alice, yesId, SELL, 6e6, 55, closeTime, FEE_RATE, 2);
        IDemoExchange.MakerFill[] memory fills = _oneFill(exchange, maker, BOB_KEY, 6e6, 60);
        bytes memory sig = _sign(exchange, taker, ALICE_KEY);
        vm.prank(OPERATOR);
        exchange.matchOrders(conditionId, taker, sig, fills);

        assertEq(usd.balanceOf(alice), 17_528_000);
        assertEq(usd.balanceOf(bob), 16_400_000);
        assertEq(usd.balanceOf(FEE_RECEIVER), 72_000);
        assertEq(usd.balanceOf(address(ctf)), 6e6);
        assertEq(ctf.balanceOf(bob, yesId), 6e6);
        _assertNoInventory();
    }

    function test_MergePaysBothSellersFromReleasedCollateral() public {
        _split(alice, 6e6);
        vm.prank(alice);
        ctf.safeTransferFrom(alice, bob, noId, 6e6, "");
        IDemoExchange.Order memory maker = _order(alice, yesId, SELL, 6e6, 58, closeTime, 0, 1);
        IDemoExchange.Order memory taker = _order(bob, noId, SELL, 6e6, 38, closeTime, FEE_RATE, 2);
        IDemoExchange.MakerFill[] memory fills = _oneFill(exchange, maker, ALICE_KEY, 6e6, 58);
        bytes memory sig = _sign(exchange, taker, BOB_KEY);
        vm.prank(OPERATOR);
        exchange.matchOrders(conditionId, taker, sig, fills);

        assertEq(usd.balanceOf(alice), 17_480_000);
        assertEq(usd.balanceOf(bob), 22_446_920);
        assertEq(usd.balanceOf(FEE_RECEIVER), 73_080);
        assertEq(usd.balanceOf(address(ctf)), 0);
        assertEq(ctf.balanceOf(alice, yesId), 0);
        assertEq(ctf.balanceOf(bob, noId), 0);
        _assertNoInventory();
    }

    function test_OverfillAndCancellationAfterPartialFill() public {
        (IDemoExchange.Order memory maker, IDemoExchange.Order memory taker) = _mintOrders(10e6, 10e6);
        bytes memory sig = _sign(exchange, taker, BOB_KEY);
        IDemoExchange.MakerFill[] memory fills = _oneFill(exchange, maker, ALICE_KEY, 6e6, 60);
        vm.prank(OPERATOR);
        exchange.matchOrders(conditionId, taker, sig, fills);

        fills[0].shares = 5e6;
        vm.prank(OPERATOR);
        vm.expectRevert(DemoExchange.Overfill.selector);
        exchange.matchOrders(conditionId, taker, sig, fills);

        taker.salt = 3;
        sig = _sign(exchange, taker, BOB_KEY);
        vm.prank(OPERATOR);
        vm.expectRevert(DemoExchange.Overfill.selector);
        exchange.matchOrders(conditionId, taker, sig, fills);
        assertEq(exchange.filledShares(exchange.hashOrder(taker)), 0);

        vm.prank(bob);
        vm.expectRevert(DemoExchange.Unauthorized.selector);
        exchange.cancelOrder(maker);
        vm.prank(alice);
        bytes32 makerHash = exchange.cancelOrder(maker);

        fills[0].shares = 4e6;
        vm.prank(OPERATOR);
        vm.expectRevert(DemoExchange.OrderIsCancelled.selector);
        exchange.matchOrders(conditionId, taker, sig, fills);
        assertEq(exchange.filledShares(makerHash), 6e6);
        assertEq(usd.balanceOf(FEE_RECEIVER), 72_000);
    }

    function test_RoundsTakerFeeDownPerFillNotPerBatch() public {
        IDemoExchange.Order memory maker = _order(alice, yesId, BUY, 10_000, 99, closeTime, 0, 1);
        IDemoExchange.Order memory maker2 = _order(alice, yesId, BUY, 10_000, 99, closeTime, 0, 2);
        IDemoExchange.Order memory taker = _order(bob, noId, BUY, 20_000, 1, closeTime, FEE_RATE, 3);
        IDemoExchange.MakerFill[] memory fills = new IDemoExchange.MakerFill[](2);
        fills[0] = IDemoExchange.MakerFill(maker, _sign(exchange, maker, ALICE_KEY), 10_000, 99);
        fills[1] = IDemoExchange.MakerFill(maker2, _sign(exchange, maker2, ALICE_KEY), 10_000, 99);
        bytes memory sig = _sign(exchange, taker, BOB_KEY);

        vm.prank(OPERATOR);
        exchange.matchOrders(conditionId, taker, sig, fills);
        assertEq(usd.balanceOf(FEE_RECEIVER), 8);
        assertEq(usd.balanceOf(bob), 19_999_792);
        assertEq(usd.balanceOf(address(ctf)), 20_000);
    }

    function test_ComplementaryFourQuadrantMirrorSettlement() public {
        _split(alice, 1e6);
        _split(bob, 1e6);

        uint256 snapshot = vm.snapshot();
        _assertComplementaryMirror(MirrorCase(yesId, BUY, 62, 60));
        assertTrue(vm.revertToAndDelete(snapshot));

        snapshot = vm.snapshot();
        _assertComplementaryMirror(MirrorCase(yesId, SELL, 55, 60));
        assertTrue(vm.revertToAndDelete(snapshot));

        snapshot = vm.snapshot();
        _assertComplementaryMirror(MirrorCase(noId, BUY, 45, 40));
        assertTrue(vm.revertToAndDelete(snapshot));

        _assertComplementaryMirror(MirrorCase(noId, SELL, 35, 40));
    }

    function testFuzz_MintInvariantRandomTickFeeAndShares(uint8 rawTick, uint16 rawFeeRate, uint16 rawShareUnits)
        public
    {
        MintInvariantCase memory input;
        input.yesTick = uint8(bound(rawTick, 1, 99));
        input.feeRate = uint16(bound(rawFeeRate, 0, exchange.MAX_FEE_RATE_BPS()));
        input.shares = bound(rawShareUnits, 1, 500) * exchange.SIZE_STEP();

        bytes32 fuzzKey = keccak256(abi.encode("mint-invariant", input.yesTick, input.feeRate, input.shares));
        (bytes32 fuzzQuestion, bytes32 fuzzCondition) = oracle.createMarket(
            fuzzKey,
            "Will the fuzz invariant event occur?",
            "https://example.com/fuzz-source",
            keccak256("fuzz-rules"),
            closeTime
        );
        input.condition = fuzzCondition;
        (, input.yesToken, input.noToken) = oracle.getMarketIds(fuzzQuestion);
        exchange.registerMarket(fuzzQuestion, input.feeRate, FEE_RECEIVER);
        _assertMintInvariant(input);
    }

    function test_LaterAllowanceFailureRollsBackWholeBatch() public {
        _fund(carol, false);
        (IDemoExchange.Order memory maker, IDemoExchange.Order memory taker) = _mintOrders(4e6, 6e6);
        IDemoExchange.Order memory maker2 = _order(carol, yesId, BUY, 2e6, 60, closeTime, 0, 3);
        IDemoExchange.MakerFill[] memory fills = new IDemoExchange.MakerFill[](2);
        fills[0] = IDemoExchange.MakerFill(maker, _sign(exchange, maker, ALICE_KEY), 4e6, 60);
        fills[1] = IDemoExchange.MakerFill(maker2, _sign(exchange, maker2, CAROL_KEY), 2e6, 60);
        bytes memory sig = _sign(exchange, taker, BOB_KEY);

        vm.prank(OPERATOR);
        vm.expectRevert();
        exchange.matchOrders(conditionId, taker, sig, fills);
        assertEq(exchange.filledShares(exchange.hashOrder(maker)), 0);
        assertEq(exchange.filledShares(exchange.hashOrder(taker)), 0);
        assertEq(usd.balanceOf(alice), 20e6);
        assertEq(usd.balanceOf(bob), 20e6);
        assertEq(usd.balanceOf(address(ctf)), 0);
        assertEq(usd.balanceOf(FEE_RECEIVER), 0);
        assertEq(ctf.balanceOf(alice, yesId), 0);
        assertEq(ctf.balanceOf(bob, noId), 0);
        _assertNoInventory();

        vm.prank(carol);
        usd.approve(address(exchange), 2e6);
        vm.prank(OPERATOR);
        exchange.matchOrders(conditionId, taker, sig, fills);
        assertEq(exchange.filledShares(exchange.hashOrder(taker)), 6e6);
        assertEq(usd.balanceOf(FEE_RECEIVER), 72_000);
        assertEq(usd.balanceOf(address(ctf)), 6e6);
    }

    function test_RejectsSignedFeeCapAndBothPriceLimitViolations() public {
        (IDemoExchange.Order memory maker, IDemoExchange.Order memory taker) = _mintOrders(6e6, 6e6);
        IDemoExchange.MakerFill[] memory fills = _oneFill(exchange, maker, ALICE_KEY, 6e6, 60);
        taker.maxFeeRateBps = FEE_RATE - 1;
        bytes memory sig = _sign(exchange, taker, BOB_KEY);
        vm.prank(OPERATOR);
        vm.expectRevert(DemoExchange.FeeExceedsLimit.selector);
        exchange.matchOrders(conditionId, taker, sig, fills);

        taker.maxFeeRateBps = FEE_RATE;
        sig = _sign(exchange, taker, BOB_KEY);
        fills[0].yesPriceTick = 59;
        vm.prank(OPERATOR);
        vm.expectRevert(DemoExchange.PriceOutsideLimit.selector);
        exchange.matchOrders(conditionId, taker, sig, fills);

        fills[0].yesPriceTick = 60;
        taker.makerAmount = 2_340_000;
        sig = _sign(exchange, taker, BOB_KEY);
        vm.prank(OPERATOR);
        vm.expectRevert(DemoExchange.PriceOutsideLimit.selector);
        exchange.matchOrders(conditionId, taker, sig, fills);
    }

    function test_RejectsNonOperatorInvalidMarketTokenAndFillStep() public {
        (IDemoExchange.Order memory maker, IDemoExchange.Order memory taker) = _mintOrders(6e6, 6e6);
        IDemoExchange.MakerFill[] memory fills = _oneFill(exchange, maker, ALICE_KEY, 6e6, 60);
        bytes memory sig = _sign(exchange, taker, BOB_KEY);
        vm.expectRevert(DemoExchange.Unauthorized.selector);
        exchange.matchOrders(conditionId, taker, sig, fills);

        (bytes32 otherQuestion,) = oracle.createMarket(
            keccak256("different-market-key"),
            "Will a different market occur?",
            "https://example.com/other",
            keccak256("other-rules"),
            closeTime
        );
        bytes32 otherCondition = exchange.registerMarket(otherQuestion, 0, address(0));
        vm.prank(OPERATOR);
        vm.expectRevert(DemoExchange.InvalidOrder.selector);
        exchange.matchOrders(otherCondition, taker, sig, fills);

        fills[0].shares = 6e6 - 1;
        vm.prank(OPERATOR);
        vm.expectRevert(DemoExchange.InvalidFill.selector);
        exchange.matchOrders(conditionId, taker, sig, fills);
    }

    function test_RejectsExpiredOrderAndClosedMarket() public {
        (IDemoExchange.Order memory maker, IDemoExchange.Order memory taker) = _mintOrders(6e6, 6e6);
        taker.deadline = closeTime - 1;
        IDemoExchange.MakerFill[] memory fills = _oneFill(exchange, maker, ALICE_KEY, 6e6, 60);
        bytes memory sig = _sign(exchange, taker, BOB_KEY);

        vm.warp(taker.deadline);
        vm.prank(OPERATOR);
        vm.expectRevert(DemoExchange.OrderExpired.selector);
        exchange.matchOrders(conditionId, taker, sig, fills);
        vm.warp(closeTime);
        vm.prank(OPERATOR);
        vm.expectRevert(DemoExchange.MarketClosed.selector);
        exchange.matchOrders(conditionId, taker, sig, fills);
    }

    function test_RejectsLegacyDomainCrossContractAndCrossChainSignatures() public {
        (IDemoExchange.Order memory maker, IDemoExchange.Order memory taker) = _mintOrders(6e6, 6e6);
        IDemoExchange.MakerFill[] memory fills = _oneFill(exchange, maker, ALICE_KEY, 6e6, 60);
        bytes32 v1Domain = keccak256(
            abi.encode(
                keccak256("EIP712Domain(string name,string version,uint256 chainId,address verifyingContract)"),
                keccak256("PredictMarket CTF Exchange"),
                keccak256("1"),
                block.chainid,
                address(exchange)
            )
        );
        bytes32 v1Struct = keccak256(
            abi.encode(
                keccak256(
                    "Order(uint256 salt,address maker,uint256 tokenId,uint8 side,uint256 makerAmount,uint256 takerAmount,uint256 deadline)"
                ),
                taker.salt,
                taker.maker,
                taker.tokenId,
                taker.side,
                taker.makerAmount,
                taker.takerAmount,
                taker.deadline
            )
        );
        bytes memory sig = _signDigest(keccak256(abi.encodePacked(hex"1901", v1Domain, v1Struct)), BOB_KEY);
        vm.prank(OPERATOR);
        vm.expectRevert(DemoExchange.InvalidSignature.selector);
        exchange.matchOrders(conditionId, taker, sig, fills);

        DemoExchange other = new DemoExchange(oracle, address(this), OPERATOR, ISmartAccountRegistry(address(0)));
        sig = _sign(other, taker, BOB_KEY);
        vm.prank(OPERATOR);
        vm.expectRevert(DemoExchange.InvalidSignature.selector);
        exchange.matchOrders(conditionId, taker, sig, fills);

        sig = _sign(exchange, taker, BOB_KEY);
        vm.chainId(block.chainid + 1);
        vm.prank(OPERATOR);
        vm.expectRevert(DemoExchange.InvalidSignature.selector);
        exchange.matchOrders(conditionId, taker, sig, fills);
    }

    function test_RegistrationLocksMarketFeeAndBatchLimit() public {
        vm.expectRevert(DemoExchange.MarketAlreadyRegistered.selector);
        exchange.registerMarket(questionId, 0, address(0));

        (, IDemoExchange.Order memory taker) = _mintOrders(6e6, 6e6);
        IDemoExchange.MakerFill[] memory fills = new IDemoExchange.MakerFill[](exchange.MAX_FILLS() + 1);
        vm.prank(OPERATOR);
        vm.expectRevert(DemoExchange.InvalidBatchSize.selector);
        exchange.matchOrders(conditionId, taker, "", fills);
    }

    function _assertMintInvariant(MintInvariantCase memory input) private {
        uint8 takerTick = uint8(100 - input.yesTick);
        IDemoExchange.Order memory maker =
            _order(alice, input.yesToken, BUY, input.shares, input.yesTick, closeTime, 0, 31);
        IDemoExchange.Order memory taker =
            _order(bob, input.noToken, BUY, input.shares, takerTick, closeTime, exchange.MAX_FEE_RATE_BPS(), 32);
        IDemoExchange.MakerFill[] memory fills = _oneFill(exchange, maker, ALICE_KEY, input.shares, input.yesTick);
        bytes memory signature = _sign(exchange, taker, BOB_KEY);

        vm.prank(OPERATOR);
        exchange.matchOrders(input.condition, taker, signature, fills);

        uint256 expectedFee = input.shares * uint256(input.feeRate) * takerTick * (100 - takerTick) / 100_000_000;
        assertEq(usd.balanceOf(address(ctf)), input.shares, "MINT locked collateral must equal shares");
        assertEq(ctf.balanceOf(alice, input.yesToken), input.shares);
        assertEq(ctf.balanceOf(bob, input.noToken), input.shares);
        assertEq(usd.balanceOf(FEE_RECEIVER), expectedFee);
        assertLe(expectedFee, input.shares * uint256(input.feeRate) / 40_000, "fee exceeds p(1-p) upper bound");
        assertEq(usd.balanceOf(alice), 20e6 - input.shares * input.yesTick / 100);
        assertEq(usd.balanceOf(bob), 20e6 - input.shares * takerTick / 100 - expectedFee);
        assertEq(usd.balanceOf(address(exchange)), 0, "exchange retained collateral");
        assertEq(ctf.balanceOf(address(exchange), input.yesToken), 0, "exchange retained YES inventory");
        assertEq(ctf.balanceOf(address(exchange), input.noToken), 0, "exchange retained NO inventory");
    }

    function _assertComplementaryMirror(MirrorCase memory input) private {
        uint256 shares = 1e6;
        uint8 yesTick = 60;
        uint8 makerSide = input.takerSide == BUY ? SELL : BUY;
        IDemoExchange.Order memory maker =
            _order(alice, input.tokenId, makerSide, shares, input.makerLimitTick, closeTime, 0, 41);
        IDemoExchange.Order memory taker =
            _order(bob, input.tokenId, input.takerSide, shares, input.takerLimitTick, closeTime, FEE_RATE, 42);
        IDemoExchange.MakerFill[] memory fills = _oneFill(exchange, maker, ALICE_KEY, shares, yesTick);
        bytes memory signature = _sign(exchange, taker, BOB_KEY);

        uint8 takerTokenTick = input.tokenId == yesId ? yesTick : uint8(100 - yesTick);
        uint256 quote = shares / 100 * takerTokenTick;
        uint256 fee = shares * uint256(FEE_RATE) * takerTokenTick * (100 - takerTokenTick) / 100_000_000;
        // Each snapshot starts immediately after Alice and Bob split 1 share each: both hold
        // 19 MockUSD and 1 unit of YES and NO. The explicit quadrant assertions therefore do not
        // need to spend scarce compiler stack slots on before-images.
        vm.prank(OPERATOR);
        exchange.matchOrders(conditionId, taker, signature, fills);

        if (input.takerSide == BUY) {
            assertEq(usd.balanceOf(bob), 19e6 - quote - fee, "buying taker cash");
            assertEq(usd.balanceOf(alice), 19e6 + quote, "selling maker cash");
            assertEq(ctf.balanceOf(bob, input.tokenId), 2e6, "buying taker position");
            assertEq(ctf.balanceOf(alice, input.tokenId), 0, "selling maker position");
        } else {
            assertEq(usd.balanceOf(alice), 19e6 - quote, "buying maker cash");
            assertEq(usd.balanceOf(bob), 19e6 + quote - fee, "selling taker cash");
            assertEq(ctf.balanceOf(alice, input.tokenId), 2e6, "buying maker position");
            assertEq(ctf.balanceOf(bob, input.tokenId), 0, "selling taker position");
        }
        assertEq(usd.balanceOf(FEE_RECEIVER), fee, "mirror fee");
        assertEq(usd.balanceOf(address(ctf)), 2e6, "complementary trade must not change locked collateral");
        _assertNoInventory();
    }

    function _mintOrders(uint256 makerShares, uint256 takerShares)
        private
        view
        returns (IDemoExchange.Order memory maker, IDemoExchange.Order memory taker)
    {
        maker = _order(alice, yesId, BUY, makerShares, 60, closeTime, 0, 1);
        taker = _order(bob, noId, BUY, takerShares, 45, closeTime, FEE_RATE, 2);
    }

    function _fund(address account, bool approve) private {
        usd.mint(account, 20e6);
        if (approve) {
            vm.startPrank(account);
            usd.approve(address(exchange), type(uint256).max);
            ctf.setApprovalForAll(address(exchange), true);
            vm.stopPrank();
        }
    }

    function _split(address account, uint256 shares) private {
        uint256[] memory partition = new uint256[](2);
        partition[0] = 1;
        partition[1] = 2;
        vm.startPrank(account);
        usd.approve(address(ctf), shares);
        ctf.splitPosition(address(usd), bytes32(0), conditionId, partition, shares);
        vm.stopPrank();
    }

    function _assertNoInventory() private view {
        assertEq(usd.balanceOf(address(exchange)), 0);
        assertEq(ctf.balanceOf(address(exchange), yesId), 0);
        assertEq(ctf.balanceOf(address(exchange), noId), 0);
    }
}
