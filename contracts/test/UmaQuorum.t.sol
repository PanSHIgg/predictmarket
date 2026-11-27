// SPDX-License-Identifier: MIT
pragma solidity 0.8.34;

import {BinaryMarketRegistry} from "../src/BinaryMarketRegistry.sol";
import {MockUSD} from "../src/MockUSD.sol";
import {IConditionalTokens} from "../src/ctf/IConditionalTokens.sol";
import {IUmaCtfAdapter, UmaQuestionData} from "../src/interfaces/IUmaCtfAdapter.sol";
import {UmaIntegration} from "./helpers/UmaIntegration.sol";

/// @notice Boundary tests for the strict-greater-than GAT/SPAT quorum design (100/100/100, GAT 150, SPAT 50%).
contract UmaQuorumTest is UmaIntegration {
    address private constant MARKET_ADMIN = address(0x1002);
    address private constant PROPOSER = address(0x1003);
    address private constant DISPUTER = address(0x1004);

    UmaCore private core;
    IConditionalTokens private ctf;
    IUmaCtfAdapter private uma;
    BinaryMarketRegistry private registry;
    bytes32 private questionId;
    bytes32 private conditionId;

    function setUp() public {
        ctf = IConditionalTokens(deployCode("ConditionalTokens.sol:ConditionalTokens"));
        MockUSD usd = new MockUSD(address(this));
        core = _deployUmaCore(address(usd));
        BinaryStack memory stack = _deployBinaryStack(core, ctf, usd, MARKET_ADMIN);
        uma = stack.adapter;
        registry = stack.registry;
        usd.mint(MARKET_ADMIN, 100e6);
        usd.mint(PROPOSER, 100e6);
        usd.mint(DISPUTER, 100e6);
        vm.prank(MARKET_ADMIN);
        usd.approve(address(registry), type(uint256).max);
        vm.prank(MARKET_ADMIN);
        (questionId, conditionId) = registry.createMarket(
            keccak256("quorum-market"),
            "Will quorum resolve?",
            "https://example.com/source",
            keccak256("rules"),
            uint64(block.timestamp + 1 days)
        );
    }

    function test_SingleVoterCannotResolveAtStrictQuorumBoundary() public {
        VoteInput[] memory inputs = _disputedVote();
        address[] memory voters = new address[](1);
        voters[0] = address(this);
        _commitRevealWithVoters(core, inputs, voters);
        assertEq(_ooState(), 4); // still Disputed
    }

    function test_TwoAgreeingVotersExceedBothStrictThresholds() public {
        VoteInput[] memory inputs = _disputedVote();
        _commitRevealWithVoters(core, inputs, _twoVoters());
        assertEq(_ooState(), 5); // Resolved
    }

    function test_TwoOfThreeMajorityWinsWhenOneVoterDissents() public {
        VoteInput[] memory inputs = _disputedVote();
        int256[] memory overrides = new int256[](3);
        overrides[0] = 1 ether;
        overrides[1] = 1 ether;
        overrides[2] = 0;
        _commitRevealWithPriceOverrides(core, inputs, _threeVoters(), overrides);
        assertEq(_ooState(), 5); // Resolved
        uma.resolve(questionId);
        assertEq(ctf.payoutNumerators(conditionId, 0), 1);
        assertEq(ctf.payoutNumerators(conditionId, 1), 0);
    }

    function _ooState() private view returns (uint8) {
        UmaQuestionData memory question = uma.getQuestion(questionId);
        return core.oo.getState(address(uma), YES_OR_NO, question.requestTimestamp, question.ancillaryData);
    }

    function _disputedVote() private returns (VoteInput[] memory inputs) {
        // UmaCtfAdapter resets after the first dispute. Only the second dispute leaves the current OO request in the
        // disputed state whose DVM outcome can resolve the question, so reproduce that production lifecycle here.
        vm.warp(block.timestamp + 10);
        _propose(core, uma, questionId, 0, PROPOSER);
        vm.warp(block.timestamp + 5);
        _dispute(core, uma, questionId, DISPUTER);
        vm.warp(block.timestamp + 5);
        uint256 proposalTime = _propose(core, uma, questionId, 0, PROPOSER);
        vm.warp(block.timestamp + 5);
        _dispute(core, uma, questionId, DISPUTER);
        inputs = new VoteInput[](1);
        inputs[0] = _stampedVoteInput(core, uma, questionId, proposalTime, 1 ether);
    }
}
