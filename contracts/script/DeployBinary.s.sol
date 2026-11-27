// SPDX-License-Identifier: MIT
pragma solidity 0.8.34;

import {Script} from "forge-std/Script.sol";
import {BinaryMarketRegistry} from "../src/BinaryMarketRegistry.sol";
import {MockUSD} from "../src/MockUSD.sol";
import {IConditionalTokens} from "../src/ctf/IConditionalTokens.sol";
import {IUmaCtfAdapter} from "../src/interfaces/IUmaCtfAdapter.sol";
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
} from "../src/interfaces/IUmaProtocol.sol";
import {UmaGovernance} from "../src/uma/UmaGovernance.sol";

/// @notice Binary-only local deployment. The DVM is deployed because binary UMA disputes still require voters.
/// `umaAdmin` is the local stand-in for production UMA/Polymarket governance and receives all durable oracle keys.
contract DeployBinary is Script {
    error LocalChainOnly();
    error InvalidConfiguration();
    error UpstreamDeploymentFailed();

    uint256 internal constant REWARD = 1e6;
    uint256 internal constant PROPOSAL_BOND = 5e6;
    uint256 internal constant FINAL_FEE = 500_000;
    uint256 internal constant OO_LIVENESS = 120;
    uint64 internal constant PHASE_LENGTH = 60;

    struct UmaDeployment {
        IUmaFinder finder;
        IUmaVotingToken votingToken;
        IUmaVotingV2 voting;
        IOptimisticOracleV2 oo;
    }

    struct BinaryDeployment {
        IConditionalTokens ctf;
        MockUSD collateral;
        BinaryMarketRegistry registry;
        IUmaCtfAdapter umaAdapter;
        UmaDeployment uma;
    }

    function run(
        address deployer,
        address minter,
        address marketAdmin,
        address umaAdmin,
        address voterOne,
        address voterTwo,
        address voterThree
    )
        external
        returns (IConditionalTokens ctf, MockUSD collateral, BinaryMarketRegistry registry, IUmaCtfAdapter umaAdapter)
    {
        if (block.chainid != 31337) revert LocalChainOnly();
        if (
            deployer == address(0) || minter == address(0) || marketAdmin == address(0) || umaAdmin == address(0)
                || voterOne == address(0) || voterTwo == address(0) || voterThree == address(0) || umaAdmin == deployer
                || voterOne == voterTwo || voterOne == voterThree || voterTwo == voterThree || voterOne == deployer
                || voterTwo == deployer || voterThree == deployer
        ) revert InvalidConfiguration();

        vm.startBroadcast(deployer);
        BinaryDeployment memory deployment = _deployBinary(deployer, minter, marketAdmin, umaAdmin);
        deployment.uma.votingToken.approve(address(deployment.uma.voting), type(uint256).max);
        deployment.uma.voting.stakeTo(voterOne, UmaGovernance.VOTER_STAKE);
        deployment.uma.voting.stakeTo(voterTwo, UmaGovernance.VOTER_STAKE);
        deployment.uma.voting.stakeTo(voterThree, UmaGovernance.VOTER_STAKE);
        deployment.uma.votingToken.approve(address(deployment.uma.voting), 0);
        ctf = deployment.ctf;
        collateral = deployment.collateral;
        registry = deployment.registry;
        umaAdapter = deployment.umaAdapter;
        vm.stopBroadcast();
    }

    function _deployBinary(address deployer, address minter, address marketAdmin, address umaAdmin)
        private
        returns (BinaryDeployment memory deployment)
    {
        deployment.ctf = IConditionalTokens(_create(vm.getCode("ConditionalTokens.sol:ConditionalTokens")));
        deployment.collateral = new MockUSD(minter);
        deployment.uma = _deployUma(deployer, address(deployment.collateral), umaAdmin);
        deployment.umaAdapter = IUmaCtfAdapter(
            _create(
                abi.encodePacked(
                    vm.getCode("UmaCtfAdapter.sol:UmaCtfAdapter"),
                    abi.encode(address(deployment.ctf), address(deployment.uma.finder))
                )
            )
        );
        deployment.registry = new BinaryMarketRegistry(
            deployment.ctf,
            address(deployment.collateral),
            deployment.umaAdapter,
            marketAdmin,
            REWARD,
            PROPOSAL_BOND,
            OO_LIVENESS
        );
        deployment.umaAdapter.addAdmin(umaAdmin);
        deployment.umaAdapter.renounceAdmin();
    }

    function _deployUma(address deployer, address collateralToken, address umaAdmin)
        private
        returns (UmaDeployment memory uma)
    {
        uma.finder = IUmaFinder(_create(vm.getCode("Finder.sol:Finder")));
        IUmaRegistry registry = IUmaRegistry(_create(vm.getCode("Registry.sol:Registry")));
        uma.votingToken = IUmaVotingToken(_create(vm.getCode("VotingToken.sol:VotingToken")));
        IUmaIdentifierWhitelist identifiers =
            IUmaIdentifierWhitelist(_create(vm.getCode("IdentifierWhitelist.sol:IdentifierWhitelist")));
        IUmaCollateralWhitelist collaterals =
            IUmaCollateralWhitelist(_create(vm.getCode("AddressWhitelist.sol:AddressWhitelist")));
        IUmaStore store = IUmaStore(
            _create(
                abi.encodePacked(
                    vm.getCode("Store.sol:Store"),
                    abi.encode(UmaFixedPointUnsigned(0), UmaFixedPointUnsigned(0), address(0))
                )
            )
        );
        address slashing = _create(
            abi.encodePacked(
                vm.getCode("FixedSlashSlashingLibrary.sol:FixedSlashSlashingLibrary"), abi.encode(0.0016 ether, 0)
            )
        );

        // Mint exactly the initial 100/100/100 stake; no free voting tokens remain with the deployer.
        uma.votingToken.addMinter(deployer);
        uma.votingToken.mint(deployer, UmaGovernance.INITIAL_VOTING_SUPPLY);
        uma.voting = IUmaVotingV2(
            _create(
                abi.encodePacked(
                    vm.getCode("VotingV2.sol:VotingV2"),
                    abi.encode(
                        uint128(1e15),
                        uint64(60),
                        PHASE_LENGTH,
                        uint32(2),
                        uint32(1000),
                        UmaGovernance.GAT,
                        UmaGovernance.SPAT,
                        address(uma.votingToken),
                        address(uma.finder),
                        slashing,
                        address(0)
                    )
                )
            )
        );
        uma.oo = IOptimisticOracleV2(
            _create(
                abi.encodePacked(
                    vm.getCode("OptimisticOracleV2.sol:OptimisticOracleV2"),
                    abi.encode(OO_LIVENESS, address(uma.finder), address(0))
                )
            )
        );
        _configureUma(uma, registry, identifiers, collaterals, store, deployer, collateralToken, umaAdmin);
    }

    function _configureUma(
        UmaDeployment memory uma,
        IUmaRegistry registry,
        IUmaIdentifierWhitelist identifiers,
        IUmaCollateralWhitelist collaterals,
        IUmaStore store,
        address deployer,
        address collateralToken,
        address umaAdmin
    ) private {
        uma.finder.changeImplementationAddress("Oracle", address(uma.voting));
        uma.finder.changeImplementationAddress("Registry", address(registry));
        uma.finder.changeImplementationAddress("Store", address(store));
        uma.finder.changeImplementationAddress("IdentifierWhitelist", address(identifiers));
        uma.finder.changeImplementationAddress("CollateralWhitelist", address(collaterals));
        uma.finder.changeImplementationAddress("OptimisticOracleV2", address(uma.oo));
        registry.addMember(1, deployer);
        registry.registerContract(new address[](0), address(uma.oo));
        uma.votingToken.addMinter(address(uma.voting));
        identifiers.addSupportedIdentifier("YES_OR_NO_QUERY");
        collaterals.addToWhitelist(collateralToken);
        store.setFinalFee(collateralToken, UmaFixedPointUnsigned(FINAL_FEE));

        // No local GovernorV2 is deployed; umaAdmin is the explicit local stand-in for that production governance
        // role. See UmaGovernance for the ordering requirements of the MultiRole handoff.
        UmaGovernance.transferControl(
            uma.finder, registry, uma.votingToken, identifiers, collaterals, store, uma.voting, deployer, umaAdmin
        );
    }

    function _create(bytes memory code) private returns (address deployed) {
        assembly ("memory-safe") {
            deployed := create(0, add(code, 0x20), mload(code))
        }
        if (deployed == address(0)) revert UpstreamDeploymentFailed();
    }
}
