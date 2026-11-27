// SPDX-License-Identifier: MIT
pragma solidity 0.8.34;

import {Script} from "forge-std/Script.sol";
import {BinaryMarketRegistry} from "../src/BinaryMarketRegistry.sol";
import {DemoExchange} from "../src/DemoExchange.sol";
import {FixedEventRegistry} from "../src/FixedEventRegistry.sol";
import {MockUSD} from "../src/MockUSD.sol";
import {SmartAccountFactory} from "../src/SmartAccountFactory.sol";
import {IConditionalTokens} from "../src/ctf/IConditionalTokens.sol";
import {INegRiskAdapter} from "../src/interfaces/INegRiskAdapter.sol";
import {INegRiskOperator} from "../src/interfaces/INegRiskOperator.sol";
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

/// @notice Full local-stack deployment. `umaAdmin` is the local stand-in for the production UMA governance /
/// Polymarket operational multisig boundary: it receives every durable oracle/emergency privilege, while the
/// deployment EOA retains none. MockUSD's market-admin minter is test collateral infrastructure only.
contract DeployDemo is Script {
    error LocalChainOnly();
    error InvalidConfiguration();
    error UpstreamDeploymentFailed();

    // Local integration parameters. MockUSD has six decimals: each market creation pays 1.0 reward,
    // proposers/disputes post 5.0 plus the 0.5 DVM final fee. VotingToken amounts use 18 decimals.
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

    struct CoreDeployment {
        IConditionalTokens ctf;
        MockUSD usd;
        INegRiskAdapter negRisk;
        UmaDeployment uma;
    }

    struct OracleDeployment {
        INegRiskOperator operator_;
        IUmaCtfAdapter binaryUma;
        IUmaCtfAdapter negRiskUma;
        BinaryMarketRegistry binary;
        FixedEventRegistry fixedEvent;
    }

    function run(
        address deployer,
        address marketAdmin,
        address umaAdmin,
        address operator,
        address adapterVault,
        address voterOne,
        address voterTwo,
        address voterThree
    ) external returns (address wrappedCollateral) {
        if (block.chainid != 31337) revert LocalChainOnly();
        if (
            deployer == address(0) || marketAdmin == address(0) || umaAdmin == address(0) || operator == address(0)
                || adapterVault == address(0) || voterOne == address(0) || voterTwo == address(0)
                || voterThree == address(0) || umaAdmin == deployer || voterOne == voterTwo || voterOne == voterThree
                || voterTwo == voterThree || voterOne == deployer || voterTwo == deployer || voterThree == deployer
        ) revert InvalidConfiguration();

        vm.startBroadcast(deployer);
        CoreDeployment memory core = _deployCore(deployer, marketAdmin, adapterVault, umaAdmin);
        OracleDeployment memory oracle = _deployOracleStack(core, deployer, marketAdmin, umaAdmin);
        _stakeVoters(core.uma, voterOne, voterTwo, voterThree);
        _deployExchanges(oracle, marketAdmin, operator);
        wrappedCollateral = core.negRisk.wcol();
        vm.stopBroadcast();
    }

    function _deployCore(address deployer, address marketAdmin, address adapterVault, address umaAdmin)
        private
        returns (CoreDeployment memory core)
    {
        core.ctf = IConditionalTokens(_create(vm.getCode("ConditionalTokens.sol:ConditionalTokens")));
        core.usd = new MockUSD(marketAdmin);
        core.negRisk = INegRiskAdapter(
            _create(
                abi.encodePacked(
                    vm.getCode("NegRiskAdapter.sol:NegRiskAdapter"),
                    abi.encode(address(core.ctf), address(core.usd), adapterVault)
                )
            )
        );
        core.negRisk.renounceAdmin();
        core.uma = _deployUma(deployer, address(core.usd), umaAdmin);
    }

    function _deployOracleStack(CoreDeployment memory core, address deployer, address marketAdmin, address umaAdmin)
        private
        returns (OracleDeployment memory oracle)
    {
        bytes memory operatorCode = vm.getCode("NegRiskOperator.sol:NegRiskOperator");
        bytes memory umaAdapterCode = vm.getCode("UmaCtfAdapter.sol:UmaCtfAdapter");
        oracle.operator_ = INegRiskOperator(_create(abi.encodePacked(operatorCode, abi.encode(address(core.negRisk)))));
        oracle.binaryUma = IUmaCtfAdapter(
            _create(abi.encodePacked(umaAdapterCode, abi.encode(address(core.ctf), address(core.uma.finder))))
        );
        oracle.negRiskUma = IUmaCtfAdapter(
            _create(abi.encodePacked(umaAdapterCode, abi.encode(address(oracle.operator_), address(core.uma.finder))))
        );
        oracle.operator_.setOracle(address(oracle.negRiskUma));

        oracle.binary = new BinaryMarketRegistry(
            core.ctf, address(core.usd), oracle.binaryUma, marketAdmin, REWARD, PROPOSAL_BOND, OO_LIVENESS
        );
        oracle.fixedEvent = new FixedEventRegistry(
            core.negRisk, oracle.operator_, oracle.negRiskUma, marketAdmin, REWARD, PROPOSAL_BOND, OO_LIVENESS
        );

        // The registry must remain an operator admin so createEvent can atomically prepare markets/questions.
        // Durable emergency/pause administration belongs exclusively to the local governance stand-in. Because the
        // deployer and umaAdmin are required to differ, this unconditional handoff leaves no deployer admin behind.
        oracle.operator_.addAdmin(address(oracle.fixedEvent));
        oracle.operator_.addAdmin(umaAdmin);
        oracle.operator_.renounceAdmin();
        oracle.binaryUma.addAdmin(umaAdmin);
        oracle.binaryUma.renounceAdmin();
        oracle.negRiskUma.addAdmin(umaAdmin);
        oracle.negRiskUma.renounceAdmin();
    }

    function _stakeVoters(UmaDeployment memory uma, address voterOne, address voterTwo, address voterThree) private {
        uma.votingToken.approve(address(uma.voting), type(uint256).max);
        uma.voting.stakeTo(voterOne, UmaGovernance.VOTER_STAKE);
        uma.voting.stakeTo(voterTwo, UmaGovernance.VOTER_STAKE);
        uma.voting.stakeTo(voterThree, UmaGovernance.VOTER_STAKE);
        uma.votingToken.approve(address(uma.voting), 0);
    }

    function _deployExchanges(OracleDeployment memory oracle, address marketAdmin, address operator) private {
        SmartAccountFactory factory = new SmartAccountFactory();
        DemoExchange binaryExchange = new DemoExchange(oracle.binary, marketAdmin, operator, factory);
        DemoExchange negRiskExchange = new DemoExchange(oracle.fixedEvent, marketAdmin, operator, factory);
        factory.configureExchanges(binaryExchange, negRiskExchange);
    }

    function _deployUma(address deployer, address collateral, address umaAdmin)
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

        // Mint exactly the initial stake. After stakeTo distributes 100/100/100, the deployer has no free voting
        // tokens that could later be staked to reconstruct a dictatorship.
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

        _configureUma(uma, registry, identifiers, collaterals, store, deployer, collateral, umaAdmin);
    }

    function _configureUma(
        UmaDeployment memory uma,
        IUmaRegistry registry,
        IUmaIdentifierWhitelist identifiers,
        IUmaCollateralWhitelist collaterals,
        IUmaStore store,
        address deployer,
        address collateral,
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
        collaterals.addToWhitelist(collateral);
        store.setFinalFee(collateral, UmaFixedPointUnsigned(FINAL_FEE));

        // In production the VotingV2 owner would be GovernorV2. This local deployment does not deploy GovernorV2,
        // so umaAdmin deliberately stands in for that governance account rather than leaving upgrade/quorum keys
        // with the deployment EOA.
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
