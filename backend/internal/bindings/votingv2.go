// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package bindings

import (
	"context"
	"errors"
	"math/big"
	"strings"
	"time"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/event"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = errors.New
	_ = big.NewInt
	_ = strings.NewReader
	_ = ethereum.NotFound
	_ = bind.Bind
	_ = common.Big1
	_ = types.BloomLookup
	_ = event.NewSubscription
	_ = abi.ConvertType
	_ = time.Tick
	_ = context.Background
)

// MinimumVotingAncillaryInterfacePendingRequestAncillary is an auto generated low-level Go binding around an user-defined struct.
type MinimumVotingAncillaryInterfacePendingRequestAncillary struct {
	Identifier    [32]byte
	Time          *big.Int
	AncillaryData []byte
}

// VotingV2InterfacePendingRequestAncillary is an auto generated low-level Go binding around an user-defined struct.
type VotingV2InterfacePendingRequestAncillary struct {
	Identifier    [32]byte
	Time          *big.Int
	AncillaryData []byte
}

// VotingV2InterfacePendingRequestAncillaryAugmented is an auto generated low-level Go binding around an user-defined struct.
type VotingV2InterfacePendingRequestAncillaryAugmented struct {
	LastVotingRound uint32
	IsGovernance    bool
	Time            uint64
	RollCount       uint32
	Identifier      [32]byte
	AncillaryData   []byte
}

// VotingV2RequestState is an auto generated low-level Go binding around an user-defined struct.
type VotingV2RequestState struct {
	Status          uint8
	LastVotingRound uint32
}

// VotingV2SlashingTracker is an auto generated low-level Go binding around an user-defined struct.
type VotingV2SlashingTracker struct {
	WrongVoteSlashPerToken *big.Int
	NoVoteSlashPerToken    *big.Int
	TotalSlashed           *big.Int
	TotalCorrectVotes      *big.Int
	LastVotingRound        uint32
}

// VotingV2MetaData contains all meta data concerning the VotingV2 contract.
var VotingV2MetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[{\"name\":\"_emissionRate\",\"type\":\"uint128\",\"internalType\":\"uint128\"},{\"name\":\"_unstakeCoolDown\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"_phaseLength\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"_maxRolls\",\"type\":\"uint32\",\"internalType\":\"uint32\"},{\"name\":\"_maxRequestsPerRound\",\"type\":\"uint32\",\"internalType\":\"uint32\"},{\"name\":\"_gat\",\"type\":\"uint128\",\"internalType\":\"uint128\"},{\"name\":\"_spat\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"_votingToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_finder\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_slashingLibrary\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_previousVotingContract\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"ANCILLARY_BYTES_LIMIT\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"UINT64_MAX\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"commitAndEmitEncryptedVote\",\"inputs\":[{\"name\":\"identifier\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"time\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"ancillaryData\",\"type\":\"bytes\",\"internalType\":\"bytes\"},{\"name\":\"hash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"encryptedVote\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"commitVote\",\"inputs\":[{\"name\":\"identifier\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"time\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"ancillaryData\",\"type\":\"bytes\",\"internalType\":\"bytes\"},{\"name\":\"hash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"cumulativeStake\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint128\",\"internalType\":\"uint128\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"currentActiveRequests\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"delegateToStaker\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"emissionRate\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint128\",\"internalType\":\"uint128\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"executeUnstake\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"finder\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractFinderInterface\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"gat\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint128\",\"internalType\":\"uint128\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getCurrentRoundId\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint32\",\"internalType\":\"uint32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getCurrentTime\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getNumberOfPriceRequests\",\"inputs\":[],\"outputs\":[{\"name\":\"numberPendingPriceRequests\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"numberResolvedPriceRequests\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getNumberOfPriceRequestsPostUpdate\",\"inputs\":[],\"outputs\":[{\"name\":\"numberPendingPriceRequests\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"numberResolvedPriceRequests\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"getPendingRequests\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"tuple[]\",\"internalType\":\"structVotingV2Interface.PendingRequestAncillaryAugmented[]\",\"components\":[{\"name\":\"lastVotingRound\",\"type\":\"uint32\",\"internalType\":\"uint32\"},{\"name\":\"isGovernance\",\"type\":\"bool\",\"internalType\":\"bool\"},{\"name\":\"time\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"rollCount\",\"type\":\"uint32\",\"internalType\":\"uint32\"},{\"name\":\"identifier\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"ancillaryData\",\"type\":\"bytes\",\"internalType\":\"bytes\"}]}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getPrice\",\"inputs\":[{\"name\":\"identifier\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"time\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"ancillaryData\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[{\"name\":\"\",\"type\":\"int256\",\"internalType\":\"int256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getPrice\",\"inputs\":[{\"name\":\"identifier\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"time\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"int256\",\"internalType\":\"int256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getPriceRequestStatuses\",\"inputs\":[{\"name\":\"requests\",\"type\":\"tuple[]\",\"internalType\":\"structVotingV2Interface.PendingRequestAncillary[]\",\"components\":[{\"name\":\"identifier\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"time\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"ancillaryData\",\"type\":\"bytes\",\"internalType\":\"bytes\"}]}],\"outputs\":[{\"name\":\"\",\"type\":\"tuple[]\",\"internalType\":\"structVotingV2.RequestState[]\",\"components\":[{\"name\":\"status\",\"type\":\"uint8\",\"internalType\":\"enumVotingV2.RequestStatus\"},{\"name\":\"lastVotingRound\",\"type\":\"uint32\",\"internalType\":\"uint32\"}]}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getRoundEndTime\",\"inputs\":[{\"name\":\"roundId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getRoundIdToVoteOnRequest\",\"inputs\":[{\"name\":\"targetRoundId\",\"type\":\"uint32\",\"internalType\":\"uint32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint32\",\"internalType\":\"uint32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getVotePhase\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint8\",\"internalType\":\"enumVotingV2Interface.Phase\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getVoterFromDelegate\",\"inputs\":[{\"name\":\"caller\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getVoterParticipation\",\"inputs\":[{\"name\":\"requestIndex\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"lastVotingRound\",\"type\":\"uint32\",\"internalType\":\"uint32\"},{\"name\":\"voter\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint8\",\"internalType\":\"enumVotingV2.VoteParticipation\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getVoterPendingStake\",\"inputs\":[{\"name\":\"voter\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"roundId\",\"type\":\"uint32\",\"internalType\":\"uint32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint128\",\"internalType\":\"uint128\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getVoterStakePostUpdate\",\"inputs\":[{\"name\":\"voter\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint128\",\"internalType\":\"uint128\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"hasPrice\",\"inputs\":[{\"name\":\"identifier\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"time\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"hasPrice\",\"inputs\":[{\"name\":\"identifier\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"time\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"ancillaryData\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"lastRoundIdProcessed\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint32\",\"internalType\":\"uint32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"lastUpdateTime\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"maxRequestsPerRound\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint32\",\"internalType\":\"uint32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"maxRolls\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint32\",\"internalType\":\"uint32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"migratedAddress\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"multicall\",\"inputs\":[{\"name\":\"data\",\"type\":\"bytes[]\",\"internalType\":\"bytes[]\"}],\"outputs\":[{\"name\":\"results\",\"type\":\"bytes[]\",\"internalType\":\"bytes[]\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"nextPendingIndexToProcess\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"outstandingRewards\",\"inputs\":[{\"name\":\"voter\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"owner\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"pendingPriceRequestsIds\",\"inputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"previousVotingContract\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractOracleAncillaryInterface\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"priceRequests\",\"inputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"lastVotingRound\",\"type\":\"uint32\",\"internalType\":\"uint32\"},{\"name\":\"isGovernance\",\"type\":\"bool\",\"internalType\":\"bool\"},{\"name\":\"time\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"rollCount\",\"type\":\"uint32\",\"internalType\":\"uint32\"},{\"name\":\"identifier\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"ancillaryData\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"processResolvablePriceRequests\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"processResolvablePriceRequestsRange\",\"inputs\":[{\"name\":\"maxTraversals\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"renounceOwnership\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"requestGovernanceAction\",\"inputs\":[{\"name\":\"identifier\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"time\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"ancillaryData\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"requestPrice\",\"inputs\":[{\"name\":\"identifier\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"time\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"ancillaryData\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"requestPrice\",\"inputs\":[{\"name\":\"identifier\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"time\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"requestSlashingTrackers\",\"inputs\":[{\"name\":\"requestIndex\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"tuple\",\"internalType\":\"structVotingV2.SlashingTracker\",\"components\":[{\"name\":\"wrongVoteSlashPerToken\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"noVoteSlashPerToken\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"totalSlashed\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"totalCorrectVotes\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"lastVotingRound\",\"type\":\"uint32\",\"internalType\":\"uint32\"}]}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"requestUnstake\",\"inputs\":[{\"name\":\"amount\",\"type\":\"uint128\",\"internalType\":\"uint128\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"resolvedPriceRequestIds\",\"inputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"retrieveRewardsOnMigratedVotingContract\",\"inputs\":[{\"name\":\"voter\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"roundId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"toRetrieve\",\"type\":\"tuple[]\",\"internalType\":\"structMinimumVotingAncillaryInterface.PendingRequestAncillary[]\",\"components\":[{\"name\":\"identifier\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"time\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"ancillaryData\",\"type\":\"bytes\",\"internalType\":\"bytes\"}]}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"revealVote\",\"inputs\":[{\"name\":\"identifier\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"time\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"price\",\"type\":\"int256\",\"internalType\":\"int256\"},{\"name\":\"ancillaryData\",\"type\":\"bytes\",\"internalType\":\"bytes\"},{\"name\":\"salt\",\"type\":\"int256\",\"internalType\":\"int256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"rewardPerToken\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"rewardPerTokenStored\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint128\",\"internalType\":\"uint128\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"rounds\",\"inputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"slashingLibrary\",\"type\":\"address\",\"internalType\":\"contractSlashingLibraryInterface\"},{\"name\":\"minParticipationRequirement\",\"type\":\"uint128\",\"internalType\":\"uint128\"},{\"name\":\"minAgreementRequirement\",\"type\":\"uint128\",\"internalType\":\"uint128\"},{\"name\":\"cumulativeStakeAtRound\",\"type\":\"uint128\",\"internalType\":\"uint128\"},{\"name\":\"numberOfRequestsToVote\",\"type\":\"uint32\",\"internalType\":\"uint32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"setDelegate\",\"inputs\":[{\"name\":\"delegate\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setDelegator\",\"inputs\":[{\"name\":\"delegator\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setEmissionRate\",\"inputs\":[{\"name\":\"newEmissionRate\",\"type\":\"uint128\",\"internalType\":\"uint128\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setGatAndSpat\",\"inputs\":[{\"name\":\"newGat\",\"type\":\"uint128\",\"internalType\":\"uint128\"},{\"name\":\"newSpat\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setMaxRequestPerRound\",\"inputs\":[{\"name\":\"newMaxRequestsPerRound\",\"type\":\"uint32\",\"internalType\":\"uint32\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setMaxRolls\",\"inputs\":[{\"name\":\"newMaxRolls\",\"type\":\"uint32\",\"internalType\":\"uint32\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setMigrated\",\"inputs\":[{\"name\":\"newVotingAddress\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setSlashingLibrary\",\"inputs\":[{\"name\":\"_newSlashingLibrary\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setUnstakeCoolDown\",\"inputs\":[{\"name\":\"newUnstakeCoolDown\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"slashingLibrary\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractSlashingLibraryInterface\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"spat\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"stake\",\"inputs\":[{\"name\":\"amount\",\"type\":\"uint128\",\"internalType\":\"uint128\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"stakeTo\",\"inputs\":[{\"name\":\"recipient\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint128\",\"internalType\":\"uint128\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"transferOwnership\",\"inputs\":[{\"name\":\"newOwner\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"unstakeCoolDown\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"updateTrackers\",\"inputs\":[{\"name\":\"voter\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"updateTrackersRange\",\"inputs\":[{\"name\":\"voter\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"maxTraversals\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"voteTiming\",\"inputs\":[],\"outputs\":[{\"name\":\"phaseLength\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"voterStakes\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"stake\",\"type\":\"uint128\",\"internalType\":\"uint128\"},{\"name\":\"pendingUnstake\",\"type\":\"uint128\",\"internalType\":\"uint128\"},{\"name\":\"rewardsPaidPerToken\",\"type\":\"uint128\",\"internalType\":\"uint128\"},{\"name\":\"outstandingRewards\",\"type\":\"uint128\",\"internalType\":\"uint128\"},{\"name\":\"unappliedSlash\",\"type\":\"int128\",\"internalType\":\"int128\"},{\"name\":\"nextIndexToProcess\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"unstakeTime\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"delegate\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"votingToken\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractExpandedIERC20\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"withdrawAndRestake\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint128\",\"internalType\":\"uint128\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"withdrawRewards\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint128\",\"internalType\":\"uint128\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"event\",\"name\":\"DelegateSet\",\"inputs\":[{\"name\":\"delegator\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"delegate\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"DelegatorSet\",\"inputs\":[{\"name\":\"delegate\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"delegator\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"EncryptedVote\",\"inputs\":[{\"name\":\"caller\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"roundId\",\"type\":\"uint32\",\"indexed\":true,\"internalType\":\"uint32\"},{\"name\":\"identifier\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"time\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"ancillaryData\",\"type\":\"bytes\",\"indexed\":false,\"internalType\":\"bytes\"},{\"name\":\"encryptedVote\",\"type\":\"bytes\",\"indexed\":false,\"internalType\":\"bytes\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"ExecutedUnstake\",\"inputs\":[{\"name\":\"voter\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"tokensSent\",\"type\":\"uint128\",\"indexed\":false,\"internalType\":\"uint128\"},{\"name\":\"voterStake\",\"type\":\"uint128\",\"indexed\":false,\"internalType\":\"uint128\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"GatAndSpatChanged\",\"inputs\":[{\"name\":\"newGat\",\"type\":\"uint128\",\"indexed\":false,\"internalType\":\"uint128\"},{\"name\":\"newSpat\",\"type\":\"uint64\",\"indexed\":false,\"internalType\":\"uint64\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"MaxRequestsPerRoundChanged\",\"inputs\":[{\"name\":\"newMaxRequestsPerRound\",\"type\":\"uint32\",\"indexed\":false,\"internalType\":\"uint32\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"MaxRollsChanged\",\"inputs\":[{\"name\":\"newMaxRolls\",\"type\":\"uint32\",\"indexed\":false,\"internalType\":\"uint32\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OwnershipTransferred\",\"inputs\":[{\"name\":\"previousOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"newOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RequestAdded\",\"inputs\":[{\"name\":\"requester\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"roundId\",\"type\":\"uint32\",\"indexed\":true,\"internalType\":\"uint32\"},{\"name\":\"identifier\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"time\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"ancillaryData\",\"type\":\"bytes\",\"indexed\":false,\"internalType\":\"bytes\"},{\"name\":\"isGovernance\",\"type\":\"bool\",\"indexed\":false,\"internalType\":\"bool\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RequestDeleted\",\"inputs\":[{\"name\":\"identifier\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"time\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"ancillaryData\",\"type\":\"bytes\",\"indexed\":false,\"internalType\":\"bytes\"},{\"name\":\"rollCount\",\"type\":\"uint32\",\"indexed\":false,\"internalType\":\"uint32\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RequestResolved\",\"inputs\":[{\"name\":\"roundId\",\"type\":\"uint32\",\"indexed\":true,\"internalType\":\"uint32\"},{\"name\":\"resolvedPriceRequestIndex\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"identifier\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"time\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"ancillaryData\",\"type\":\"bytes\",\"indexed\":false,\"internalType\":\"bytes\"},{\"name\":\"price\",\"type\":\"int256\",\"indexed\":false,\"internalType\":\"int256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RequestRolled\",\"inputs\":[{\"name\":\"identifier\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"time\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"ancillaryData\",\"type\":\"bytes\",\"indexed\":false,\"internalType\":\"bytes\"},{\"name\":\"rollCount\",\"type\":\"uint32\",\"indexed\":false,\"internalType\":\"uint32\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RequestedUnstake\",\"inputs\":[{\"name\":\"voter\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint128\",\"indexed\":false,\"internalType\":\"uint128\"},{\"name\":\"unstakeTime\",\"type\":\"uint64\",\"indexed\":false,\"internalType\":\"uint64\"},{\"name\":\"voterStake\",\"type\":\"uint128\",\"indexed\":false,\"internalType\":\"uint128\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"SetNewEmissionRate\",\"inputs\":[{\"name\":\"newEmissionRate\",\"type\":\"uint128\",\"indexed\":false,\"internalType\":\"uint128\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"SetNewUnstakeCoolDown\",\"inputs\":[{\"name\":\"newUnstakeCoolDown\",\"type\":\"uint64\",\"indexed\":false,\"internalType\":\"uint64\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"SlashingLibraryChanged\",\"inputs\":[{\"name\":\"newAddress\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Staked\",\"inputs\":[{\"name\":\"voter\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"from\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint128\",\"indexed\":false,\"internalType\":\"uint128\"},{\"name\":\"voterStake\",\"type\":\"uint128\",\"indexed\":false,\"internalType\":\"uint128\"},{\"name\":\"voterPendingUnstake\",\"type\":\"uint128\",\"indexed\":false,\"internalType\":\"uint128\"},{\"name\":\"cumulativeStake\",\"type\":\"uint128\",\"indexed\":false,\"internalType\":\"uint128\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"UpdatedReward\",\"inputs\":[{\"name\":\"voter\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"newReward\",\"type\":\"uint128\",\"indexed\":false,\"internalType\":\"uint128\"},{\"name\":\"lastUpdateTime\",\"type\":\"uint64\",\"indexed\":false,\"internalType\":\"uint64\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"VoteCommitted\",\"inputs\":[{\"name\":\"voter\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"caller\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"roundId\",\"type\":\"uint32\",\"indexed\":false,\"internalType\":\"uint32\"},{\"name\":\"identifier\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"time\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"ancillaryData\",\"type\":\"bytes\",\"indexed\":false,\"internalType\":\"bytes\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"VoteRevealed\",\"inputs\":[{\"name\":\"voter\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"caller\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"roundId\",\"type\":\"uint32\",\"indexed\":false,\"internalType\":\"uint32\"},{\"name\":\"identifier\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"time\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"ancillaryData\",\"type\":\"bytes\",\"indexed\":false,\"internalType\":\"bytes\"},{\"name\":\"price\",\"type\":\"int256\",\"indexed\":false,\"internalType\":\"int256\"},{\"name\":\"numTokens\",\"type\":\"uint128\",\"indexed\":false,\"internalType\":\"uint128\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"VoterSlashApplied\",\"inputs\":[{\"name\":\"voter\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"slashedTokens\",\"type\":\"int128\",\"indexed\":false,\"internalType\":\"int128\"},{\"name\":\"postStake\",\"type\":\"uint128\",\"indexed\":false,\"internalType\":\"uint128\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"VoterSlashed\",\"inputs\":[{\"name\":\"voter\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"requestIndex\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"slashedTokens\",\"type\":\"int128\",\"indexed\":false,\"internalType\":\"int128\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"VotingContractMigrated\",\"inputs\":[{\"name\":\"newAddress\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"WithdrawnRewards\",\"inputs\":[{\"name\":\"voter\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"delegate\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"tokensWithdrawn\",\"type\":\"uint128\",\"indexed\":false,\"internalType\":\"uint128\"}],\"anonymous\":false}]",
}

// VotingV2ABI is the input ABI used to generate the binding from.
// Deprecated: Use VotingV2MetaData.ABI instead.
var VotingV2ABI = VotingV2MetaData.ABI

// VotingV2 is an auto generated Go binding around an Ethereum contract.
type VotingV2 struct {
	VotingV2Caller     // Read-only binding to the contract
	VotingV2Transactor // Write-only binding to the contract
	VotingV2Filterer   // Log filterer for contract events
}

// VotingV2Caller is an auto generated read-only Go binding around an Ethereum contract.
type VotingV2Caller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VotingV2Transactor is an auto generated write-only Go binding around an Ethereum contract.
type VotingV2Transactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VotingV2Filterer is an auto generated log filtering Go binding around an Ethereum contract events.
type VotingV2Filterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VotingV2Session is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type VotingV2Session struct {
	Contract     *VotingV2         // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// VotingV2CallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type VotingV2CallerSession struct {
	Contract *VotingV2Caller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts   // Call options to use throughout this session
}

// VotingV2TransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type VotingV2TransactorSession struct {
	Contract     *VotingV2Transactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts   // Transaction auth options to use throughout this session
}

// VotingV2Raw is an auto generated low-level Go binding around an Ethereum contract.
type VotingV2Raw struct {
	Contract *VotingV2 // Generic contract binding to access the raw methods on
}

// VotingV2CallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type VotingV2CallerRaw struct {
	Contract *VotingV2Caller // Generic read-only contract binding to access the raw methods on
}

// VotingV2TransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type VotingV2TransactorRaw struct {
	Contract *VotingV2Transactor // Generic write-only contract binding to access the raw methods on
}

// NewVotingV2 creates a new instance of VotingV2, bound to a specific deployed contract.
func NewVotingV2(address common.Address, backend bind.ContractBackend) (*VotingV2, error) {
	contract, err := bindVotingV2(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &VotingV2{VotingV2Caller: VotingV2Caller{contract: contract}, VotingV2Transactor: VotingV2Transactor{contract: contract}, VotingV2Filterer: VotingV2Filterer{contract: contract}}, nil
}

// NewVotingV2Caller creates a new read-only instance of VotingV2, bound to a specific deployed contract.
func NewVotingV2Caller(address common.Address, caller bind.ContractCaller) (*VotingV2Caller, error) {
	contract, err := bindVotingV2(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &VotingV2Caller{contract: contract}, nil
}

// NewVotingV2Transactor creates a new write-only instance of VotingV2, bound to a specific deployed contract.
func NewVotingV2Transactor(address common.Address, transactor bind.ContractTransactor) (*VotingV2Transactor, error) {
	contract, err := bindVotingV2(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &VotingV2Transactor{contract: contract}, nil
}

// NewVotingV2Filterer creates a new log filterer instance of VotingV2, bound to a specific deployed contract.
func NewVotingV2Filterer(address common.Address, filterer bind.ContractFilterer) (*VotingV2Filterer, error) {
	contract, err := bindVotingV2(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &VotingV2Filterer{contract: contract}, nil
}

// bindVotingV2 binds a generic wrapper to an already deployed contract.
func bindVotingV2(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := VotingV2MetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_VotingV2 *VotingV2Raw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _VotingV2.Contract.VotingV2Caller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_VotingV2 *VotingV2Raw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VotingV2.Contract.VotingV2Transactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_VotingV2 *VotingV2Raw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _VotingV2.Contract.VotingV2Transactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_VotingV2 *VotingV2CallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _VotingV2.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_VotingV2 *VotingV2TransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VotingV2.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_VotingV2 *VotingV2TransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _VotingV2.Contract.contract.Transact(opts, method, params...)
}

// ANCILLARYBYTESLIMIT is a free data retrieval call binding the contract method 0x7bda7981.
//
// Solidity: function ANCILLARY_BYTES_LIMIT() view returns(uint256)
func (_VotingV2 *VotingV2Caller) ANCILLARYBYTESLIMIT(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VotingV2.contract.Call(opts, &out, "ANCILLARY_BYTES_LIMIT")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ANCILLARYBYTESLIMIT is a free data retrieval call binding the contract method 0x7bda7981.
//
// Solidity: function ANCILLARY_BYTES_LIMIT() view returns(uint256)
func (_VotingV2 *VotingV2Session) ANCILLARYBYTESLIMIT() (*big.Int, error) {
	return _VotingV2.Contract.ANCILLARYBYTESLIMIT(&_VotingV2.CallOpts)
}

// ANCILLARYBYTESLIMIT is a free data retrieval call binding the contract method 0x7bda7981.
//
// Solidity: function ANCILLARY_BYTES_LIMIT() view returns(uint256)
func (_VotingV2 *VotingV2CallerSession) ANCILLARYBYTESLIMIT() (*big.Int, error) {
	return _VotingV2.Contract.ANCILLARYBYTESLIMIT(&_VotingV2.CallOpts)
}

// UINT64MAX is a free data retrieval call binding the contract method 0x5b7f254e.
//
// Solidity: function UINT64_MAX() view returns(uint64)
func (_VotingV2 *VotingV2Caller) UINT64MAX(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _VotingV2.contract.Call(opts, &out, "UINT64_MAX")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// UINT64MAX is a free data retrieval call binding the contract method 0x5b7f254e.
//
// Solidity: function UINT64_MAX() view returns(uint64)
func (_VotingV2 *VotingV2Session) UINT64MAX() (uint64, error) {
	return _VotingV2.Contract.UINT64MAX(&_VotingV2.CallOpts)
}

// UINT64MAX is a free data retrieval call binding the contract method 0x5b7f254e.
//
// Solidity: function UINT64_MAX() view returns(uint64)
func (_VotingV2 *VotingV2CallerSession) UINT64MAX() (uint64, error) {
	return _VotingV2.Contract.UINT64MAX(&_VotingV2.CallOpts)
}

// CumulativeStake is a free data retrieval call binding the contract method 0xdd487283.
//
// Solidity: function cumulativeStake() view returns(uint128)
func (_VotingV2 *VotingV2Caller) CumulativeStake(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VotingV2.contract.Call(opts, &out, "cumulativeStake")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// CumulativeStake is a free data retrieval call binding the contract method 0xdd487283.
//
// Solidity: function cumulativeStake() view returns(uint128)
func (_VotingV2 *VotingV2Session) CumulativeStake() (*big.Int, error) {
	return _VotingV2.Contract.CumulativeStake(&_VotingV2.CallOpts)
}

// CumulativeStake is a free data retrieval call binding the contract method 0xdd487283.
//
// Solidity: function cumulativeStake() view returns(uint128)
func (_VotingV2 *VotingV2CallerSession) CumulativeStake() (*big.Int, error) {
	return _VotingV2.Contract.CumulativeStake(&_VotingV2.CallOpts)
}

// CurrentActiveRequests is a free data retrieval call binding the contract method 0x0dc57567.
//
// Solidity: function currentActiveRequests() view returns(bool)
func (_VotingV2 *VotingV2Caller) CurrentActiveRequests(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _VotingV2.contract.Call(opts, &out, "currentActiveRequests")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// CurrentActiveRequests is a free data retrieval call binding the contract method 0x0dc57567.
//
// Solidity: function currentActiveRequests() view returns(bool)
func (_VotingV2 *VotingV2Session) CurrentActiveRequests() (bool, error) {
	return _VotingV2.Contract.CurrentActiveRequests(&_VotingV2.CallOpts)
}

// CurrentActiveRequests is a free data retrieval call binding the contract method 0x0dc57567.
//
// Solidity: function currentActiveRequests() view returns(bool)
func (_VotingV2 *VotingV2CallerSession) CurrentActiveRequests() (bool, error) {
	return _VotingV2.Contract.CurrentActiveRequests(&_VotingV2.CallOpts)
}

// DelegateToStaker is a free data retrieval call binding the contract method 0xa2654447.
//
// Solidity: function delegateToStaker(address ) view returns(address)
func (_VotingV2 *VotingV2Caller) DelegateToStaker(opts *bind.CallOpts, arg0 common.Address) (common.Address, error) {
	var out []interface{}
	err := _VotingV2.contract.Call(opts, &out, "delegateToStaker", arg0)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// DelegateToStaker is a free data retrieval call binding the contract method 0xa2654447.
//
// Solidity: function delegateToStaker(address ) view returns(address)
func (_VotingV2 *VotingV2Session) DelegateToStaker(arg0 common.Address) (common.Address, error) {
	return _VotingV2.Contract.DelegateToStaker(&_VotingV2.CallOpts, arg0)
}

// DelegateToStaker is a free data retrieval call binding the contract method 0xa2654447.
//
// Solidity: function delegateToStaker(address ) view returns(address)
func (_VotingV2 *VotingV2CallerSession) DelegateToStaker(arg0 common.Address) (common.Address, error) {
	return _VotingV2.Contract.DelegateToStaker(&_VotingV2.CallOpts, arg0)
}

// EmissionRate is a free data retrieval call binding the contract method 0x96afc450.
//
// Solidity: function emissionRate() view returns(uint128)
func (_VotingV2 *VotingV2Caller) EmissionRate(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VotingV2.contract.Call(opts, &out, "emissionRate")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// EmissionRate is a free data retrieval call binding the contract method 0x96afc450.
//
// Solidity: function emissionRate() view returns(uint128)
func (_VotingV2 *VotingV2Session) EmissionRate() (*big.Int, error) {
	return _VotingV2.Contract.EmissionRate(&_VotingV2.CallOpts)
}

// EmissionRate is a free data retrieval call binding the contract method 0x96afc450.
//
// Solidity: function emissionRate() view returns(uint128)
func (_VotingV2 *VotingV2CallerSession) EmissionRate() (*big.Int, error) {
	return _VotingV2.Contract.EmissionRate(&_VotingV2.CallOpts)
}

// Finder is a free data retrieval call binding the contract method 0xb9a3c84c.
//
// Solidity: function finder() view returns(address)
func (_VotingV2 *VotingV2Caller) Finder(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VotingV2.contract.Call(opts, &out, "finder")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Finder is a free data retrieval call binding the contract method 0xb9a3c84c.
//
// Solidity: function finder() view returns(address)
func (_VotingV2 *VotingV2Session) Finder() (common.Address, error) {
	return _VotingV2.Contract.Finder(&_VotingV2.CallOpts)
}

// Finder is a free data retrieval call binding the contract method 0xb9a3c84c.
//
// Solidity: function finder() view returns(address)
func (_VotingV2 *VotingV2CallerSession) Finder() (common.Address, error) {
	return _VotingV2.Contract.Finder(&_VotingV2.CallOpts)
}

// Gat is a free data retrieval call binding the contract method 0x57266def.
//
// Solidity: function gat() view returns(uint128)
func (_VotingV2 *VotingV2Caller) Gat(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VotingV2.contract.Call(opts, &out, "gat")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Gat is a free data retrieval call binding the contract method 0x57266def.
//
// Solidity: function gat() view returns(uint128)
func (_VotingV2 *VotingV2Session) Gat() (*big.Int, error) {
	return _VotingV2.Contract.Gat(&_VotingV2.CallOpts)
}

// Gat is a free data retrieval call binding the contract method 0x57266def.
//
// Solidity: function gat() view returns(uint128)
func (_VotingV2 *VotingV2CallerSession) Gat() (*big.Int, error) {
	return _VotingV2.Contract.Gat(&_VotingV2.CallOpts)
}

// GetCurrentRoundId is a free data retrieval call binding the contract method 0x5727e25d.
//
// Solidity: function getCurrentRoundId() view returns(uint32)
func (_VotingV2 *VotingV2Caller) GetCurrentRoundId(opts *bind.CallOpts) (uint32, error) {
	var out []interface{}
	err := _VotingV2.contract.Call(opts, &out, "getCurrentRoundId")

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// GetCurrentRoundId is a free data retrieval call binding the contract method 0x5727e25d.
//
// Solidity: function getCurrentRoundId() view returns(uint32)
func (_VotingV2 *VotingV2Session) GetCurrentRoundId() (uint32, error) {
	return _VotingV2.Contract.GetCurrentRoundId(&_VotingV2.CallOpts)
}

// GetCurrentRoundId is a free data retrieval call binding the contract method 0x5727e25d.
//
// Solidity: function getCurrentRoundId() view returns(uint32)
func (_VotingV2 *VotingV2CallerSession) GetCurrentRoundId() (uint32, error) {
	return _VotingV2.Contract.GetCurrentRoundId(&_VotingV2.CallOpts)
}

// GetCurrentTime is a free data retrieval call binding the contract method 0x29cb924d.
//
// Solidity: function getCurrentTime() view returns(uint256)
func (_VotingV2 *VotingV2Caller) GetCurrentTime(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VotingV2.contract.Call(opts, &out, "getCurrentTime")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetCurrentTime is a free data retrieval call binding the contract method 0x29cb924d.
//
// Solidity: function getCurrentTime() view returns(uint256)
func (_VotingV2 *VotingV2Session) GetCurrentTime() (*big.Int, error) {
	return _VotingV2.Contract.GetCurrentTime(&_VotingV2.CallOpts)
}

// GetCurrentTime is a free data retrieval call binding the contract method 0x29cb924d.
//
// Solidity: function getCurrentTime() view returns(uint256)
func (_VotingV2 *VotingV2CallerSession) GetCurrentTime() (*big.Int, error) {
	return _VotingV2.Contract.GetCurrentTime(&_VotingV2.CallOpts)
}

// GetNumberOfPriceRequests is a free data retrieval call binding the contract method 0xef994010.
//
// Solidity: function getNumberOfPriceRequests() view returns(uint256 numberPendingPriceRequests, uint256 numberResolvedPriceRequests)
func (_VotingV2 *VotingV2Caller) GetNumberOfPriceRequests(opts *bind.CallOpts) (struct {
	NumberPendingPriceRequests  *big.Int
	NumberResolvedPriceRequests *big.Int
}, error) {
	var out []interface{}
	err := _VotingV2.contract.Call(opts, &out, "getNumberOfPriceRequests")

	outstruct := new(struct {
		NumberPendingPriceRequests  *big.Int
		NumberResolvedPriceRequests *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.NumberPendingPriceRequests = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.NumberResolvedPriceRequests = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetNumberOfPriceRequests is a free data retrieval call binding the contract method 0xef994010.
//
// Solidity: function getNumberOfPriceRequests() view returns(uint256 numberPendingPriceRequests, uint256 numberResolvedPriceRequests)
func (_VotingV2 *VotingV2Session) GetNumberOfPriceRequests() (struct {
	NumberPendingPriceRequests  *big.Int
	NumberResolvedPriceRequests *big.Int
}, error) {
	return _VotingV2.Contract.GetNumberOfPriceRequests(&_VotingV2.CallOpts)
}

// GetNumberOfPriceRequests is a free data retrieval call binding the contract method 0xef994010.
//
// Solidity: function getNumberOfPriceRequests() view returns(uint256 numberPendingPriceRequests, uint256 numberResolvedPriceRequests)
func (_VotingV2 *VotingV2CallerSession) GetNumberOfPriceRequests() (struct {
	NumberPendingPriceRequests  *big.Int
	NumberResolvedPriceRequests *big.Int
}, error) {
	return _VotingV2.Contract.GetNumberOfPriceRequests(&_VotingV2.CallOpts)
}

// GetPendingRequests is a free data retrieval call binding the contract method 0x80a1f712.
//
// Solidity: function getPendingRequests() view returns((uint32,bool,uint64,uint32,bytes32,bytes)[])
func (_VotingV2 *VotingV2Caller) GetPendingRequests(opts *bind.CallOpts) ([]VotingV2InterfacePendingRequestAncillaryAugmented, error) {
	var out []interface{}
	err := _VotingV2.contract.Call(opts, &out, "getPendingRequests")

	if err != nil {
		return *new([]VotingV2InterfacePendingRequestAncillaryAugmented), err
	}

	out0 := *abi.ConvertType(out[0], new([]VotingV2InterfacePendingRequestAncillaryAugmented)).(*[]VotingV2InterfacePendingRequestAncillaryAugmented)

	return out0, err

}

// GetPendingRequests is a free data retrieval call binding the contract method 0x80a1f712.
//
// Solidity: function getPendingRequests() view returns((uint32,bool,uint64,uint32,bytes32,bytes)[])
func (_VotingV2 *VotingV2Session) GetPendingRequests() ([]VotingV2InterfacePendingRequestAncillaryAugmented, error) {
	return _VotingV2.Contract.GetPendingRequests(&_VotingV2.CallOpts)
}

// GetPendingRequests is a free data retrieval call binding the contract method 0x80a1f712.
//
// Solidity: function getPendingRequests() view returns((uint32,bool,uint64,uint32,bytes32,bytes)[])
func (_VotingV2 *VotingV2CallerSession) GetPendingRequests() ([]VotingV2InterfacePendingRequestAncillaryAugmented, error) {
	return _VotingV2.Contract.GetPendingRequests(&_VotingV2.CallOpts)
}

// GetPrice is a free data retrieval call binding the contract method 0x719c6d56.
//
// Solidity: function getPrice(bytes32 identifier, uint256 time, bytes ancillaryData) view returns(int256)
func (_VotingV2 *VotingV2Caller) GetPrice(opts *bind.CallOpts, identifier [32]byte, time *big.Int, ancillaryData []byte) (*big.Int, error) {
	var out []interface{}
	err := _VotingV2.contract.Call(opts, &out, "getPrice", identifier, time, ancillaryData)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetPrice is a free data retrieval call binding the contract method 0x719c6d56.
//
// Solidity: function getPrice(bytes32 identifier, uint256 time, bytes ancillaryData) view returns(int256)
func (_VotingV2 *VotingV2Session) GetPrice(identifier [32]byte, time *big.Int, ancillaryData []byte) (*big.Int, error) {
	return _VotingV2.Contract.GetPrice(&_VotingV2.CallOpts, identifier, time, ancillaryData)
}

// GetPrice is a free data retrieval call binding the contract method 0x719c6d56.
//
// Solidity: function getPrice(bytes32 identifier, uint256 time, bytes ancillaryData) view returns(int256)
func (_VotingV2 *VotingV2CallerSession) GetPrice(identifier [32]byte, time *big.Int, ancillaryData []byte) (*big.Int, error) {
	return _VotingV2.Contract.GetPrice(&_VotingV2.CallOpts, identifier, time, ancillaryData)
}

// GetPrice0 is a free data retrieval call binding the contract method 0xc9280f06.
//
// Solidity: function getPrice(bytes32 identifier, uint256 time) view returns(int256)
func (_VotingV2 *VotingV2Caller) GetPrice0(opts *bind.CallOpts, identifier [32]byte, time *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _VotingV2.contract.Call(opts, &out, "getPrice0", identifier, time)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetPrice0 is a free data retrieval call binding the contract method 0xc9280f06.
//
// Solidity: function getPrice(bytes32 identifier, uint256 time) view returns(int256)
func (_VotingV2 *VotingV2Session) GetPrice0(identifier [32]byte, time *big.Int) (*big.Int, error) {
	return _VotingV2.Contract.GetPrice0(&_VotingV2.CallOpts, identifier, time)
}

// GetPrice0 is a free data retrieval call binding the contract method 0xc9280f06.
//
// Solidity: function getPrice(bytes32 identifier, uint256 time) view returns(int256)
func (_VotingV2 *VotingV2CallerSession) GetPrice0(identifier [32]byte, time *big.Int) (*big.Int, error) {
	return _VotingV2.Contract.GetPrice0(&_VotingV2.CallOpts, identifier, time)
}

// GetPriceRequestStatuses is a free data retrieval call binding the contract method 0x498ec3c9.
//
// Solidity: function getPriceRequestStatuses((bytes32,uint256,bytes)[] requests) view returns((uint8,uint32)[])
func (_VotingV2 *VotingV2Caller) GetPriceRequestStatuses(opts *bind.CallOpts, requests []VotingV2InterfacePendingRequestAncillary) ([]VotingV2RequestState, error) {
	var out []interface{}
	err := _VotingV2.contract.Call(opts, &out, "getPriceRequestStatuses", requests)

	if err != nil {
		return *new([]VotingV2RequestState), err
	}

	out0 := *abi.ConvertType(out[0], new([]VotingV2RequestState)).(*[]VotingV2RequestState)

	return out0, err

}

// GetPriceRequestStatuses is a free data retrieval call binding the contract method 0x498ec3c9.
//
// Solidity: function getPriceRequestStatuses((bytes32,uint256,bytes)[] requests) view returns((uint8,uint32)[])
func (_VotingV2 *VotingV2Session) GetPriceRequestStatuses(requests []VotingV2InterfacePendingRequestAncillary) ([]VotingV2RequestState, error) {
	return _VotingV2.Contract.GetPriceRequestStatuses(&_VotingV2.CallOpts, requests)
}

// GetPriceRequestStatuses is a free data retrieval call binding the contract method 0x498ec3c9.
//
// Solidity: function getPriceRequestStatuses((bytes32,uint256,bytes)[] requests) view returns((uint8,uint32)[])
func (_VotingV2 *VotingV2CallerSession) GetPriceRequestStatuses(requests []VotingV2InterfacePendingRequestAncillary) ([]VotingV2RequestState, error) {
	return _VotingV2.Contract.GetPriceRequestStatuses(&_VotingV2.CallOpts, requests)
}

// GetRoundEndTime is a free data retrieval call binding the contract method 0x12b19a13.
//
// Solidity: function getRoundEndTime(uint256 roundId) view returns(uint256)
func (_VotingV2 *VotingV2Caller) GetRoundEndTime(opts *bind.CallOpts, roundId *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _VotingV2.contract.Call(opts, &out, "getRoundEndTime", roundId)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetRoundEndTime is a free data retrieval call binding the contract method 0x12b19a13.
//
// Solidity: function getRoundEndTime(uint256 roundId) view returns(uint256)
func (_VotingV2 *VotingV2Session) GetRoundEndTime(roundId *big.Int) (*big.Int, error) {
	return _VotingV2.Contract.GetRoundEndTime(&_VotingV2.CallOpts, roundId)
}

// GetRoundEndTime is a free data retrieval call binding the contract method 0x12b19a13.
//
// Solidity: function getRoundEndTime(uint256 roundId) view returns(uint256)
func (_VotingV2 *VotingV2CallerSession) GetRoundEndTime(roundId *big.Int) (*big.Int, error) {
	return _VotingV2.Contract.GetRoundEndTime(&_VotingV2.CallOpts, roundId)
}

// GetRoundIdToVoteOnRequest is a free data retrieval call binding the contract method 0xb4c0cbdd.
//
// Solidity: function getRoundIdToVoteOnRequest(uint32 targetRoundId) view returns(uint32)
func (_VotingV2 *VotingV2Caller) GetRoundIdToVoteOnRequest(opts *bind.CallOpts, targetRoundId uint32) (uint32, error) {
	var out []interface{}
	err := _VotingV2.contract.Call(opts, &out, "getRoundIdToVoteOnRequest", targetRoundId)

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// GetRoundIdToVoteOnRequest is a free data retrieval call binding the contract method 0xb4c0cbdd.
//
// Solidity: function getRoundIdToVoteOnRequest(uint32 targetRoundId) view returns(uint32)
func (_VotingV2 *VotingV2Session) GetRoundIdToVoteOnRequest(targetRoundId uint32) (uint32, error) {
	return _VotingV2.Contract.GetRoundIdToVoteOnRequest(&_VotingV2.CallOpts, targetRoundId)
}

// GetRoundIdToVoteOnRequest is a free data retrieval call binding the contract method 0xb4c0cbdd.
//
// Solidity: function getRoundIdToVoteOnRequest(uint32 targetRoundId) view returns(uint32)
func (_VotingV2 *VotingV2CallerSession) GetRoundIdToVoteOnRequest(targetRoundId uint32) (uint32, error) {
	return _VotingV2.Contract.GetRoundIdToVoteOnRequest(&_VotingV2.CallOpts, targetRoundId)
}

// GetVotePhase is a free data retrieval call binding the contract method 0x74dd278c.
//
// Solidity: function getVotePhase() view returns(uint8)
func (_VotingV2 *VotingV2Caller) GetVotePhase(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _VotingV2.contract.Call(opts, &out, "getVotePhase")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// GetVotePhase is a free data retrieval call binding the contract method 0x74dd278c.
//
// Solidity: function getVotePhase() view returns(uint8)
func (_VotingV2 *VotingV2Session) GetVotePhase() (uint8, error) {
	return _VotingV2.Contract.GetVotePhase(&_VotingV2.CallOpts)
}

// GetVotePhase is a free data retrieval call binding the contract method 0x74dd278c.
//
// Solidity: function getVotePhase() view returns(uint8)
func (_VotingV2 *VotingV2CallerSession) GetVotePhase() (uint8, error) {
	return _VotingV2.Contract.GetVotePhase(&_VotingV2.CallOpts)
}

// GetVoterFromDelegate is a free data retrieval call binding the contract method 0x3aa3ed1a.
//
// Solidity: function getVoterFromDelegate(address caller) view returns(address)
func (_VotingV2 *VotingV2Caller) GetVoterFromDelegate(opts *bind.CallOpts, caller common.Address) (common.Address, error) {
	var out []interface{}
	err := _VotingV2.contract.Call(opts, &out, "getVoterFromDelegate", caller)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetVoterFromDelegate is a free data retrieval call binding the contract method 0x3aa3ed1a.
//
// Solidity: function getVoterFromDelegate(address caller) view returns(address)
func (_VotingV2 *VotingV2Session) GetVoterFromDelegate(caller common.Address) (common.Address, error) {
	return _VotingV2.Contract.GetVoterFromDelegate(&_VotingV2.CallOpts, caller)
}

// GetVoterFromDelegate is a free data retrieval call binding the contract method 0x3aa3ed1a.
//
// Solidity: function getVoterFromDelegate(address caller) view returns(address)
func (_VotingV2 *VotingV2CallerSession) GetVoterFromDelegate(caller common.Address) (common.Address, error) {
	return _VotingV2.Contract.GetVoterFromDelegate(&_VotingV2.CallOpts, caller)
}

// GetVoterParticipation is a free data retrieval call binding the contract method 0xc0ba4b61.
//
// Solidity: function getVoterParticipation(uint256 requestIndex, uint32 lastVotingRound, address voter) view returns(uint8)
func (_VotingV2 *VotingV2Caller) GetVoterParticipation(opts *bind.CallOpts, requestIndex *big.Int, lastVotingRound uint32, voter common.Address) (uint8, error) {
	var out []interface{}
	err := _VotingV2.contract.Call(opts, &out, "getVoterParticipation", requestIndex, lastVotingRound, voter)

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// GetVoterParticipation is a free data retrieval call binding the contract method 0xc0ba4b61.
//
// Solidity: function getVoterParticipation(uint256 requestIndex, uint32 lastVotingRound, address voter) view returns(uint8)
func (_VotingV2 *VotingV2Session) GetVoterParticipation(requestIndex *big.Int, lastVotingRound uint32, voter common.Address) (uint8, error) {
	return _VotingV2.Contract.GetVoterParticipation(&_VotingV2.CallOpts, requestIndex, lastVotingRound, voter)
}

// GetVoterParticipation is a free data retrieval call binding the contract method 0xc0ba4b61.
//
// Solidity: function getVoterParticipation(uint256 requestIndex, uint32 lastVotingRound, address voter) view returns(uint8)
func (_VotingV2 *VotingV2CallerSession) GetVoterParticipation(requestIndex *big.Int, lastVotingRound uint32, voter common.Address) (uint8, error) {
	return _VotingV2.Contract.GetVoterParticipation(&_VotingV2.CallOpts, requestIndex, lastVotingRound, voter)
}

// GetVoterPendingStake is a free data retrieval call binding the contract method 0xc6b8ac4e.
//
// Solidity: function getVoterPendingStake(address voter, uint32 roundId) view returns(uint128)
func (_VotingV2 *VotingV2Caller) GetVoterPendingStake(opts *bind.CallOpts, voter common.Address, roundId uint32) (*big.Int, error) {
	var out []interface{}
	err := _VotingV2.contract.Call(opts, &out, "getVoterPendingStake", voter, roundId)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetVoterPendingStake is a free data retrieval call binding the contract method 0xc6b8ac4e.
//
// Solidity: function getVoterPendingStake(address voter, uint32 roundId) view returns(uint128)
func (_VotingV2 *VotingV2Session) GetVoterPendingStake(voter common.Address, roundId uint32) (*big.Int, error) {
	return _VotingV2.Contract.GetVoterPendingStake(&_VotingV2.CallOpts, voter, roundId)
}

// GetVoterPendingStake is a free data retrieval call binding the contract method 0xc6b8ac4e.
//
// Solidity: function getVoterPendingStake(address voter, uint32 roundId) view returns(uint128)
func (_VotingV2 *VotingV2CallerSession) GetVoterPendingStake(voter common.Address, roundId uint32) (*big.Int, error) {
	return _VotingV2.Contract.GetVoterPendingStake(&_VotingV2.CallOpts, voter, roundId)
}

// HasPrice is a free data retrieval call binding the contract method 0xa03e881a.
//
// Solidity: function hasPrice(bytes32 identifier, uint256 time) view returns(bool)
func (_VotingV2 *VotingV2Caller) HasPrice(opts *bind.CallOpts, identifier [32]byte, time *big.Int) (bool, error) {
	var out []interface{}
	err := _VotingV2.contract.Call(opts, &out, "hasPrice", identifier, time)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasPrice is a free data retrieval call binding the contract method 0xa03e881a.
//
// Solidity: function hasPrice(bytes32 identifier, uint256 time) view returns(bool)
func (_VotingV2 *VotingV2Session) HasPrice(identifier [32]byte, time *big.Int) (bool, error) {
	return _VotingV2.Contract.HasPrice(&_VotingV2.CallOpts, identifier, time)
}

// HasPrice is a free data retrieval call binding the contract method 0xa03e881a.
//
// Solidity: function hasPrice(bytes32 identifier, uint256 time) view returns(bool)
func (_VotingV2 *VotingV2CallerSession) HasPrice(identifier [32]byte, time *big.Int) (bool, error) {
	return _VotingV2.Contract.HasPrice(&_VotingV2.CallOpts, identifier, time)
}

// HasPrice0 is a free data retrieval call binding the contract method 0xb551cd50.
//
// Solidity: function hasPrice(bytes32 identifier, uint256 time, bytes ancillaryData) view returns(bool)
func (_VotingV2 *VotingV2Caller) HasPrice0(opts *bind.CallOpts, identifier [32]byte, time *big.Int, ancillaryData []byte) (bool, error) {
	var out []interface{}
	err := _VotingV2.contract.Call(opts, &out, "hasPrice0", identifier, time, ancillaryData)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasPrice0 is a free data retrieval call binding the contract method 0xb551cd50.
//
// Solidity: function hasPrice(bytes32 identifier, uint256 time, bytes ancillaryData) view returns(bool)
func (_VotingV2 *VotingV2Session) HasPrice0(identifier [32]byte, time *big.Int, ancillaryData []byte) (bool, error) {
	return _VotingV2.Contract.HasPrice0(&_VotingV2.CallOpts, identifier, time, ancillaryData)
}

// HasPrice0 is a free data retrieval call binding the contract method 0xb551cd50.
//
// Solidity: function hasPrice(bytes32 identifier, uint256 time, bytes ancillaryData) view returns(bool)
func (_VotingV2 *VotingV2CallerSession) HasPrice0(identifier [32]byte, time *big.Int, ancillaryData []byte) (bool, error) {
	return _VotingV2.Contract.HasPrice0(&_VotingV2.CallOpts, identifier, time, ancillaryData)
}

// LastRoundIdProcessed is a free data retrieval call binding the contract method 0x834a6183.
//
// Solidity: function lastRoundIdProcessed() view returns(uint32)
func (_VotingV2 *VotingV2Caller) LastRoundIdProcessed(opts *bind.CallOpts) (uint32, error) {
	var out []interface{}
	err := _VotingV2.contract.Call(opts, &out, "lastRoundIdProcessed")

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// LastRoundIdProcessed is a free data retrieval call binding the contract method 0x834a6183.
//
// Solidity: function lastRoundIdProcessed() view returns(uint32)
func (_VotingV2 *VotingV2Session) LastRoundIdProcessed() (uint32, error) {
	return _VotingV2.Contract.LastRoundIdProcessed(&_VotingV2.CallOpts)
}

// LastRoundIdProcessed is a free data retrieval call binding the contract method 0x834a6183.
//
// Solidity: function lastRoundIdProcessed() view returns(uint32)
func (_VotingV2 *VotingV2CallerSession) LastRoundIdProcessed() (uint32, error) {
	return _VotingV2.Contract.LastRoundIdProcessed(&_VotingV2.CallOpts)
}

// LastUpdateTime is a free data retrieval call binding the contract method 0xc8f33c91.
//
// Solidity: function lastUpdateTime() view returns(uint64)
func (_VotingV2 *VotingV2Caller) LastUpdateTime(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _VotingV2.contract.Call(opts, &out, "lastUpdateTime")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// LastUpdateTime is a free data retrieval call binding the contract method 0xc8f33c91.
//
// Solidity: function lastUpdateTime() view returns(uint64)
func (_VotingV2 *VotingV2Session) LastUpdateTime() (uint64, error) {
	return _VotingV2.Contract.LastUpdateTime(&_VotingV2.CallOpts)
}

// LastUpdateTime is a free data retrieval call binding the contract method 0xc8f33c91.
//
// Solidity: function lastUpdateTime() view returns(uint64)
func (_VotingV2 *VotingV2CallerSession) LastUpdateTime() (uint64, error) {
	return _VotingV2.Contract.LastUpdateTime(&_VotingV2.CallOpts)
}

// MaxRequestsPerRound is a free data retrieval call binding the contract method 0x5d7460bf.
//
// Solidity: function maxRequestsPerRound() view returns(uint32)
func (_VotingV2 *VotingV2Caller) MaxRequestsPerRound(opts *bind.CallOpts) (uint32, error) {
	var out []interface{}
	err := _VotingV2.contract.Call(opts, &out, "maxRequestsPerRound")

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// MaxRequestsPerRound is a free data retrieval call binding the contract method 0x5d7460bf.
//
// Solidity: function maxRequestsPerRound() view returns(uint32)
func (_VotingV2 *VotingV2Session) MaxRequestsPerRound() (uint32, error) {
	return _VotingV2.Contract.MaxRequestsPerRound(&_VotingV2.CallOpts)
}

// MaxRequestsPerRound is a free data retrieval call binding the contract method 0x5d7460bf.
//
// Solidity: function maxRequestsPerRound() view returns(uint32)
func (_VotingV2 *VotingV2CallerSession) MaxRequestsPerRound() (uint32, error) {
	return _VotingV2.Contract.MaxRequestsPerRound(&_VotingV2.CallOpts)
}

// MaxRolls is a free data retrieval call binding the contract method 0xd94e4467.
//
// Solidity: function maxRolls() view returns(uint32)
func (_VotingV2 *VotingV2Caller) MaxRolls(opts *bind.CallOpts) (uint32, error) {
	var out []interface{}
	err := _VotingV2.contract.Call(opts, &out, "maxRolls")

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// MaxRolls is a free data retrieval call binding the contract method 0xd94e4467.
//
// Solidity: function maxRolls() view returns(uint32)
func (_VotingV2 *VotingV2Session) MaxRolls() (uint32, error) {
	return _VotingV2.Contract.MaxRolls(&_VotingV2.CallOpts)
}

// MaxRolls is a free data retrieval call binding the contract method 0xd94e4467.
//
// Solidity: function maxRolls() view returns(uint32)
func (_VotingV2 *VotingV2CallerSession) MaxRolls() (uint32, error) {
	return _VotingV2.Contract.MaxRolls(&_VotingV2.CallOpts)
}

// MigratedAddress is a free data retrieval call binding the contract method 0x4000851f.
//
// Solidity: function migratedAddress() view returns(address)
func (_VotingV2 *VotingV2Caller) MigratedAddress(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VotingV2.contract.Call(opts, &out, "migratedAddress")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// MigratedAddress is a free data retrieval call binding the contract method 0x4000851f.
//
// Solidity: function migratedAddress() view returns(address)
func (_VotingV2 *VotingV2Session) MigratedAddress() (common.Address, error) {
	return _VotingV2.Contract.MigratedAddress(&_VotingV2.CallOpts)
}

// MigratedAddress is a free data retrieval call binding the contract method 0x4000851f.
//
// Solidity: function migratedAddress() view returns(address)
func (_VotingV2 *VotingV2CallerSession) MigratedAddress() (common.Address, error) {
	return _VotingV2.Contract.MigratedAddress(&_VotingV2.CallOpts)
}

// NextPendingIndexToProcess is a free data retrieval call binding the contract method 0x35a76eac.
//
// Solidity: function nextPendingIndexToProcess() view returns(uint64)
func (_VotingV2 *VotingV2Caller) NextPendingIndexToProcess(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _VotingV2.contract.Call(opts, &out, "nextPendingIndexToProcess")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// NextPendingIndexToProcess is a free data retrieval call binding the contract method 0x35a76eac.
//
// Solidity: function nextPendingIndexToProcess() view returns(uint64)
func (_VotingV2 *VotingV2Session) NextPendingIndexToProcess() (uint64, error) {
	return _VotingV2.Contract.NextPendingIndexToProcess(&_VotingV2.CallOpts)
}

// NextPendingIndexToProcess is a free data retrieval call binding the contract method 0x35a76eac.
//
// Solidity: function nextPendingIndexToProcess() view returns(uint64)
func (_VotingV2 *VotingV2CallerSession) NextPendingIndexToProcess() (uint64, error) {
	return _VotingV2.Contract.NextPendingIndexToProcess(&_VotingV2.CallOpts)
}

// OutstandingRewards is a free data retrieval call binding the contract method 0x6d15454d.
//
// Solidity: function outstandingRewards(address voter) view returns(uint256)
func (_VotingV2 *VotingV2Caller) OutstandingRewards(opts *bind.CallOpts, voter common.Address) (*big.Int, error) {
	var out []interface{}
	err := _VotingV2.contract.Call(opts, &out, "outstandingRewards", voter)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// OutstandingRewards is a free data retrieval call binding the contract method 0x6d15454d.
//
// Solidity: function outstandingRewards(address voter) view returns(uint256)
func (_VotingV2 *VotingV2Session) OutstandingRewards(voter common.Address) (*big.Int, error) {
	return _VotingV2.Contract.OutstandingRewards(&_VotingV2.CallOpts, voter)
}

// OutstandingRewards is a free data retrieval call binding the contract method 0x6d15454d.
//
// Solidity: function outstandingRewards(address voter) view returns(uint256)
func (_VotingV2 *VotingV2CallerSession) OutstandingRewards(voter common.Address) (*big.Int, error) {
	return _VotingV2.Contract.OutstandingRewards(&_VotingV2.CallOpts, voter)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_VotingV2 *VotingV2Caller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VotingV2.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_VotingV2 *VotingV2Session) Owner() (common.Address, error) {
	return _VotingV2.Contract.Owner(&_VotingV2.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_VotingV2 *VotingV2CallerSession) Owner() (common.Address, error) {
	return _VotingV2.Contract.Owner(&_VotingV2.CallOpts)
}

// PendingPriceRequestsIds is a free data retrieval call binding the contract method 0xbd8c13ad.
//
// Solidity: function pendingPriceRequestsIds(uint256 ) view returns(bytes32)
func (_VotingV2 *VotingV2Caller) PendingPriceRequestsIds(opts *bind.CallOpts, arg0 *big.Int) ([32]byte, error) {
	var out []interface{}
	err := _VotingV2.contract.Call(opts, &out, "pendingPriceRequestsIds", arg0)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// PendingPriceRequestsIds is a free data retrieval call binding the contract method 0xbd8c13ad.
//
// Solidity: function pendingPriceRequestsIds(uint256 ) view returns(bytes32)
func (_VotingV2 *VotingV2Session) PendingPriceRequestsIds(arg0 *big.Int) ([32]byte, error) {
	return _VotingV2.Contract.PendingPriceRequestsIds(&_VotingV2.CallOpts, arg0)
}

// PendingPriceRequestsIds is a free data retrieval call binding the contract method 0xbd8c13ad.
//
// Solidity: function pendingPriceRequestsIds(uint256 ) view returns(bytes32)
func (_VotingV2 *VotingV2CallerSession) PendingPriceRequestsIds(arg0 *big.Int) ([32]byte, error) {
	return _VotingV2.Contract.PendingPriceRequestsIds(&_VotingV2.CallOpts, arg0)
}

// PreviousVotingContract is a free data retrieval call binding the contract method 0x81f48377.
//
// Solidity: function previousVotingContract() view returns(address)
func (_VotingV2 *VotingV2Caller) PreviousVotingContract(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VotingV2.contract.Call(opts, &out, "previousVotingContract")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PreviousVotingContract is a free data retrieval call binding the contract method 0x81f48377.
//
// Solidity: function previousVotingContract() view returns(address)
func (_VotingV2 *VotingV2Session) PreviousVotingContract() (common.Address, error) {
	return _VotingV2.Contract.PreviousVotingContract(&_VotingV2.CallOpts)
}

// PreviousVotingContract is a free data retrieval call binding the contract method 0x81f48377.
//
// Solidity: function previousVotingContract() view returns(address)
func (_VotingV2 *VotingV2CallerSession) PreviousVotingContract() (common.Address, error) {
	return _VotingV2.Contract.PreviousVotingContract(&_VotingV2.CallOpts)
}

// PriceRequests is a free data retrieval call binding the contract method 0xbed40f6f.
//
// Solidity: function priceRequests(bytes32 ) view returns(uint32 lastVotingRound, bool isGovernance, uint64 time, uint32 rollCount, bytes32 identifier, bytes ancillaryData)
func (_VotingV2 *VotingV2Caller) PriceRequests(opts *bind.CallOpts, arg0 [32]byte) (struct {
	LastVotingRound uint32
	IsGovernance    bool
	Time            uint64
	RollCount       uint32
	Identifier      [32]byte
	AncillaryData   []byte
}, error) {
	var out []interface{}
	err := _VotingV2.contract.Call(opts, &out, "priceRequests", arg0)

	outstruct := new(struct {
		LastVotingRound uint32
		IsGovernance    bool
		Time            uint64
		RollCount       uint32
		Identifier      [32]byte
		AncillaryData   []byte
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.LastVotingRound = *abi.ConvertType(out[0], new(uint32)).(*uint32)
	outstruct.IsGovernance = *abi.ConvertType(out[1], new(bool)).(*bool)
	outstruct.Time = *abi.ConvertType(out[2], new(uint64)).(*uint64)
	outstruct.RollCount = *abi.ConvertType(out[3], new(uint32)).(*uint32)
	outstruct.Identifier = *abi.ConvertType(out[4], new([32]byte)).(*[32]byte)
	outstruct.AncillaryData = *abi.ConvertType(out[5], new([]byte)).(*[]byte)

	return *outstruct, err

}

// PriceRequests is a free data retrieval call binding the contract method 0xbed40f6f.
//
// Solidity: function priceRequests(bytes32 ) view returns(uint32 lastVotingRound, bool isGovernance, uint64 time, uint32 rollCount, bytes32 identifier, bytes ancillaryData)
func (_VotingV2 *VotingV2Session) PriceRequests(arg0 [32]byte) (struct {
	LastVotingRound uint32
	IsGovernance    bool
	Time            uint64
	RollCount       uint32
	Identifier      [32]byte
	AncillaryData   []byte
}, error) {
	return _VotingV2.Contract.PriceRequests(&_VotingV2.CallOpts, arg0)
}

// PriceRequests is a free data retrieval call binding the contract method 0xbed40f6f.
//
// Solidity: function priceRequests(bytes32 ) view returns(uint32 lastVotingRound, bool isGovernance, uint64 time, uint32 rollCount, bytes32 identifier, bytes ancillaryData)
func (_VotingV2 *VotingV2CallerSession) PriceRequests(arg0 [32]byte) (struct {
	LastVotingRound uint32
	IsGovernance    bool
	Time            uint64
	RollCount       uint32
	Identifier      [32]byte
	AncillaryData   []byte
}, error) {
	return _VotingV2.Contract.PriceRequests(&_VotingV2.CallOpts, arg0)
}

// RequestSlashingTrackers is a free data retrieval call binding the contract method 0xc504a522.
//
// Solidity: function requestSlashingTrackers(uint256 requestIndex) view returns((uint256,uint256,uint256,uint256,uint32))
func (_VotingV2 *VotingV2Caller) RequestSlashingTrackers(opts *bind.CallOpts, requestIndex *big.Int) (VotingV2SlashingTracker, error) {
	var out []interface{}
	err := _VotingV2.contract.Call(opts, &out, "requestSlashingTrackers", requestIndex)

	if err != nil {
		return *new(VotingV2SlashingTracker), err
	}

	out0 := *abi.ConvertType(out[0], new(VotingV2SlashingTracker)).(*VotingV2SlashingTracker)

	return out0, err

}

// RequestSlashingTrackers is a free data retrieval call binding the contract method 0xc504a522.
//
// Solidity: function requestSlashingTrackers(uint256 requestIndex) view returns((uint256,uint256,uint256,uint256,uint32))
func (_VotingV2 *VotingV2Session) RequestSlashingTrackers(requestIndex *big.Int) (VotingV2SlashingTracker, error) {
	return _VotingV2.Contract.RequestSlashingTrackers(&_VotingV2.CallOpts, requestIndex)
}

// RequestSlashingTrackers is a free data retrieval call binding the contract method 0xc504a522.
//
// Solidity: function requestSlashingTrackers(uint256 requestIndex) view returns((uint256,uint256,uint256,uint256,uint32))
func (_VotingV2 *VotingV2CallerSession) RequestSlashingTrackers(requestIndex *big.Int) (VotingV2SlashingTracker, error) {
	return _VotingV2.Contract.RequestSlashingTrackers(&_VotingV2.CallOpts, requestIndex)
}

// ResolvedPriceRequestIds is a free data retrieval call binding the contract method 0xbf81936f.
//
// Solidity: function resolvedPriceRequestIds(uint256 ) view returns(bytes32)
func (_VotingV2 *VotingV2Caller) ResolvedPriceRequestIds(opts *bind.CallOpts, arg0 *big.Int) ([32]byte, error) {
	var out []interface{}
	err := _VotingV2.contract.Call(opts, &out, "resolvedPriceRequestIds", arg0)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// ResolvedPriceRequestIds is a free data retrieval call binding the contract method 0xbf81936f.
//
// Solidity: function resolvedPriceRequestIds(uint256 ) view returns(bytes32)
func (_VotingV2 *VotingV2Session) ResolvedPriceRequestIds(arg0 *big.Int) ([32]byte, error) {
	return _VotingV2.Contract.ResolvedPriceRequestIds(&_VotingV2.CallOpts, arg0)
}

// ResolvedPriceRequestIds is a free data retrieval call binding the contract method 0xbf81936f.
//
// Solidity: function resolvedPriceRequestIds(uint256 ) view returns(bytes32)
func (_VotingV2 *VotingV2CallerSession) ResolvedPriceRequestIds(arg0 *big.Int) ([32]byte, error) {
	return _VotingV2.Contract.ResolvedPriceRequestIds(&_VotingV2.CallOpts, arg0)
}

// RewardPerToken is a free data retrieval call binding the contract method 0xcd3daf9d.
//
// Solidity: function rewardPerToken() view returns(uint256)
func (_VotingV2 *VotingV2Caller) RewardPerToken(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VotingV2.contract.Call(opts, &out, "rewardPerToken")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// RewardPerToken is a free data retrieval call binding the contract method 0xcd3daf9d.
//
// Solidity: function rewardPerToken() view returns(uint256)
func (_VotingV2 *VotingV2Session) RewardPerToken() (*big.Int, error) {
	return _VotingV2.Contract.RewardPerToken(&_VotingV2.CallOpts)
}

// RewardPerToken is a free data retrieval call binding the contract method 0xcd3daf9d.
//
// Solidity: function rewardPerToken() view returns(uint256)
func (_VotingV2 *VotingV2CallerSession) RewardPerToken() (*big.Int, error) {
	return _VotingV2.Contract.RewardPerToken(&_VotingV2.CallOpts)
}

// RewardPerTokenStored is a free data retrieval call binding the contract method 0xdf136d65.
//
// Solidity: function rewardPerTokenStored() view returns(uint128)
func (_VotingV2 *VotingV2Caller) RewardPerTokenStored(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VotingV2.contract.Call(opts, &out, "rewardPerTokenStored")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// RewardPerTokenStored is a free data retrieval call binding the contract method 0xdf136d65.
//
// Solidity: function rewardPerTokenStored() view returns(uint128)
func (_VotingV2 *VotingV2Session) RewardPerTokenStored() (*big.Int, error) {
	return _VotingV2.Contract.RewardPerTokenStored(&_VotingV2.CallOpts)
}

// RewardPerTokenStored is a free data retrieval call binding the contract method 0xdf136d65.
//
// Solidity: function rewardPerTokenStored() view returns(uint128)
func (_VotingV2 *VotingV2CallerSession) RewardPerTokenStored() (*big.Int, error) {
	return _VotingV2.Contract.RewardPerTokenStored(&_VotingV2.CallOpts)
}

// Rounds is a free data retrieval call binding the contract method 0x8c65c81f.
//
// Solidity: function rounds(uint256 ) view returns(address slashingLibrary, uint128 minParticipationRequirement, uint128 minAgreementRequirement, uint128 cumulativeStakeAtRound, uint32 numberOfRequestsToVote)
func (_VotingV2 *VotingV2Caller) Rounds(opts *bind.CallOpts, arg0 *big.Int) (struct {
	SlashingLibrary             common.Address
	MinParticipationRequirement *big.Int
	MinAgreementRequirement     *big.Int
	CumulativeStakeAtRound      *big.Int
	NumberOfRequestsToVote      uint32
}, error) {
	var out []interface{}
	err := _VotingV2.contract.Call(opts, &out, "rounds", arg0)

	outstruct := new(struct {
		SlashingLibrary             common.Address
		MinParticipationRequirement *big.Int
		MinAgreementRequirement     *big.Int
		CumulativeStakeAtRound      *big.Int
		NumberOfRequestsToVote      uint32
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.SlashingLibrary = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.MinParticipationRequirement = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.MinAgreementRequirement = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.CumulativeStakeAtRound = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.NumberOfRequestsToVote = *abi.ConvertType(out[4], new(uint32)).(*uint32)

	return *outstruct, err

}

// Rounds is a free data retrieval call binding the contract method 0x8c65c81f.
//
// Solidity: function rounds(uint256 ) view returns(address slashingLibrary, uint128 minParticipationRequirement, uint128 minAgreementRequirement, uint128 cumulativeStakeAtRound, uint32 numberOfRequestsToVote)
func (_VotingV2 *VotingV2Session) Rounds(arg0 *big.Int) (struct {
	SlashingLibrary             common.Address
	MinParticipationRequirement *big.Int
	MinAgreementRequirement     *big.Int
	CumulativeStakeAtRound      *big.Int
	NumberOfRequestsToVote      uint32
}, error) {
	return _VotingV2.Contract.Rounds(&_VotingV2.CallOpts, arg0)
}

// Rounds is a free data retrieval call binding the contract method 0x8c65c81f.
//
// Solidity: function rounds(uint256 ) view returns(address slashingLibrary, uint128 minParticipationRequirement, uint128 minAgreementRequirement, uint128 cumulativeStakeAtRound, uint32 numberOfRequestsToVote)
func (_VotingV2 *VotingV2CallerSession) Rounds(arg0 *big.Int) (struct {
	SlashingLibrary             common.Address
	MinParticipationRequirement *big.Int
	MinAgreementRequirement     *big.Int
	CumulativeStakeAtRound      *big.Int
	NumberOfRequestsToVote      uint32
}, error) {
	return _VotingV2.Contract.Rounds(&_VotingV2.CallOpts, arg0)
}

// SlashingLibrary is a free data retrieval call binding the contract method 0x8b577ffe.
//
// Solidity: function slashingLibrary() view returns(address)
func (_VotingV2 *VotingV2Caller) SlashingLibrary(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VotingV2.contract.Call(opts, &out, "slashingLibrary")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// SlashingLibrary is a free data retrieval call binding the contract method 0x8b577ffe.
//
// Solidity: function slashingLibrary() view returns(address)
func (_VotingV2 *VotingV2Session) SlashingLibrary() (common.Address, error) {
	return _VotingV2.Contract.SlashingLibrary(&_VotingV2.CallOpts)
}

// SlashingLibrary is a free data retrieval call binding the contract method 0x8b577ffe.
//
// Solidity: function slashingLibrary() view returns(address)
func (_VotingV2 *VotingV2CallerSession) SlashingLibrary() (common.Address, error) {
	return _VotingV2.Contract.SlashingLibrary(&_VotingV2.CallOpts)
}

// Spat is a free data retrieval call binding the contract method 0xadafb111.
//
// Solidity: function spat() view returns(uint64)
func (_VotingV2 *VotingV2Caller) Spat(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _VotingV2.contract.Call(opts, &out, "spat")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// Spat is a free data retrieval call binding the contract method 0xadafb111.
//
// Solidity: function spat() view returns(uint64)
func (_VotingV2 *VotingV2Session) Spat() (uint64, error) {
	return _VotingV2.Contract.Spat(&_VotingV2.CallOpts)
}

// Spat is a free data retrieval call binding the contract method 0xadafb111.
//
// Solidity: function spat() view returns(uint64)
func (_VotingV2 *VotingV2CallerSession) Spat() (uint64, error) {
	return _VotingV2.Contract.Spat(&_VotingV2.CallOpts)
}

// UnstakeCoolDown is a free data retrieval call binding the contract method 0x7f69df32.
//
// Solidity: function unstakeCoolDown() view returns(uint64)
func (_VotingV2 *VotingV2Caller) UnstakeCoolDown(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _VotingV2.contract.Call(opts, &out, "unstakeCoolDown")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// UnstakeCoolDown is a free data retrieval call binding the contract method 0x7f69df32.
//
// Solidity: function unstakeCoolDown() view returns(uint64)
func (_VotingV2 *VotingV2Session) UnstakeCoolDown() (uint64, error) {
	return _VotingV2.Contract.UnstakeCoolDown(&_VotingV2.CallOpts)
}

// UnstakeCoolDown is a free data retrieval call binding the contract method 0x7f69df32.
//
// Solidity: function unstakeCoolDown() view returns(uint64)
func (_VotingV2 *VotingV2CallerSession) UnstakeCoolDown() (uint64, error) {
	return _VotingV2.Contract.UnstakeCoolDown(&_VotingV2.CallOpts)
}

// VoteTiming is a free data retrieval call binding the contract method 0x71b7db53.
//
// Solidity: function voteTiming() view returns(uint256 phaseLength)
func (_VotingV2 *VotingV2Caller) VoteTiming(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VotingV2.contract.Call(opts, &out, "voteTiming")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// VoteTiming is a free data retrieval call binding the contract method 0x71b7db53.
//
// Solidity: function voteTiming() view returns(uint256 phaseLength)
func (_VotingV2 *VotingV2Session) VoteTiming() (*big.Int, error) {
	return _VotingV2.Contract.VoteTiming(&_VotingV2.CallOpts)
}

// VoteTiming is a free data retrieval call binding the contract method 0x71b7db53.
//
// Solidity: function voteTiming() view returns(uint256 phaseLength)
func (_VotingV2 *VotingV2CallerSession) VoteTiming() (*big.Int, error) {
	return _VotingV2.Contract.VoteTiming(&_VotingV2.CallOpts)
}

// VoterStakes is a free data retrieval call binding the contract method 0x4edd8d53.
//
// Solidity: function voterStakes(address ) view returns(uint128 stake, uint128 pendingUnstake, uint128 rewardsPaidPerToken, uint128 outstandingRewards, int128 unappliedSlash, uint64 nextIndexToProcess, uint64 unstakeTime, address delegate)
func (_VotingV2 *VotingV2Caller) VoterStakes(opts *bind.CallOpts, arg0 common.Address) (struct {
	Stake               *big.Int
	PendingUnstake      *big.Int
	RewardsPaidPerToken *big.Int
	OutstandingRewards  *big.Int
	UnappliedSlash      *big.Int
	NextIndexToProcess  uint64
	UnstakeTime         uint64
	Delegate            common.Address
}, error) {
	var out []interface{}
	err := _VotingV2.contract.Call(opts, &out, "voterStakes", arg0)

	outstruct := new(struct {
		Stake               *big.Int
		PendingUnstake      *big.Int
		RewardsPaidPerToken *big.Int
		OutstandingRewards  *big.Int
		UnappliedSlash      *big.Int
		NextIndexToProcess  uint64
		UnstakeTime         uint64
		Delegate            common.Address
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Stake = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.PendingUnstake = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.RewardsPaidPerToken = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.OutstandingRewards = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.UnappliedSlash = *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)
	outstruct.NextIndexToProcess = *abi.ConvertType(out[5], new(uint64)).(*uint64)
	outstruct.UnstakeTime = *abi.ConvertType(out[6], new(uint64)).(*uint64)
	outstruct.Delegate = *abi.ConvertType(out[7], new(common.Address)).(*common.Address)

	return *outstruct, err

}

// VoterStakes is a free data retrieval call binding the contract method 0x4edd8d53.
//
// Solidity: function voterStakes(address ) view returns(uint128 stake, uint128 pendingUnstake, uint128 rewardsPaidPerToken, uint128 outstandingRewards, int128 unappliedSlash, uint64 nextIndexToProcess, uint64 unstakeTime, address delegate)
func (_VotingV2 *VotingV2Session) VoterStakes(arg0 common.Address) (struct {
	Stake               *big.Int
	PendingUnstake      *big.Int
	RewardsPaidPerToken *big.Int
	OutstandingRewards  *big.Int
	UnappliedSlash      *big.Int
	NextIndexToProcess  uint64
	UnstakeTime         uint64
	Delegate            common.Address
}, error) {
	return _VotingV2.Contract.VoterStakes(&_VotingV2.CallOpts, arg0)
}

// VoterStakes is a free data retrieval call binding the contract method 0x4edd8d53.
//
// Solidity: function voterStakes(address ) view returns(uint128 stake, uint128 pendingUnstake, uint128 rewardsPaidPerToken, uint128 outstandingRewards, int128 unappliedSlash, uint64 nextIndexToProcess, uint64 unstakeTime, address delegate)
func (_VotingV2 *VotingV2CallerSession) VoterStakes(arg0 common.Address) (struct {
	Stake               *big.Int
	PendingUnstake      *big.Int
	RewardsPaidPerToken *big.Int
	OutstandingRewards  *big.Int
	UnappliedSlash      *big.Int
	NextIndexToProcess  uint64
	UnstakeTime         uint64
	Delegate            common.Address
}, error) {
	return _VotingV2.Contract.VoterStakes(&_VotingV2.CallOpts, arg0)
}

// VotingToken is a free data retrieval call binding the contract method 0xb0340123.
//
// Solidity: function votingToken() view returns(address)
func (_VotingV2 *VotingV2Caller) VotingToken(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VotingV2.contract.Call(opts, &out, "votingToken")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// VotingToken is a free data retrieval call binding the contract method 0xb0340123.
//
// Solidity: function votingToken() view returns(address)
func (_VotingV2 *VotingV2Session) VotingToken() (common.Address, error) {
	return _VotingV2.Contract.VotingToken(&_VotingV2.CallOpts)
}

// VotingToken is a free data retrieval call binding the contract method 0xb0340123.
//
// Solidity: function votingToken() view returns(address)
func (_VotingV2 *VotingV2CallerSession) VotingToken() (common.Address, error) {
	return _VotingV2.Contract.VotingToken(&_VotingV2.CallOpts)
}

// CommitAndEmitEncryptedVote is a paid mutator transaction binding the contract method 0x16d32474.
//
// Solidity: function commitAndEmitEncryptedVote(bytes32 identifier, uint256 time, bytes ancillaryData, bytes32 hash, bytes encryptedVote) returns()
func (_VotingV2 *VotingV2Transactor) CommitAndEmitEncryptedVote(opts *bind.TransactOpts, identifier [32]byte, time *big.Int, ancillaryData []byte, hash [32]byte, encryptedVote []byte) (*types.Transaction, error) {
	return _VotingV2.contract.Transact(opts, "commitAndEmitEncryptedVote", identifier, time, ancillaryData, hash, encryptedVote)
}

// CommitAndEmitEncryptedVote is a paid mutator transaction binding the contract method 0x16d32474.
//
// Solidity: function commitAndEmitEncryptedVote(bytes32 identifier, uint256 time, bytes ancillaryData, bytes32 hash, bytes encryptedVote) returns()
func (_VotingV2 *VotingV2Session) CommitAndEmitEncryptedVote(identifier [32]byte, time *big.Int, ancillaryData []byte, hash [32]byte, encryptedVote []byte) (*types.Transaction, error) {
	return _VotingV2.Contract.CommitAndEmitEncryptedVote(&_VotingV2.TransactOpts, identifier, time, ancillaryData, hash, encryptedVote)
}

// CommitAndEmitEncryptedVote is a paid mutator transaction binding the contract method 0x16d32474.
//
// Solidity: function commitAndEmitEncryptedVote(bytes32 identifier, uint256 time, bytes ancillaryData, bytes32 hash, bytes encryptedVote) returns()
func (_VotingV2 *VotingV2TransactorSession) CommitAndEmitEncryptedVote(identifier [32]byte, time *big.Int, ancillaryData []byte, hash [32]byte, encryptedVote []byte) (*types.Transaction, error) {
	return _VotingV2.Contract.CommitAndEmitEncryptedVote(&_VotingV2.TransactOpts, identifier, time, ancillaryData, hash, encryptedVote)
}

// CommitVote is a paid mutator transaction binding the contract method 0x894fcecc.
//
// Solidity: function commitVote(bytes32 identifier, uint256 time, bytes ancillaryData, bytes32 hash) returns()
func (_VotingV2 *VotingV2Transactor) CommitVote(opts *bind.TransactOpts, identifier [32]byte, time *big.Int, ancillaryData []byte, hash [32]byte) (*types.Transaction, error) {
	return _VotingV2.contract.Transact(opts, "commitVote", identifier, time, ancillaryData, hash)
}

// CommitVote is a paid mutator transaction binding the contract method 0x894fcecc.
//
// Solidity: function commitVote(bytes32 identifier, uint256 time, bytes ancillaryData, bytes32 hash) returns()
func (_VotingV2 *VotingV2Session) CommitVote(identifier [32]byte, time *big.Int, ancillaryData []byte, hash [32]byte) (*types.Transaction, error) {
	return _VotingV2.Contract.CommitVote(&_VotingV2.TransactOpts, identifier, time, ancillaryData, hash)
}

// CommitVote is a paid mutator transaction binding the contract method 0x894fcecc.
//
// Solidity: function commitVote(bytes32 identifier, uint256 time, bytes ancillaryData, bytes32 hash) returns()
func (_VotingV2 *VotingV2TransactorSession) CommitVote(identifier [32]byte, time *big.Int, ancillaryData []byte, hash [32]byte) (*types.Transaction, error) {
	return _VotingV2.Contract.CommitVote(&_VotingV2.TransactOpts, identifier, time, ancillaryData, hash)
}

// ExecuteUnstake is a paid mutator transaction binding the contract method 0x0cea2bda.
//
// Solidity: function executeUnstake() returns()
func (_VotingV2 *VotingV2Transactor) ExecuteUnstake(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VotingV2.contract.Transact(opts, "executeUnstake")
}

// ExecuteUnstake is a paid mutator transaction binding the contract method 0x0cea2bda.
//
// Solidity: function executeUnstake() returns()
func (_VotingV2 *VotingV2Session) ExecuteUnstake() (*types.Transaction, error) {
	return _VotingV2.Contract.ExecuteUnstake(&_VotingV2.TransactOpts)
}

// ExecuteUnstake is a paid mutator transaction binding the contract method 0x0cea2bda.
//
// Solidity: function executeUnstake() returns()
func (_VotingV2 *VotingV2TransactorSession) ExecuteUnstake() (*types.Transaction, error) {
	return _VotingV2.Contract.ExecuteUnstake(&_VotingV2.TransactOpts)
}

// GetNumberOfPriceRequestsPostUpdate is a paid mutator transaction binding the contract method 0xd7b17f24.
//
// Solidity: function getNumberOfPriceRequestsPostUpdate() returns(uint256 numberPendingPriceRequests, uint256 numberResolvedPriceRequests)
func (_VotingV2 *VotingV2Transactor) GetNumberOfPriceRequestsPostUpdate(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VotingV2.contract.Transact(opts, "getNumberOfPriceRequestsPostUpdate")
}

// GetNumberOfPriceRequestsPostUpdate is a paid mutator transaction binding the contract method 0xd7b17f24.
//
// Solidity: function getNumberOfPriceRequestsPostUpdate() returns(uint256 numberPendingPriceRequests, uint256 numberResolvedPriceRequests)
func (_VotingV2 *VotingV2Session) GetNumberOfPriceRequestsPostUpdate() (*types.Transaction, error) {
	return _VotingV2.Contract.GetNumberOfPriceRequestsPostUpdate(&_VotingV2.TransactOpts)
}

// GetNumberOfPriceRequestsPostUpdate is a paid mutator transaction binding the contract method 0xd7b17f24.
//
// Solidity: function getNumberOfPriceRequestsPostUpdate() returns(uint256 numberPendingPriceRequests, uint256 numberResolvedPriceRequests)
func (_VotingV2 *VotingV2TransactorSession) GetNumberOfPriceRequestsPostUpdate() (*types.Transaction, error) {
	return _VotingV2.Contract.GetNumberOfPriceRequestsPostUpdate(&_VotingV2.TransactOpts)
}

// GetVoterStakePostUpdate is a paid mutator transaction binding the contract method 0xcb1330f5.
//
// Solidity: function getVoterStakePostUpdate(address voter) returns(uint128)
func (_VotingV2 *VotingV2Transactor) GetVoterStakePostUpdate(opts *bind.TransactOpts, voter common.Address) (*types.Transaction, error) {
	return _VotingV2.contract.Transact(opts, "getVoterStakePostUpdate", voter)
}

// GetVoterStakePostUpdate is a paid mutator transaction binding the contract method 0xcb1330f5.
//
// Solidity: function getVoterStakePostUpdate(address voter) returns(uint128)
func (_VotingV2 *VotingV2Session) GetVoterStakePostUpdate(voter common.Address) (*types.Transaction, error) {
	return _VotingV2.Contract.GetVoterStakePostUpdate(&_VotingV2.TransactOpts, voter)
}

// GetVoterStakePostUpdate is a paid mutator transaction binding the contract method 0xcb1330f5.
//
// Solidity: function getVoterStakePostUpdate(address voter) returns(uint128)
func (_VotingV2 *VotingV2TransactorSession) GetVoterStakePostUpdate(voter common.Address) (*types.Transaction, error) {
	return _VotingV2.Contract.GetVoterStakePostUpdate(&_VotingV2.TransactOpts, voter)
}

// Multicall is a paid mutator transaction binding the contract method 0xac9650d8.
//
// Solidity: function multicall(bytes[] data) returns(bytes[] results)
func (_VotingV2 *VotingV2Transactor) Multicall(opts *bind.TransactOpts, data [][]byte) (*types.Transaction, error) {
	return _VotingV2.contract.Transact(opts, "multicall", data)
}

// Multicall is a paid mutator transaction binding the contract method 0xac9650d8.
//
// Solidity: function multicall(bytes[] data) returns(bytes[] results)
func (_VotingV2 *VotingV2Session) Multicall(data [][]byte) (*types.Transaction, error) {
	return _VotingV2.Contract.Multicall(&_VotingV2.TransactOpts, data)
}

// Multicall is a paid mutator transaction binding the contract method 0xac9650d8.
//
// Solidity: function multicall(bytes[] data) returns(bytes[] results)
func (_VotingV2 *VotingV2TransactorSession) Multicall(data [][]byte) (*types.Transaction, error) {
	return _VotingV2.Contract.Multicall(&_VotingV2.TransactOpts, data)
}

// ProcessResolvablePriceRequests is a paid mutator transaction binding the contract method 0x2aecac2d.
//
// Solidity: function processResolvablePriceRequests() returns()
func (_VotingV2 *VotingV2Transactor) ProcessResolvablePriceRequests(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VotingV2.contract.Transact(opts, "processResolvablePriceRequests")
}

// ProcessResolvablePriceRequests is a paid mutator transaction binding the contract method 0x2aecac2d.
//
// Solidity: function processResolvablePriceRequests() returns()
func (_VotingV2 *VotingV2Session) ProcessResolvablePriceRequests() (*types.Transaction, error) {
	return _VotingV2.Contract.ProcessResolvablePriceRequests(&_VotingV2.TransactOpts)
}

// ProcessResolvablePriceRequests is a paid mutator transaction binding the contract method 0x2aecac2d.
//
// Solidity: function processResolvablePriceRequests() returns()
func (_VotingV2 *VotingV2TransactorSession) ProcessResolvablePriceRequests() (*types.Transaction, error) {
	return _VotingV2.Contract.ProcessResolvablePriceRequests(&_VotingV2.TransactOpts)
}

// ProcessResolvablePriceRequestsRange is a paid mutator transaction binding the contract method 0xd85d98f1.
//
// Solidity: function processResolvablePriceRequestsRange(uint64 maxTraversals) returns()
func (_VotingV2 *VotingV2Transactor) ProcessResolvablePriceRequestsRange(opts *bind.TransactOpts, maxTraversals uint64) (*types.Transaction, error) {
	return _VotingV2.contract.Transact(opts, "processResolvablePriceRequestsRange", maxTraversals)
}

// ProcessResolvablePriceRequestsRange is a paid mutator transaction binding the contract method 0xd85d98f1.
//
// Solidity: function processResolvablePriceRequestsRange(uint64 maxTraversals) returns()
func (_VotingV2 *VotingV2Session) ProcessResolvablePriceRequestsRange(maxTraversals uint64) (*types.Transaction, error) {
	return _VotingV2.Contract.ProcessResolvablePriceRequestsRange(&_VotingV2.TransactOpts, maxTraversals)
}

// ProcessResolvablePriceRequestsRange is a paid mutator transaction binding the contract method 0xd85d98f1.
//
// Solidity: function processResolvablePriceRequestsRange(uint64 maxTraversals) returns()
func (_VotingV2 *VotingV2TransactorSession) ProcessResolvablePriceRequestsRange(maxTraversals uint64) (*types.Transaction, error) {
	return _VotingV2.Contract.ProcessResolvablePriceRequestsRange(&_VotingV2.TransactOpts, maxTraversals)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_VotingV2 *VotingV2Transactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VotingV2.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_VotingV2 *VotingV2Session) RenounceOwnership() (*types.Transaction, error) {
	return _VotingV2.Contract.RenounceOwnership(&_VotingV2.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_VotingV2 *VotingV2TransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _VotingV2.Contract.RenounceOwnership(&_VotingV2.TransactOpts)
}

// RequestGovernanceAction is a paid mutator transaction binding the contract method 0x9b21758d.
//
// Solidity: function requestGovernanceAction(bytes32 identifier, uint256 time, bytes ancillaryData) returns()
func (_VotingV2 *VotingV2Transactor) RequestGovernanceAction(opts *bind.TransactOpts, identifier [32]byte, time *big.Int, ancillaryData []byte) (*types.Transaction, error) {
	return _VotingV2.contract.Transact(opts, "requestGovernanceAction", identifier, time, ancillaryData)
}

// RequestGovernanceAction is a paid mutator transaction binding the contract method 0x9b21758d.
//
// Solidity: function requestGovernanceAction(bytes32 identifier, uint256 time, bytes ancillaryData) returns()
func (_VotingV2 *VotingV2Session) RequestGovernanceAction(identifier [32]byte, time *big.Int, ancillaryData []byte) (*types.Transaction, error) {
	return _VotingV2.Contract.RequestGovernanceAction(&_VotingV2.TransactOpts, identifier, time, ancillaryData)
}

// RequestGovernanceAction is a paid mutator transaction binding the contract method 0x9b21758d.
//
// Solidity: function requestGovernanceAction(bytes32 identifier, uint256 time, bytes ancillaryData) returns()
func (_VotingV2 *VotingV2TransactorSession) RequestGovernanceAction(identifier [32]byte, time *big.Int, ancillaryData []byte) (*types.Transaction, error) {
	return _VotingV2.Contract.RequestGovernanceAction(&_VotingV2.TransactOpts, identifier, time, ancillaryData)
}

// RequestPrice is a paid mutator transaction binding the contract method 0x216666a4.
//
// Solidity: function requestPrice(bytes32 identifier, uint256 time, bytes ancillaryData) returns()
func (_VotingV2 *VotingV2Transactor) RequestPrice(opts *bind.TransactOpts, identifier [32]byte, time *big.Int, ancillaryData []byte) (*types.Transaction, error) {
	return _VotingV2.contract.Transact(opts, "requestPrice", identifier, time, ancillaryData)
}

// RequestPrice is a paid mutator transaction binding the contract method 0x216666a4.
//
// Solidity: function requestPrice(bytes32 identifier, uint256 time, bytes ancillaryData) returns()
func (_VotingV2 *VotingV2Session) RequestPrice(identifier [32]byte, time *big.Int, ancillaryData []byte) (*types.Transaction, error) {
	return _VotingV2.Contract.RequestPrice(&_VotingV2.TransactOpts, identifier, time, ancillaryData)
}

// RequestPrice is a paid mutator transaction binding the contract method 0x216666a4.
//
// Solidity: function requestPrice(bytes32 identifier, uint256 time, bytes ancillaryData) returns()
func (_VotingV2 *VotingV2TransactorSession) RequestPrice(identifier [32]byte, time *big.Int, ancillaryData []byte) (*types.Transaction, error) {
	return _VotingV2.Contract.RequestPrice(&_VotingV2.TransactOpts, identifier, time, ancillaryData)
}

// RequestPrice0 is a paid mutator transaction binding the contract method 0x68ad8ae3.
//
// Solidity: function requestPrice(bytes32 identifier, uint256 time) returns()
func (_VotingV2 *VotingV2Transactor) RequestPrice0(opts *bind.TransactOpts, identifier [32]byte, time *big.Int) (*types.Transaction, error) {
	return _VotingV2.contract.Transact(opts, "requestPrice0", identifier, time)
}

// RequestPrice0 is a paid mutator transaction binding the contract method 0x68ad8ae3.
//
// Solidity: function requestPrice(bytes32 identifier, uint256 time) returns()
func (_VotingV2 *VotingV2Session) RequestPrice0(identifier [32]byte, time *big.Int) (*types.Transaction, error) {
	return _VotingV2.Contract.RequestPrice0(&_VotingV2.TransactOpts, identifier, time)
}

// RequestPrice0 is a paid mutator transaction binding the contract method 0x68ad8ae3.
//
// Solidity: function requestPrice(bytes32 identifier, uint256 time) returns()
func (_VotingV2 *VotingV2TransactorSession) RequestPrice0(identifier [32]byte, time *big.Int) (*types.Transaction, error) {
	return _VotingV2.Contract.RequestPrice0(&_VotingV2.TransactOpts, identifier, time)
}

// RequestUnstake is a paid mutator transaction binding the contract method 0x866be1e1.
//
// Solidity: function requestUnstake(uint128 amount) returns()
func (_VotingV2 *VotingV2Transactor) RequestUnstake(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _VotingV2.contract.Transact(opts, "requestUnstake", amount)
}

// RequestUnstake is a paid mutator transaction binding the contract method 0x866be1e1.
//
// Solidity: function requestUnstake(uint128 amount) returns()
func (_VotingV2 *VotingV2Session) RequestUnstake(amount *big.Int) (*types.Transaction, error) {
	return _VotingV2.Contract.RequestUnstake(&_VotingV2.TransactOpts, amount)
}

// RequestUnstake is a paid mutator transaction binding the contract method 0x866be1e1.
//
// Solidity: function requestUnstake(uint128 amount) returns()
func (_VotingV2 *VotingV2TransactorSession) RequestUnstake(amount *big.Int) (*types.Transaction, error) {
	return _VotingV2.Contract.RequestUnstake(&_VotingV2.TransactOpts, amount)
}

// RetrieveRewardsOnMigratedVotingContract is a paid mutator transaction binding the contract method 0x26739d2a.
//
// Solidity: function retrieveRewardsOnMigratedVotingContract(address voter, uint256 roundId, (bytes32,uint256,bytes)[] toRetrieve) returns(uint256)
func (_VotingV2 *VotingV2Transactor) RetrieveRewardsOnMigratedVotingContract(opts *bind.TransactOpts, voter common.Address, roundId *big.Int, toRetrieve []MinimumVotingAncillaryInterfacePendingRequestAncillary) (*types.Transaction, error) {
	return _VotingV2.contract.Transact(opts, "retrieveRewardsOnMigratedVotingContract", voter, roundId, toRetrieve)
}

// RetrieveRewardsOnMigratedVotingContract is a paid mutator transaction binding the contract method 0x26739d2a.
//
// Solidity: function retrieveRewardsOnMigratedVotingContract(address voter, uint256 roundId, (bytes32,uint256,bytes)[] toRetrieve) returns(uint256)
func (_VotingV2 *VotingV2Session) RetrieveRewardsOnMigratedVotingContract(voter common.Address, roundId *big.Int, toRetrieve []MinimumVotingAncillaryInterfacePendingRequestAncillary) (*types.Transaction, error) {
	return _VotingV2.Contract.RetrieveRewardsOnMigratedVotingContract(&_VotingV2.TransactOpts, voter, roundId, toRetrieve)
}

// RetrieveRewardsOnMigratedVotingContract is a paid mutator transaction binding the contract method 0x26739d2a.
//
// Solidity: function retrieveRewardsOnMigratedVotingContract(address voter, uint256 roundId, (bytes32,uint256,bytes)[] toRetrieve) returns(uint256)
func (_VotingV2 *VotingV2TransactorSession) RetrieveRewardsOnMigratedVotingContract(voter common.Address, roundId *big.Int, toRetrieve []MinimumVotingAncillaryInterfacePendingRequestAncillary) (*types.Transaction, error) {
	return _VotingV2.Contract.RetrieveRewardsOnMigratedVotingContract(&_VotingV2.TransactOpts, voter, roundId, toRetrieve)
}

// RevealVote is a paid mutator transaction binding the contract method 0xadd2ccb4.
//
// Solidity: function revealVote(bytes32 identifier, uint256 time, int256 price, bytes ancillaryData, int256 salt) returns()
func (_VotingV2 *VotingV2Transactor) RevealVote(opts *bind.TransactOpts, identifier [32]byte, time *big.Int, price *big.Int, ancillaryData []byte, salt *big.Int) (*types.Transaction, error) {
	return _VotingV2.contract.Transact(opts, "revealVote", identifier, time, price, ancillaryData, salt)
}

// RevealVote is a paid mutator transaction binding the contract method 0xadd2ccb4.
//
// Solidity: function revealVote(bytes32 identifier, uint256 time, int256 price, bytes ancillaryData, int256 salt) returns()
func (_VotingV2 *VotingV2Session) RevealVote(identifier [32]byte, time *big.Int, price *big.Int, ancillaryData []byte, salt *big.Int) (*types.Transaction, error) {
	return _VotingV2.Contract.RevealVote(&_VotingV2.TransactOpts, identifier, time, price, ancillaryData, salt)
}

// RevealVote is a paid mutator transaction binding the contract method 0xadd2ccb4.
//
// Solidity: function revealVote(bytes32 identifier, uint256 time, int256 price, bytes ancillaryData, int256 salt) returns()
func (_VotingV2 *VotingV2TransactorSession) RevealVote(identifier [32]byte, time *big.Int, price *big.Int, ancillaryData []byte, salt *big.Int) (*types.Transaction, error) {
	return _VotingV2.Contract.RevealVote(&_VotingV2.TransactOpts, identifier, time, price, ancillaryData, salt)
}

// SetDelegate is a paid mutator transaction binding the contract method 0xca5eb5e1.
//
// Solidity: function setDelegate(address delegate) returns()
func (_VotingV2 *VotingV2Transactor) SetDelegate(opts *bind.TransactOpts, delegate common.Address) (*types.Transaction, error) {
	return _VotingV2.contract.Transact(opts, "setDelegate", delegate)
}

// SetDelegate is a paid mutator transaction binding the contract method 0xca5eb5e1.
//
// Solidity: function setDelegate(address delegate) returns()
func (_VotingV2 *VotingV2Session) SetDelegate(delegate common.Address) (*types.Transaction, error) {
	return _VotingV2.Contract.SetDelegate(&_VotingV2.TransactOpts, delegate)
}

// SetDelegate is a paid mutator transaction binding the contract method 0xca5eb5e1.
//
// Solidity: function setDelegate(address delegate) returns()
func (_VotingV2 *VotingV2TransactorSession) SetDelegate(delegate common.Address) (*types.Transaction, error) {
	return _VotingV2.Contract.SetDelegate(&_VotingV2.TransactOpts, delegate)
}

// SetDelegator is a paid mutator transaction binding the contract method 0x83cd9cc3.
//
// Solidity: function setDelegator(address delegator) returns()
func (_VotingV2 *VotingV2Transactor) SetDelegator(opts *bind.TransactOpts, delegator common.Address) (*types.Transaction, error) {
	return _VotingV2.contract.Transact(opts, "setDelegator", delegator)
}

// SetDelegator is a paid mutator transaction binding the contract method 0x83cd9cc3.
//
// Solidity: function setDelegator(address delegator) returns()
func (_VotingV2 *VotingV2Session) SetDelegator(delegator common.Address) (*types.Transaction, error) {
	return _VotingV2.Contract.SetDelegator(&_VotingV2.TransactOpts, delegator)
}

// SetDelegator is a paid mutator transaction binding the contract method 0x83cd9cc3.
//
// Solidity: function setDelegator(address delegator) returns()
func (_VotingV2 *VotingV2TransactorSession) SetDelegator(delegator common.Address) (*types.Transaction, error) {
	return _VotingV2.Contract.SetDelegator(&_VotingV2.TransactOpts, delegator)
}

// SetEmissionRate is a paid mutator transaction binding the contract method 0xbd68ab01.
//
// Solidity: function setEmissionRate(uint128 newEmissionRate) returns()
func (_VotingV2 *VotingV2Transactor) SetEmissionRate(opts *bind.TransactOpts, newEmissionRate *big.Int) (*types.Transaction, error) {
	return _VotingV2.contract.Transact(opts, "setEmissionRate", newEmissionRate)
}

// SetEmissionRate is a paid mutator transaction binding the contract method 0xbd68ab01.
//
// Solidity: function setEmissionRate(uint128 newEmissionRate) returns()
func (_VotingV2 *VotingV2Session) SetEmissionRate(newEmissionRate *big.Int) (*types.Transaction, error) {
	return _VotingV2.Contract.SetEmissionRate(&_VotingV2.TransactOpts, newEmissionRate)
}

// SetEmissionRate is a paid mutator transaction binding the contract method 0xbd68ab01.
//
// Solidity: function setEmissionRate(uint128 newEmissionRate) returns()
func (_VotingV2 *VotingV2TransactorSession) SetEmissionRate(newEmissionRate *big.Int) (*types.Transaction, error) {
	return _VotingV2.Contract.SetEmissionRate(&_VotingV2.TransactOpts, newEmissionRate)
}

// SetGatAndSpat is a paid mutator transaction binding the contract method 0xd6d67003.
//
// Solidity: function setGatAndSpat(uint128 newGat, uint64 newSpat) returns()
func (_VotingV2 *VotingV2Transactor) SetGatAndSpat(opts *bind.TransactOpts, newGat *big.Int, newSpat uint64) (*types.Transaction, error) {
	return _VotingV2.contract.Transact(opts, "setGatAndSpat", newGat, newSpat)
}

// SetGatAndSpat is a paid mutator transaction binding the contract method 0xd6d67003.
//
// Solidity: function setGatAndSpat(uint128 newGat, uint64 newSpat) returns()
func (_VotingV2 *VotingV2Session) SetGatAndSpat(newGat *big.Int, newSpat uint64) (*types.Transaction, error) {
	return _VotingV2.Contract.SetGatAndSpat(&_VotingV2.TransactOpts, newGat, newSpat)
}

// SetGatAndSpat is a paid mutator transaction binding the contract method 0xd6d67003.
//
// Solidity: function setGatAndSpat(uint128 newGat, uint64 newSpat) returns()
func (_VotingV2 *VotingV2TransactorSession) SetGatAndSpat(newGat *big.Int, newSpat uint64) (*types.Transaction, error) {
	return _VotingV2.Contract.SetGatAndSpat(&_VotingV2.TransactOpts, newGat, newSpat)
}

// SetMaxRequestPerRound is a paid mutator transaction binding the contract method 0x52dc0c83.
//
// Solidity: function setMaxRequestPerRound(uint32 newMaxRequestsPerRound) returns()
func (_VotingV2 *VotingV2Transactor) SetMaxRequestPerRound(opts *bind.TransactOpts, newMaxRequestsPerRound uint32) (*types.Transaction, error) {
	return _VotingV2.contract.Transact(opts, "setMaxRequestPerRound", newMaxRequestsPerRound)
}

// SetMaxRequestPerRound is a paid mutator transaction binding the contract method 0x52dc0c83.
//
// Solidity: function setMaxRequestPerRound(uint32 newMaxRequestsPerRound) returns()
func (_VotingV2 *VotingV2Session) SetMaxRequestPerRound(newMaxRequestsPerRound uint32) (*types.Transaction, error) {
	return _VotingV2.Contract.SetMaxRequestPerRound(&_VotingV2.TransactOpts, newMaxRequestsPerRound)
}

// SetMaxRequestPerRound is a paid mutator transaction binding the contract method 0x52dc0c83.
//
// Solidity: function setMaxRequestPerRound(uint32 newMaxRequestsPerRound) returns()
func (_VotingV2 *VotingV2TransactorSession) SetMaxRequestPerRound(newMaxRequestsPerRound uint32) (*types.Transaction, error) {
	return _VotingV2.Contract.SetMaxRequestPerRound(&_VotingV2.TransactOpts, newMaxRequestsPerRound)
}

// SetMaxRolls is a paid mutator transaction binding the contract method 0xb38d1c22.
//
// Solidity: function setMaxRolls(uint32 newMaxRolls) returns()
func (_VotingV2 *VotingV2Transactor) SetMaxRolls(opts *bind.TransactOpts, newMaxRolls uint32) (*types.Transaction, error) {
	return _VotingV2.contract.Transact(opts, "setMaxRolls", newMaxRolls)
}

// SetMaxRolls is a paid mutator transaction binding the contract method 0xb38d1c22.
//
// Solidity: function setMaxRolls(uint32 newMaxRolls) returns()
func (_VotingV2 *VotingV2Session) SetMaxRolls(newMaxRolls uint32) (*types.Transaction, error) {
	return _VotingV2.Contract.SetMaxRolls(&_VotingV2.TransactOpts, newMaxRolls)
}

// SetMaxRolls is a paid mutator transaction binding the contract method 0xb38d1c22.
//
// Solidity: function setMaxRolls(uint32 newMaxRolls) returns()
func (_VotingV2 *VotingV2TransactorSession) SetMaxRolls(newMaxRolls uint32) (*types.Transaction, error) {
	return _VotingV2.Contract.SetMaxRolls(&_VotingV2.TransactOpts, newMaxRolls)
}

// SetMigrated is a paid mutator transaction binding the contract method 0x2960b5af.
//
// Solidity: function setMigrated(address newVotingAddress) returns()
func (_VotingV2 *VotingV2Transactor) SetMigrated(opts *bind.TransactOpts, newVotingAddress common.Address) (*types.Transaction, error) {
	return _VotingV2.contract.Transact(opts, "setMigrated", newVotingAddress)
}

// SetMigrated is a paid mutator transaction binding the contract method 0x2960b5af.
//
// Solidity: function setMigrated(address newVotingAddress) returns()
func (_VotingV2 *VotingV2Session) SetMigrated(newVotingAddress common.Address) (*types.Transaction, error) {
	return _VotingV2.Contract.SetMigrated(&_VotingV2.TransactOpts, newVotingAddress)
}

// SetMigrated is a paid mutator transaction binding the contract method 0x2960b5af.
//
// Solidity: function setMigrated(address newVotingAddress) returns()
func (_VotingV2 *VotingV2TransactorSession) SetMigrated(newVotingAddress common.Address) (*types.Transaction, error) {
	return _VotingV2.Contract.SetMigrated(&_VotingV2.TransactOpts, newVotingAddress)
}

// SetSlashingLibrary is a paid mutator transaction binding the contract method 0x0318684e.
//
// Solidity: function setSlashingLibrary(address _newSlashingLibrary) returns()
func (_VotingV2 *VotingV2Transactor) SetSlashingLibrary(opts *bind.TransactOpts, _newSlashingLibrary common.Address) (*types.Transaction, error) {
	return _VotingV2.contract.Transact(opts, "setSlashingLibrary", _newSlashingLibrary)
}

// SetSlashingLibrary is a paid mutator transaction binding the contract method 0x0318684e.
//
// Solidity: function setSlashingLibrary(address _newSlashingLibrary) returns()
func (_VotingV2 *VotingV2Session) SetSlashingLibrary(_newSlashingLibrary common.Address) (*types.Transaction, error) {
	return _VotingV2.Contract.SetSlashingLibrary(&_VotingV2.TransactOpts, _newSlashingLibrary)
}

// SetSlashingLibrary is a paid mutator transaction binding the contract method 0x0318684e.
//
// Solidity: function setSlashingLibrary(address _newSlashingLibrary) returns()
func (_VotingV2 *VotingV2TransactorSession) SetSlashingLibrary(_newSlashingLibrary common.Address) (*types.Transaction, error) {
	return _VotingV2.Contract.SetSlashingLibrary(&_VotingV2.TransactOpts, _newSlashingLibrary)
}

// SetUnstakeCoolDown is a paid mutator transaction binding the contract method 0x850c6a49.
//
// Solidity: function setUnstakeCoolDown(uint64 newUnstakeCoolDown) returns()
func (_VotingV2 *VotingV2Transactor) SetUnstakeCoolDown(opts *bind.TransactOpts, newUnstakeCoolDown uint64) (*types.Transaction, error) {
	return _VotingV2.contract.Transact(opts, "setUnstakeCoolDown", newUnstakeCoolDown)
}

// SetUnstakeCoolDown is a paid mutator transaction binding the contract method 0x850c6a49.
//
// Solidity: function setUnstakeCoolDown(uint64 newUnstakeCoolDown) returns()
func (_VotingV2 *VotingV2Session) SetUnstakeCoolDown(newUnstakeCoolDown uint64) (*types.Transaction, error) {
	return _VotingV2.Contract.SetUnstakeCoolDown(&_VotingV2.TransactOpts, newUnstakeCoolDown)
}

// SetUnstakeCoolDown is a paid mutator transaction binding the contract method 0x850c6a49.
//
// Solidity: function setUnstakeCoolDown(uint64 newUnstakeCoolDown) returns()
func (_VotingV2 *VotingV2TransactorSession) SetUnstakeCoolDown(newUnstakeCoolDown uint64) (*types.Transaction, error) {
	return _VotingV2.Contract.SetUnstakeCoolDown(&_VotingV2.TransactOpts, newUnstakeCoolDown)
}

// Stake is a paid mutator transaction binding the contract method 0x88fe2be8.
//
// Solidity: function stake(uint128 amount) returns()
func (_VotingV2 *VotingV2Transactor) Stake(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _VotingV2.contract.Transact(opts, "stake", amount)
}

// Stake is a paid mutator transaction binding the contract method 0x88fe2be8.
//
// Solidity: function stake(uint128 amount) returns()
func (_VotingV2 *VotingV2Session) Stake(amount *big.Int) (*types.Transaction, error) {
	return _VotingV2.Contract.Stake(&_VotingV2.TransactOpts, amount)
}

// Stake is a paid mutator transaction binding the contract method 0x88fe2be8.
//
// Solidity: function stake(uint128 amount) returns()
func (_VotingV2 *VotingV2TransactorSession) Stake(amount *big.Int) (*types.Transaction, error) {
	return _VotingV2.Contract.Stake(&_VotingV2.TransactOpts, amount)
}

// StakeTo is a paid mutator transaction binding the contract method 0xc54325af.
//
// Solidity: function stakeTo(address recipient, uint128 amount) returns()
func (_VotingV2 *VotingV2Transactor) StakeTo(opts *bind.TransactOpts, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VotingV2.contract.Transact(opts, "stakeTo", recipient, amount)
}

// StakeTo is a paid mutator transaction binding the contract method 0xc54325af.
//
// Solidity: function stakeTo(address recipient, uint128 amount) returns()
func (_VotingV2 *VotingV2Session) StakeTo(recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VotingV2.Contract.StakeTo(&_VotingV2.TransactOpts, recipient, amount)
}

// StakeTo is a paid mutator transaction binding the contract method 0xc54325af.
//
// Solidity: function stakeTo(address recipient, uint128 amount) returns()
func (_VotingV2 *VotingV2TransactorSession) StakeTo(recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VotingV2.Contract.StakeTo(&_VotingV2.TransactOpts, recipient, amount)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_VotingV2 *VotingV2Transactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _VotingV2.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_VotingV2 *VotingV2Session) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _VotingV2.Contract.TransferOwnership(&_VotingV2.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_VotingV2 *VotingV2TransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _VotingV2.Contract.TransferOwnership(&_VotingV2.TransactOpts, newOwner)
}

// UpdateTrackers is a paid mutator transaction binding the contract method 0xae467fda.
//
// Solidity: function updateTrackers(address voter) returns()
func (_VotingV2 *VotingV2Transactor) UpdateTrackers(opts *bind.TransactOpts, voter common.Address) (*types.Transaction, error) {
	return _VotingV2.contract.Transact(opts, "updateTrackers", voter)
}

// UpdateTrackers is a paid mutator transaction binding the contract method 0xae467fda.
//
// Solidity: function updateTrackers(address voter) returns()
func (_VotingV2 *VotingV2Session) UpdateTrackers(voter common.Address) (*types.Transaction, error) {
	return _VotingV2.Contract.UpdateTrackers(&_VotingV2.TransactOpts, voter)
}

// UpdateTrackers is a paid mutator transaction binding the contract method 0xae467fda.
//
// Solidity: function updateTrackers(address voter) returns()
func (_VotingV2 *VotingV2TransactorSession) UpdateTrackers(voter common.Address) (*types.Transaction, error) {
	return _VotingV2.Contract.UpdateTrackers(&_VotingV2.TransactOpts, voter)
}

// UpdateTrackersRange is a paid mutator transaction binding the contract method 0xfaf92a3f.
//
// Solidity: function updateTrackersRange(address voter, uint64 maxTraversals) returns()
func (_VotingV2 *VotingV2Transactor) UpdateTrackersRange(opts *bind.TransactOpts, voter common.Address, maxTraversals uint64) (*types.Transaction, error) {
	return _VotingV2.contract.Transact(opts, "updateTrackersRange", voter, maxTraversals)
}

// UpdateTrackersRange is a paid mutator transaction binding the contract method 0xfaf92a3f.
//
// Solidity: function updateTrackersRange(address voter, uint64 maxTraversals) returns()
func (_VotingV2 *VotingV2Session) UpdateTrackersRange(voter common.Address, maxTraversals uint64) (*types.Transaction, error) {
	return _VotingV2.Contract.UpdateTrackersRange(&_VotingV2.TransactOpts, voter, maxTraversals)
}

// UpdateTrackersRange is a paid mutator transaction binding the contract method 0xfaf92a3f.
//
// Solidity: function updateTrackersRange(address voter, uint64 maxTraversals) returns()
func (_VotingV2 *VotingV2TransactorSession) UpdateTrackersRange(voter common.Address, maxTraversals uint64) (*types.Transaction, error) {
	return _VotingV2.Contract.UpdateTrackersRange(&_VotingV2.TransactOpts, voter, maxTraversals)
}

// WithdrawAndRestake is a paid mutator transaction binding the contract method 0xe835e343.
//
// Solidity: function withdrawAndRestake() returns(uint128)
func (_VotingV2 *VotingV2Transactor) WithdrawAndRestake(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VotingV2.contract.Transact(opts, "withdrawAndRestake")
}

// WithdrawAndRestake is a paid mutator transaction binding the contract method 0xe835e343.
//
// Solidity: function withdrawAndRestake() returns(uint128)
func (_VotingV2 *VotingV2Session) WithdrawAndRestake() (*types.Transaction, error) {
	return _VotingV2.Contract.WithdrawAndRestake(&_VotingV2.TransactOpts)
}

// WithdrawAndRestake is a paid mutator transaction binding the contract method 0xe835e343.
//
// Solidity: function withdrawAndRestake() returns(uint128)
func (_VotingV2 *VotingV2TransactorSession) WithdrawAndRestake() (*types.Transaction, error) {
	return _VotingV2.Contract.WithdrawAndRestake(&_VotingV2.TransactOpts)
}

// WithdrawRewards is a paid mutator transaction binding the contract method 0xc7b8981c.
//
// Solidity: function withdrawRewards() returns(uint128)
func (_VotingV2 *VotingV2Transactor) WithdrawRewards(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VotingV2.contract.Transact(opts, "withdrawRewards")
}

// WithdrawRewards is a paid mutator transaction binding the contract method 0xc7b8981c.
//
// Solidity: function withdrawRewards() returns(uint128)
func (_VotingV2 *VotingV2Session) WithdrawRewards() (*types.Transaction, error) {
	return _VotingV2.Contract.WithdrawRewards(&_VotingV2.TransactOpts)
}

// WithdrawRewards is a paid mutator transaction binding the contract method 0xc7b8981c.
//
// Solidity: function withdrawRewards() returns(uint128)
func (_VotingV2 *VotingV2TransactorSession) WithdrawRewards() (*types.Transaction, error) {
	return _VotingV2.Contract.WithdrawRewards(&_VotingV2.TransactOpts)
}

// VotingV2DelegateSetIterator is returned from FilterDelegateSet and is used to iterate over the raw logs and unpacked data for DelegateSet events raised by the VotingV2 contract.
type VotingV2DelegateSetIterator struct {
	Event *VotingV2DelegateSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *VotingV2DelegateSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VotingV2DelegateSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(VotingV2DelegateSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *VotingV2DelegateSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VotingV2DelegateSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VotingV2DelegateSet represents a DelegateSet event raised by the VotingV2 contract.
type VotingV2DelegateSet struct {
	Delegator common.Address
	Delegate  common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterDelegateSet is a free log retrieval operation binding the contract event 0x6ee10e9ed4d6ce9742703a498707862f4b00f1396a87195eb93267b3d7983981.
//
// Solidity: event DelegateSet(address indexed delegator, address indexed delegate)
func (_VotingV2 *VotingV2Filterer) FilterDelegateSet(opts *bind.FilterOpts, delegator []common.Address, delegate []common.Address) (*VotingV2DelegateSetIterator, error) {

	var delegatorRule []interface{}
	for _, delegatorItem := range delegator {
		delegatorRule = append(delegatorRule, delegatorItem)
	}
	var delegateRule []interface{}
	for _, delegateItem := range delegate {
		delegateRule = append(delegateRule, delegateItem)
	}

	logs, sub, err := _VotingV2.contract.FilterLogs(opts, "DelegateSet", delegatorRule, delegateRule)
	if err != nil {
		return nil, err
	}
	return &VotingV2DelegateSetIterator{contract: _VotingV2.contract, event: "DelegateSet", logs: logs, sub: sub}, nil
}

// WatchDelegateSet is a free log subscription operation binding the contract event 0x6ee10e9ed4d6ce9742703a498707862f4b00f1396a87195eb93267b3d7983981.
//
// Solidity: event DelegateSet(address indexed delegator, address indexed delegate)
func (_VotingV2 *VotingV2Filterer) WatchDelegateSet(opts *bind.WatchOpts, sink chan<- *VotingV2DelegateSet, delegator []common.Address, delegate []common.Address) (event.Subscription, error) {

	var delegatorRule []interface{}
	for _, delegatorItem := range delegator {
		delegatorRule = append(delegatorRule, delegatorItem)
	}
	var delegateRule []interface{}
	for _, delegateItem := range delegate {
		delegateRule = append(delegateRule, delegateItem)
	}

	logs, sub, err := _VotingV2.contract.WatchLogs(opts, "DelegateSet", delegatorRule, delegateRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VotingV2DelegateSet)
				if err := _VotingV2.contract.UnpackLog(event, "DelegateSet", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseDelegateSet is a log parse operation binding the contract event 0x6ee10e9ed4d6ce9742703a498707862f4b00f1396a87195eb93267b3d7983981.
//
// Solidity: event DelegateSet(address indexed delegator, address indexed delegate)
func (_VotingV2 *VotingV2Filterer) ParseDelegateSet(log types.Log) (*VotingV2DelegateSet, error) {
	event := new(VotingV2DelegateSet)
	if err := _VotingV2.contract.UnpackLog(event, "DelegateSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VotingV2DelegatorSetIterator is returned from FilterDelegatorSet and is used to iterate over the raw logs and unpacked data for DelegatorSet events raised by the VotingV2 contract.
type VotingV2DelegatorSetIterator struct {
	Event *VotingV2DelegatorSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *VotingV2DelegatorSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VotingV2DelegatorSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(VotingV2DelegatorSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *VotingV2DelegatorSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VotingV2DelegatorSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VotingV2DelegatorSet represents a DelegatorSet event raised by the VotingV2 contract.
type VotingV2DelegatorSet struct {
	Delegate  common.Address
	Delegator common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterDelegatorSet is a free log retrieval operation binding the contract event 0xd53d434a82fef5b73423a464db0bb3e4c0bfa1b2f7fe991c8c62c6adbf9bbb09.
//
// Solidity: event DelegatorSet(address indexed delegate, address indexed delegator)
func (_VotingV2 *VotingV2Filterer) FilterDelegatorSet(opts *bind.FilterOpts, delegate []common.Address, delegator []common.Address) (*VotingV2DelegatorSetIterator, error) {

	var delegateRule []interface{}
	for _, delegateItem := range delegate {
		delegateRule = append(delegateRule, delegateItem)
	}
	var delegatorRule []interface{}
	for _, delegatorItem := range delegator {
		delegatorRule = append(delegatorRule, delegatorItem)
	}

	logs, sub, err := _VotingV2.contract.FilterLogs(opts, "DelegatorSet", delegateRule, delegatorRule)
	if err != nil {
		return nil, err
	}
	return &VotingV2DelegatorSetIterator{contract: _VotingV2.contract, event: "DelegatorSet", logs: logs, sub: sub}, nil
}

// WatchDelegatorSet is a free log subscription operation binding the contract event 0xd53d434a82fef5b73423a464db0bb3e4c0bfa1b2f7fe991c8c62c6adbf9bbb09.
//
// Solidity: event DelegatorSet(address indexed delegate, address indexed delegator)
func (_VotingV2 *VotingV2Filterer) WatchDelegatorSet(opts *bind.WatchOpts, sink chan<- *VotingV2DelegatorSet, delegate []common.Address, delegator []common.Address) (event.Subscription, error) {

	var delegateRule []interface{}
	for _, delegateItem := range delegate {
		delegateRule = append(delegateRule, delegateItem)
	}
	var delegatorRule []interface{}
	for _, delegatorItem := range delegator {
		delegatorRule = append(delegatorRule, delegatorItem)
	}

	logs, sub, err := _VotingV2.contract.WatchLogs(opts, "DelegatorSet", delegateRule, delegatorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VotingV2DelegatorSet)
				if err := _VotingV2.contract.UnpackLog(event, "DelegatorSet", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseDelegatorSet is a log parse operation binding the contract event 0xd53d434a82fef5b73423a464db0bb3e4c0bfa1b2f7fe991c8c62c6adbf9bbb09.
//
// Solidity: event DelegatorSet(address indexed delegate, address indexed delegator)
func (_VotingV2 *VotingV2Filterer) ParseDelegatorSet(log types.Log) (*VotingV2DelegatorSet, error) {
	event := new(VotingV2DelegatorSet)
	if err := _VotingV2.contract.UnpackLog(event, "DelegatorSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VotingV2EncryptedVoteIterator is returned from FilterEncryptedVote and is used to iterate over the raw logs and unpacked data for EncryptedVote events raised by the VotingV2 contract.
type VotingV2EncryptedVoteIterator struct {
	Event *VotingV2EncryptedVote // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *VotingV2EncryptedVoteIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VotingV2EncryptedVote)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(VotingV2EncryptedVote)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *VotingV2EncryptedVoteIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VotingV2EncryptedVoteIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VotingV2EncryptedVote represents a EncryptedVote event raised by the VotingV2 contract.
type VotingV2EncryptedVote struct {
	Caller        common.Address
	RoundId       uint32
	Identifier    [32]byte
	Time          *big.Int
	AncillaryData []byte
	EncryptedVote []byte
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterEncryptedVote is a free log retrieval operation binding the contract event 0x8022192bcf69f9acab6286405c558cbcf8900605e5b2e6ebf3db5a28c57f0d56.
//
// Solidity: event EncryptedVote(address indexed caller, uint32 indexed roundId, bytes32 indexed identifier, uint256 time, bytes ancillaryData, bytes encryptedVote)
func (_VotingV2 *VotingV2Filterer) FilterEncryptedVote(opts *bind.FilterOpts, caller []common.Address, roundId []uint32, identifier [][32]byte) (*VotingV2EncryptedVoteIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var roundIdRule []interface{}
	for _, roundIdItem := range roundId {
		roundIdRule = append(roundIdRule, roundIdItem)
	}
	var identifierRule []interface{}
	for _, identifierItem := range identifier {
		identifierRule = append(identifierRule, identifierItem)
	}

	logs, sub, err := _VotingV2.contract.FilterLogs(opts, "EncryptedVote", callerRule, roundIdRule, identifierRule)
	if err != nil {
		return nil, err
	}
	return &VotingV2EncryptedVoteIterator{contract: _VotingV2.contract, event: "EncryptedVote", logs: logs, sub: sub}, nil
}

// WatchEncryptedVote is a free log subscription operation binding the contract event 0x8022192bcf69f9acab6286405c558cbcf8900605e5b2e6ebf3db5a28c57f0d56.
//
// Solidity: event EncryptedVote(address indexed caller, uint32 indexed roundId, bytes32 indexed identifier, uint256 time, bytes ancillaryData, bytes encryptedVote)
func (_VotingV2 *VotingV2Filterer) WatchEncryptedVote(opts *bind.WatchOpts, sink chan<- *VotingV2EncryptedVote, caller []common.Address, roundId []uint32, identifier [][32]byte) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var roundIdRule []interface{}
	for _, roundIdItem := range roundId {
		roundIdRule = append(roundIdRule, roundIdItem)
	}
	var identifierRule []interface{}
	for _, identifierItem := range identifier {
		identifierRule = append(identifierRule, identifierItem)
	}

	logs, sub, err := _VotingV2.contract.WatchLogs(opts, "EncryptedVote", callerRule, roundIdRule, identifierRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VotingV2EncryptedVote)
				if err := _VotingV2.contract.UnpackLog(event, "EncryptedVote", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseEncryptedVote is a log parse operation binding the contract event 0x8022192bcf69f9acab6286405c558cbcf8900605e5b2e6ebf3db5a28c57f0d56.
//
// Solidity: event EncryptedVote(address indexed caller, uint32 indexed roundId, bytes32 indexed identifier, uint256 time, bytes ancillaryData, bytes encryptedVote)
func (_VotingV2 *VotingV2Filterer) ParseEncryptedVote(log types.Log) (*VotingV2EncryptedVote, error) {
	event := new(VotingV2EncryptedVote)
	if err := _VotingV2.contract.UnpackLog(event, "EncryptedVote", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VotingV2ExecutedUnstakeIterator is returned from FilterExecutedUnstake and is used to iterate over the raw logs and unpacked data for ExecutedUnstake events raised by the VotingV2 contract.
type VotingV2ExecutedUnstakeIterator struct {
	Event *VotingV2ExecutedUnstake // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *VotingV2ExecutedUnstakeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VotingV2ExecutedUnstake)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(VotingV2ExecutedUnstake)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *VotingV2ExecutedUnstakeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VotingV2ExecutedUnstakeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VotingV2ExecutedUnstake represents a ExecutedUnstake event raised by the VotingV2 contract.
type VotingV2ExecutedUnstake struct {
	Voter      common.Address
	TokensSent *big.Int
	VoterStake *big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterExecutedUnstake is a free log retrieval operation binding the contract event 0x9fd690f29df8ed7998d3c24676930128627d860ddd2eb9afede588dd7d607a77.
//
// Solidity: event ExecutedUnstake(address indexed voter, uint128 tokensSent, uint128 voterStake)
func (_VotingV2 *VotingV2Filterer) FilterExecutedUnstake(opts *bind.FilterOpts, voter []common.Address) (*VotingV2ExecutedUnstakeIterator, error) {

	var voterRule []interface{}
	for _, voterItem := range voter {
		voterRule = append(voterRule, voterItem)
	}

	logs, sub, err := _VotingV2.contract.FilterLogs(opts, "ExecutedUnstake", voterRule)
	if err != nil {
		return nil, err
	}
	return &VotingV2ExecutedUnstakeIterator{contract: _VotingV2.contract, event: "ExecutedUnstake", logs: logs, sub: sub}, nil
}

// WatchExecutedUnstake is a free log subscription operation binding the contract event 0x9fd690f29df8ed7998d3c24676930128627d860ddd2eb9afede588dd7d607a77.
//
// Solidity: event ExecutedUnstake(address indexed voter, uint128 tokensSent, uint128 voterStake)
func (_VotingV2 *VotingV2Filterer) WatchExecutedUnstake(opts *bind.WatchOpts, sink chan<- *VotingV2ExecutedUnstake, voter []common.Address) (event.Subscription, error) {

	var voterRule []interface{}
	for _, voterItem := range voter {
		voterRule = append(voterRule, voterItem)
	}

	logs, sub, err := _VotingV2.contract.WatchLogs(opts, "ExecutedUnstake", voterRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VotingV2ExecutedUnstake)
				if err := _VotingV2.contract.UnpackLog(event, "ExecutedUnstake", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseExecutedUnstake is a log parse operation binding the contract event 0x9fd690f29df8ed7998d3c24676930128627d860ddd2eb9afede588dd7d607a77.
//
// Solidity: event ExecutedUnstake(address indexed voter, uint128 tokensSent, uint128 voterStake)
func (_VotingV2 *VotingV2Filterer) ParseExecutedUnstake(log types.Log) (*VotingV2ExecutedUnstake, error) {
	event := new(VotingV2ExecutedUnstake)
	if err := _VotingV2.contract.UnpackLog(event, "ExecutedUnstake", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VotingV2GatAndSpatChangedIterator is returned from FilterGatAndSpatChanged and is used to iterate over the raw logs and unpacked data for GatAndSpatChanged events raised by the VotingV2 contract.
type VotingV2GatAndSpatChangedIterator struct {
	Event *VotingV2GatAndSpatChanged // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *VotingV2GatAndSpatChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VotingV2GatAndSpatChanged)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(VotingV2GatAndSpatChanged)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *VotingV2GatAndSpatChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VotingV2GatAndSpatChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VotingV2GatAndSpatChanged represents a GatAndSpatChanged event raised by the VotingV2 contract.
type VotingV2GatAndSpatChanged struct {
	NewGat  *big.Int
	NewSpat uint64
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterGatAndSpatChanged is a free log retrieval operation binding the contract event 0xd861e8dcf18f9080f620dc69fcc716305a60e2861c5a32ac1602c86ee36fe855.
//
// Solidity: event GatAndSpatChanged(uint128 newGat, uint64 newSpat)
func (_VotingV2 *VotingV2Filterer) FilterGatAndSpatChanged(opts *bind.FilterOpts) (*VotingV2GatAndSpatChangedIterator, error) {

	logs, sub, err := _VotingV2.contract.FilterLogs(opts, "GatAndSpatChanged")
	if err != nil {
		return nil, err
	}
	return &VotingV2GatAndSpatChangedIterator{contract: _VotingV2.contract, event: "GatAndSpatChanged", logs: logs, sub: sub}, nil
}

// WatchGatAndSpatChanged is a free log subscription operation binding the contract event 0xd861e8dcf18f9080f620dc69fcc716305a60e2861c5a32ac1602c86ee36fe855.
//
// Solidity: event GatAndSpatChanged(uint128 newGat, uint64 newSpat)
func (_VotingV2 *VotingV2Filterer) WatchGatAndSpatChanged(opts *bind.WatchOpts, sink chan<- *VotingV2GatAndSpatChanged) (event.Subscription, error) {

	logs, sub, err := _VotingV2.contract.WatchLogs(opts, "GatAndSpatChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VotingV2GatAndSpatChanged)
				if err := _VotingV2.contract.UnpackLog(event, "GatAndSpatChanged", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseGatAndSpatChanged is a log parse operation binding the contract event 0xd861e8dcf18f9080f620dc69fcc716305a60e2861c5a32ac1602c86ee36fe855.
//
// Solidity: event GatAndSpatChanged(uint128 newGat, uint64 newSpat)
func (_VotingV2 *VotingV2Filterer) ParseGatAndSpatChanged(log types.Log) (*VotingV2GatAndSpatChanged, error) {
	event := new(VotingV2GatAndSpatChanged)
	if err := _VotingV2.contract.UnpackLog(event, "GatAndSpatChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VotingV2MaxRequestsPerRoundChangedIterator is returned from FilterMaxRequestsPerRoundChanged and is used to iterate over the raw logs and unpacked data for MaxRequestsPerRoundChanged events raised by the VotingV2 contract.
type VotingV2MaxRequestsPerRoundChangedIterator struct {
	Event *VotingV2MaxRequestsPerRoundChanged // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *VotingV2MaxRequestsPerRoundChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VotingV2MaxRequestsPerRoundChanged)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(VotingV2MaxRequestsPerRoundChanged)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *VotingV2MaxRequestsPerRoundChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VotingV2MaxRequestsPerRoundChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VotingV2MaxRequestsPerRoundChanged represents a MaxRequestsPerRoundChanged event raised by the VotingV2 contract.
type VotingV2MaxRequestsPerRoundChanged struct {
	NewMaxRequestsPerRound uint32
	Raw                    types.Log // Blockchain specific contextual infos
}

// FilterMaxRequestsPerRoundChanged is a free log retrieval operation binding the contract event 0x090d190dd9f50016745cbd180433e60a924b2be7def43c6387393baea428c90f.
//
// Solidity: event MaxRequestsPerRoundChanged(uint32 newMaxRequestsPerRound)
func (_VotingV2 *VotingV2Filterer) FilterMaxRequestsPerRoundChanged(opts *bind.FilterOpts) (*VotingV2MaxRequestsPerRoundChangedIterator, error) {

	logs, sub, err := _VotingV2.contract.FilterLogs(opts, "MaxRequestsPerRoundChanged")
	if err != nil {
		return nil, err
	}
	return &VotingV2MaxRequestsPerRoundChangedIterator{contract: _VotingV2.contract, event: "MaxRequestsPerRoundChanged", logs: logs, sub: sub}, nil
}

// WatchMaxRequestsPerRoundChanged is a free log subscription operation binding the contract event 0x090d190dd9f50016745cbd180433e60a924b2be7def43c6387393baea428c90f.
//
// Solidity: event MaxRequestsPerRoundChanged(uint32 newMaxRequestsPerRound)
func (_VotingV2 *VotingV2Filterer) WatchMaxRequestsPerRoundChanged(opts *bind.WatchOpts, sink chan<- *VotingV2MaxRequestsPerRoundChanged) (event.Subscription, error) {

	logs, sub, err := _VotingV2.contract.WatchLogs(opts, "MaxRequestsPerRoundChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VotingV2MaxRequestsPerRoundChanged)
				if err := _VotingV2.contract.UnpackLog(event, "MaxRequestsPerRoundChanged", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseMaxRequestsPerRoundChanged is a log parse operation binding the contract event 0x090d190dd9f50016745cbd180433e60a924b2be7def43c6387393baea428c90f.
//
// Solidity: event MaxRequestsPerRoundChanged(uint32 newMaxRequestsPerRound)
func (_VotingV2 *VotingV2Filterer) ParseMaxRequestsPerRoundChanged(log types.Log) (*VotingV2MaxRequestsPerRoundChanged, error) {
	event := new(VotingV2MaxRequestsPerRoundChanged)
	if err := _VotingV2.contract.UnpackLog(event, "MaxRequestsPerRoundChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VotingV2MaxRollsChangedIterator is returned from FilterMaxRollsChanged and is used to iterate over the raw logs and unpacked data for MaxRollsChanged events raised by the VotingV2 contract.
type VotingV2MaxRollsChangedIterator struct {
	Event *VotingV2MaxRollsChanged // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *VotingV2MaxRollsChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VotingV2MaxRollsChanged)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(VotingV2MaxRollsChanged)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *VotingV2MaxRollsChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VotingV2MaxRollsChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VotingV2MaxRollsChanged represents a MaxRollsChanged event raised by the VotingV2 contract.
type VotingV2MaxRollsChanged struct {
	NewMaxRolls uint32
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterMaxRollsChanged is a free log retrieval operation binding the contract event 0x0829bfed4f020a78f59e6791d74e5c8030e9e91da439755d3dc22e6b531499e2.
//
// Solidity: event MaxRollsChanged(uint32 newMaxRolls)
func (_VotingV2 *VotingV2Filterer) FilterMaxRollsChanged(opts *bind.FilterOpts) (*VotingV2MaxRollsChangedIterator, error) {

	logs, sub, err := _VotingV2.contract.FilterLogs(opts, "MaxRollsChanged")
	if err != nil {
		return nil, err
	}
	return &VotingV2MaxRollsChangedIterator{contract: _VotingV2.contract, event: "MaxRollsChanged", logs: logs, sub: sub}, nil
}

// WatchMaxRollsChanged is a free log subscription operation binding the contract event 0x0829bfed4f020a78f59e6791d74e5c8030e9e91da439755d3dc22e6b531499e2.
//
// Solidity: event MaxRollsChanged(uint32 newMaxRolls)
func (_VotingV2 *VotingV2Filterer) WatchMaxRollsChanged(opts *bind.WatchOpts, sink chan<- *VotingV2MaxRollsChanged) (event.Subscription, error) {

	logs, sub, err := _VotingV2.contract.WatchLogs(opts, "MaxRollsChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VotingV2MaxRollsChanged)
				if err := _VotingV2.contract.UnpackLog(event, "MaxRollsChanged", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseMaxRollsChanged is a log parse operation binding the contract event 0x0829bfed4f020a78f59e6791d74e5c8030e9e91da439755d3dc22e6b531499e2.
//
// Solidity: event MaxRollsChanged(uint32 newMaxRolls)
func (_VotingV2 *VotingV2Filterer) ParseMaxRollsChanged(log types.Log) (*VotingV2MaxRollsChanged, error) {
	event := new(VotingV2MaxRollsChanged)
	if err := _VotingV2.contract.UnpackLog(event, "MaxRollsChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VotingV2OwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the VotingV2 contract.
type VotingV2OwnershipTransferredIterator struct {
	Event *VotingV2OwnershipTransferred // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *VotingV2OwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VotingV2OwnershipTransferred)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(VotingV2OwnershipTransferred)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *VotingV2OwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VotingV2OwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VotingV2OwnershipTransferred represents a OwnershipTransferred event raised by the VotingV2 contract.
type VotingV2OwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_VotingV2 *VotingV2Filterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*VotingV2OwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _VotingV2.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &VotingV2OwnershipTransferredIterator{contract: _VotingV2.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_VotingV2 *VotingV2Filterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *VotingV2OwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _VotingV2.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VotingV2OwnershipTransferred)
				if err := _VotingV2.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOwnershipTransferred is a log parse operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_VotingV2 *VotingV2Filterer) ParseOwnershipTransferred(log types.Log) (*VotingV2OwnershipTransferred, error) {
	event := new(VotingV2OwnershipTransferred)
	if err := _VotingV2.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VotingV2RequestAddedIterator is returned from FilterRequestAdded and is used to iterate over the raw logs and unpacked data for RequestAdded events raised by the VotingV2 contract.
type VotingV2RequestAddedIterator struct {
	Event *VotingV2RequestAdded // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *VotingV2RequestAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VotingV2RequestAdded)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(VotingV2RequestAdded)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *VotingV2RequestAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VotingV2RequestAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VotingV2RequestAdded represents a RequestAdded event raised by the VotingV2 contract.
type VotingV2RequestAdded struct {
	Requester     common.Address
	RoundId       uint32
	Identifier    [32]byte
	Time          *big.Int
	AncillaryData []byte
	IsGovernance  bool
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterRequestAdded is a free log retrieval operation binding the contract event 0x4161f76cfc9e9ae436231be94fe49310565599b4549176e7471c5dff78abcbf1.
//
// Solidity: event RequestAdded(address indexed requester, uint32 indexed roundId, bytes32 indexed identifier, uint256 time, bytes ancillaryData, bool isGovernance)
func (_VotingV2 *VotingV2Filterer) FilterRequestAdded(opts *bind.FilterOpts, requester []common.Address, roundId []uint32, identifier [][32]byte) (*VotingV2RequestAddedIterator, error) {

	var requesterRule []interface{}
	for _, requesterItem := range requester {
		requesterRule = append(requesterRule, requesterItem)
	}
	var roundIdRule []interface{}
	for _, roundIdItem := range roundId {
		roundIdRule = append(roundIdRule, roundIdItem)
	}
	var identifierRule []interface{}
	for _, identifierItem := range identifier {
		identifierRule = append(identifierRule, identifierItem)
	}

	logs, sub, err := _VotingV2.contract.FilterLogs(opts, "RequestAdded", requesterRule, roundIdRule, identifierRule)
	if err != nil {
		return nil, err
	}
	return &VotingV2RequestAddedIterator{contract: _VotingV2.contract, event: "RequestAdded", logs: logs, sub: sub}, nil
}

// WatchRequestAdded is a free log subscription operation binding the contract event 0x4161f76cfc9e9ae436231be94fe49310565599b4549176e7471c5dff78abcbf1.
//
// Solidity: event RequestAdded(address indexed requester, uint32 indexed roundId, bytes32 indexed identifier, uint256 time, bytes ancillaryData, bool isGovernance)
func (_VotingV2 *VotingV2Filterer) WatchRequestAdded(opts *bind.WatchOpts, sink chan<- *VotingV2RequestAdded, requester []common.Address, roundId []uint32, identifier [][32]byte) (event.Subscription, error) {

	var requesterRule []interface{}
	for _, requesterItem := range requester {
		requesterRule = append(requesterRule, requesterItem)
	}
	var roundIdRule []interface{}
	for _, roundIdItem := range roundId {
		roundIdRule = append(roundIdRule, roundIdItem)
	}
	var identifierRule []interface{}
	for _, identifierItem := range identifier {
		identifierRule = append(identifierRule, identifierItem)
	}

	logs, sub, err := _VotingV2.contract.WatchLogs(opts, "RequestAdded", requesterRule, roundIdRule, identifierRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VotingV2RequestAdded)
				if err := _VotingV2.contract.UnpackLog(event, "RequestAdded", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRequestAdded is a log parse operation binding the contract event 0x4161f76cfc9e9ae436231be94fe49310565599b4549176e7471c5dff78abcbf1.
//
// Solidity: event RequestAdded(address indexed requester, uint32 indexed roundId, bytes32 indexed identifier, uint256 time, bytes ancillaryData, bool isGovernance)
func (_VotingV2 *VotingV2Filterer) ParseRequestAdded(log types.Log) (*VotingV2RequestAdded, error) {
	event := new(VotingV2RequestAdded)
	if err := _VotingV2.contract.UnpackLog(event, "RequestAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VotingV2RequestDeletedIterator is returned from FilterRequestDeleted and is used to iterate over the raw logs and unpacked data for RequestDeleted events raised by the VotingV2 contract.
type VotingV2RequestDeletedIterator struct {
	Event *VotingV2RequestDeleted // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *VotingV2RequestDeletedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VotingV2RequestDeleted)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(VotingV2RequestDeleted)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *VotingV2RequestDeletedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VotingV2RequestDeletedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VotingV2RequestDeleted represents a RequestDeleted event raised by the VotingV2 contract.
type VotingV2RequestDeleted struct {
	Identifier    [32]byte
	Time          *big.Int
	AncillaryData []byte
	RollCount     uint32
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterRequestDeleted is a free log retrieval operation binding the contract event 0xa7e3c5db97e015fde8037bfb8af6f4acb1dd04850d34e181cb31c63ab58a068d.
//
// Solidity: event RequestDeleted(bytes32 indexed identifier, uint256 indexed time, bytes ancillaryData, uint32 rollCount)
func (_VotingV2 *VotingV2Filterer) FilterRequestDeleted(opts *bind.FilterOpts, identifier [][32]byte, time []*big.Int) (*VotingV2RequestDeletedIterator, error) {

	var identifierRule []interface{}
	for _, identifierItem := range identifier {
		identifierRule = append(identifierRule, identifierItem)
	}
	var timeRule []interface{}
	for _, timeItem := range time {
		timeRule = append(timeRule, timeItem)
	}

	logs, sub, err := _VotingV2.contract.FilterLogs(opts, "RequestDeleted", identifierRule, timeRule)
	if err != nil {
		return nil, err
	}
	return &VotingV2RequestDeletedIterator{contract: _VotingV2.contract, event: "RequestDeleted", logs: logs, sub: sub}, nil
}

// WatchRequestDeleted is a free log subscription operation binding the contract event 0xa7e3c5db97e015fde8037bfb8af6f4acb1dd04850d34e181cb31c63ab58a068d.
//
// Solidity: event RequestDeleted(bytes32 indexed identifier, uint256 indexed time, bytes ancillaryData, uint32 rollCount)
func (_VotingV2 *VotingV2Filterer) WatchRequestDeleted(opts *bind.WatchOpts, sink chan<- *VotingV2RequestDeleted, identifier [][32]byte, time []*big.Int) (event.Subscription, error) {

	var identifierRule []interface{}
	for _, identifierItem := range identifier {
		identifierRule = append(identifierRule, identifierItem)
	}
	var timeRule []interface{}
	for _, timeItem := range time {
		timeRule = append(timeRule, timeItem)
	}

	logs, sub, err := _VotingV2.contract.WatchLogs(opts, "RequestDeleted", identifierRule, timeRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VotingV2RequestDeleted)
				if err := _VotingV2.contract.UnpackLog(event, "RequestDeleted", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRequestDeleted is a log parse operation binding the contract event 0xa7e3c5db97e015fde8037bfb8af6f4acb1dd04850d34e181cb31c63ab58a068d.
//
// Solidity: event RequestDeleted(bytes32 indexed identifier, uint256 indexed time, bytes ancillaryData, uint32 rollCount)
func (_VotingV2 *VotingV2Filterer) ParseRequestDeleted(log types.Log) (*VotingV2RequestDeleted, error) {
	event := new(VotingV2RequestDeleted)
	if err := _VotingV2.contract.UnpackLog(event, "RequestDeleted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VotingV2RequestResolvedIterator is returned from FilterRequestResolved and is used to iterate over the raw logs and unpacked data for RequestResolved events raised by the VotingV2 contract.
type VotingV2RequestResolvedIterator struct {
	Event *VotingV2RequestResolved // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *VotingV2RequestResolvedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VotingV2RequestResolved)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(VotingV2RequestResolved)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *VotingV2RequestResolvedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VotingV2RequestResolvedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VotingV2RequestResolved represents a RequestResolved event raised by the VotingV2 contract.
type VotingV2RequestResolved struct {
	RoundId                   uint32
	ResolvedPriceRequestIndex *big.Int
	Identifier                [32]byte
	Time                      *big.Int
	AncillaryData             []byte
	Price                     *big.Int
	Raw                       types.Log // Blockchain specific contextual infos
}

// FilterRequestResolved is a free log retrieval operation binding the contract event 0x4bd654e0f2fccf397ffdd356a54802a5a7888799057ecac1ca29c523bbeb1433.
//
// Solidity: event RequestResolved(uint32 indexed roundId, uint256 indexed resolvedPriceRequestIndex, bytes32 indexed identifier, uint256 time, bytes ancillaryData, int256 price)
func (_VotingV2 *VotingV2Filterer) FilterRequestResolved(opts *bind.FilterOpts, roundId []uint32, resolvedPriceRequestIndex []*big.Int, identifier [][32]byte) (*VotingV2RequestResolvedIterator, error) {

	var roundIdRule []interface{}
	for _, roundIdItem := range roundId {
		roundIdRule = append(roundIdRule, roundIdItem)
	}
	var resolvedPriceRequestIndexRule []interface{}
	for _, resolvedPriceRequestIndexItem := range resolvedPriceRequestIndex {
		resolvedPriceRequestIndexRule = append(resolvedPriceRequestIndexRule, resolvedPriceRequestIndexItem)
	}
	var identifierRule []interface{}
	for _, identifierItem := range identifier {
		identifierRule = append(identifierRule, identifierItem)
	}

	logs, sub, err := _VotingV2.contract.FilterLogs(opts, "RequestResolved", roundIdRule, resolvedPriceRequestIndexRule, identifierRule)
	if err != nil {
		return nil, err
	}
	return &VotingV2RequestResolvedIterator{contract: _VotingV2.contract, event: "RequestResolved", logs: logs, sub: sub}, nil
}

// WatchRequestResolved is a free log subscription operation binding the contract event 0x4bd654e0f2fccf397ffdd356a54802a5a7888799057ecac1ca29c523bbeb1433.
//
// Solidity: event RequestResolved(uint32 indexed roundId, uint256 indexed resolvedPriceRequestIndex, bytes32 indexed identifier, uint256 time, bytes ancillaryData, int256 price)
func (_VotingV2 *VotingV2Filterer) WatchRequestResolved(opts *bind.WatchOpts, sink chan<- *VotingV2RequestResolved, roundId []uint32, resolvedPriceRequestIndex []*big.Int, identifier [][32]byte) (event.Subscription, error) {

	var roundIdRule []interface{}
	for _, roundIdItem := range roundId {
		roundIdRule = append(roundIdRule, roundIdItem)
	}
	var resolvedPriceRequestIndexRule []interface{}
	for _, resolvedPriceRequestIndexItem := range resolvedPriceRequestIndex {
		resolvedPriceRequestIndexRule = append(resolvedPriceRequestIndexRule, resolvedPriceRequestIndexItem)
	}
	var identifierRule []interface{}
	for _, identifierItem := range identifier {
		identifierRule = append(identifierRule, identifierItem)
	}

	logs, sub, err := _VotingV2.contract.WatchLogs(opts, "RequestResolved", roundIdRule, resolvedPriceRequestIndexRule, identifierRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VotingV2RequestResolved)
				if err := _VotingV2.contract.UnpackLog(event, "RequestResolved", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRequestResolved is a log parse operation binding the contract event 0x4bd654e0f2fccf397ffdd356a54802a5a7888799057ecac1ca29c523bbeb1433.
//
// Solidity: event RequestResolved(uint32 indexed roundId, uint256 indexed resolvedPriceRequestIndex, bytes32 indexed identifier, uint256 time, bytes ancillaryData, int256 price)
func (_VotingV2 *VotingV2Filterer) ParseRequestResolved(log types.Log) (*VotingV2RequestResolved, error) {
	event := new(VotingV2RequestResolved)
	if err := _VotingV2.contract.UnpackLog(event, "RequestResolved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VotingV2RequestRolledIterator is returned from FilterRequestRolled and is used to iterate over the raw logs and unpacked data for RequestRolled events raised by the VotingV2 contract.
type VotingV2RequestRolledIterator struct {
	Event *VotingV2RequestRolled // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *VotingV2RequestRolledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VotingV2RequestRolled)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(VotingV2RequestRolled)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *VotingV2RequestRolledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VotingV2RequestRolledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VotingV2RequestRolled represents a RequestRolled event raised by the VotingV2 contract.
type VotingV2RequestRolled struct {
	Identifier    [32]byte
	Time          *big.Int
	AncillaryData []byte
	RollCount     uint32
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterRequestRolled is a free log retrieval operation binding the contract event 0xd2015110b61cf45ac25df193536f3da3ca934752cf8612a62b74636681c25e6f.
//
// Solidity: event RequestRolled(bytes32 indexed identifier, uint256 indexed time, bytes ancillaryData, uint32 rollCount)
func (_VotingV2 *VotingV2Filterer) FilterRequestRolled(opts *bind.FilterOpts, identifier [][32]byte, time []*big.Int) (*VotingV2RequestRolledIterator, error) {

	var identifierRule []interface{}
	for _, identifierItem := range identifier {
		identifierRule = append(identifierRule, identifierItem)
	}
	var timeRule []interface{}
	for _, timeItem := range time {
		timeRule = append(timeRule, timeItem)
	}

	logs, sub, err := _VotingV2.contract.FilterLogs(opts, "RequestRolled", identifierRule, timeRule)
	if err != nil {
		return nil, err
	}
	return &VotingV2RequestRolledIterator{contract: _VotingV2.contract, event: "RequestRolled", logs: logs, sub: sub}, nil
}

// WatchRequestRolled is a free log subscription operation binding the contract event 0xd2015110b61cf45ac25df193536f3da3ca934752cf8612a62b74636681c25e6f.
//
// Solidity: event RequestRolled(bytes32 indexed identifier, uint256 indexed time, bytes ancillaryData, uint32 rollCount)
func (_VotingV2 *VotingV2Filterer) WatchRequestRolled(opts *bind.WatchOpts, sink chan<- *VotingV2RequestRolled, identifier [][32]byte, time []*big.Int) (event.Subscription, error) {

	var identifierRule []interface{}
	for _, identifierItem := range identifier {
		identifierRule = append(identifierRule, identifierItem)
	}
	var timeRule []interface{}
	for _, timeItem := range time {
		timeRule = append(timeRule, timeItem)
	}

	logs, sub, err := _VotingV2.contract.WatchLogs(opts, "RequestRolled", identifierRule, timeRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VotingV2RequestRolled)
				if err := _VotingV2.contract.UnpackLog(event, "RequestRolled", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRequestRolled is a log parse operation binding the contract event 0xd2015110b61cf45ac25df193536f3da3ca934752cf8612a62b74636681c25e6f.
//
// Solidity: event RequestRolled(bytes32 indexed identifier, uint256 indexed time, bytes ancillaryData, uint32 rollCount)
func (_VotingV2 *VotingV2Filterer) ParseRequestRolled(log types.Log) (*VotingV2RequestRolled, error) {
	event := new(VotingV2RequestRolled)
	if err := _VotingV2.contract.UnpackLog(event, "RequestRolled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VotingV2RequestedUnstakeIterator is returned from FilterRequestedUnstake and is used to iterate over the raw logs and unpacked data for RequestedUnstake events raised by the VotingV2 contract.
type VotingV2RequestedUnstakeIterator struct {
	Event *VotingV2RequestedUnstake // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *VotingV2RequestedUnstakeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VotingV2RequestedUnstake)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(VotingV2RequestedUnstake)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *VotingV2RequestedUnstakeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VotingV2RequestedUnstakeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VotingV2RequestedUnstake represents a RequestedUnstake event raised by the VotingV2 contract.
type VotingV2RequestedUnstake struct {
	Voter       common.Address
	Amount      *big.Int
	UnstakeTime uint64
	VoterStake  *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterRequestedUnstake is a free log retrieval operation binding the contract event 0xec15715d5901584d30b89ba136df7de31ab6062f3ab46577eccc76e6a810109b.
//
// Solidity: event RequestedUnstake(address indexed voter, uint128 amount, uint64 unstakeTime, uint128 voterStake)
func (_VotingV2 *VotingV2Filterer) FilterRequestedUnstake(opts *bind.FilterOpts, voter []common.Address) (*VotingV2RequestedUnstakeIterator, error) {

	var voterRule []interface{}
	for _, voterItem := range voter {
		voterRule = append(voterRule, voterItem)
	}

	logs, sub, err := _VotingV2.contract.FilterLogs(opts, "RequestedUnstake", voterRule)
	if err != nil {
		return nil, err
	}
	return &VotingV2RequestedUnstakeIterator{contract: _VotingV2.contract, event: "RequestedUnstake", logs: logs, sub: sub}, nil
}

// WatchRequestedUnstake is a free log subscription operation binding the contract event 0xec15715d5901584d30b89ba136df7de31ab6062f3ab46577eccc76e6a810109b.
//
// Solidity: event RequestedUnstake(address indexed voter, uint128 amount, uint64 unstakeTime, uint128 voterStake)
func (_VotingV2 *VotingV2Filterer) WatchRequestedUnstake(opts *bind.WatchOpts, sink chan<- *VotingV2RequestedUnstake, voter []common.Address) (event.Subscription, error) {

	var voterRule []interface{}
	for _, voterItem := range voter {
		voterRule = append(voterRule, voterItem)
	}

	logs, sub, err := _VotingV2.contract.WatchLogs(opts, "RequestedUnstake", voterRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VotingV2RequestedUnstake)
				if err := _VotingV2.contract.UnpackLog(event, "RequestedUnstake", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRequestedUnstake is a log parse operation binding the contract event 0xec15715d5901584d30b89ba136df7de31ab6062f3ab46577eccc76e6a810109b.
//
// Solidity: event RequestedUnstake(address indexed voter, uint128 amount, uint64 unstakeTime, uint128 voterStake)
func (_VotingV2 *VotingV2Filterer) ParseRequestedUnstake(log types.Log) (*VotingV2RequestedUnstake, error) {
	event := new(VotingV2RequestedUnstake)
	if err := _VotingV2.contract.UnpackLog(event, "RequestedUnstake", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VotingV2SetNewEmissionRateIterator is returned from FilterSetNewEmissionRate and is used to iterate over the raw logs and unpacked data for SetNewEmissionRate events raised by the VotingV2 contract.
type VotingV2SetNewEmissionRateIterator struct {
	Event *VotingV2SetNewEmissionRate // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *VotingV2SetNewEmissionRateIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VotingV2SetNewEmissionRate)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(VotingV2SetNewEmissionRate)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *VotingV2SetNewEmissionRateIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VotingV2SetNewEmissionRateIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VotingV2SetNewEmissionRate represents a SetNewEmissionRate event raised by the VotingV2 contract.
type VotingV2SetNewEmissionRate struct {
	NewEmissionRate *big.Int
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterSetNewEmissionRate is a free log retrieval operation binding the contract event 0x3eab7e83bfb7802f97538786ad0102d2403e5cc5df974ad4b22415fa1c285bb5.
//
// Solidity: event SetNewEmissionRate(uint128 newEmissionRate)
func (_VotingV2 *VotingV2Filterer) FilterSetNewEmissionRate(opts *bind.FilterOpts) (*VotingV2SetNewEmissionRateIterator, error) {

	logs, sub, err := _VotingV2.contract.FilterLogs(opts, "SetNewEmissionRate")
	if err != nil {
		return nil, err
	}
	return &VotingV2SetNewEmissionRateIterator{contract: _VotingV2.contract, event: "SetNewEmissionRate", logs: logs, sub: sub}, nil
}

// WatchSetNewEmissionRate is a free log subscription operation binding the contract event 0x3eab7e83bfb7802f97538786ad0102d2403e5cc5df974ad4b22415fa1c285bb5.
//
// Solidity: event SetNewEmissionRate(uint128 newEmissionRate)
func (_VotingV2 *VotingV2Filterer) WatchSetNewEmissionRate(opts *bind.WatchOpts, sink chan<- *VotingV2SetNewEmissionRate) (event.Subscription, error) {

	logs, sub, err := _VotingV2.contract.WatchLogs(opts, "SetNewEmissionRate")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VotingV2SetNewEmissionRate)
				if err := _VotingV2.contract.UnpackLog(event, "SetNewEmissionRate", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseSetNewEmissionRate is a log parse operation binding the contract event 0x3eab7e83bfb7802f97538786ad0102d2403e5cc5df974ad4b22415fa1c285bb5.
//
// Solidity: event SetNewEmissionRate(uint128 newEmissionRate)
func (_VotingV2 *VotingV2Filterer) ParseSetNewEmissionRate(log types.Log) (*VotingV2SetNewEmissionRate, error) {
	event := new(VotingV2SetNewEmissionRate)
	if err := _VotingV2.contract.UnpackLog(event, "SetNewEmissionRate", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VotingV2SetNewUnstakeCoolDownIterator is returned from FilterSetNewUnstakeCoolDown and is used to iterate over the raw logs and unpacked data for SetNewUnstakeCoolDown events raised by the VotingV2 contract.
type VotingV2SetNewUnstakeCoolDownIterator struct {
	Event *VotingV2SetNewUnstakeCoolDown // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *VotingV2SetNewUnstakeCoolDownIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VotingV2SetNewUnstakeCoolDown)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(VotingV2SetNewUnstakeCoolDown)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *VotingV2SetNewUnstakeCoolDownIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VotingV2SetNewUnstakeCoolDownIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VotingV2SetNewUnstakeCoolDown represents a SetNewUnstakeCoolDown event raised by the VotingV2 contract.
type VotingV2SetNewUnstakeCoolDown struct {
	NewUnstakeCoolDown uint64
	Raw                types.Log // Blockchain specific contextual infos
}

// FilterSetNewUnstakeCoolDown is a free log retrieval operation binding the contract event 0x10e59e3b9ff68682729e90bdcd40b15e99bbd231ff3e15c2354d2fe80ab220f5.
//
// Solidity: event SetNewUnstakeCoolDown(uint64 newUnstakeCoolDown)
func (_VotingV2 *VotingV2Filterer) FilterSetNewUnstakeCoolDown(opts *bind.FilterOpts) (*VotingV2SetNewUnstakeCoolDownIterator, error) {

	logs, sub, err := _VotingV2.contract.FilterLogs(opts, "SetNewUnstakeCoolDown")
	if err != nil {
		return nil, err
	}
	return &VotingV2SetNewUnstakeCoolDownIterator{contract: _VotingV2.contract, event: "SetNewUnstakeCoolDown", logs: logs, sub: sub}, nil
}

// WatchSetNewUnstakeCoolDown is a free log subscription operation binding the contract event 0x10e59e3b9ff68682729e90bdcd40b15e99bbd231ff3e15c2354d2fe80ab220f5.
//
// Solidity: event SetNewUnstakeCoolDown(uint64 newUnstakeCoolDown)
func (_VotingV2 *VotingV2Filterer) WatchSetNewUnstakeCoolDown(opts *bind.WatchOpts, sink chan<- *VotingV2SetNewUnstakeCoolDown) (event.Subscription, error) {

	logs, sub, err := _VotingV2.contract.WatchLogs(opts, "SetNewUnstakeCoolDown")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VotingV2SetNewUnstakeCoolDown)
				if err := _VotingV2.contract.UnpackLog(event, "SetNewUnstakeCoolDown", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseSetNewUnstakeCoolDown is a log parse operation binding the contract event 0x10e59e3b9ff68682729e90bdcd40b15e99bbd231ff3e15c2354d2fe80ab220f5.
//
// Solidity: event SetNewUnstakeCoolDown(uint64 newUnstakeCoolDown)
func (_VotingV2 *VotingV2Filterer) ParseSetNewUnstakeCoolDown(log types.Log) (*VotingV2SetNewUnstakeCoolDown, error) {
	event := new(VotingV2SetNewUnstakeCoolDown)
	if err := _VotingV2.contract.UnpackLog(event, "SetNewUnstakeCoolDown", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VotingV2SlashingLibraryChangedIterator is returned from FilterSlashingLibraryChanged and is used to iterate over the raw logs and unpacked data for SlashingLibraryChanged events raised by the VotingV2 contract.
type VotingV2SlashingLibraryChangedIterator struct {
	Event *VotingV2SlashingLibraryChanged // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *VotingV2SlashingLibraryChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VotingV2SlashingLibraryChanged)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(VotingV2SlashingLibraryChanged)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *VotingV2SlashingLibraryChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VotingV2SlashingLibraryChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VotingV2SlashingLibraryChanged represents a SlashingLibraryChanged event raised by the VotingV2 contract.
type VotingV2SlashingLibraryChanged struct {
	NewAddress common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterSlashingLibraryChanged is a free log retrieval operation binding the contract event 0x580323edadd37236d7d0b0e26f8cc826c4b06b8ffbe8709e93ea321ff7e25c20.
//
// Solidity: event SlashingLibraryChanged(address newAddress)
func (_VotingV2 *VotingV2Filterer) FilterSlashingLibraryChanged(opts *bind.FilterOpts) (*VotingV2SlashingLibraryChangedIterator, error) {

	logs, sub, err := _VotingV2.contract.FilterLogs(opts, "SlashingLibraryChanged")
	if err != nil {
		return nil, err
	}
	return &VotingV2SlashingLibraryChangedIterator{contract: _VotingV2.contract, event: "SlashingLibraryChanged", logs: logs, sub: sub}, nil
}

// WatchSlashingLibraryChanged is a free log subscription operation binding the contract event 0x580323edadd37236d7d0b0e26f8cc826c4b06b8ffbe8709e93ea321ff7e25c20.
//
// Solidity: event SlashingLibraryChanged(address newAddress)
func (_VotingV2 *VotingV2Filterer) WatchSlashingLibraryChanged(opts *bind.WatchOpts, sink chan<- *VotingV2SlashingLibraryChanged) (event.Subscription, error) {

	logs, sub, err := _VotingV2.contract.WatchLogs(opts, "SlashingLibraryChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VotingV2SlashingLibraryChanged)
				if err := _VotingV2.contract.UnpackLog(event, "SlashingLibraryChanged", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseSlashingLibraryChanged is a log parse operation binding the contract event 0x580323edadd37236d7d0b0e26f8cc826c4b06b8ffbe8709e93ea321ff7e25c20.
//
// Solidity: event SlashingLibraryChanged(address newAddress)
func (_VotingV2 *VotingV2Filterer) ParseSlashingLibraryChanged(log types.Log) (*VotingV2SlashingLibraryChanged, error) {
	event := new(VotingV2SlashingLibraryChanged)
	if err := _VotingV2.contract.UnpackLog(event, "SlashingLibraryChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VotingV2StakedIterator is returned from FilterStaked and is used to iterate over the raw logs and unpacked data for Staked events raised by the VotingV2 contract.
type VotingV2StakedIterator struct {
	Event *VotingV2Staked // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *VotingV2StakedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VotingV2Staked)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(VotingV2Staked)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *VotingV2StakedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VotingV2StakedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VotingV2Staked represents a Staked event raised by the VotingV2 contract.
type VotingV2Staked struct {
	Voter               common.Address
	From                common.Address
	Amount              *big.Int
	VoterStake          *big.Int
	VoterPendingUnstake *big.Int
	CumulativeStake     *big.Int
	Raw                 types.Log // Blockchain specific contextual infos
}

// FilterStaked is a free log retrieval operation binding the contract event 0x0e983752ad07bb2e762ddb9eaa4032ab0e801c8420f689a069a4a47f813c7631.
//
// Solidity: event Staked(address indexed voter, address indexed from, uint128 amount, uint128 voterStake, uint128 voterPendingUnstake, uint128 cumulativeStake)
func (_VotingV2 *VotingV2Filterer) FilterStaked(opts *bind.FilterOpts, voter []common.Address, from []common.Address) (*VotingV2StakedIterator, error) {

	var voterRule []interface{}
	for _, voterItem := range voter {
		voterRule = append(voterRule, voterItem)
	}
	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}

	logs, sub, err := _VotingV2.contract.FilterLogs(opts, "Staked", voterRule, fromRule)
	if err != nil {
		return nil, err
	}
	return &VotingV2StakedIterator{contract: _VotingV2.contract, event: "Staked", logs: logs, sub: sub}, nil
}

// WatchStaked is a free log subscription operation binding the contract event 0x0e983752ad07bb2e762ddb9eaa4032ab0e801c8420f689a069a4a47f813c7631.
//
// Solidity: event Staked(address indexed voter, address indexed from, uint128 amount, uint128 voterStake, uint128 voterPendingUnstake, uint128 cumulativeStake)
func (_VotingV2 *VotingV2Filterer) WatchStaked(opts *bind.WatchOpts, sink chan<- *VotingV2Staked, voter []common.Address, from []common.Address) (event.Subscription, error) {

	var voterRule []interface{}
	for _, voterItem := range voter {
		voterRule = append(voterRule, voterItem)
	}
	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}

	logs, sub, err := _VotingV2.contract.WatchLogs(opts, "Staked", voterRule, fromRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VotingV2Staked)
				if err := _VotingV2.contract.UnpackLog(event, "Staked", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseStaked is a log parse operation binding the contract event 0x0e983752ad07bb2e762ddb9eaa4032ab0e801c8420f689a069a4a47f813c7631.
//
// Solidity: event Staked(address indexed voter, address indexed from, uint128 amount, uint128 voterStake, uint128 voterPendingUnstake, uint128 cumulativeStake)
func (_VotingV2 *VotingV2Filterer) ParseStaked(log types.Log) (*VotingV2Staked, error) {
	event := new(VotingV2Staked)
	if err := _VotingV2.contract.UnpackLog(event, "Staked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VotingV2UpdatedRewardIterator is returned from FilterUpdatedReward and is used to iterate over the raw logs and unpacked data for UpdatedReward events raised by the VotingV2 contract.
type VotingV2UpdatedRewardIterator struct {
	Event *VotingV2UpdatedReward // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *VotingV2UpdatedRewardIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VotingV2UpdatedReward)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(VotingV2UpdatedReward)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *VotingV2UpdatedRewardIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VotingV2UpdatedRewardIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VotingV2UpdatedReward represents a UpdatedReward event raised by the VotingV2 contract.
type VotingV2UpdatedReward struct {
	Voter          common.Address
	NewReward      *big.Int
	LastUpdateTime uint64
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterUpdatedReward is a free log retrieval operation binding the contract event 0x089eaf6122e2e81603e99f1664c6f997c5696063a26c2eabf93b4663a22001b1.
//
// Solidity: event UpdatedReward(address indexed voter, uint128 newReward, uint64 lastUpdateTime)
func (_VotingV2 *VotingV2Filterer) FilterUpdatedReward(opts *bind.FilterOpts, voter []common.Address) (*VotingV2UpdatedRewardIterator, error) {

	var voterRule []interface{}
	for _, voterItem := range voter {
		voterRule = append(voterRule, voterItem)
	}

	logs, sub, err := _VotingV2.contract.FilterLogs(opts, "UpdatedReward", voterRule)
	if err != nil {
		return nil, err
	}
	return &VotingV2UpdatedRewardIterator{contract: _VotingV2.contract, event: "UpdatedReward", logs: logs, sub: sub}, nil
}

// WatchUpdatedReward is a free log subscription operation binding the contract event 0x089eaf6122e2e81603e99f1664c6f997c5696063a26c2eabf93b4663a22001b1.
//
// Solidity: event UpdatedReward(address indexed voter, uint128 newReward, uint64 lastUpdateTime)
func (_VotingV2 *VotingV2Filterer) WatchUpdatedReward(opts *bind.WatchOpts, sink chan<- *VotingV2UpdatedReward, voter []common.Address) (event.Subscription, error) {

	var voterRule []interface{}
	for _, voterItem := range voter {
		voterRule = append(voterRule, voterItem)
	}

	logs, sub, err := _VotingV2.contract.WatchLogs(opts, "UpdatedReward", voterRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VotingV2UpdatedReward)
				if err := _VotingV2.contract.UnpackLog(event, "UpdatedReward", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseUpdatedReward is a log parse operation binding the contract event 0x089eaf6122e2e81603e99f1664c6f997c5696063a26c2eabf93b4663a22001b1.
//
// Solidity: event UpdatedReward(address indexed voter, uint128 newReward, uint64 lastUpdateTime)
func (_VotingV2 *VotingV2Filterer) ParseUpdatedReward(log types.Log) (*VotingV2UpdatedReward, error) {
	event := new(VotingV2UpdatedReward)
	if err := _VotingV2.contract.UnpackLog(event, "UpdatedReward", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VotingV2VoteCommittedIterator is returned from FilterVoteCommitted and is used to iterate over the raw logs and unpacked data for VoteCommitted events raised by the VotingV2 contract.
type VotingV2VoteCommittedIterator struct {
	Event *VotingV2VoteCommitted // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *VotingV2VoteCommittedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VotingV2VoteCommitted)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(VotingV2VoteCommitted)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *VotingV2VoteCommittedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VotingV2VoteCommittedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VotingV2VoteCommitted represents a VoteCommitted event raised by the VotingV2 contract.
type VotingV2VoteCommitted struct {
	Voter         common.Address
	Caller        common.Address
	RoundId       uint32
	Identifier    [32]byte
	Time          *big.Int
	AncillaryData []byte
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterVoteCommitted is a free log retrieval operation binding the contract event 0xcb3360a5c92f7310d655266c30a450dae6323bc9773aad5959198ed60a03111b.
//
// Solidity: event VoteCommitted(address indexed voter, address indexed caller, uint32 roundId, bytes32 indexed identifier, uint256 time, bytes ancillaryData)
func (_VotingV2 *VotingV2Filterer) FilterVoteCommitted(opts *bind.FilterOpts, voter []common.Address, caller []common.Address, identifier [][32]byte) (*VotingV2VoteCommittedIterator, error) {

	var voterRule []interface{}
	for _, voterItem := range voter {
		voterRule = append(voterRule, voterItem)
	}
	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}

	var identifierRule []interface{}
	for _, identifierItem := range identifier {
		identifierRule = append(identifierRule, identifierItem)
	}

	logs, sub, err := _VotingV2.contract.FilterLogs(opts, "VoteCommitted", voterRule, callerRule, identifierRule)
	if err != nil {
		return nil, err
	}
	return &VotingV2VoteCommittedIterator{contract: _VotingV2.contract, event: "VoteCommitted", logs: logs, sub: sub}, nil
}

// WatchVoteCommitted is a free log subscription operation binding the contract event 0xcb3360a5c92f7310d655266c30a450dae6323bc9773aad5959198ed60a03111b.
//
// Solidity: event VoteCommitted(address indexed voter, address indexed caller, uint32 roundId, bytes32 indexed identifier, uint256 time, bytes ancillaryData)
func (_VotingV2 *VotingV2Filterer) WatchVoteCommitted(opts *bind.WatchOpts, sink chan<- *VotingV2VoteCommitted, voter []common.Address, caller []common.Address, identifier [][32]byte) (event.Subscription, error) {

	var voterRule []interface{}
	for _, voterItem := range voter {
		voterRule = append(voterRule, voterItem)
	}
	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}

	var identifierRule []interface{}
	for _, identifierItem := range identifier {
		identifierRule = append(identifierRule, identifierItem)
	}

	logs, sub, err := _VotingV2.contract.WatchLogs(opts, "VoteCommitted", voterRule, callerRule, identifierRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VotingV2VoteCommitted)
				if err := _VotingV2.contract.UnpackLog(event, "VoteCommitted", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseVoteCommitted is a log parse operation binding the contract event 0xcb3360a5c92f7310d655266c30a450dae6323bc9773aad5959198ed60a03111b.
//
// Solidity: event VoteCommitted(address indexed voter, address indexed caller, uint32 roundId, bytes32 indexed identifier, uint256 time, bytes ancillaryData)
func (_VotingV2 *VotingV2Filterer) ParseVoteCommitted(log types.Log) (*VotingV2VoteCommitted, error) {
	event := new(VotingV2VoteCommitted)
	if err := _VotingV2.contract.UnpackLog(event, "VoteCommitted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VotingV2VoteRevealedIterator is returned from FilterVoteRevealed and is used to iterate over the raw logs and unpacked data for VoteRevealed events raised by the VotingV2 contract.
type VotingV2VoteRevealedIterator struct {
	Event *VotingV2VoteRevealed // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *VotingV2VoteRevealedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VotingV2VoteRevealed)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(VotingV2VoteRevealed)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *VotingV2VoteRevealedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VotingV2VoteRevealedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VotingV2VoteRevealed represents a VoteRevealed event raised by the VotingV2 contract.
type VotingV2VoteRevealed struct {
	Voter         common.Address
	Caller        common.Address
	RoundId       uint32
	Identifier    [32]byte
	Time          *big.Int
	AncillaryData []byte
	Price         *big.Int
	NumTokens     *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterVoteRevealed is a free log retrieval operation binding the contract event 0x97fd2ce926defea5c438a5e8084209a81af5ad8539d8198af200a52e0b7b374c.
//
// Solidity: event VoteRevealed(address indexed voter, address indexed caller, uint32 roundId, bytes32 indexed identifier, uint256 time, bytes ancillaryData, int256 price, uint128 numTokens)
func (_VotingV2 *VotingV2Filterer) FilterVoteRevealed(opts *bind.FilterOpts, voter []common.Address, caller []common.Address, identifier [][32]byte) (*VotingV2VoteRevealedIterator, error) {

	var voterRule []interface{}
	for _, voterItem := range voter {
		voterRule = append(voterRule, voterItem)
	}
	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}

	var identifierRule []interface{}
	for _, identifierItem := range identifier {
		identifierRule = append(identifierRule, identifierItem)
	}

	logs, sub, err := _VotingV2.contract.FilterLogs(opts, "VoteRevealed", voterRule, callerRule, identifierRule)
	if err != nil {
		return nil, err
	}
	return &VotingV2VoteRevealedIterator{contract: _VotingV2.contract, event: "VoteRevealed", logs: logs, sub: sub}, nil
}

// WatchVoteRevealed is a free log subscription operation binding the contract event 0x97fd2ce926defea5c438a5e8084209a81af5ad8539d8198af200a52e0b7b374c.
//
// Solidity: event VoteRevealed(address indexed voter, address indexed caller, uint32 roundId, bytes32 indexed identifier, uint256 time, bytes ancillaryData, int256 price, uint128 numTokens)
func (_VotingV2 *VotingV2Filterer) WatchVoteRevealed(opts *bind.WatchOpts, sink chan<- *VotingV2VoteRevealed, voter []common.Address, caller []common.Address, identifier [][32]byte) (event.Subscription, error) {

	var voterRule []interface{}
	for _, voterItem := range voter {
		voterRule = append(voterRule, voterItem)
	}
	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}

	var identifierRule []interface{}
	for _, identifierItem := range identifier {
		identifierRule = append(identifierRule, identifierItem)
	}

	logs, sub, err := _VotingV2.contract.WatchLogs(opts, "VoteRevealed", voterRule, callerRule, identifierRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VotingV2VoteRevealed)
				if err := _VotingV2.contract.UnpackLog(event, "VoteRevealed", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseVoteRevealed is a log parse operation binding the contract event 0x97fd2ce926defea5c438a5e8084209a81af5ad8539d8198af200a52e0b7b374c.
//
// Solidity: event VoteRevealed(address indexed voter, address indexed caller, uint32 roundId, bytes32 indexed identifier, uint256 time, bytes ancillaryData, int256 price, uint128 numTokens)
func (_VotingV2 *VotingV2Filterer) ParseVoteRevealed(log types.Log) (*VotingV2VoteRevealed, error) {
	event := new(VotingV2VoteRevealed)
	if err := _VotingV2.contract.UnpackLog(event, "VoteRevealed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VotingV2VoterSlashAppliedIterator is returned from FilterVoterSlashApplied and is used to iterate over the raw logs and unpacked data for VoterSlashApplied events raised by the VotingV2 contract.
type VotingV2VoterSlashAppliedIterator struct {
	Event *VotingV2VoterSlashApplied // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *VotingV2VoterSlashAppliedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VotingV2VoterSlashApplied)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(VotingV2VoterSlashApplied)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *VotingV2VoterSlashAppliedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VotingV2VoterSlashAppliedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VotingV2VoterSlashApplied represents a VoterSlashApplied event raised by the VotingV2 contract.
type VotingV2VoterSlashApplied struct {
	Voter         common.Address
	SlashedTokens *big.Int
	PostStake     *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterVoterSlashApplied is a free log retrieval operation binding the contract event 0xc2be4e0100330100d6f985214474331aa8f1a686d719540c9951cf4463640e6a.
//
// Solidity: event VoterSlashApplied(address indexed voter, int128 slashedTokens, uint128 postStake)
func (_VotingV2 *VotingV2Filterer) FilterVoterSlashApplied(opts *bind.FilterOpts, voter []common.Address) (*VotingV2VoterSlashAppliedIterator, error) {

	var voterRule []interface{}
	for _, voterItem := range voter {
		voterRule = append(voterRule, voterItem)
	}

	logs, sub, err := _VotingV2.contract.FilterLogs(opts, "VoterSlashApplied", voterRule)
	if err != nil {
		return nil, err
	}
	return &VotingV2VoterSlashAppliedIterator{contract: _VotingV2.contract, event: "VoterSlashApplied", logs: logs, sub: sub}, nil
}

// WatchVoterSlashApplied is a free log subscription operation binding the contract event 0xc2be4e0100330100d6f985214474331aa8f1a686d719540c9951cf4463640e6a.
//
// Solidity: event VoterSlashApplied(address indexed voter, int128 slashedTokens, uint128 postStake)
func (_VotingV2 *VotingV2Filterer) WatchVoterSlashApplied(opts *bind.WatchOpts, sink chan<- *VotingV2VoterSlashApplied, voter []common.Address) (event.Subscription, error) {

	var voterRule []interface{}
	for _, voterItem := range voter {
		voterRule = append(voterRule, voterItem)
	}

	logs, sub, err := _VotingV2.contract.WatchLogs(opts, "VoterSlashApplied", voterRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VotingV2VoterSlashApplied)
				if err := _VotingV2.contract.UnpackLog(event, "VoterSlashApplied", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseVoterSlashApplied is a log parse operation binding the contract event 0xc2be4e0100330100d6f985214474331aa8f1a686d719540c9951cf4463640e6a.
//
// Solidity: event VoterSlashApplied(address indexed voter, int128 slashedTokens, uint128 postStake)
func (_VotingV2 *VotingV2Filterer) ParseVoterSlashApplied(log types.Log) (*VotingV2VoterSlashApplied, error) {
	event := new(VotingV2VoterSlashApplied)
	if err := _VotingV2.contract.UnpackLog(event, "VoterSlashApplied", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VotingV2VoterSlashedIterator is returned from FilterVoterSlashed and is used to iterate over the raw logs and unpacked data for VoterSlashed events raised by the VotingV2 contract.
type VotingV2VoterSlashedIterator struct {
	Event *VotingV2VoterSlashed // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *VotingV2VoterSlashedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VotingV2VoterSlashed)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(VotingV2VoterSlashed)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *VotingV2VoterSlashedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VotingV2VoterSlashedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VotingV2VoterSlashed represents a VoterSlashed event raised by the VotingV2 contract.
type VotingV2VoterSlashed struct {
	Voter         common.Address
	RequestIndex  *big.Int
	SlashedTokens *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterVoterSlashed is a free log retrieval operation binding the contract event 0x593cc9e8b5c7ffeda8064388c1503e9d80ca1c3e39c9943b87ea17702962c18a.
//
// Solidity: event VoterSlashed(address indexed voter, uint256 indexed requestIndex, int128 slashedTokens)
func (_VotingV2 *VotingV2Filterer) FilterVoterSlashed(opts *bind.FilterOpts, voter []common.Address, requestIndex []*big.Int) (*VotingV2VoterSlashedIterator, error) {

	var voterRule []interface{}
	for _, voterItem := range voter {
		voterRule = append(voterRule, voterItem)
	}
	var requestIndexRule []interface{}
	for _, requestIndexItem := range requestIndex {
		requestIndexRule = append(requestIndexRule, requestIndexItem)
	}

	logs, sub, err := _VotingV2.contract.FilterLogs(opts, "VoterSlashed", voterRule, requestIndexRule)
	if err != nil {
		return nil, err
	}
	return &VotingV2VoterSlashedIterator{contract: _VotingV2.contract, event: "VoterSlashed", logs: logs, sub: sub}, nil
}

// WatchVoterSlashed is a free log subscription operation binding the contract event 0x593cc9e8b5c7ffeda8064388c1503e9d80ca1c3e39c9943b87ea17702962c18a.
//
// Solidity: event VoterSlashed(address indexed voter, uint256 indexed requestIndex, int128 slashedTokens)
func (_VotingV2 *VotingV2Filterer) WatchVoterSlashed(opts *bind.WatchOpts, sink chan<- *VotingV2VoterSlashed, voter []common.Address, requestIndex []*big.Int) (event.Subscription, error) {

	var voterRule []interface{}
	for _, voterItem := range voter {
		voterRule = append(voterRule, voterItem)
	}
	var requestIndexRule []interface{}
	for _, requestIndexItem := range requestIndex {
		requestIndexRule = append(requestIndexRule, requestIndexItem)
	}

	logs, sub, err := _VotingV2.contract.WatchLogs(opts, "VoterSlashed", voterRule, requestIndexRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VotingV2VoterSlashed)
				if err := _VotingV2.contract.UnpackLog(event, "VoterSlashed", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseVoterSlashed is a log parse operation binding the contract event 0x593cc9e8b5c7ffeda8064388c1503e9d80ca1c3e39c9943b87ea17702962c18a.
//
// Solidity: event VoterSlashed(address indexed voter, uint256 indexed requestIndex, int128 slashedTokens)
func (_VotingV2 *VotingV2Filterer) ParseVoterSlashed(log types.Log) (*VotingV2VoterSlashed, error) {
	event := new(VotingV2VoterSlashed)
	if err := _VotingV2.contract.UnpackLog(event, "VoterSlashed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VotingV2VotingContractMigratedIterator is returned from FilterVotingContractMigrated and is used to iterate over the raw logs and unpacked data for VotingContractMigrated events raised by the VotingV2 contract.
type VotingV2VotingContractMigratedIterator struct {
	Event *VotingV2VotingContractMigrated // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *VotingV2VotingContractMigratedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VotingV2VotingContractMigrated)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(VotingV2VotingContractMigrated)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *VotingV2VotingContractMigratedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VotingV2VotingContractMigratedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VotingV2VotingContractMigrated represents a VotingContractMigrated event raised by the VotingV2 contract.
type VotingV2VotingContractMigrated struct {
	NewAddress common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterVotingContractMigrated is a free log retrieval operation binding the contract event 0x9e5f613685b823c3e4ed3730b578e2faa46dd779218416602a56a80c39573315.
//
// Solidity: event VotingContractMigrated(address newAddress)
func (_VotingV2 *VotingV2Filterer) FilterVotingContractMigrated(opts *bind.FilterOpts) (*VotingV2VotingContractMigratedIterator, error) {

	logs, sub, err := _VotingV2.contract.FilterLogs(opts, "VotingContractMigrated")
	if err != nil {
		return nil, err
	}
	return &VotingV2VotingContractMigratedIterator{contract: _VotingV2.contract, event: "VotingContractMigrated", logs: logs, sub: sub}, nil
}

// WatchVotingContractMigrated is a free log subscription operation binding the contract event 0x9e5f613685b823c3e4ed3730b578e2faa46dd779218416602a56a80c39573315.
//
// Solidity: event VotingContractMigrated(address newAddress)
func (_VotingV2 *VotingV2Filterer) WatchVotingContractMigrated(opts *bind.WatchOpts, sink chan<- *VotingV2VotingContractMigrated) (event.Subscription, error) {

	logs, sub, err := _VotingV2.contract.WatchLogs(opts, "VotingContractMigrated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VotingV2VotingContractMigrated)
				if err := _VotingV2.contract.UnpackLog(event, "VotingContractMigrated", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseVotingContractMigrated is a log parse operation binding the contract event 0x9e5f613685b823c3e4ed3730b578e2faa46dd779218416602a56a80c39573315.
//
// Solidity: event VotingContractMigrated(address newAddress)
func (_VotingV2 *VotingV2Filterer) ParseVotingContractMigrated(log types.Log) (*VotingV2VotingContractMigrated, error) {
	event := new(VotingV2VotingContractMigrated)
	if err := _VotingV2.contract.UnpackLog(event, "VotingContractMigrated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VotingV2WithdrawnRewardsIterator is returned from FilterWithdrawnRewards and is used to iterate over the raw logs and unpacked data for WithdrawnRewards events raised by the VotingV2 contract.
type VotingV2WithdrawnRewardsIterator struct {
	Event *VotingV2WithdrawnRewards // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *VotingV2WithdrawnRewardsIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VotingV2WithdrawnRewards)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(VotingV2WithdrawnRewards)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *VotingV2WithdrawnRewardsIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VotingV2WithdrawnRewardsIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VotingV2WithdrawnRewards represents a WithdrawnRewards event raised by the VotingV2 contract.
type VotingV2WithdrawnRewards struct {
	Voter           common.Address
	Delegate        common.Address
	TokensWithdrawn *big.Int
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterWithdrawnRewards is a free log retrieval operation binding the contract event 0x75bb656594d0ab329fd042518b5cbae77549fe759ec5bcb5de79ff5536d9fabc.
//
// Solidity: event WithdrawnRewards(address indexed voter, address indexed delegate, uint128 tokensWithdrawn)
func (_VotingV2 *VotingV2Filterer) FilterWithdrawnRewards(opts *bind.FilterOpts, voter []common.Address, delegate []common.Address) (*VotingV2WithdrawnRewardsIterator, error) {

	var voterRule []interface{}
	for _, voterItem := range voter {
		voterRule = append(voterRule, voterItem)
	}
	var delegateRule []interface{}
	for _, delegateItem := range delegate {
		delegateRule = append(delegateRule, delegateItem)
	}

	logs, sub, err := _VotingV2.contract.FilterLogs(opts, "WithdrawnRewards", voterRule, delegateRule)
	if err != nil {
		return nil, err
	}
	return &VotingV2WithdrawnRewardsIterator{contract: _VotingV2.contract, event: "WithdrawnRewards", logs: logs, sub: sub}, nil
}

// WatchWithdrawnRewards is a free log subscription operation binding the contract event 0x75bb656594d0ab329fd042518b5cbae77549fe759ec5bcb5de79ff5536d9fabc.
//
// Solidity: event WithdrawnRewards(address indexed voter, address indexed delegate, uint128 tokensWithdrawn)
func (_VotingV2 *VotingV2Filterer) WatchWithdrawnRewards(opts *bind.WatchOpts, sink chan<- *VotingV2WithdrawnRewards, voter []common.Address, delegate []common.Address) (event.Subscription, error) {

	var voterRule []interface{}
	for _, voterItem := range voter {
		voterRule = append(voterRule, voterItem)
	}
	var delegateRule []interface{}
	for _, delegateItem := range delegate {
		delegateRule = append(delegateRule, delegateItem)
	}

	logs, sub, err := _VotingV2.contract.WatchLogs(opts, "WithdrawnRewards", voterRule, delegateRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VotingV2WithdrawnRewards)
				if err := _VotingV2.contract.UnpackLog(event, "WithdrawnRewards", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseWithdrawnRewards is a log parse operation binding the contract event 0x75bb656594d0ab329fd042518b5cbae77549fe759ec5bcb5de79ff5536d9fabc.
//
// Solidity: event WithdrawnRewards(address indexed voter, address indexed delegate, uint128 tokensWithdrawn)
func (_VotingV2 *VotingV2Filterer) ParseWithdrawnRewards(log types.Log) (*VotingV2WithdrawnRewards, error) {
	event := new(VotingV2WithdrawnRewards)
	if err := _VotingV2.contract.UnpackLog(event, "WithdrawnRewards", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
