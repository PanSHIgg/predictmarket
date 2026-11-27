// SPDX-License-Identifier: MIT
pragma solidity 0.8.34;

import {Test} from "forge-std/Test.sol";
import {IERC20} from "@openzeppelin/contracts/token/ERC20/IERC20.sol";
import {BinaryMarketRegistry} from "../../src/BinaryMarketRegistry.sol";
import {FixedEventRegistry} from "../../src/FixedEventRegistry.sol";
import {MockUSD} from "../../src/MockUSD.sol";
import {IConditionalTokens} from "../../src/ctf/IConditionalTokens.sol";
import {INegRiskAdapter} from "../../src/interfaces/INegRiskAdapter.sol";
import {INegRiskOperator} from "../../src/interfaces/INegRiskOperator.sol";
import {IUmaCtfAdapter, UmaQuestionData} from "../../src/interfaces/IUmaCtfAdapter.sol";
import {
    IUmaFinder,
    IUmaRegistry,
    IUmaVotingToken,
    IUmaIdentifierWhitelist,
    IUmaCollateralWhitelist,
    IUmaStore,
    IUmaVotingV2,
    IOptimisticOracleV2,
    UmaFixedPointUnsigned
} from "../../src/interfaces/IUmaProtocol.sol";
import {UmaGovernance} from "../../src/uma/UmaGovernance.sol";

abstract contract UmaIntegration is Test {
    uint64 internal constant PHASE_LENGTH = 60;
    uint256 internal constant OO_LIVENESS = 120;
    uint256 internal constant OO_REWARD = 1e6;
    uint256 internal constant OO_PROPOSAL_BOND = 5e6;
    uint256 internal constant OO_FINAL_FEE = 500_000;
    bytes32 internal constant YES_OR_NO = bytes32("YES_OR_NO_QUERY");
    address internal constant SECOND_VOTER = address(0x2002);
    address internal constant THIRD_VOTER = address(0x2003);
    // Local stand-in for the production UMA governance / Polymarket multisig boundary.
    address internal constant UMA_GOVERNANCE = address(0x6007);

    struct UmaCore {
        IUmaFinder finder;
        IUmaRegistry registry;
        IUmaVotingToken votingToken;
        IUmaIdentifierWhitelist identifierWhitelist;
        IUmaCollateralWhitelist collateralWhitelist;
        IUmaStore store;
        IUmaVotingV2 voting;
        IOptimisticOracleV2 oo;
    }

    struct BinaryStack {
        IUmaCtfAdapter adapter;
        BinaryMarketRegistry registry;
    }

    struct NegRiskStack {
        INegRiskAdapter adapter;
        INegRiskOperator operator_;
        IUmaCtfAdapter umaAdapter;
        FixedEventRegistry registry;
    }

    struct VoteInput {
        bytes32 identifier;
        uint256 time;
        bytes ancillaryData;
        int256 price;
        int256 salt;
    }

    function _deployUmaCore(address collateral) internal returns (UmaCore memory core) {
        core.finder = IUmaFinder(deployCode("Finder.sol:Finder"));
        core.registry = IUmaRegistry(deployCode("Registry.sol:Registry"));
        core.votingToken = IUmaVotingToken(deployCode("VotingToken.sol:VotingToken"));
        core.identifierWhitelist = IUmaIdentifierWhitelist(deployCode("IdentifierWhitelist.sol:IdentifierWhitelist"));
        core.collateralWhitelist = IUmaCollateralWhitelist(deployCode("AddressWhitelist.sol:AddressWhitelist"));
        core.store = IUmaStore(
            deployCode("Store.sol:Store", abi.encode(UmaFixedPointUnsigned(0), UmaFixedPointUnsigned(0), address(0)))
        );
        address slashing =
            deployCode("FixedSlashSlashingLibrary.sol:FixedSlashSlashingLibrary", abi.encode(0.0016 ether, 0));

        // VotingV2 requires GAT < totalSupply in its constructor, so mint exactly the initial stake before deployment.
        core.votingToken.addMinter(address(this));
        core.votingToken.mint(address(this), UmaGovernance.INITIAL_VOTING_SUPPLY);
        core.voting = IUmaVotingV2(
            deployCode(
                "VotingV2.sol:VotingV2",
                abi.encode(
                    uint128(1e15),
                    uint64(60),
                    PHASE_LENGTH,
                    uint32(2),
                    uint32(1000),
                    UmaGovernance.GAT,
                    UmaGovernance.SPAT,
                    address(core.votingToken),
                    address(core.finder),
                    slashing,
                    address(0)
                )
            )
        );
        core.oo = IOptimisticOracleV2(
            deployCode(
                "OptimisticOracleV2.sol:OptimisticOracleV2", abi.encode(OO_LIVENESS, address(core.finder), address(0))
            )
        );

        core.finder.changeImplementationAddress("Oracle", address(core.voting));
        core.finder.changeImplementationAddress("Registry", address(core.registry));
        core.finder.changeImplementationAddress("Store", address(core.store));
        core.finder.changeImplementationAddress("IdentifierWhitelist", address(core.identifierWhitelist));
        core.finder.changeImplementationAddress("CollateralWhitelist", address(core.collateralWhitelist));
        core.finder.changeImplementationAddress("OptimisticOracleV2", address(core.oo));
        core.registry.addMember(1, address(this));
        core.registry.registerContract(new address[](0), address(core.oo));
        core.votingToken.addMinter(address(core.voting));
        core.votingToken.approve(address(core.voting), type(uint256).max);
        core.voting.stakeTo(address(this), UmaGovernance.VOTER_STAKE);
        core.voting.stakeTo(SECOND_VOTER, UmaGovernance.VOTER_STAKE);
        core.voting.stakeTo(THIRD_VOTER, UmaGovernance.VOTER_STAKE);
        core.votingToken.approve(address(core.voting), 0);
        core.identifierWhitelist.addSupportedIdentifier(YES_OR_NO);
        core.collateralWhitelist.addToWhitelist(collateral);
        core.store.setFinalFee(collateral, UmaFixedPointUnsigned(OO_FINAL_FEE));

        UmaGovernance.transferControl(
            core.finder,
            core.registry,
            core.votingToken,
            core.identifierWhitelist,
            core.collateralWhitelist,
            core.store,
            core.voting,
            address(this),
            UMA_GOVERNANCE
        );
    }

    function _deployBinaryStack(UmaCore memory core, IConditionalTokens ctf, MockUSD usd, address admin)
        internal
        returns (BinaryStack memory stack)
    {
        stack.adapter = IUmaCtfAdapter(
            deployCode("UmaCtfAdapter.sol:UmaCtfAdapter", abi.encode(address(ctf), address(core.finder)))
        );
        stack.registry =
            new BinaryMarketRegistry(ctf, address(usd), stack.adapter, admin, OO_REWARD, OO_PROPOSAL_BOND, OO_LIVENESS);
        stack.adapter.addAdmin(UMA_GOVERNANCE);
        stack.adapter.renounceAdmin();
    }

    function _deployNegRiskStack(UmaCore memory core, IConditionalTokens ctf, MockUSD usd, address vault, address admin)
        internal
        returns (NegRiskStack memory stack)
    {
        stack.adapter = INegRiskAdapter(deployCode("NegRiskAdapter.sol:NegRiskAdapter", abi.encode(ctf, usd, vault)));
        stack.adapter.renounceAdmin();
        stack.operator_ =
            INegRiskOperator(deployCode("NegRiskOperator.sol:NegRiskOperator", abi.encode(address(stack.adapter))));
        stack.umaAdapter = IUmaCtfAdapter(
            deployCode("UmaCtfAdapter.sol:UmaCtfAdapter", abi.encode(address(stack.operator_), address(core.finder)))
        );
        stack.operator_.setOracle(address(stack.umaAdapter));
        stack.registry = new FixedEventRegistry(
            stack.adapter, stack.operator_, stack.umaAdapter, admin, OO_REWARD, OO_PROPOSAL_BOND, OO_LIVENESS
        );
        stack.operator_.addAdmin(address(stack.registry));
        stack.operator_.addAdmin(UMA_GOVERNANCE);
        stack.operator_.renounceAdmin();
        stack.umaAdapter.addAdmin(UMA_GOVERNANCE);
        stack.umaAdapter.renounceAdmin();
    }

    function _propose(UmaCore memory core, IUmaCtfAdapter adapter, bytes32 questionId, int256 price, address proposer)
        internal
        returns (uint256 proposalTime)
    {
        UmaQuestionData memory question = adapter.getQuestion(questionId);
        proposalTime = block.timestamp;
        vm.startPrank(proposer);
        IERC20(question.rewardToken).approve(address(core.oo), type(uint256).max);
        core.oo.proposePrice(address(adapter), YES_OR_NO, question.requestTimestamp, question.ancillaryData, price);
        vm.stopPrank();
    }

    function _dispute(UmaCore memory core, IUmaCtfAdapter adapter, bytes32 questionId, address disputer) internal {
        UmaQuestionData memory question = adapter.getQuestion(questionId);
        vm.startPrank(disputer);
        IERC20(question.rewardToken).approve(address(core.oo), type(uint256).max);
        core.oo.disputePrice(address(adapter), YES_OR_NO, question.requestTimestamp, question.ancillaryData);
        vm.stopPrank();
    }

    function _stampedVoteInput(
        UmaCore memory core,
        IUmaCtfAdapter adapter,
        bytes32 questionId,
        uint256 proposalTime,
        int256 price
    ) internal view returns (VoteInput memory input) {
        UmaQuestionData memory question = adapter.getQuestion(questionId);
        input.identifier = YES_OR_NO;
        input.time = proposalTime;
        input.ancillaryData = core.oo.stampAncillaryData(question.ancillaryData, address(adapter));
        input.price = price;
        input.salt = 12345;
    }

    /// @notice Commits and reveals every input with the test contract plus the second voter.
    /// @dev Two agreeing 100-token voters exceed the strict 150-token quorum while the third voter abstains.
    function _commitReveal(UmaCore memory core, VoteInput[] memory inputs) internal {
        _commitRevealWithPriceOverrides(core, inputs, _twoVoters(), new int256[](0));
    }

    function _commitRevealWithVoters(UmaCore memory core, VoteInput[] memory inputs, address[] memory voters) internal {
        _commitRevealWithPriceOverrides(core, inputs, voters, new int256[](0));
    }

    /// @notice Commits/reveals inputs from explicit voters. If priceOverrides is non-empty it must have one price per
    /// voter and that price is used for every input; otherwise each input's own price is used for all voters.
    function _commitRevealWithPriceOverrides(
        UmaCore memory core,
        VoteInput[] memory inputs,
        address[] memory voters,
        int256[] memory priceOverrides
    ) internal {
        require(voters.length != 0, "no voters");
        require(priceOverrides.length == 0 || priceOverrides.length == voters.length, "price override length");
        uint32 targetRound = core.voting.getCurrentRoundId() + 1;
        uint256 roundLength = uint256(PHASE_LENGTH) * 2;
        vm.warp(uint256(targetRound) * roundLength + 1);
        for (uint256 v; v < voters.length; ++v) {
            bool pranked = voters[v] != address(this);
            if (pranked) vm.startPrank(voters[v]);
            for (uint256 i; i < inputs.length; ++i) {
                int256 price = priceOverrides.length == 0 ? inputs[i].price : priceOverrides[v];
                bytes32 hash = keccak256(
                    abi.encodePacked(
                        price,
                        inputs[i].salt,
                        voters[v],
                        inputs[i].time,
                        inputs[i].ancillaryData,
                        uint256(targetRound),
                        inputs[i].identifier
                    )
                );
                core.voting.commitVote(inputs[i].identifier, inputs[i].time, inputs[i].ancillaryData, hash);
            }
            if (pranked) vm.stopPrank();
        }
        vm.warp(uint256(targetRound) * roundLength + uint256(PHASE_LENGTH) + 1);
        for (uint256 v; v < voters.length; ++v) {
            bool pranked = voters[v] != address(this);
            if (pranked) vm.startPrank(voters[v]);
            for (uint256 i; i < inputs.length; ++i) {
                int256 price = priceOverrides.length == 0 ? inputs[i].price : priceOverrides[v];
                core.voting
                    .revealVote(inputs[i].identifier, inputs[i].time, price, inputs[i].ancillaryData, inputs[i].salt);
            }
            if (pranked) vm.stopPrank();
        }
        vm.warp((uint256(targetRound) + 1) * roundLength + 1);
        core.voting.processResolvablePriceRequests();
    }

    function _twoVoters() internal view returns (address[] memory voters) {
        voters = new address[](2);
        voters[0] = address(this);
        voters[1] = SECOND_VOTER;
    }

    function _threeVoters() internal view returns (address[] memory voters) {
        voters = new address[](3);
        voters[0] = address(this);
        voters[1] = SECOND_VOTER;
        voters[2] = THIRD_VOTER;
    }

    function _binaryPartition() internal pure returns (uint256[] memory partition) {
        partition = new uint256[](2);
        partition[0] = 1;
        partition[1] = 2;
    }
}
