// SPDX-License-Identifier: MIT
pragma solidity 0.8.34;

import {MockUSD} from "../src/MockUSD.sol";
import {IConditionalTokens} from "../src/ctf/IConditionalTokens.sol";
import {INegRiskOperator} from "../src/interfaces/INegRiskOperator.sol";
import {UmaGovernance} from "../src/uma/UmaGovernance.sol";
import {UmaIntegration} from "./helpers/UmaIntegration.sol";

/// @notice Integration-level permission matrix for the production-shaped local deployment topology.
contract UmaGovernanceTest is UmaIntegration {
    UmaCore private core;
    BinaryStack private binary;
    NegRiskStack private negRisk;

    function setUp() public {
        IConditionalTokens ctf = IConditionalTokens(deployCode("ConditionalTokens.sol:ConditionalTokens"));
        MockUSD usd = new MockUSD(address(this));
        core = _deployUmaCore(address(usd));
        binary = _deployBinaryStack(core, ctf, usd, address(0x1002));
        negRisk = _deployNegRiskStack(core, ctf, usd, address(0x1003), address(0x1002));
    }

    function test_UmaOwnershipAndRolesAreHeldByGovernanceNotDeployer() public {
        assertEq(core.finder.owner(), UMA_GOVERNANCE);
        assertEq(core.voting.owner(), UMA_GOVERNANCE);
        assertEq(core.identifierWhitelist.owner(), UMA_GOVERNANCE);
        assertEq(core.collateralWhitelist.owner(), UMA_GOVERNANCE);
        assertEq(core.registry.getMember(0), UMA_GOVERNANCE);
        assertEq(core.store.getMember(0), UMA_GOVERNANCE);
        assertEq(core.store.getMember(1), UMA_GOVERNANCE);
        assertEq(core.votingToken.getMember(0), UMA_GOVERNANCE);

        assertFalse(core.registry.holdsRole(1, address(this)));
        assertFalse(core.votingToken.holdsRole(1, address(this)));
        assertTrue(core.votingToken.holdsRole(1, address(core.voting)));
        assertEq(core.votingToken.balanceOf(address(this)), 0);
    }

    function test_OnlyGovernanceCanScheduleEmergencyAndRegistryWiringIsFinal() public {
        assertFalse(binary.adapter.isAdmin(address(this)));
        assertTrue(binary.adapter.isAdmin(UMA_GOVERNANCE));
        assertFalse(negRisk.umaAdapter.isAdmin(address(this)));
        assertFalse(negRisk.umaAdapter.isAdmin(UMA_GOVERNANCE));
        assertEq(negRisk.operator_.emergencyAdmin(), UMA_GOVERNANCE);
        assertEq(negRisk.operator_.registry(), address(negRisk.registry));
        assertFalse(negRisk.adapter.isAdmin(address(this)));
        vm.expectRevert(INegRiskOperator.InvalidConfiguration.selector);
        negRisk.operator_.setOracle(address(negRisk.umaAdapter));
        vm.expectRevert(INegRiskOperator.InvalidConfiguration.selector);
        negRisk.operator_.setRegistry(address(negRisk.registry));
    }

    function test_VotingParametersAndStakeDistributionMatchStrictQuorumDesign() public {
        assertEq(core.voting.gat(), UmaGovernance.GAT);
        assertEq(core.voting.spat(), UmaGovernance.SPAT);
        assertEq(core.voting.cumulativeStake(), 3 * UmaGovernance.VOTER_STAKE);
        assertEq(core.votingToken.totalSupply(), UmaGovernance.INITIAL_VOTING_SUPPLY);
        assertTrue(UmaGovernance.VOTER_STAKE < UmaGovernance.GAT);
        assertTrue(2 * UmaGovernance.VOTER_STAKE > UmaGovernance.GAT);
        assertEq((uint256(UmaGovernance.SPAT) * 3 * UmaGovernance.VOTER_STAKE) / 1e18, 150 ether);
    }
}
