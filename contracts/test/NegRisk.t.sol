// SPDX-License-Identifier: MIT
pragma solidity 0.8.34;

import {IERC20} from "@openzeppelin/contracts/token/ERC20/IERC20.sol";
import {FixedEventRegistry} from "../src/FixedEventRegistry.sol";
import {DemoExchange} from "../src/DemoExchange.sol";
import {MockUSD} from "../src/MockUSD.sol";
import {IConditionalTokens} from "../src/ctf/IConditionalTokens.sol";
import {IDemoExchange} from "../src/interfaces/IDemoExchange.sol";
import {INegRiskAdapter} from "../src/interfaces/INegRiskAdapter.sol";
import {INegRiskOperator} from "../src/interfaces/INegRiskOperator.sol";
import {ISmartAccountRegistry} from "../src/interfaces/ISmartAccountRegistry.sol";
import {IUmaCtfAdapter, UmaQuestionData} from "../src/interfaces/IUmaCtfAdapter.sol";
import {OrderTest} from "./helpers/OrderTest.sol";

contract NegRiskTest is OrderTest {
    uint256 private constant ALICE_KEY = 0xA11CE;
    uint256 private constant BOB_KEY = 0xB0B;
    address private constant MARKET_ADMIN = address(0x1002);
    address private constant PROPOSER = address(0x1003);
    address private constant DISPUTER = address(0x1004);
    address private constant OPERATOR = address(0x1010);
    address private constant FEE_RECEIVER = address(0x1011);
    uint16 private constant FEE_RATE = 500;
    bytes32 private constant EVENT_KEY = keccak256("three-option-event");
    bytes32 private constant RULES_HASH = keccak256("exactly-one-winner");

    IConditionalTokens private ctf;
    UmaCore private core;
    MockUSD private usd;
    INegRiskAdapter private adapter;
    INegRiskOperator private operatorContract;
    IUmaCtfAdapter private uma;
    IERC20 private wrapped;
    FixedEventRegistry private registry;
    address private alice;
    address private bob;
    uint64 private closeTime;
    bytes32 private marketId;
    bytes32[] private questions;
    bytes32[] private requests;

    function setUp() public {
        alice = vm.addr(ALICE_KEY);
        bob = vm.addr(BOB_KEY);
        ctf = IConditionalTokens(deployCode("ConditionalTokens.sol:ConditionalTokens"));
        usd = new MockUSD(address(this));
        core = _deployUmaCore(address(usd));
        NegRiskStack memory stack = _deployNegRiskStack(core, ctf, usd, FEE_RECEIVER, MARKET_ADMIN);
        adapter = stack.adapter;
        operatorContract = stack.operator_;
        uma = stack.umaAdapter;
        registry = stack.registry;
        wrapped = IERC20(adapter.wcol());

        usd.mint(MARKET_ADMIN, 100e6);
        usd.mint(PROPOSER, 100e6);
        vm.prank(MARKET_ADMIN);
        usd.approve(address(registry), type(uint256).max);
        closeTime = uint64(block.timestamp + 1 days);
        vm.prank(MARKET_ADMIN);
        marketId = registry.createEvent(EVENT_KEY, RULES_HASH, closeTime, _options());
        questions = registry.getQuestionIds(marketId);
        requests = registry.getRequestIds(marketId);
    }

    function test_OptionSetIsFrozenAndResolutionUsesOperatorAsAdapterOracle() public {
        assertEq(questions.length, 3);
        assertEq(requests.length, 3);
        assertEq(registry.getEventId(questions[2]), marketId);
        assertEq(adapter.getOracle(marketId), address(operatorContract));
        assertEq(adapter.getQuestionCount(marketId), 3);
        assertEq(adapter.getFeeBips(marketId), 0);
        assertEq(operatorContract.oracle(), address(uma));
        assertEq(operatorContract.questionIds(requests[0]), questions[0]);
        assertEq(operatorContract.registry(), address(registry));

        (bytes32 mappedMarket, uint8 optionIndex, bytes32 requestId,) = registry.getOptionByQuestion(questions[1]);
        assertEq(mappedMarket, marketId);
        assertEq(optionIndex, 1);
        assertEq(requestId, requests[1]);

        vm.prank(alice);
        vm.expectRevert(FixedEventRegistry.Unauthorized.selector);
        registry.createEvent(keccak256("unauthorized"), RULES_HASH, closeTime, _options());
        vm.prank(MARKET_ADMIN);
        vm.expectRevert(FixedEventRegistry.EventAlreadyExists.selector);
        registry.createEvent(EVENT_KEY, keccak256("changed"), closeTime, _options());
        vm.expectRevert(INegRiskAdapter.OnlyOracle.selector);
        adapter.prepareQuestion(marketId, "");
        vm.expectRevert(INegRiskAdapter.OnlyOracle.selector);
        adapter.reportOutcome(questions[0], true);
        uint256[] memory payouts = new uint256[](2);
        payouts[0] = 1;
        vm.expectRevert(INegRiskOperator.OnlyOracle.selector);
        operatorContract.reportPayouts(requests[0], payouts);

        FixedEventRegistry.OptionInput[] memory duplicateOptions = _options();
        duplicateOptions[1] = duplicateOptions[0];
        vm.prank(MARKET_ADMIN);
        vm.expectRevert(FixedEventRegistry.InvalidConfiguration.selector);
        registry.createEvent(keccak256("duplicate-options"), RULES_HASH, closeTime, duplicateOptions);
        assertEq(adapter.getQuestionCount(marketId), 3);
    }

    function test_FinalizationRequiresEveryReportAndDelayThenPaysExactlyOneWinner() public {
        _proposeOptionResults(2);
        uma.resolve(requests[0]);
        vm.expectRevert(INegRiskOperator.ResultNotAvailable.selector);
        operatorContract.finalizeEvent(marketId);
        _assertUnresolved();

        uma.resolve(requests[1]);
        uma.resolve(requests[2]);
        uint256 readyAt = vm.getBlockTimestamp() + operatorContract.DELAY_PERIOD();
        vm.warp(readyAt - 1);
        vm.expectRevert(INegRiskOperator.DelayPeriodNotOver.selector);
        operatorContract.finalizeEvent(marketId);
        _assertUnresolved();

        vm.warp(readyAt);
        operatorContract.finalizeEvent(marketId);
        _assertWinner(1);
        vm.expectRevert(INegRiskOperator.EventAlreadyFinalized.selector);
        operatorContract.finalizeEvent(marketId);
    }

    function test_AllNoReportsLeaveEveryOptionUnresolved() public {
        _assertInconsistentReportsCannotFinalize(0);
    }

    function test_ConflictingWinnersLeaveEveryOptionUnresolved() public {
        _assertInconsistentReportsCannotFinalize(3);
    }

    function test_UnknownIsNotAValidNegRiskProposal() public {
        vm.warp(closeTime);
        UmaQuestionData memory question = uma.getQuestion(requests[0]);
        vm.startPrank(PROPOSER);
        usd.approve(address(core.oo), type(uint256).max);
        vm.expectRevert(IUmaCtfAdapter.InvalidOOPrice.selector);
        core.oo.proposePrice(address(uma), YES_OR_NO, question.requestTimestamp, question.ancillaryData, 0.5 ether);
        vm.stopPrank();
        assertFalse(uma.ready(requests[0]));
        _assertUnresolved();
    }

    function test_UnknownDvmResultRetriesWithoutPublishingAndReusesRefund() public {
        usd.mint(DISPUTER, 100e6);
        bytes32 requestId = requests[0];
        vm.warp(closeTime);
        _propose(core, uma, requestId, 0, PROPOSER);
        vm.warp(closeTime + 1);
        _dispute(core, uma, requestId, DISPUTER);
        vm.warp(closeTime + 2);
        uint256 proposalTime = _propose(core, uma, requestId, 0, PROPOSER);
        vm.warp(closeTime + 3);
        _dispute(core, uma, requestId, DISPUTER);

        VoteInput[] memory votes = new VoteInput[](1);
        votes[0] = _stampedVoteInput(core, uma, requestId, proposalTime, 0.5 ether);
        _commitReveal(core, votes);
        uint256 previousTimestamp = uma.getQuestion(requestId).requestTimestamp;
        assertEq(usd.balanceOf(address(uma)), OO_REWARD);
        uma.resolve(requestId);

        UmaQuestionData memory retried = uma.getQuestion(requestId);
        assertGt(retried.requestTimestamp, previousTimestamp);
        assertFalse(retried.resolved);
        assertFalse(retried.refund);
        assertEq(usd.balanceOf(address(uma)), 0);
        assertEq(
            core.oo.getRequest(address(uma), YES_OR_NO, retried.requestTimestamp, retried.ancillaryData).reward,
            OO_REWARD
        );
        assertEq(operatorContract.reportedAt(questions[0]), 0);

        _propose(core, uma, requestId, 1 ether, PROPOSER);
        vm.warp(vm.getBlockTimestamp() + OO_LIVENESS);
        uma.resolve(requestId);
        assertTrue(operatorContract.results(questions[0]));
        _assertUnresolved();
    }

    function test_EmergencySchedulesASpecificWinnerAfterCloseAndWaits() public {
        vm.expectRevert(INegRiskOperator.Unauthorized.selector);
        operatorContract.scheduleEmergencyResolution(marketId, 2);
        vm.prank(UMA_GOVERNANCE);
        vm.expectRevert(INegRiskOperator.MarketOpen.selector);
        operatorContract.scheduleEmergencyResolution(marketId, 2);

        _proposeOptionResults(1);
        for (uint256 i; i < requests.length; ++i) {
            uma.resolve(requests[i]);
        }
        vm.prank(UMA_GOVERNANCE);
        operatorContract.scheduleEmergencyResolution(marketId, 2);

        uint256 readyAt = vm.getBlockTimestamp() + operatorContract.EMERGENCY_SAFETY_PERIOD();
        vm.warp(readyAt - 1);
        vm.expectRevert(INegRiskOperator.EmergencyScheduled.selector);
        operatorContract.finalizeEvent(marketId);
        vm.expectRevert(INegRiskOperator.DelayPeriodNotOver.selector);
        operatorContract.finalizeEmergencyResolution(marketId);
        _assertUnresolved();

        vm.warp(readyAt);
        operatorContract.finalizeEmergencyResolution(marketId);
        _assertWinner(2);
    }

    function test_ConversionRejectsInvalidMasksAndInsufficientNoAtomically() public {
        _splitFirstTwo(2e6);
        vm.startPrank(alice);
        vm.expectRevert(bytes4(keccak256("InvalidIndexSet()")));
        adapter.convertPositions(marketId, 0, 2e6);
        vm.expectRevert(bytes4(keccak256("InvalidIndexSet()")));
        adapter.convertPositions(marketId, 8, 2e6);
        vm.expectRevert();
        adapter.convertPositions(marketId, 3, 3e6);
        ctf.setApprovalForAll(address(adapter), false);
        vm.expectRevert();
        adapter.convertPositions(marketId, 3, 2e6);
        vm.stopPrank();

        assertEq(usd.balanceOf(address(wrapped)), 4e6);
        assertEq(wrapped.balanceOf(address(ctf)), 4e6);
        assertEq(ctf.balanceOf(alice, adapter.getPositionId(questions[0], false)), 2e6);
        assertEq(ctf.balanceOf(alice, adapter.getPositionId(questions[2], true)), 0);
        assertEq(usd.balanceOf(alice), 0);
    }

    function testFuzz_ConvertTwoNoPaysCashAndConservesUnderlyingForAnyWinner(uint8 rawWinner, uint64 rawAmount) public {
        uint8 winner = uint8(bound(rawWinner, 0, 2));
        uint256 amount = bound(rawAmount, 1, 100e6);
        _splitFirstTwo(amount);
        assertEq(usd.balanceOf(address(wrapped)), 2 * amount);
        assertEq(wrapped.balanceOf(address(ctf)), 2 * amount);

        vm.prank(alice);
        adapter.convertPositions(marketId, 3, amount);
        assertEq(usd.balanceOf(alice), amount);
        assertEq(usd.balanceOf(address(wrapped)), amount);
        assertEq(wrapped.balanceOf(address(ctf)), 3 * amount);
        address retired = adapter.NO_TOKEN_BURN_ADDRESS();
        for (uint256 i; i < questions.length; ++i) {
            uint256 noId = adapter.getPositionId(questions[i], false);
            assertEq(ctf.balanceOf(retired, noId), amount);
            assertEq(ctf.balanceOf(alice, noId), 0);
            assertEq(ctf.balanceOf(alice, adapter.getPositionId(questions[i], true)), amount);
        }
        assertEq(usd.balanceOf(FEE_RECEIVER), 0);

        _resolveAllEmergency(winner);
        _assertWinner(winner);
        assertEq(usd.balanceOf(address(wrapped)), amount);
        uint256[] memory amounts = new uint256[](2);
        amounts[0] = amount;
        vm.startPrank(alice);
        for (uint256 i; i < questions.length; ++i) {
            adapter.redeemPositions(adapter.getConditionId(questions[i]), amounts);
        }
        vm.stopPrank();
        assertEq(usd.balanceOf(alice), 2 * amount);
        assertEq(usd.balanceOf(address(wrapped)), 0);
        assertEq(wrapped.balanceOf(address(ctf)), 2 * amount);
    }

    function test_NegRiskExchangeThreePathsAndWinnerRedemption() public {
        DemoExchange exchange = new DemoExchange(registry, address(this), OPERATOR, ISmartAccountRegistry(address(0)));
        (bytes32 condition, uint256 yesId, uint256 noId) = registry.getMarketIds(questions[0]);
        exchange.registerMarket(questions[0], FEE_RATE, FEE_RECEIVER);
        assertEq(exchange.positionCollateral(), address(wrapped));
        _fundAndApprove(alice, exchange);
        _fundAndApprove(bob, exchange);

        _trade(
            exchange,
            condition,
            _order(alice, yesId, BUY, 6e6, 60, closeTime, 0, 1),
            _order(bob, noId, BUY, 6e6, 40, closeTime, FEE_RATE, 2),
            6e6,
            60
        );
        assertEq(wrapped.balanceOf(address(ctf)), 6e6);
        assertEq(usd.balanceOf(address(wrapped)), 6e6);
        assertEq(usd.balanceOf(address(ctf)), 0);
        assertEq(ctf.balanceOf(alice, yesId), 6e6);
        assertEq(ctf.balanceOf(bob, noId), 6e6);

        _trade(
            exchange,
            condition,
            _order(alice, yesId, SELL, 1e6, 60, closeTime, 0, 3),
            _order(bob, yesId, BUY, 1e6, 62, closeTime, FEE_RATE, 4),
            1e6,
            60
        );
        assertEq(wrapped.balanceOf(address(ctf)), 6e6);
        assertEq(ctf.balanceOf(bob, yesId), 1e6);

        _trade(
            exchange,
            condition,
            _order(alice, yesId, SELL, 5e6, 58, closeTime, 0, 5),
            _order(bob, noId, SELL, 5e6, 38, closeTime, FEE_RATE, 6),
            5e6,
            58
        );
        assertEq(wrapped.balanceOf(address(ctf)), 1e6);
        assertEq(usd.balanceOf(address(wrapped)), 1e6);
        assertEq(usd.balanceOf(address(exchange)), 0);
        assertEq(ctf.balanceOf(address(exchange), yesId), 0);
        assertEq(ctf.balanceOf(address(exchange), noId), 0);

        _resolveAllEmergency(0);
        uint256[] memory amounts = new uint256[](2);
        amounts[0] = 1e6;
        amounts[1] = 1e6;
        vm.startPrank(bob);
        ctf.setApprovalForAll(address(adapter), true);
        adapter.redeemPositions(condition, amounts);
        vm.stopPrank();
        assertEq(usd.balanceOf(alice), 19_900_000);
        assertEq(usd.balanceOf(bob), 19_955_100);
        assertEq(usd.balanceOf(FEE_RECEIVER), 144_900);
        assertEq(usd.balanceOf(address(wrapped)), 0);
        assertEq(wrapped.balanceOf(address(ctf)), 0);
    }

    function _trade(
        DemoExchange exchange,
        bytes32 condition,
        IDemoExchange.Order memory maker,
        IDemoExchange.Order memory taker,
        uint256 shares,
        uint8 yesTick
    ) private {
        IDemoExchange.MakerFill[] memory fills = _oneFill(exchange, maker, ALICE_KEY, shares, yesTick);
        bytes memory signature = _sign(exchange, taker, BOB_KEY);
        vm.prank(OPERATOR);
        exchange.matchOrders(condition, taker, signature, fills);
    }

    function _fundAndApprove(address account, DemoExchange exchange) private {
        usd.mint(account, 20e6);
        vm.startPrank(account);
        usd.approve(address(exchange), type(uint256).max);
        ctf.setApprovalForAll(address(exchange), true);
        vm.stopPrank();
    }

    function _splitFirstTwo(uint256 amount) private {
        usd.mint(alice, 2 * amount);
        vm.startPrank(alice);
        usd.approve(address(adapter), 2 * amount);
        ctf.setApprovalForAll(address(adapter), true);
        adapter.splitPosition(adapter.getConditionId(questions[0]), amount);
        adapter.splitPosition(adapter.getConditionId(questions[1]), amount);
        vm.stopPrank();
    }

    function _proposeOptionResults(uint256 yesMask) private {
        vm.warp(closeTime);
        for (uint256 i; i < requests.length; ++i) {
            int256 price = (yesMask & (1 << i)) != 0 ? int256(1 ether) : int256(0);
            _propose(core, uma, requests[i], price, PROPOSER);
        }
        vm.warp(uint256(closeTime) + OO_LIVENESS);
    }

    function _assertInconsistentReportsCannotFinalize(uint256 yesMask) private {
        _proposeOptionResults(yesMask);
        for (uint256 i; i < requests.length; ++i) {
            uma.resolve(requests[i]);
        }
        vm.warp(vm.getBlockTimestamp() + operatorContract.DELAY_PERIOD());
        vm.expectRevert(INegRiskOperator.InvalidWinnerCount.selector);
        operatorContract.finalizeEvent(marketId);
        _assertUnresolved();
    }

    function _resolveAllEmergency(uint8 winner) private {
        vm.warp(closeTime);
        vm.prank(UMA_GOVERNANCE);
        operatorContract.scheduleEmergencyResolution(marketId, winner);
        vm.warp(uint256(closeTime) + operatorContract.EMERGENCY_SAFETY_PERIOD());
        operatorContract.finalizeEmergencyResolution(marketId);
    }

    function _assertUnresolved() private view {
        for (uint256 i; i < questions.length; ++i) {
            assertEq(ctf.payoutDenominator(adapter.getConditionId(questions[i])), 0);
        }
    }

    function _assertWinner(uint8 winner) private view {
        for (uint256 i; i < questions.length; ++i) {
            bytes32 condition = adapter.getConditionId(questions[i]);
            assertEq(ctf.payoutDenominator(condition), 1);
            assertEq(ctf.payoutNumerators(condition, 0), i == winner ? 1 : 0);
            assertEq(ctf.payoutNumerators(condition, 1), i == winner ? 0 : 1);
        }
    }

    function _options() private pure returns (FixedEventRegistry.OptionInput[] memory options) {
        options = new FixedEventRegistry.OptionInput[](3);
        options[0] = FixedEventRegistry.OptionInput("Does candidate A win?", "https://example.com/a", keccak256("A"));
        options[1] = FixedEventRegistry.OptionInput("Does candidate B win?", "https://example.com/b", keccak256("B"));
        options[2] = FixedEventRegistry.OptionInput(
            "Does another candidate win?", "https://example.com/other", keccak256("Other")
        );
    }
}
