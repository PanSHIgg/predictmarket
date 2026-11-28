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

// UmaQuestionData is an auto generated low-level Go binding around an user-defined struct.
type UmaQuestionData struct {
	RequestTimestamp             *big.Int
	Reward                       *big.Int
	ProposalBond                 *big.Int
	Liveness                     *big.Int
	EmergencyResolutionTimestamp *big.Int
	Resolved                     bool
	Paused                       bool
	Reset                        bool
	Refund                       bool
	RewardToken                  common.Address
	Creator                      common.Address
	AncillaryData                []byte
}

// MarketUmaCtfAdapterMetaData contains all meta data concerning the MarketUmaCtfAdapter contract.
var MarketUmaCtfAdapterMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[{\"name\":\"ctf_\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"finder\",\"type\":\"address\",\"internalType\":\"contractIUmaFinder\"},{\"name\":\"emergencyAdmin_\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"negativeRisk_\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"EMERGENCY_SAFETY_PERIOD\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"MAX_ANCILLARY_DATA\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"YES_OR_NO_IDENTIFIER\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"closeTimes\",\"inputs\":[{\"name\":\"questionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"collateralWhitelist\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIUmaCollateralWhitelist\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"ctf\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"emergencyAdmin\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"emergencyResolve\",\"inputs\":[{\"name\":\"questionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"payouts\",\"type\":\"uint256[]\",\"internalType\":\"uint256[]\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"flag\",\"inputs\":[{\"name\":\"questionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"getExpectedPayouts\",\"inputs\":[{\"name\":\"questionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256[]\",\"internalType\":\"uint256[]\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getQuestion\",\"inputs\":[{\"name\":\"questionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"tuple\",\"internalType\":\"structUmaQuestionData\",\"components\":[{\"name\":\"requestTimestamp\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"reward\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"proposalBond\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"liveness\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"emergencyResolutionTimestamp\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"resolved\",\"type\":\"bool\",\"internalType\":\"bool\"},{\"name\":\"paused\",\"type\":\"bool\",\"internalType\":\"bool\"},{\"name\":\"reset\",\"type\":\"bool\",\"internalType\":\"bool\"},{\"name\":\"refund\",\"type\":\"bool\",\"internalType\":\"bool\"},{\"name\":\"rewardToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"creator\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"ancillaryData\",\"type\":\"bytes\",\"internalType\":\"bytes\"}]}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"initialize\",\"inputs\":[{\"name\":\"ancillaryData\",\"type\":\"bytes\",\"internalType\":\"bytes\"},{\"name\":\"rewardToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"reward\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"proposalBond\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"liveness\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"closeTime\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"outputs\":[{\"name\":\"questionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"isAdmin\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"isFlagged\",\"inputs\":[{\"name\":\"questionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"isInitialized\",\"inputs\":[{\"name\":\"questionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"negativeRisk\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"optimisticOracle\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIOptimisticOracleV2\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"priceDisputed\",\"inputs\":[{\"name\":\"identifier\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"timestamp\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"ancillaryData\",\"type\":\"bytes\",\"internalType\":\"bytes\"},{\"name\":\"refundedReward\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"priceProposed\",\"inputs\":[{\"name\":\"identifier\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"timestamp\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"ancillaryData\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"ready\",\"inputs\":[{\"name\":\"questionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"resolve\",\"inputs\":[{\"name\":\"questionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"unflag\",\"inputs\":[{\"name\":\"questionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"event\",\"name\":\"InvalidPriceRetried\",\"inputs\":[{\"name\":\"questionId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"price\",\"type\":\"int256\",\"indexed\":false,\"internalType\":\"int256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"QuestionEmergencyResolved\",\"inputs\":[{\"name\":\"questionId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"payouts\",\"type\":\"uint256[]\",\"indexed\":false,\"internalType\":\"uint256[]\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"QuestionFlagged\",\"inputs\":[{\"name\":\"questionId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"emergencyResolutionTimestamp\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"QuestionInitialized\",\"inputs\":[{\"name\":\"questionId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"requestTimestamp\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"creator\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"QuestionReset\",\"inputs\":[{\"name\":\"questionId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"requestTimestamp\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"QuestionResolved\",\"inputs\":[{\"name\":\"questionId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"price\",\"type\":\"int256\",\"indexed\":false,\"internalType\":\"int256\"},{\"name\":\"payouts\",\"type\":\"uint256[]\",\"indexed\":false,\"internalType\":\"uint256[]\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"QuestionUnflagged\",\"inputs\":[{\"name\":\"questionId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"Flagged\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"Initialized\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidAncillaryData\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidConfiguration\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidOOPrice\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidOracleRequest\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidPayouts\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"MarketOpen\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"NotFlagged\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"NotInitialized\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"NotOptimisticOracle\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"NotReadyToResolve\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"Paused\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"PriceNotAvailable\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"Resolved\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"SafetyPeriodNotPassed\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"Unauthorized\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"UnsupportedToken\",\"inputs\":[]}]",
}

// MarketUmaCtfAdapterABI is the input ABI used to generate the binding from.
// Deprecated: Use MarketUmaCtfAdapterMetaData.ABI instead.
var MarketUmaCtfAdapterABI = MarketUmaCtfAdapterMetaData.ABI

// MarketUmaCtfAdapter is an auto generated Go binding around an Ethereum contract.
type MarketUmaCtfAdapter struct {
	MarketUmaCtfAdapterCaller     // Read-only binding to the contract
	MarketUmaCtfAdapterTransactor // Write-only binding to the contract
	MarketUmaCtfAdapterFilterer   // Log filterer for contract events
}

// MarketUmaCtfAdapterCaller is an auto generated read-only Go binding around an Ethereum contract.
type MarketUmaCtfAdapterCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MarketUmaCtfAdapterTransactor is an auto generated write-only Go binding around an Ethereum contract.
type MarketUmaCtfAdapterTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MarketUmaCtfAdapterFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type MarketUmaCtfAdapterFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MarketUmaCtfAdapterSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type MarketUmaCtfAdapterSession struct {
	Contract     *MarketUmaCtfAdapter // Generic contract binding to set the session for
	CallOpts     bind.CallOpts        // Call options to use throughout this session
	TransactOpts bind.TransactOpts    // Transaction auth options to use throughout this session
}

// MarketUmaCtfAdapterCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type MarketUmaCtfAdapterCallerSession struct {
	Contract *MarketUmaCtfAdapterCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts              // Call options to use throughout this session
}

// MarketUmaCtfAdapterTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type MarketUmaCtfAdapterTransactorSession struct {
	Contract     *MarketUmaCtfAdapterTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts              // Transaction auth options to use throughout this session
}

// MarketUmaCtfAdapterRaw is an auto generated low-level Go binding around an Ethereum contract.
type MarketUmaCtfAdapterRaw struct {
	Contract *MarketUmaCtfAdapter // Generic contract binding to access the raw methods on
}

// MarketUmaCtfAdapterCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type MarketUmaCtfAdapterCallerRaw struct {
	Contract *MarketUmaCtfAdapterCaller // Generic read-only contract binding to access the raw methods on
}

// MarketUmaCtfAdapterTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type MarketUmaCtfAdapterTransactorRaw struct {
	Contract *MarketUmaCtfAdapterTransactor // Generic write-only contract binding to access the raw methods on
}

// NewMarketUmaCtfAdapter creates a new instance of MarketUmaCtfAdapter, bound to a specific deployed contract.
func NewMarketUmaCtfAdapter(address common.Address, backend bind.ContractBackend) (*MarketUmaCtfAdapter, error) {
	contract, err := bindMarketUmaCtfAdapter(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &MarketUmaCtfAdapter{MarketUmaCtfAdapterCaller: MarketUmaCtfAdapterCaller{contract: contract}, MarketUmaCtfAdapterTransactor: MarketUmaCtfAdapterTransactor{contract: contract}, MarketUmaCtfAdapterFilterer: MarketUmaCtfAdapterFilterer{contract: contract}}, nil
}

// NewMarketUmaCtfAdapterCaller creates a new read-only instance of MarketUmaCtfAdapter, bound to a specific deployed contract.
func NewMarketUmaCtfAdapterCaller(address common.Address, caller bind.ContractCaller) (*MarketUmaCtfAdapterCaller, error) {
	contract, err := bindMarketUmaCtfAdapter(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &MarketUmaCtfAdapterCaller{contract: contract}, nil
}

// NewMarketUmaCtfAdapterTransactor creates a new write-only instance of MarketUmaCtfAdapter, bound to a specific deployed contract.
func NewMarketUmaCtfAdapterTransactor(address common.Address, transactor bind.ContractTransactor) (*MarketUmaCtfAdapterTransactor, error) {
	contract, err := bindMarketUmaCtfAdapter(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &MarketUmaCtfAdapterTransactor{contract: contract}, nil
}

// NewMarketUmaCtfAdapterFilterer creates a new log filterer instance of MarketUmaCtfAdapter, bound to a specific deployed contract.
func NewMarketUmaCtfAdapterFilterer(address common.Address, filterer bind.ContractFilterer) (*MarketUmaCtfAdapterFilterer, error) {
	contract, err := bindMarketUmaCtfAdapter(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &MarketUmaCtfAdapterFilterer{contract: contract}, nil
}

// bindMarketUmaCtfAdapter binds a generic wrapper to an already deployed contract.
func bindMarketUmaCtfAdapter(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := MarketUmaCtfAdapterMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _MarketUmaCtfAdapter.Contract.MarketUmaCtfAdapterCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MarketUmaCtfAdapter.Contract.MarketUmaCtfAdapterTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _MarketUmaCtfAdapter.Contract.MarketUmaCtfAdapterTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _MarketUmaCtfAdapter.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MarketUmaCtfAdapter.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _MarketUmaCtfAdapter.Contract.contract.Transact(opts, method, params...)
}

// EMERGENCYSAFETYPERIOD is a free data retrieval call binding the contract method 0x1cfaeaaf.
//
// Solidity: function EMERGENCY_SAFETY_PERIOD() view returns(uint256)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterCaller) EMERGENCYSAFETYPERIOD(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MarketUmaCtfAdapter.contract.Call(opts, &out, "EMERGENCY_SAFETY_PERIOD")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// EMERGENCYSAFETYPERIOD is a free data retrieval call binding the contract method 0x1cfaeaaf.
//
// Solidity: function EMERGENCY_SAFETY_PERIOD() view returns(uint256)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterSession) EMERGENCYSAFETYPERIOD() (*big.Int, error) {
	return _MarketUmaCtfAdapter.Contract.EMERGENCYSAFETYPERIOD(&_MarketUmaCtfAdapter.CallOpts)
}

// EMERGENCYSAFETYPERIOD is a free data retrieval call binding the contract method 0x1cfaeaaf.
//
// Solidity: function EMERGENCY_SAFETY_PERIOD() view returns(uint256)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterCallerSession) EMERGENCYSAFETYPERIOD() (*big.Int, error) {
	return _MarketUmaCtfAdapter.Contract.EMERGENCYSAFETYPERIOD(&_MarketUmaCtfAdapter.CallOpts)
}

// MAXANCILLARYDATA is a free data retrieval call binding the contract method 0x27f8feac.
//
// Solidity: function MAX_ANCILLARY_DATA() view returns(uint256)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterCaller) MAXANCILLARYDATA(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MarketUmaCtfAdapter.contract.Call(opts, &out, "MAX_ANCILLARY_DATA")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MAXANCILLARYDATA is a free data retrieval call binding the contract method 0x27f8feac.
//
// Solidity: function MAX_ANCILLARY_DATA() view returns(uint256)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterSession) MAXANCILLARYDATA() (*big.Int, error) {
	return _MarketUmaCtfAdapter.Contract.MAXANCILLARYDATA(&_MarketUmaCtfAdapter.CallOpts)
}

// MAXANCILLARYDATA is a free data retrieval call binding the contract method 0x27f8feac.
//
// Solidity: function MAX_ANCILLARY_DATA() view returns(uint256)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterCallerSession) MAXANCILLARYDATA() (*big.Int, error) {
	return _MarketUmaCtfAdapter.Contract.MAXANCILLARYDATA(&_MarketUmaCtfAdapter.CallOpts)
}

// YESORNOIDENTIFIER is a free data retrieval call binding the contract method 0x6c66f07d.
//
// Solidity: function YES_OR_NO_IDENTIFIER() view returns(bytes32)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterCaller) YESORNOIDENTIFIER(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _MarketUmaCtfAdapter.contract.Call(opts, &out, "YES_OR_NO_IDENTIFIER")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// YESORNOIDENTIFIER is a free data retrieval call binding the contract method 0x6c66f07d.
//
// Solidity: function YES_OR_NO_IDENTIFIER() view returns(bytes32)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterSession) YESORNOIDENTIFIER() ([32]byte, error) {
	return _MarketUmaCtfAdapter.Contract.YESORNOIDENTIFIER(&_MarketUmaCtfAdapter.CallOpts)
}

// YESORNOIDENTIFIER is a free data retrieval call binding the contract method 0x6c66f07d.
//
// Solidity: function YES_OR_NO_IDENTIFIER() view returns(bytes32)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterCallerSession) YESORNOIDENTIFIER() ([32]byte, error) {
	return _MarketUmaCtfAdapter.Contract.YESORNOIDENTIFIER(&_MarketUmaCtfAdapter.CallOpts)
}

// CloseTimes is a free data retrieval call binding the contract method 0xa1b5bcca.
//
// Solidity: function closeTimes(bytes32 questionId) view returns(uint64)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterCaller) CloseTimes(opts *bind.CallOpts, questionId [32]byte) (uint64, error) {
	var out []interface{}
	err := _MarketUmaCtfAdapter.contract.Call(opts, &out, "closeTimes", questionId)

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// CloseTimes is a free data retrieval call binding the contract method 0xa1b5bcca.
//
// Solidity: function closeTimes(bytes32 questionId) view returns(uint64)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterSession) CloseTimes(questionId [32]byte) (uint64, error) {
	return _MarketUmaCtfAdapter.Contract.CloseTimes(&_MarketUmaCtfAdapter.CallOpts, questionId)
}

// CloseTimes is a free data retrieval call binding the contract method 0xa1b5bcca.
//
// Solidity: function closeTimes(bytes32 questionId) view returns(uint64)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterCallerSession) CloseTimes(questionId [32]byte) (uint64, error) {
	return _MarketUmaCtfAdapter.Contract.CloseTimes(&_MarketUmaCtfAdapter.CallOpts, questionId)
}

// CollateralWhitelist is a free data retrieval call binding the contract method 0xe4ee614a.
//
// Solidity: function collateralWhitelist() view returns(address)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterCaller) CollateralWhitelist(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MarketUmaCtfAdapter.contract.Call(opts, &out, "collateralWhitelist")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// CollateralWhitelist is a free data retrieval call binding the contract method 0xe4ee614a.
//
// Solidity: function collateralWhitelist() view returns(address)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterSession) CollateralWhitelist() (common.Address, error) {
	return _MarketUmaCtfAdapter.Contract.CollateralWhitelist(&_MarketUmaCtfAdapter.CallOpts)
}

// CollateralWhitelist is a free data retrieval call binding the contract method 0xe4ee614a.
//
// Solidity: function collateralWhitelist() view returns(address)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterCallerSession) CollateralWhitelist() (common.Address, error) {
	return _MarketUmaCtfAdapter.Contract.CollateralWhitelist(&_MarketUmaCtfAdapter.CallOpts)
}

// Ctf is a free data retrieval call binding the contract method 0x22a9339f.
//
// Solidity: function ctf() view returns(address)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterCaller) Ctf(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MarketUmaCtfAdapter.contract.Call(opts, &out, "ctf")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Ctf is a free data retrieval call binding the contract method 0x22a9339f.
//
// Solidity: function ctf() view returns(address)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterSession) Ctf() (common.Address, error) {
	return _MarketUmaCtfAdapter.Contract.Ctf(&_MarketUmaCtfAdapter.CallOpts)
}

// Ctf is a free data retrieval call binding the contract method 0x22a9339f.
//
// Solidity: function ctf() view returns(address)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterCallerSession) Ctf() (common.Address, error) {
	return _MarketUmaCtfAdapter.Contract.Ctf(&_MarketUmaCtfAdapter.CallOpts)
}

// EmergencyAdmin is a free data retrieval call binding the contract method 0x70905dce.
//
// Solidity: function emergencyAdmin() view returns(address)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterCaller) EmergencyAdmin(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MarketUmaCtfAdapter.contract.Call(opts, &out, "emergencyAdmin")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// EmergencyAdmin is a free data retrieval call binding the contract method 0x70905dce.
//
// Solidity: function emergencyAdmin() view returns(address)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterSession) EmergencyAdmin() (common.Address, error) {
	return _MarketUmaCtfAdapter.Contract.EmergencyAdmin(&_MarketUmaCtfAdapter.CallOpts)
}

// EmergencyAdmin is a free data retrieval call binding the contract method 0x70905dce.
//
// Solidity: function emergencyAdmin() view returns(address)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterCallerSession) EmergencyAdmin() (common.Address, error) {
	return _MarketUmaCtfAdapter.Contract.EmergencyAdmin(&_MarketUmaCtfAdapter.CallOpts)
}

// GetExpectedPayouts is a free data retrieval call binding the contract method 0x34e5e28e.
//
// Solidity: function getExpectedPayouts(bytes32 questionId) view returns(uint256[])
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterCaller) GetExpectedPayouts(opts *bind.CallOpts, questionId [32]byte) ([]*big.Int, error) {
	var out []interface{}
	err := _MarketUmaCtfAdapter.contract.Call(opts, &out, "getExpectedPayouts", questionId)

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// GetExpectedPayouts is a free data retrieval call binding the contract method 0x34e5e28e.
//
// Solidity: function getExpectedPayouts(bytes32 questionId) view returns(uint256[])
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterSession) GetExpectedPayouts(questionId [32]byte) ([]*big.Int, error) {
	return _MarketUmaCtfAdapter.Contract.GetExpectedPayouts(&_MarketUmaCtfAdapter.CallOpts, questionId)
}

// GetExpectedPayouts is a free data retrieval call binding the contract method 0x34e5e28e.
//
// Solidity: function getExpectedPayouts(bytes32 questionId) view returns(uint256[])
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterCallerSession) GetExpectedPayouts(questionId [32]byte) ([]*big.Int, error) {
	return _MarketUmaCtfAdapter.Contract.GetExpectedPayouts(&_MarketUmaCtfAdapter.CallOpts, questionId)
}

// GetQuestion is a free data retrieval call binding the contract method 0x58c039cd.
//
// Solidity: function getQuestion(bytes32 questionId) view returns((uint256,uint256,uint256,uint256,uint256,bool,bool,bool,bool,address,address,bytes))
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterCaller) GetQuestion(opts *bind.CallOpts, questionId [32]byte) (UmaQuestionData, error) {
	var out []interface{}
	err := _MarketUmaCtfAdapter.contract.Call(opts, &out, "getQuestion", questionId)

	if err != nil {
		return *new(UmaQuestionData), err
	}

	out0 := *abi.ConvertType(out[0], new(UmaQuestionData)).(*UmaQuestionData)

	return out0, err

}

// GetQuestion is a free data retrieval call binding the contract method 0x58c039cd.
//
// Solidity: function getQuestion(bytes32 questionId) view returns((uint256,uint256,uint256,uint256,uint256,bool,bool,bool,bool,address,address,bytes))
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterSession) GetQuestion(questionId [32]byte) (UmaQuestionData, error) {
	return _MarketUmaCtfAdapter.Contract.GetQuestion(&_MarketUmaCtfAdapter.CallOpts, questionId)
}

// GetQuestion is a free data retrieval call binding the contract method 0x58c039cd.
//
// Solidity: function getQuestion(bytes32 questionId) view returns((uint256,uint256,uint256,uint256,uint256,bool,bool,bool,bool,address,address,bytes))
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterCallerSession) GetQuestion(questionId [32]byte) (UmaQuestionData, error) {
	return _MarketUmaCtfAdapter.Contract.GetQuestion(&_MarketUmaCtfAdapter.CallOpts, questionId)
}

// IsAdmin is a free data retrieval call binding the contract method 0x24d7806c.
//
// Solidity: function isAdmin(address account) view returns(bool)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterCaller) IsAdmin(opts *bind.CallOpts, account common.Address) (bool, error) {
	var out []interface{}
	err := _MarketUmaCtfAdapter.contract.Call(opts, &out, "isAdmin", account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsAdmin is a free data retrieval call binding the contract method 0x24d7806c.
//
// Solidity: function isAdmin(address account) view returns(bool)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterSession) IsAdmin(account common.Address) (bool, error) {
	return _MarketUmaCtfAdapter.Contract.IsAdmin(&_MarketUmaCtfAdapter.CallOpts, account)
}

// IsAdmin is a free data retrieval call binding the contract method 0x24d7806c.
//
// Solidity: function isAdmin(address account) view returns(bool)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterCallerSession) IsAdmin(account common.Address) (bool, error) {
	return _MarketUmaCtfAdapter.Contract.IsAdmin(&_MarketUmaCtfAdapter.CallOpts, account)
}

// IsFlagged is a free data retrieval call binding the contract method 0xbf2dde38.
//
// Solidity: function isFlagged(bytes32 questionId) view returns(bool)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterCaller) IsFlagged(opts *bind.CallOpts, questionId [32]byte) (bool, error) {
	var out []interface{}
	err := _MarketUmaCtfAdapter.contract.Call(opts, &out, "isFlagged", questionId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsFlagged is a free data retrieval call binding the contract method 0xbf2dde38.
//
// Solidity: function isFlagged(bytes32 questionId) view returns(bool)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterSession) IsFlagged(questionId [32]byte) (bool, error) {
	return _MarketUmaCtfAdapter.Contract.IsFlagged(&_MarketUmaCtfAdapter.CallOpts, questionId)
}

// IsFlagged is a free data retrieval call binding the contract method 0xbf2dde38.
//
// Solidity: function isFlagged(bytes32 questionId) view returns(bool)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterCallerSession) IsFlagged(questionId [32]byte) (bool, error) {
	return _MarketUmaCtfAdapter.Contract.IsFlagged(&_MarketUmaCtfAdapter.CallOpts, questionId)
}

// IsInitialized is a free data retrieval call binding the contract method 0xf7b637bb.
//
// Solidity: function isInitialized(bytes32 questionId) view returns(bool)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterCaller) IsInitialized(opts *bind.CallOpts, questionId [32]byte) (bool, error) {
	var out []interface{}
	err := _MarketUmaCtfAdapter.contract.Call(opts, &out, "isInitialized", questionId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsInitialized is a free data retrieval call binding the contract method 0xf7b637bb.
//
// Solidity: function isInitialized(bytes32 questionId) view returns(bool)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterSession) IsInitialized(questionId [32]byte) (bool, error) {
	return _MarketUmaCtfAdapter.Contract.IsInitialized(&_MarketUmaCtfAdapter.CallOpts, questionId)
}

// IsInitialized is a free data retrieval call binding the contract method 0xf7b637bb.
//
// Solidity: function isInitialized(bytes32 questionId) view returns(bool)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterCallerSession) IsInitialized(questionId [32]byte) (bool, error) {
	return _MarketUmaCtfAdapter.Contract.IsInitialized(&_MarketUmaCtfAdapter.CallOpts, questionId)
}

// NegativeRisk is a free data retrieval call binding the contract method 0x8cb54a7f.
//
// Solidity: function negativeRisk() view returns(bool)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterCaller) NegativeRisk(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _MarketUmaCtfAdapter.contract.Call(opts, &out, "negativeRisk")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// NegativeRisk is a free data retrieval call binding the contract method 0x8cb54a7f.
//
// Solidity: function negativeRisk() view returns(bool)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterSession) NegativeRisk() (bool, error) {
	return _MarketUmaCtfAdapter.Contract.NegativeRisk(&_MarketUmaCtfAdapter.CallOpts)
}

// NegativeRisk is a free data retrieval call binding the contract method 0x8cb54a7f.
//
// Solidity: function negativeRisk() view returns(bool)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterCallerSession) NegativeRisk() (bool, error) {
	return _MarketUmaCtfAdapter.Contract.NegativeRisk(&_MarketUmaCtfAdapter.CallOpts)
}

// OptimisticOracle is a free data retrieval call binding the contract method 0x22302922.
//
// Solidity: function optimisticOracle() view returns(address)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterCaller) OptimisticOracle(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MarketUmaCtfAdapter.contract.Call(opts, &out, "optimisticOracle")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// OptimisticOracle is a free data retrieval call binding the contract method 0x22302922.
//
// Solidity: function optimisticOracle() view returns(address)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterSession) OptimisticOracle() (common.Address, error) {
	return _MarketUmaCtfAdapter.Contract.OptimisticOracle(&_MarketUmaCtfAdapter.CallOpts)
}

// OptimisticOracle is a free data retrieval call binding the contract method 0x22302922.
//
// Solidity: function optimisticOracle() view returns(address)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterCallerSession) OptimisticOracle() (common.Address, error) {
	return _MarketUmaCtfAdapter.Contract.OptimisticOracle(&_MarketUmaCtfAdapter.CallOpts)
}

// PriceProposed is a free data retrieval call binding the contract method 0x9c2fd1df.
//
// Solidity: function priceProposed(bytes32 identifier, uint256 timestamp, bytes ancillaryData) view returns()
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterCaller) PriceProposed(opts *bind.CallOpts, identifier [32]byte, timestamp *big.Int, ancillaryData []byte) error {
	var out []interface{}
	err := _MarketUmaCtfAdapter.contract.Call(opts, &out, "priceProposed", identifier, timestamp, ancillaryData)

	if err != nil {
		return err
	}

	return err

}

// PriceProposed is a free data retrieval call binding the contract method 0x9c2fd1df.
//
// Solidity: function priceProposed(bytes32 identifier, uint256 timestamp, bytes ancillaryData) view returns()
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterSession) PriceProposed(identifier [32]byte, timestamp *big.Int, ancillaryData []byte) error {
	return _MarketUmaCtfAdapter.Contract.PriceProposed(&_MarketUmaCtfAdapter.CallOpts, identifier, timestamp, ancillaryData)
}

// PriceProposed is a free data retrieval call binding the contract method 0x9c2fd1df.
//
// Solidity: function priceProposed(bytes32 identifier, uint256 timestamp, bytes ancillaryData) view returns()
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterCallerSession) PriceProposed(identifier [32]byte, timestamp *big.Int, ancillaryData []byte) error {
	return _MarketUmaCtfAdapter.Contract.PriceProposed(&_MarketUmaCtfAdapter.CallOpts, identifier, timestamp, ancillaryData)
}

// Ready is a free data retrieval call binding the contract method 0xfcac49a2.
//
// Solidity: function ready(bytes32 questionId) view returns(bool)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterCaller) Ready(opts *bind.CallOpts, questionId [32]byte) (bool, error) {
	var out []interface{}
	err := _MarketUmaCtfAdapter.contract.Call(opts, &out, "ready", questionId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Ready is a free data retrieval call binding the contract method 0xfcac49a2.
//
// Solidity: function ready(bytes32 questionId) view returns(bool)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterSession) Ready(questionId [32]byte) (bool, error) {
	return _MarketUmaCtfAdapter.Contract.Ready(&_MarketUmaCtfAdapter.CallOpts, questionId)
}

// Ready is a free data retrieval call binding the contract method 0xfcac49a2.
//
// Solidity: function ready(bytes32 questionId) view returns(bool)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterCallerSession) Ready(questionId [32]byte) (bool, error) {
	return _MarketUmaCtfAdapter.Contract.Ready(&_MarketUmaCtfAdapter.CallOpts, questionId)
}

// EmergencyResolve is a paid mutator transaction binding the contract method 0x9ce7c0e0.
//
// Solidity: function emergencyResolve(bytes32 questionId, uint256[] payouts) returns()
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterTransactor) EmergencyResolve(opts *bind.TransactOpts, questionId [32]byte, payouts []*big.Int) (*types.Transaction, error) {
	return _MarketUmaCtfAdapter.contract.Transact(opts, "emergencyResolve", questionId, payouts)
}

// EmergencyResolve is a paid mutator transaction binding the contract method 0x9ce7c0e0.
//
// Solidity: function emergencyResolve(bytes32 questionId, uint256[] payouts) returns()
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterSession) EmergencyResolve(questionId [32]byte, payouts []*big.Int) (*types.Transaction, error) {
	return _MarketUmaCtfAdapter.Contract.EmergencyResolve(&_MarketUmaCtfAdapter.TransactOpts, questionId, payouts)
}

// EmergencyResolve is a paid mutator transaction binding the contract method 0x9ce7c0e0.
//
// Solidity: function emergencyResolve(bytes32 questionId, uint256[] payouts) returns()
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterTransactorSession) EmergencyResolve(questionId [32]byte, payouts []*big.Int) (*types.Transaction, error) {
	return _MarketUmaCtfAdapter.Contract.EmergencyResolve(&_MarketUmaCtfAdapter.TransactOpts, questionId, payouts)
}

// Flag is a paid mutator transaction binding the contract method 0x78165a48.
//
// Solidity: function flag(bytes32 questionId) returns()
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterTransactor) Flag(opts *bind.TransactOpts, questionId [32]byte) (*types.Transaction, error) {
	return _MarketUmaCtfAdapter.contract.Transact(opts, "flag", questionId)
}

// Flag is a paid mutator transaction binding the contract method 0x78165a48.
//
// Solidity: function flag(bytes32 questionId) returns()
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterSession) Flag(questionId [32]byte) (*types.Transaction, error) {
	return _MarketUmaCtfAdapter.Contract.Flag(&_MarketUmaCtfAdapter.TransactOpts, questionId)
}

// Flag is a paid mutator transaction binding the contract method 0x78165a48.
//
// Solidity: function flag(bytes32 questionId) returns()
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterTransactorSession) Flag(questionId [32]byte) (*types.Transaction, error) {
	return _MarketUmaCtfAdapter.Contract.Flag(&_MarketUmaCtfAdapter.TransactOpts, questionId)
}

// Initialize is a paid mutator transaction binding the contract method 0x92210b95.
//
// Solidity: function initialize(bytes ancillaryData, address rewardToken, uint256 reward, uint256 proposalBond, uint256 liveness, uint64 closeTime) returns(bytes32 questionId)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterTransactor) Initialize(opts *bind.TransactOpts, ancillaryData []byte, rewardToken common.Address, reward *big.Int, proposalBond *big.Int, liveness *big.Int, closeTime uint64) (*types.Transaction, error) {
	return _MarketUmaCtfAdapter.contract.Transact(opts, "initialize", ancillaryData, rewardToken, reward, proposalBond, liveness, closeTime)
}

// Initialize is a paid mutator transaction binding the contract method 0x92210b95.
//
// Solidity: function initialize(bytes ancillaryData, address rewardToken, uint256 reward, uint256 proposalBond, uint256 liveness, uint64 closeTime) returns(bytes32 questionId)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterSession) Initialize(ancillaryData []byte, rewardToken common.Address, reward *big.Int, proposalBond *big.Int, liveness *big.Int, closeTime uint64) (*types.Transaction, error) {
	return _MarketUmaCtfAdapter.Contract.Initialize(&_MarketUmaCtfAdapter.TransactOpts, ancillaryData, rewardToken, reward, proposalBond, liveness, closeTime)
}

// Initialize is a paid mutator transaction binding the contract method 0x92210b95.
//
// Solidity: function initialize(bytes ancillaryData, address rewardToken, uint256 reward, uint256 proposalBond, uint256 liveness, uint64 closeTime) returns(bytes32 questionId)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterTransactorSession) Initialize(ancillaryData []byte, rewardToken common.Address, reward *big.Int, proposalBond *big.Int, liveness *big.Int, closeTime uint64) (*types.Transaction, error) {
	return _MarketUmaCtfAdapter.Contract.Initialize(&_MarketUmaCtfAdapter.TransactOpts, ancillaryData, rewardToken, reward, proposalBond, liveness, closeTime)
}

// PriceDisputed is a paid mutator transaction binding the contract method 0x0d8f2372.
//
// Solidity: function priceDisputed(bytes32 identifier, uint256 timestamp, bytes ancillaryData, uint256 refundedReward) returns()
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterTransactor) PriceDisputed(opts *bind.TransactOpts, identifier [32]byte, timestamp *big.Int, ancillaryData []byte, refundedReward *big.Int) (*types.Transaction, error) {
	return _MarketUmaCtfAdapter.contract.Transact(opts, "priceDisputed", identifier, timestamp, ancillaryData, refundedReward)
}

// PriceDisputed is a paid mutator transaction binding the contract method 0x0d8f2372.
//
// Solidity: function priceDisputed(bytes32 identifier, uint256 timestamp, bytes ancillaryData, uint256 refundedReward) returns()
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterSession) PriceDisputed(identifier [32]byte, timestamp *big.Int, ancillaryData []byte, refundedReward *big.Int) (*types.Transaction, error) {
	return _MarketUmaCtfAdapter.Contract.PriceDisputed(&_MarketUmaCtfAdapter.TransactOpts, identifier, timestamp, ancillaryData, refundedReward)
}

// PriceDisputed is a paid mutator transaction binding the contract method 0x0d8f2372.
//
// Solidity: function priceDisputed(bytes32 identifier, uint256 timestamp, bytes ancillaryData, uint256 refundedReward) returns()
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterTransactorSession) PriceDisputed(identifier [32]byte, timestamp *big.Int, ancillaryData []byte, refundedReward *big.Int) (*types.Transaction, error) {
	return _MarketUmaCtfAdapter.Contract.PriceDisputed(&_MarketUmaCtfAdapter.TransactOpts, identifier, timestamp, ancillaryData, refundedReward)
}

// Resolve is a paid mutator transaction binding the contract method 0x5c23bdf5.
//
// Solidity: function resolve(bytes32 questionId) returns()
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterTransactor) Resolve(opts *bind.TransactOpts, questionId [32]byte) (*types.Transaction, error) {
	return _MarketUmaCtfAdapter.contract.Transact(opts, "resolve", questionId)
}

// Resolve is a paid mutator transaction binding the contract method 0x5c23bdf5.
//
// Solidity: function resolve(bytes32 questionId) returns()
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterSession) Resolve(questionId [32]byte) (*types.Transaction, error) {
	return _MarketUmaCtfAdapter.Contract.Resolve(&_MarketUmaCtfAdapter.TransactOpts, questionId)
}

// Resolve is a paid mutator transaction binding the contract method 0x5c23bdf5.
//
// Solidity: function resolve(bytes32 questionId) returns()
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterTransactorSession) Resolve(questionId [32]byte) (*types.Transaction, error) {
	return _MarketUmaCtfAdapter.Contract.Resolve(&_MarketUmaCtfAdapter.TransactOpts, questionId)
}

// Unflag is a paid mutator transaction binding the contract method 0x88697de4.
//
// Solidity: function unflag(bytes32 questionId) returns()
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterTransactor) Unflag(opts *bind.TransactOpts, questionId [32]byte) (*types.Transaction, error) {
	return _MarketUmaCtfAdapter.contract.Transact(opts, "unflag", questionId)
}

// Unflag is a paid mutator transaction binding the contract method 0x88697de4.
//
// Solidity: function unflag(bytes32 questionId) returns()
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterSession) Unflag(questionId [32]byte) (*types.Transaction, error) {
	return _MarketUmaCtfAdapter.Contract.Unflag(&_MarketUmaCtfAdapter.TransactOpts, questionId)
}

// Unflag is a paid mutator transaction binding the contract method 0x88697de4.
//
// Solidity: function unflag(bytes32 questionId) returns()
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterTransactorSession) Unflag(questionId [32]byte) (*types.Transaction, error) {
	return _MarketUmaCtfAdapter.Contract.Unflag(&_MarketUmaCtfAdapter.TransactOpts, questionId)
}

// MarketUmaCtfAdapterInvalidPriceRetriedIterator is returned from FilterInvalidPriceRetried and is used to iterate over the raw logs and unpacked data for InvalidPriceRetried events raised by the MarketUmaCtfAdapter contract.
type MarketUmaCtfAdapterInvalidPriceRetriedIterator struct {
	Event *MarketUmaCtfAdapterInvalidPriceRetried // Event containing the contract specifics and raw log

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
func (it *MarketUmaCtfAdapterInvalidPriceRetriedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MarketUmaCtfAdapterInvalidPriceRetried)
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
		it.Event = new(MarketUmaCtfAdapterInvalidPriceRetried)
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
func (it *MarketUmaCtfAdapterInvalidPriceRetriedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MarketUmaCtfAdapterInvalidPriceRetriedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MarketUmaCtfAdapterInvalidPriceRetried represents a InvalidPriceRetried event raised by the MarketUmaCtfAdapter contract.
type MarketUmaCtfAdapterInvalidPriceRetried struct {
	QuestionId [32]byte
	Price      *big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterInvalidPriceRetried is a free log retrieval operation binding the contract event 0x376b2d2fd7257fd1119305e6e660f23645443e80bb695beb8ff85bf8309cfe89.
//
// Solidity: event InvalidPriceRetried(bytes32 indexed questionId, int256 price)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterFilterer) FilterInvalidPriceRetried(opts *bind.FilterOpts, questionId [][32]byte) (*MarketUmaCtfAdapterInvalidPriceRetriedIterator, error) {

	var questionIdRule []interface{}
	for _, questionIdItem := range questionId {
		questionIdRule = append(questionIdRule, questionIdItem)
	}

	logs, sub, err := _MarketUmaCtfAdapter.contract.FilterLogs(opts, "InvalidPriceRetried", questionIdRule)
	if err != nil {
		return nil, err
	}
	return &MarketUmaCtfAdapterInvalidPriceRetriedIterator{contract: _MarketUmaCtfAdapter.contract, event: "InvalidPriceRetried", logs: logs, sub: sub}, nil
}

// WatchInvalidPriceRetried is a free log subscription operation binding the contract event 0x376b2d2fd7257fd1119305e6e660f23645443e80bb695beb8ff85bf8309cfe89.
//
// Solidity: event InvalidPriceRetried(bytes32 indexed questionId, int256 price)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterFilterer) WatchInvalidPriceRetried(opts *bind.WatchOpts, sink chan<- *MarketUmaCtfAdapterInvalidPriceRetried, questionId [][32]byte) (event.Subscription, error) {

	var questionIdRule []interface{}
	for _, questionIdItem := range questionId {
		questionIdRule = append(questionIdRule, questionIdItem)
	}

	logs, sub, err := _MarketUmaCtfAdapter.contract.WatchLogs(opts, "InvalidPriceRetried", questionIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MarketUmaCtfAdapterInvalidPriceRetried)
				if err := _MarketUmaCtfAdapter.contract.UnpackLog(event, "InvalidPriceRetried", log); err != nil {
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

// ParseInvalidPriceRetried is a log parse operation binding the contract event 0x376b2d2fd7257fd1119305e6e660f23645443e80bb695beb8ff85bf8309cfe89.
//
// Solidity: event InvalidPriceRetried(bytes32 indexed questionId, int256 price)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterFilterer) ParseInvalidPriceRetried(log types.Log) (*MarketUmaCtfAdapterInvalidPriceRetried, error) {
	event := new(MarketUmaCtfAdapterInvalidPriceRetried)
	if err := _MarketUmaCtfAdapter.contract.UnpackLog(event, "InvalidPriceRetried", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MarketUmaCtfAdapterQuestionEmergencyResolvedIterator is returned from FilterQuestionEmergencyResolved and is used to iterate over the raw logs and unpacked data for QuestionEmergencyResolved events raised by the MarketUmaCtfAdapter contract.
type MarketUmaCtfAdapterQuestionEmergencyResolvedIterator struct {
	Event *MarketUmaCtfAdapterQuestionEmergencyResolved // Event containing the contract specifics and raw log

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
func (it *MarketUmaCtfAdapterQuestionEmergencyResolvedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MarketUmaCtfAdapterQuestionEmergencyResolved)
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
		it.Event = new(MarketUmaCtfAdapterQuestionEmergencyResolved)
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
func (it *MarketUmaCtfAdapterQuestionEmergencyResolvedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MarketUmaCtfAdapterQuestionEmergencyResolvedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MarketUmaCtfAdapterQuestionEmergencyResolved represents a QuestionEmergencyResolved event raised by the MarketUmaCtfAdapter contract.
type MarketUmaCtfAdapterQuestionEmergencyResolved struct {
	QuestionId [32]byte
	Payouts    []*big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterQuestionEmergencyResolved is a free log retrieval operation binding the contract event 0x6edb5841a476c9c29c34a652d1a44f785fe71a6157a3da9a6a6a589a1bd2945a.
//
// Solidity: event QuestionEmergencyResolved(bytes32 indexed questionId, uint256[] payouts)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterFilterer) FilterQuestionEmergencyResolved(opts *bind.FilterOpts, questionId [][32]byte) (*MarketUmaCtfAdapterQuestionEmergencyResolvedIterator, error) {

	var questionIdRule []interface{}
	for _, questionIdItem := range questionId {
		questionIdRule = append(questionIdRule, questionIdItem)
	}

	logs, sub, err := _MarketUmaCtfAdapter.contract.FilterLogs(opts, "QuestionEmergencyResolved", questionIdRule)
	if err != nil {
		return nil, err
	}
	return &MarketUmaCtfAdapterQuestionEmergencyResolvedIterator{contract: _MarketUmaCtfAdapter.contract, event: "QuestionEmergencyResolved", logs: logs, sub: sub}, nil
}

// WatchQuestionEmergencyResolved is a free log subscription operation binding the contract event 0x6edb5841a476c9c29c34a652d1a44f785fe71a6157a3da9a6a6a589a1bd2945a.
//
// Solidity: event QuestionEmergencyResolved(bytes32 indexed questionId, uint256[] payouts)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterFilterer) WatchQuestionEmergencyResolved(opts *bind.WatchOpts, sink chan<- *MarketUmaCtfAdapterQuestionEmergencyResolved, questionId [][32]byte) (event.Subscription, error) {

	var questionIdRule []interface{}
	for _, questionIdItem := range questionId {
		questionIdRule = append(questionIdRule, questionIdItem)
	}

	logs, sub, err := _MarketUmaCtfAdapter.contract.WatchLogs(opts, "QuestionEmergencyResolved", questionIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MarketUmaCtfAdapterQuestionEmergencyResolved)
				if err := _MarketUmaCtfAdapter.contract.UnpackLog(event, "QuestionEmergencyResolved", log); err != nil {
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

// ParseQuestionEmergencyResolved is a log parse operation binding the contract event 0x6edb5841a476c9c29c34a652d1a44f785fe71a6157a3da9a6a6a589a1bd2945a.
//
// Solidity: event QuestionEmergencyResolved(bytes32 indexed questionId, uint256[] payouts)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterFilterer) ParseQuestionEmergencyResolved(log types.Log) (*MarketUmaCtfAdapterQuestionEmergencyResolved, error) {
	event := new(MarketUmaCtfAdapterQuestionEmergencyResolved)
	if err := _MarketUmaCtfAdapter.contract.UnpackLog(event, "QuestionEmergencyResolved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MarketUmaCtfAdapterQuestionFlaggedIterator is returned from FilterQuestionFlagged and is used to iterate over the raw logs and unpacked data for QuestionFlagged events raised by the MarketUmaCtfAdapter contract.
type MarketUmaCtfAdapterQuestionFlaggedIterator struct {
	Event *MarketUmaCtfAdapterQuestionFlagged // Event containing the contract specifics and raw log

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
func (it *MarketUmaCtfAdapterQuestionFlaggedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MarketUmaCtfAdapterQuestionFlagged)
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
		it.Event = new(MarketUmaCtfAdapterQuestionFlagged)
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
func (it *MarketUmaCtfAdapterQuestionFlaggedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MarketUmaCtfAdapterQuestionFlaggedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MarketUmaCtfAdapterQuestionFlagged represents a QuestionFlagged event raised by the MarketUmaCtfAdapter contract.
type MarketUmaCtfAdapterQuestionFlagged struct {
	QuestionId                   [32]byte
	EmergencyResolutionTimestamp *big.Int
	Raw                          types.Log // Blockchain specific contextual infos
}

// FilterQuestionFlagged is a free log retrieval operation binding the contract event 0x70d1ad05b3e117b1cf8f119c231f72d88cec3a96c3424be68196b2203c5c8d2e.
//
// Solidity: event QuestionFlagged(bytes32 indexed questionId, uint256 emergencyResolutionTimestamp)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterFilterer) FilterQuestionFlagged(opts *bind.FilterOpts, questionId [][32]byte) (*MarketUmaCtfAdapterQuestionFlaggedIterator, error) {

	var questionIdRule []interface{}
	for _, questionIdItem := range questionId {
		questionIdRule = append(questionIdRule, questionIdItem)
	}

	logs, sub, err := _MarketUmaCtfAdapter.contract.FilterLogs(opts, "QuestionFlagged", questionIdRule)
	if err != nil {
		return nil, err
	}
	return &MarketUmaCtfAdapterQuestionFlaggedIterator{contract: _MarketUmaCtfAdapter.contract, event: "QuestionFlagged", logs: logs, sub: sub}, nil
}

// WatchQuestionFlagged is a free log subscription operation binding the contract event 0x70d1ad05b3e117b1cf8f119c231f72d88cec3a96c3424be68196b2203c5c8d2e.
//
// Solidity: event QuestionFlagged(bytes32 indexed questionId, uint256 emergencyResolutionTimestamp)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterFilterer) WatchQuestionFlagged(opts *bind.WatchOpts, sink chan<- *MarketUmaCtfAdapterQuestionFlagged, questionId [][32]byte) (event.Subscription, error) {

	var questionIdRule []interface{}
	for _, questionIdItem := range questionId {
		questionIdRule = append(questionIdRule, questionIdItem)
	}

	logs, sub, err := _MarketUmaCtfAdapter.contract.WatchLogs(opts, "QuestionFlagged", questionIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MarketUmaCtfAdapterQuestionFlagged)
				if err := _MarketUmaCtfAdapter.contract.UnpackLog(event, "QuestionFlagged", log); err != nil {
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

// ParseQuestionFlagged is a log parse operation binding the contract event 0x70d1ad05b3e117b1cf8f119c231f72d88cec3a96c3424be68196b2203c5c8d2e.
//
// Solidity: event QuestionFlagged(bytes32 indexed questionId, uint256 emergencyResolutionTimestamp)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterFilterer) ParseQuestionFlagged(log types.Log) (*MarketUmaCtfAdapterQuestionFlagged, error) {
	event := new(MarketUmaCtfAdapterQuestionFlagged)
	if err := _MarketUmaCtfAdapter.contract.UnpackLog(event, "QuestionFlagged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MarketUmaCtfAdapterQuestionInitializedIterator is returned from FilterQuestionInitialized and is used to iterate over the raw logs and unpacked data for QuestionInitialized events raised by the MarketUmaCtfAdapter contract.
type MarketUmaCtfAdapterQuestionInitializedIterator struct {
	Event *MarketUmaCtfAdapterQuestionInitialized // Event containing the contract specifics and raw log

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
func (it *MarketUmaCtfAdapterQuestionInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MarketUmaCtfAdapterQuestionInitialized)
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
		it.Event = new(MarketUmaCtfAdapterQuestionInitialized)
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
func (it *MarketUmaCtfAdapterQuestionInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MarketUmaCtfAdapterQuestionInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MarketUmaCtfAdapterQuestionInitialized represents a QuestionInitialized event raised by the MarketUmaCtfAdapter contract.
type MarketUmaCtfAdapterQuestionInitialized struct {
	QuestionId       [32]byte
	RequestTimestamp *big.Int
	Creator          common.Address
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterQuestionInitialized is a free log retrieval operation binding the contract event 0x5efef0fd5f529333af7c63616fe6618b6d1769860ddb6f176bfaeb8220937ad9.
//
// Solidity: event QuestionInitialized(bytes32 indexed questionId, uint256 indexed requestTimestamp, address indexed creator)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterFilterer) FilterQuestionInitialized(opts *bind.FilterOpts, questionId [][32]byte, requestTimestamp []*big.Int, creator []common.Address) (*MarketUmaCtfAdapterQuestionInitializedIterator, error) {

	var questionIdRule []interface{}
	for _, questionIdItem := range questionId {
		questionIdRule = append(questionIdRule, questionIdItem)
	}
	var requestTimestampRule []interface{}
	for _, requestTimestampItem := range requestTimestamp {
		requestTimestampRule = append(requestTimestampRule, requestTimestampItem)
	}
	var creatorRule []interface{}
	for _, creatorItem := range creator {
		creatorRule = append(creatorRule, creatorItem)
	}

	logs, sub, err := _MarketUmaCtfAdapter.contract.FilterLogs(opts, "QuestionInitialized", questionIdRule, requestTimestampRule, creatorRule)
	if err != nil {
		return nil, err
	}
	return &MarketUmaCtfAdapterQuestionInitializedIterator{contract: _MarketUmaCtfAdapter.contract, event: "QuestionInitialized", logs: logs, sub: sub}, nil
}

// WatchQuestionInitialized is a free log subscription operation binding the contract event 0x5efef0fd5f529333af7c63616fe6618b6d1769860ddb6f176bfaeb8220937ad9.
//
// Solidity: event QuestionInitialized(bytes32 indexed questionId, uint256 indexed requestTimestamp, address indexed creator)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterFilterer) WatchQuestionInitialized(opts *bind.WatchOpts, sink chan<- *MarketUmaCtfAdapterQuestionInitialized, questionId [][32]byte, requestTimestamp []*big.Int, creator []common.Address) (event.Subscription, error) {

	var questionIdRule []interface{}
	for _, questionIdItem := range questionId {
		questionIdRule = append(questionIdRule, questionIdItem)
	}
	var requestTimestampRule []interface{}
	for _, requestTimestampItem := range requestTimestamp {
		requestTimestampRule = append(requestTimestampRule, requestTimestampItem)
	}
	var creatorRule []interface{}
	for _, creatorItem := range creator {
		creatorRule = append(creatorRule, creatorItem)
	}

	logs, sub, err := _MarketUmaCtfAdapter.contract.WatchLogs(opts, "QuestionInitialized", questionIdRule, requestTimestampRule, creatorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MarketUmaCtfAdapterQuestionInitialized)
				if err := _MarketUmaCtfAdapter.contract.UnpackLog(event, "QuestionInitialized", log); err != nil {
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

// ParseQuestionInitialized is a log parse operation binding the contract event 0x5efef0fd5f529333af7c63616fe6618b6d1769860ddb6f176bfaeb8220937ad9.
//
// Solidity: event QuestionInitialized(bytes32 indexed questionId, uint256 indexed requestTimestamp, address indexed creator)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterFilterer) ParseQuestionInitialized(log types.Log) (*MarketUmaCtfAdapterQuestionInitialized, error) {
	event := new(MarketUmaCtfAdapterQuestionInitialized)
	if err := _MarketUmaCtfAdapter.contract.UnpackLog(event, "QuestionInitialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MarketUmaCtfAdapterQuestionResetIterator is returned from FilterQuestionReset and is used to iterate over the raw logs and unpacked data for QuestionReset events raised by the MarketUmaCtfAdapter contract.
type MarketUmaCtfAdapterQuestionResetIterator struct {
	Event *MarketUmaCtfAdapterQuestionReset // Event containing the contract specifics and raw log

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
func (it *MarketUmaCtfAdapterQuestionResetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MarketUmaCtfAdapterQuestionReset)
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
		it.Event = new(MarketUmaCtfAdapterQuestionReset)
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
func (it *MarketUmaCtfAdapterQuestionResetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MarketUmaCtfAdapterQuestionResetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MarketUmaCtfAdapterQuestionReset represents a QuestionReset event raised by the MarketUmaCtfAdapter contract.
type MarketUmaCtfAdapterQuestionReset struct {
	QuestionId       [32]byte
	RequestTimestamp *big.Int
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterQuestionReset is a free log retrieval operation binding the contract event 0x57ba21956fd6784b2abf9b132db9f2915640b5d03dceba8358ca21dcd60cf05e.
//
// Solidity: event QuestionReset(bytes32 indexed questionId, uint256 indexed requestTimestamp)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterFilterer) FilterQuestionReset(opts *bind.FilterOpts, questionId [][32]byte, requestTimestamp []*big.Int) (*MarketUmaCtfAdapterQuestionResetIterator, error) {

	var questionIdRule []interface{}
	for _, questionIdItem := range questionId {
		questionIdRule = append(questionIdRule, questionIdItem)
	}
	var requestTimestampRule []interface{}
	for _, requestTimestampItem := range requestTimestamp {
		requestTimestampRule = append(requestTimestampRule, requestTimestampItem)
	}

	logs, sub, err := _MarketUmaCtfAdapter.contract.FilterLogs(opts, "QuestionReset", questionIdRule, requestTimestampRule)
	if err != nil {
		return nil, err
	}
	return &MarketUmaCtfAdapterQuestionResetIterator{contract: _MarketUmaCtfAdapter.contract, event: "QuestionReset", logs: logs, sub: sub}, nil
}

// WatchQuestionReset is a free log subscription operation binding the contract event 0x57ba21956fd6784b2abf9b132db9f2915640b5d03dceba8358ca21dcd60cf05e.
//
// Solidity: event QuestionReset(bytes32 indexed questionId, uint256 indexed requestTimestamp)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterFilterer) WatchQuestionReset(opts *bind.WatchOpts, sink chan<- *MarketUmaCtfAdapterQuestionReset, questionId [][32]byte, requestTimestamp []*big.Int) (event.Subscription, error) {

	var questionIdRule []interface{}
	for _, questionIdItem := range questionId {
		questionIdRule = append(questionIdRule, questionIdItem)
	}
	var requestTimestampRule []interface{}
	for _, requestTimestampItem := range requestTimestamp {
		requestTimestampRule = append(requestTimestampRule, requestTimestampItem)
	}

	logs, sub, err := _MarketUmaCtfAdapter.contract.WatchLogs(opts, "QuestionReset", questionIdRule, requestTimestampRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MarketUmaCtfAdapterQuestionReset)
				if err := _MarketUmaCtfAdapter.contract.UnpackLog(event, "QuestionReset", log); err != nil {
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

// ParseQuestionReset is a log parse operation binding the contract event 0x57ba21956fd6784b2abf9b132db9f2915640b5d03dceba8358ca21dcd60cf05e.
//
// Solidity: event QuestionReset(bytes32 indexed questionId, uint256 indexed requestTimestamp)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterFilterer) ParseQuestionReset(log types.Log) (*MarketUmaCtfAdapterQuestionReset, error) {
	event := new(MarketUmaCtfAdapterQuestionReset)
	if err := _MarketUmaCtfAdapter.contract.UnpackLog(event, "QuestionReset", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MarketUmaCtfAdapterQuestionResolvedIterator is returned from FilterQuestionResolved and is used to iterate over the raw logs and unpacked data for QuestionResolved events raised by the MarketUmaCtfAdapter contract.
type MarketUmaCtfAdapterQuestionResolvedIterator struct {
	Event *MarketUmaCtfAdapterQuestionResolved // Event containing the contract specifics and raw log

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
func (it *MarketUmaCtfAdapterQuestionResolvedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MarketUmaCtfAdapterQuestionResolved)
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
		it.Event = new(MarketUmaCtfAdapterQuestionResolved)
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
func (it *MarketUmaCtfAdapterQuestionResolvedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MarketUmaCtfAdapterQuestionResolvedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MarketUmaCtfAdapterQuestionResolved represents a QuestionResolved event raised by the MarketUmaCtfAdapter contract.
type MarketUmaCtfAdapterQuestionResolved struct {
	QuestionId [32]byte
	Price      *big.Int
	Payouts    []*big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterQuestionResolved is a free log retrieval operation binding the contract event 0x566c3fbdd12dd86bb341787f6d531f79fd7ad4ce7e3ae2d15ac0ca1b601af9df.
//
// Solidity: event QuestionResolved(bytes32 indexed questionId, int256 price, uint256[] payouts)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterFilterer) FilterQuestionResolved(opts *bind.FilterOpts, questionId [][32]byte) (*MarketUmaCtfAdapterQuestionResolvedIterator, error) {

	var questionIdRule []interface{}
	for _, questionIdItem := range questionId {
		questionIdRule = append(questionIdRule, questionIdItem)
	}

	logs, sub, err := _MarketUmaCtfAdapter.contract.FilterLogs(opts, "QuestionResolved", questionIdRule)
	if err != nil {
		return nil, err
	}
	return &MarketUmaCtfAdapterQuestionResolvedIterator{contract: _MarketUmaCtfAdapter.contract, event: "QuestionResolved", logs: logs, sub: sub}, nil
}

// WatchQuestionResolved is a free log subscription operation binding the contract event 0x566c3fbdd12dd86bb341787f6d531f79fd7ad4ce7e3ae2d15ac0ca1b601af9df.
//
// Solidity: event QuestionResolved(bytes32 indexed questionId, int256 price, uint256[] payouts)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterFilterer) WatchQuestionResolved(opts *bind.WatchOpts, sink chan<- *MarketUmaCtfAdapterQuestionResolved, questionId [][32]byte) (event.Subscription, error) {

	var questionIdRule []interface{}
	for _, questionIdItem := range questionId {
		questionIdRule = append(questionIdRule, questionIdItem)
	}

	logs, sub, err := _MarketUmaCtfAdapter.contract.WatchLogs(opts, "QuestionResolved", questionIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MarketUmaCtfAdapterQuestionResolved)
				if err := _MarketUmaCtfAdapter.contract.UnpackLog(event, "QuestionResolved", log); err != nil {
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

// ParseQuestionResolved is a log parse operation binding the contract event 0x566c3fbdd12dd86bb341787f6d531f79fd7ad4ce7e3ae2d15ac0ca1b601af9df.
//
// Solidity: event QuestionResolved(bytes32 indexed questionId, int256 price, uint256[] payouts)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterFilterer) ParseQuestionResolved(log types.Log) (*MarketUmaCtfAdapterQuestionResolved, error) {
	event := new(MarketUmaCtfAdapterQuestionResolved)
	if err := _MarketUmaCtfAdapter.contract.UnpackLog(event, "QuestionResolved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MarketUmaCtfAdapterQuestionUnflaggedIterator is returned from FilterQuestionUnflagged and is used to iterate over the raw logs and unpacked data for QuestionUnflagged events raised by the MarketUmaCtfAdapter contract.
type MarketUmaCtfAdapterQuestionUnflaggedIterator struct {
	Event *MarketUmaCtfAdapterQuestionUnflagged // Event containing the contract specifics and raw log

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
func (it *MarketUmaCtfAdapterQuestionUnflaggedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MarketUmaCtfAdapterQuestionUnflagged)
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
		it.Event = new(MarketUmaCtfAdapterQuestionUnflagged)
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
func (it *MarketUmaCtfAdapterQuestionUnflaggedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MarketUmaCtfAdapterQuestionUnflaggedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MarketUmaCtfAdapterQuestionUnflagged represents a QuestionUnflagged event raised by the MarketUmaCtfAdapter contract.
type MarketUmaCtfAdapterQuestionUnflagged struct {
	QuestionId [32]byte
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterQuestionUnflagged is a free log retrieval operation binding the contract event 0x052435bc04fc49113a7bfd9198a92c0852ca622a621800f6da66d4b29b786c05.
//
// Solidity: event QuestionUnflagged(bytes32 indexed questionId)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterFilterer) FilterQuestionUnflagged(opts *bind.FilterOpts, questionId [][32]byte) (*MarketUmaCtfAdapterQuestionUnflaggedIterator, error) {

	var questionIdRule []interface{}
	for _, questionIdItem := range questionId {
		questionIdRule = append(questionIdRule, questionIdItem)
	}

	logs, sub, err := _MarketUmaCtfAdapter.contract.FilterLogs(opts, "QuestionUnflagged", questionIdRule)
	if err != nil {
		return nil, err
	}
	return &MarketUmaCtfAdapterQuestionUnflaggedIterator{contract: _MarketUmaCtfAdapter.contract, event: "QuestionUnflagged", logs: logs, sub: sub}, nil
}

// WatchQuestionUnflagged is a free log subscription operation binding the contract event 0x052435bc04fc49113a7bfd9198a92c0852ca622a621800f6da66d4b29b786c05.
//
// Solidity: event QuestionUnflagged(bytes32 indexed questionId)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterFilterer) WatchQuestionUnflagged(opts *bind.WatchOpts, sink chan<- *MarketUmaCtfAdapterQuestionUnflagged, questionId [][32]byte) (event.Subscription, error) {

	var questionIdRule []interface{}
	for _, questionIdItem := range questionId {
		questionIdRule = append(questionIdRule, questionIdItem)
	}

	logs, sub, err := _MarketUmaCtfAdapter.contract.WatchLogs(opts, "QuestionUnflagged", questionIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MarketUmaCtfAdapterQuestionUnflagged)
				if err := _MarketUmaCtfAdapter.contract.UnpackLog(event, "QuestionUnflagged", log); err != nil {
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

// ParseQuestionUnflagged is a log parse operation binding the contract event 0x052435bc04fc49113a7bfd9198a92c0852ca622a621800f6da66d4b29b786c05.
//
// Solidity: event QuestionUnflagged(bytes32 indexed questionId)
func (_MarketUmaCtfAdapter *MarketUmaCtfAdapterFilterer) ParseQuestionUnflagged(log types.Log) (*MarketUmaCtfAdapterQuestionUnflagged, error) {
	event := new(MarketUmaCtfAdapterQuestionUnflagged)
	if err := _MarketUmaCtfAdapter.contract.UnpackLog(event, "QuestionUnflagged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
