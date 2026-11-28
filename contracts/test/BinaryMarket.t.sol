// SPDX-License-Identifier: MIT
pragma solidity 0.8.34;

import {BinaryMarketRegistry} from "../src/BinaryMarketRegistry.sol";
import {MockUSD} from "../src/MockUSD.sol";
import {IConditionalTokens} from "../src/ctf/IConditionalTokens.sol";
import {IUmaCtfAdapter, UmaQuestionData} from "../src/interfaces/IUmaCtfAdapter.sol";
import {UmaIntegration} from "./helpers/UmaIntegration.sol";

contract BinaryMarketTest is UmaIntegration {
    address private constant MARKET_ADMIN = address(0x1002);
    address private constant PROPOSER = address(0x1003);
    address private constant DISPUTER = address(0x1004);
    address private constant ALICE = address(0xA11CE);
    address private constant BOB = address(0xB0B);
    bytes32 private constant MARKET_KEY = keccak256("binary-market-key");
    bytes32 private constant RULES_HASH = keccak256("binary-market-rules-v1");

    IConditionalTokens private ctf;
    UmaCore private core;
    IUmaCtfAdapter private uma;
    BinaryMarketRegistry private registry;
    MockUSD private collateral;
    uint64 private closeTime;
    bytes32 private questionId;
    bytes32 private conditionId;
    uint256 private yesTokenId;
    uint256 private noTokenId;

    function setUp() public {
        ctf = IConditionalTokens(deployCode("ConditionalTokens.sol:ConditionalTokens"));
        collateral = new MockUSD(address(this));
        core = _deployUmaCore(address(collateral));
        BinaryStack memory stack = _deployBinaryStack(core, ctf, collateral, MARKET_ADMIN);
        uma = stack.adapter;
        registry = stack.registry;

        collateral.mint(MARKET_ADMIN, 100e6);
        collateral.mint(PROPOSER, 100e6);
        collateral.mint(DISPUTER, 100e6);
        vm.prank(MARKET_ADMIN);
        collateral.approve(address(registry), type(uint256).max);
        closeTime = uint64(block.timestamp + 1 days);
        vm.prank(MARKET_ADMIN);
        (questionId, conditionId) = registry.createMarket(
            MARKET_KEY,
            "Will the binary reference event happen in 2026?",
            "https://example.com/oracle-source",
            RULES_HASH,
            closeTime
        );
        (, yesTokenId, noTokenId) = registry.getMarketIds(questionId);
    }

    function test_SplitTransferMergeAndRedeemConserveCollateral() public {
        _split(conditionId, 500e6);
        vm.startPrank(ALICE);
        ctf.safeTransferFrom(ALICE, BOB, yesTokenId, 30e6, "");
        ctf.mergePositions(address(collateral), bytes32(0), conditionId, _binaryPartition(), 470e6);
        vm.stopPrank();

        _resolveWithPrice(1 ether);
        assertEq(ctf.payoutNumerators(conditionId, 0), 1);
        assertEq(ctf.payoutNumerators(conditionId, 1), 0);

        _redeem(BOB, conditionId);
        _redeem(ALICE, conditionId);
        assertEq(collateral.balanceOf(BOB), 30e6);
        assertEq(collateral.balanceOf(ALICE), 470e6);
        assertEq(collateral.balanceOf(address(ctf)), 0);
    }

    function test_UnknownPricePaysHalfForEachSide() public {
        _split(conditionId, 6e6);
        vm.prank(ALICE);
        ctf.safeTransferFrom(ALICE, BOB, yesTokenId, 6e6, "");
        _resolveWithPrice(0.5 ether);

        assertEq(ctf.payoutDenominator(conditionId), 2);
        _redeem(ALICE, conditionId);
        _redeem(BOB, conditionId);
        assertEq(collateral.balanceOf(ALICE), 3e6);
        assertEq(collateral.balanceOf(BOB), 3e6);
        assertEq(collateral.balanceOf(address(ctf)), 0);
    }

    function test_TwoDisputesResetOnceThenResolveThroughDvm() public {
        vm.warp(closeTime);
        uint256 firstProposalTime = _propose(core, uma, questionId, 1 ether, PROPOSER);
        vm.warp(block.timestamp + 5);
        _dispute(core, uma, questionId, DISPUTER);
        assertTrue(uma.getQuestion(questionId).reset);
        assertFalse(uma.getQuestion(questionId).refund);

        vm.warp(block.timestamp + 5);
        uint256 secondProposalTime = _propose(core, uma, questionId, 1 ether, PROPOSER);
        vm.warp(block.timestamp + 5);
        _dispute(core, uma, questionId, DISPUTER);
        assertTrue(uma.getQuestion(questionId).refund);

        VoteInput[] memory votes = new VoteInput[](2);
        votes[0] = _stampedVoteInput(core, uma, questionId, firstProposalTime, 0);
        votes[1] = _stampedVoteInput(core, uma, questionId, secondProposalTime, 0);
        votes[1].salt = 12346;
        _commitReveal(core, votes);
        uma.resolve(questionId);

        assertEq(ctf.payoutDenominator(conditionId), 1);
        assertEq(ctf.payoutNumerators(conditionId, 0), 0);
        assertEq(ctf.payoutNumerators(conditionId, 1), 1);
        assertEq(collateral.balanceOf(address(registry)), OO_REWARD);
    }

    function test_EmergencyResolveWaitsForSafetyPeriod() public {
        uint256 readyAt = uint256(closeTime) + uma.EMERGENCY_SAFETY_PERIOD();
        vm.startPrank(UMA_GOVERNANCE);
        uma.flag(questionId);
        uint256[] memory payouts = new uint256[](2);
        payouts[0] = 1;
        vm.warp(readyAt - 1);
        vm.expectRevert(IUmaCtfAdapter.SafetyPeriodNotPassed.selector);
        uma.emergencyResolve(questionId, payouts);

        vm.warp(readyAt);
        uma.emergencyResolve(questionId, payouts);
        vm.stopPrank();
        assertEq(ctf.payoutNumerators(conditionId, 0), 1);
        assertEq(ctf.payoutNumerators(conditionId, 1), 0);
    }

    function test_ProposalRequiresCloseAndSupportedPriceWithoutConsumingRequest() public {
        UmaQuestionData memory question = uma.getQuestion(questionId);
        uint256 proposerBalance = collateral.balanceOf(PROPOSER);
        vm.startPrank(PROPOSER);
        collateral.approve(address(core.oo), type(uint256).max);
        vm.warp(closeTime - 1);
        vm.expectRevert(IUmaCtfAdapter.MarketOpen.selector);
        core.oo.proposePrice(address(uma), YES_OR_NO, question.requestTimestamp, question.ancillaryData, 1 ether);

        vm.warp(closeTime);
        vm.expectRevert(IUmaCtfAdapter.InvalidOOPrice.selector);
        core.oo.proposePrice(address(uma), YES_OR_NO, question.requestTimestamp, question.ancillaryData, 2 ether);
        vm.stopPrank();
        assertEq(collateral.balanceOf(PROPOSER), proposerBalance);
        assertFalse(uma.ready(questionId));
        assertEq(ctf.payoutDenominator(conditionId), 0);

        _propose(core, uma, questionId, 1 ether, PROPOSER);
        vm.warp(uint256(closeTime) + OO_LIVENESS);
        uma.resolve(questionId);
        assertEq(ctf.payoutNumerators(conditionId, 0), 1);
    }

    function test_CreateMarketReusesAnUnresolvedPreparedCondition() public {
        bytes32 key = keccak256("already-prepared-market");
        uint256 snapshot = vm.snapshotState();
        (bytes32 expectedQuestion, bytes32 expectedCondition) = _createAdditionalMarket(key);
        assertTrue(vm.revertToStateAndDelete(snapshot));

        ctf.prepareCondition(address(uma), expectedQuestion, 2);
        (bytes32 question, bytes32 condition) = _createAdditionalMarket(key);
        assertEq(question, expectedQuestion);
        assertEq(condition, expectedCondition);
        assertEq(uma.closeTimes(question), closeTime);
        assertEq(ctf.payoutDenominator(condition), 0);
    }

    function test_CreateMarketUsesAdapterOracleAndRejectsDuplicates() public {
        assertEq(ctf.getOutcomeSlotCount(conditionId), 2);
        assertEq(conditionId, ctf.getConditionId(address(uma), questionId, 2));
        assertTrue(bytes(uma.getQuestion(questionId).ancillaryData).length > 100);
        assertEq(registry.getMarketCloseTime(questionId), closeTime);
        assertEq(registry.marketForKey(MARKET_KEY), questionId);

        vm.prank(BOB);
        vm.expectRevert(BinaryMarketRegistry.Unauthorized.selector);
        registry.createMarket(keccak256("unauthorized"), "Question?", "source", RULES_HASH, closeTime);
        vm.prank(MARKET_ADMIN);
        vm.expectRevert(BinaryMarketRegistry.MarketAlreadyExists.selector);
        registry.createMarket(MARKET_KEY, "Question?", "source", RULES_HASH, closeTime);
    }

    function test_AnotherOracleCannotReportOurCondition() public {
        uint256[] memory payouts = new uint256[](2);
        payouts[0] = 1;
        vm.startPrank(BOB);
        vm.expectRevert(bytes("condition not prepared or found"));
        ctf.reportPayouts(questionId, payouts);
        ctf.prepareCondition(BOB, questionId, 2);
        ctf.reportPayouts(questionId, payouts);
        vm.stopPrank();
        assertEq(ctf.payoutDenominator(conditionId), 0);
        assertEq(ctf.payoutDenominator(ctf.getConditionId(BOB, questionId, 2)), 1);
    }

    function test_RedeemBeforeReportDoesNotBurnPositions() public {
        _split(conditionId, 6e6);
        vm.expectRevert(bytes("result for condition not received yet"));
        _redeem(ALICE, conditionId);
        assertEq(ctf.balanceOf(ALICE, yesTokenId), 6e6);
        assertEq(ctf.balanceOf(ALICE, noTokenId), 6e6);
    }

    function test_CollateralHasSixDecimalsAndRequiresAuthorizedMinter() public {
        assertEq(collateral.decimals(), 6);
        vm.prank(ALICE);
        vm.expectRevert(MockUSD.UnauthorizedMinter.selector);
        collateral.mint(ALICE, 1e6);
    }

    function _resolveWithPrice(int256 price) private {
        vm.warp(closeTime);
        _propose(core, uma, questionId, price, PROPOSER);
        vm.warp(block.timestamp + OO_LIVENESS);
        uma.resolve(questionId);
    }

    function _createAdditionalMarket(bytes32 key) private returns (bytes32, bytes32) {
        vm.prank(MARKET_ADMIN);
        return registry.createMarket(key, "Additional market?", "https://example.com/source", RULES_HASH, closeTime);
    }

    function _split(bytes32 condition, uint256 amount) private {
        collateral.mint(ALICE, amount);
        vm.startPrank(ALICE);
        collateral.approve(address(ctf), amount);
        ctf.splitPosition(address(collateral), bytes32(0), condition, _binaryPartition(), amount);
        vm.stopPrank();
    }

    function _redeem(address redeemer, bytes32 condition) private {
        vm.prank(redeemer);
        ctf.redeemPositions(address(collateral), bytes32(0), condition, _binaryPartition());
    }
}
