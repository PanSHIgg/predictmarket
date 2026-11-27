// SPDX-License-Identifier: MIT
pragma solidity 0.8.34;

import {
    IUmaFinder,
    IUmaRegistry,
    IUmaVotingToken,
    IUmaIdentifierWhitelist,
    IUmaCollateralWhitelist,
    IUmaStore,
    IUmaVotingV2
} from "../interfaces/IUmaProtocol.sol";

/// @notice Shared local-DVM parameters and the production-shaped governance handoff used by deployments and tests.
/// @dev In production these powers belong to UMA governance / the Polymarket operational multisigs rather than to a
/// deployment EOA. The local `umaAdmin` account is a stand-in for that governance boundary. Keeping this handoff in
/// one library avoids the deploy scripts and integration helpers drifting apart.
library UmaGovernance {
    error InvalidGovernanceHandoff();

    // Three voters stake 100 each. Both VotingV2 thresholds are strict-greater-than checks:
    // one voter contributes only 100/300 and cannot resolve; two agreeing voters contribute 200/300, exceeding both
    // the 150-token GAT and the 150-token SPAT agreement floor (0.5 * 300 staked). A dissenting pair has no modal
    // outcome above the floor, while any 2-of-3 majority resolves.
    uint128 internal constant VOTER_STAKE = 100 ether;
    uint256 internal constant INITIAL_VOTING_SUPPLY = 300 ether;
    uint128 internal constant GAT = 150 ether;
    uint64 internal constant SPAT = 0.5 ether;

    uint256 internal constant OWNER_ROLE = 0;
    uint256 internal constant REGISTRY_CONTRACT_CREATOR_ROLE = 1;
    uint256 internal constant VOTING_TOKEN_MINTER_ROLE = 1;
    uint256 internal constant STORE_WITHDRAWER_ROLE = 1;

    /// @notice Removes every deployer privilege established only for initialization and transfers durable control.
    /// @dev Ordering matters for MultiRole contracts: the deployer must still hold the managing Owner role when the
    /// Store withdrawer and VotingToken minter roles are changed. Finder is transferred last because it is the key
    /// that can replace the DVM implementation. VotingV2 keeps its minter role for staking emissions; the deployer
    /// does not. The local deployer is also removed as a Registry ContractCreator before losing Owner.
    function transferControl(
        IUmaFinder finder,
        IUmaRegistry registry,
        IUmaVotingToken votingToken,
        IUmaIdentifierWhitelist identifierWhitelist,
        IUmaCollateralWhitelist collateralWhitelist,
        IUmaStore store,
        IUmaVotingV2 voting,
        address deployer,
        address umaAdmin
    ) internal {
        if (deployer == address(0) || umaAdmin == address(0) || deployer == umaAdmin) {
            revert InvalidGovernanceHandoff();
        }

        registry.removeMember(REGISTRY_CONTRACT_CREATOR_ROLE, deployer);
        registry.resetMember(OWNER_ROLE, umaAdmin);

        votingToken.removeMember(VOTING_TOKEN_MINTER_ROLE, deployer);
        votingToken.resetMember(OWNER_ROLE, umaAdmin);

        // Store.Withdrawer is managed by Store.Owner, so transfer the withdrawer before transferring ownership.
        store.resetMember(STORE_WITHDRAWER_ROLE, umaAdmin);
        store.resetMember(OWNER_ROLE, umaAdmin);

        identifierWhitelist.transferOwnership(umaAdmin);
        collateralWhitelist.transferOwnership(umaAdmin);
        voting.transferOwnership(umaAdmin);
        finder.transferOwnership(umaAdmin);
    }
}
