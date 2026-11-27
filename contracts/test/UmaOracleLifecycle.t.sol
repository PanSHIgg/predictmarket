// SPDX-License-Identifier: AGPL-3.0-only
pragma solidity 0.8.16;

import "uma-protocol/optimistic-oracle-v2/implementation/OptimisticOracleV2.sol";
import "uma-protocol/data-verification-mechanism/implementation/VotingV2.sol";
import "uma-protocol/data-verification-mechanism/implementation/Finder.sol";
import "uma-protocol/data-verification-mechanism/implementation/Store.sol";
import "uma-protocol/data-verification-mechanism/implementation/VotingToken.sol";
import "uma-protocol/data-verification-mechanism/implementation/IdentifierWhitelist.sol";
import "uma-protocol/data-verification-mechanism/implementation/FixedSlashSlashingLibrary.sol";
import "uma-protocol/data-verification-mechanism/implementation/Registry.sol";
import "uma-protocol/common/implementation/AddressWhitelist.sol";
import "uma-protocol/common/implementation/ExpandedERC20.sol";

interface Vm {
    function warp(uint256) external;
    function prank(address) external;
    function startPrank(address) external;
    function stopPrank() external;
}

contract UmaOracleLifecycleTest {
    Vm constant vm = Vm(0x7109709ECfa91a80626fF3989D68f67F5b1DD12D);
    uint64 constant PHASE_LENGTH = 100;

    Finder finder;
    Registry registry;
    VotingToken votingToken;
    IdentifierWhitelist identifierWhitelist;
    AddressWhitelist collateralWhitelist;
    Store store;
    FixedSlashSlashingLibrary slashingLibrary;
    VotingV2 voting;
    OptimisticOracleV2 oo;
    ExpandedERC20 collateral;

    address proposer = address(0x1001);
    address disputer = address(0x1002);
    address secondVoter = address(0x1004);
    address nonVoter = address(0x1003);
    bytes32 identifier = bytes32(uint256(1));
    bytes ancillaryData = bytes("market-1");
    bytes stampedAncillaryData;
    uint256 requestTime;
    uint32 targetRound;
    int256 proposedPrice = 10 ether;
    int256 resolvedPrice = 1 ether;
    int256 salt = 12345;

    function deploySystem() internal {
        finder = new Finder();
        registry = new Registry();
        votingToken = new VotingToken();
        identifierWhitelist = new IdentifierWhitelist();
        collateralWhitelist = new AddressWhitelist();
        store = new Store(FixedPoint.Unsigned(0), FixedPoint.Unsigned(0), address(0));
        slashingLibrary = new FixedSlashSlashingLibrary(0.0016 ether, 0);
    }

    function deployVoting() internal {
        votingToken.addMinter(address(this));
        votingToken.mint(address(this), 300 ether);
        voting = new VotingV2(
            1e15,
            60,
            PHASE_LENGTH,
            2,
            1000,
            uint128(150 ether),
            uint64(0.5 ether),
            address(votingToken),
            address(finder),
            address(slashingLibrary),
            address(0)
        );
    }

    function configureSystem() internal {
        oo = new OptimisticOracleV2(50, address(finder), address(0));
        finder.changeImplementationAddress("Oracle", address(voting));
        finder.changeImplementationAddress("Registry", address(registry));
        finder.changeImplementationAddress("Store", address(store));
        finder.changeImplementationAddress("IdentifierWhitelist", address(identifierWhitelist));
        finder.changeImplementationAddress("CollateralWhitelist", address(collateralWhitelist));
        finder.changeImplementationAddress("OptimisticOracleV2", address(oo));
        registry.addMember(1, address(this)); // Registry.Roles.ContractCreator
        registry.registerContract(new address[](0), address(oo));
        votingToken.addMinter(address(voting));
        votingToken.approve(address(voting), type(uint256).max);
        voting.stakeTo(address(this), uint128(100 ether));
        voting.stakeTo(secondVoter, uint128(100 ether));
        voting.stakeTo(nonVoter, uint128(100 ether));
        votingToken.approve(address(voting), 0);
    }

    function deployCollateral() internal {
        collateral = new ExpandedERC20("Collateral", "COL", 18);
        collateral.addMinter(address(this));
        collateral.mint(proposer, 10 ether);
        collateral.mint(disputer, 10 ether);
    }

    function makeRequest() internal {
        identifierWhitelist.addSupportedIdentifier(identifier);
        collateralWhitelist.addToWhitelist(address(collateral));
        store.setFinalFee(address(collateral), FixedPoint.Unsigned(1 ether));
        requestTime = block.timestamp;
        uint256 totalBond = oo.requestPrice(identifier, requestTime, ancillaryData, IERC20(address(collateral)), 0);
        require(totalBond == 2 ether, "unexpected initial total bond");
    }

    function proposeAndDispute() internal {
        vm.startPrank(proposer);
        collateral.approve(address(oo), type(uint256).max);
        uint256 proposerBond = oo.proposePrice(address(this), identifier, requestTime, ancillaryData, proposedPrice);
        vm.stopPrank();
        require(proposerBond == 2 ether, "unexpected proposer bond");

        vm.startPrank(disputer);
        collateral.approve(address(oo), type(uint256).max);
        uint256 disputerBond = oo.disputePrice(address(this), identifier, requestTime, ancillaryData);
        vm.stopPrank();
        require(disputerBond == 2 ether, "unexpected disputer bond");
    }

    function commitAndReveal() internal {
        stampedAncillaryData = oo.stampAncillaryData(ancillaryData, address(this));
        targetRound = voting.getCurrentRoundId() + 1;
        uint256 roundLength = uint256(PHASE_LENGTH) * 2;
        vm.warp(uint256(targetRound) * roundLength + 1);
        require(voting.getCurrentRoundId() == targetRound, "not target round");
        require(uint256(voting.getVotePhase()) == uint256(VotingV2Interface.Phase.Commit), "not commit phase");
        voting.commitVote(identifier, requestTime, stampedAncillaryData, hashVote(address(this)));
        vm.prank(secondVoter);
        voting.commitVote(identifier, requestTime, stampedAncillaryData, hashVote(secondVoter));
        vm.warp(uint256(targetRound) * roundLength + uint256(PHASE_LENGTH) + 1);
        require(uint256(voting.getVotePhase()) == uint256(VotingV2Interface.Phase.Reveal), "not reveal phase");
        voting.revealVote(identifier, requestTime, resolvedPrice, stampedAncillaryData, salt);
        vm.prank(secondVoter);
        voting.revealVote(identifier, requestTime, resolvedPrice, stampedAncillaryData, salt);
        vm.warp((uint256(targetRound) + 1) * roundLength + 1);
        voting.processResolvablePriceRequests();
    }

    function hashVote(address voter) internal view returns (bytes32) {
        return keccak256(
            abi.encodePacked(
                resolvedPrice, salt, voter, requestTime, stampedAncillaryData, uint256(targetRound), identifier
            )
        );
    }

    function settleAndVerify() internal {
        uint256 disputerBefore = collateral.balanceOf(disputer);
        uint256 payout = oo.settle(address(this), identifier, requestTime, ancillaryData);
        int256 settledPrice = oo.settleAndGetPrice(identifier, requestTime, ancillaryData);
        require(settledPrice == resolvedPrice, "unexpected resolved price");
        require(payout == 2.5 ether, "unexpected winner payout");
        require(collateral.balanceOf(disputer) == disputerBefore + payout, "payout not received");
        require(collateral.balanceOf(address(store)) == 1.5 ether, "store fee mismatch");
        require(collateral.balanceOf(address(oo)) == 0, "OO retained collateral");
        uint256 supplyBeforeRewards = votingToken.totalSupply();
        uint128 mintedRewards = voting.withdrawRewards();
        require(mintedRewards > 0, "no staking rewards minted");
        require(votingToken.totalSupply() == supplyBeforeRewards + mintedRewards, "reward supply mismatch");
        require(voting.getVoterStakePostUpdate(nonVoter) == 99.84 ether, "no-voter slash mismatch");
        require(voting.getVoterStakePostUpdate(address(this)) == 100.08 ether, "correct-voter redistribution mismatch");
        require(voting.getVoterStakePostUpdate(secondVoter) == 100.08 ether, "second-voter redistribution mismatch");
    }

    function testFullDisputeVotingSettlement() public {
        deploySystem();
        deployVoting();
        configureSystem();
        deployCollateral();
        makeRequest();
        proposeAndDispute();
        commitAndReveal();
        settleAndVerify();
    }
}
