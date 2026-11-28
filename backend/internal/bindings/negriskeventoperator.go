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

// NegRiskEventOperatorMetaData contains all meta data concerning the NegRiskEventOperator contract.
var NegRiskEventOperatorMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[{\"name\":\"adapter\",\"type\":\"address\",\"internalType\":\"contractINegRiskAdapter\"},{\"name\":\"emergencyAdmin_\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"delay\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"DELAY_PERIOD\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"EMERGENCY_SAFETY_PERIOD\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"cancelEmergencyResolution\",\"inputs\":[{\"name\":\"marketId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"emergencyAdmin\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"events\",\"inputs\":[{\"name\":\"marketId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"closeTime\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"optionCount\",\"type\":\"uint8\",\"internalType\":\"uint8\"},{\"name\":\"emergencyWinner\",\"type\":\"uint8\",\"internalType\":\"uint8\"},{\"name\":\"finalized\",\"type\":\"bool\",\"internalType\":\"bool\"},{\"name\":\"emergencyReadyAt\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"finalizeEmergencyResolution\",\"inputs\":[{\"name\":\"marketId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"finalizeEvent\",\"inputs\":[{\"name\":\"marketId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"nrAdapter\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractINegRiskAdapter\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"oracle\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"prepareMarket\",\"inputs\":[{\"name\":\"closeTime\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"optionCount\",\"type\":\"uint8\",\"internalType\":\"uint8\"},{\"name\":\"data\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[{\"name\":\"marketId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"prepareQuestion\",\"inputs\":[{\"name\":\"marketId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"data\",\"type\":\"bytes\",\"internalType\":\"bytes\"},{\"name\":\"requestId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"questionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"questionIds\",\"inputs\":[{\"name\":\"requestId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"registry\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"reportPayouts\",\"inputs\":[{\"name\":\"requestId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"payouts\",\"type\":\"uint256[]\",\"internalType\":\"uint256[]\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"reportedAt\",\"inputs\":[{\"name\":\"questionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"results\",\"inputs\":[{\"name\":\"questionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"scheduleEmergencyResolution\",\"inputs\":[{\"name\":\"marketId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"winner\",\"type\":\"uint8\",\"internalType\":\"uint8\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setOracle\",\"inputs\":[{\"name\":\"oracle_\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setRegistry\",\"inputs\":[{\"name\":\"registry_\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"event\",\"name\":\"EmergencyResolutionCancelled\",\"inputs\":[{\"name\":\"marketId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"EmergencyResolutionScheduled\",\"inputs\":[{\"name\":\"marketId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"winner\",\"type\":\"uint8\",\"indexed\":true,\"internalType\":\"uint8\"},{\"name\":\"readyAt\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"EventFinalized\",\"inputs\":[{\"name\":\"marketId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"winner\",\"type\":\"uint8\",\"indexed\":true,\"internalType\":\"uint8\"},{\"name\":\"emergency\",\"type\":\"bool\",\"indexed\":false,\"internalType\":\"bool\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"QuestionReported\",\"inputs\":[{\"name\":\"marketId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"questionId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"requestId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"result\",\"type\":\"bool\",\"indexed\":false,\"internalType\":\"bool\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"DelayPeriodNotOver\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"EmergencyScheduled\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"EventAlreadyFinalized\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidConfiguration\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidPayouts\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidRequestId\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidWinner\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidWinnerCount\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"MarketOpen\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"NoEmergencyScheduled\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"OnlyOracle\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"QuestionAlreadyReported\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"QuestionWithRequestIdAlreadyPrepared\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"ResultNotAvailable\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"Unauthorized\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"UnknownEvent\",\"inputs\":[]}]",
}

// NegRiskEventOperatorABI is the input ABI used to generate the binding from.
// Deprecated: Use NegRiskEventOperatorMetaData.ABI instead.
var NegRiskEventOperatorABI = NegRiskEventOperatorMetaData.ABI

// NegRiskEventOperator is an auto generated Go binding around an Ethereum contract.
type NegRiskEventOperator struct {
	NegRiskEventOperatorCaller     // Read-only binding to the contract
	NegRiskEventOperatorTransactor // Write-only binding to the contract
	NegRiskEventOperatorFilterer   // Log filterer for contract events
}

// NegRiskEventOperatorCaller is an auto generated read-only Go binding around an Ethereum contract.
type NegRiskEventOperatorCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// NegRiskEventOperatorTransactor is an auto generated write-only Go binding around an Ethereum contract.
type NegRiskEventOperatorTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// NegRiskEventOperatorFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type NegRiskEventOperatorFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// NegRiskEventOperatorSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type NegRiskEventOperatorSession struct {
	Contract     *NegRiskEventOperator // Generic contract binding to set the session for
	CallOpts     bind.CallOpts         // Call options to use throughout this session
	TransactOpts bind.TransactOpts     // Transaction auth options to use throughout this session
}

// NegRiskEventOperatorCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type NegRiskEventOperatorCallerSession struct {
	Contract *NegRiskEventOperatorCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts               // Call options to use throughout this session
}

// NegRiskEventOperatorTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type NegRiskEventOperatorTransactorSession struct {
	Contract     *NegRiskEventOperatorTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts               // Transaction auth options to use throughout this session
}

// NegRiskEventOperatorRaw is an auto generated low-level Go binding around an Ethereum contract.
type NegRiskEventOperatorRaw struct {
	Contract *NegRiskEventOperator // Generic contract binding to access the raw methods on
}

// NegRiskEventOperatorCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type NegRiskEventOperatorCallerRaw struct {
	Contract *NegRiskEventOperatorCaller // Generic read-only contract binding to access the raw methods on
}

// NegRiskEventOperatorTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type NegRiskEventOperatorTransactorRaw struct {
	Contract *NegRiskEventOperatorTransactor // Generic write-only contract binding to access the raw methods on
}

// NewNegRiskEventOperator creates a new instance of NegRiskEventOperator, bound to a specific deployed contract.
func NewNegRiskEventOperator(address common.Address, backend bind.ContractBackend) (*NegRiskEventOperator, error) {
	contract, err := bindNegRiskEventOperator(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &NegRiskEventOperator{NegRiskEventOperatorCaller: NegRiskEventOperatorCaller{contract: contract}, NegRiskEventOperatorTransactor: NegRiskEventOperatorTransactor{contract: contract}, NegRiskEventOperatorFilterer: NegRiskEventOperatorFilterer{contract: contract}}, nil
}

// NewNegRiskEventOperatorCaller creates a new read-only instance of NegRiskEventOperator, bound to a specific deployed contract.
func NewNegRiskEventOperatorCaller(address common.Address, caller bind.ContractCaller) (*NegRiskEventOperatorCaller, error) {
	contract, err := bindNegRiskEventOperator(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &NegRiskEventOperatorCaller{contract: contract}, nil
}

// NewNegRiskEventOperatorTransactor creates a new write-only instance of NegRiskEventOperator, bound to a specific deployed contract.
func NewNegRiskEventOperatorTransactor(address common.Address, transactor bind.ContractTransactor) (*NegRiskEventOperatorTransactor, error) {
	contract, err := bindNegRiskEventOperator(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &NegRiskEventOperatorTransactor{contract: contract}, nil
}

// NewNegRiskEventOperatorFilterer creates a new log filterer instance of NegRiskEventOperator, bound to a specific deployed contract.
func NewNegRiskEventOperatorFilterer(address common.Address, filterer bind.ContractFilterer) (*NegRiskEventOperatorFilterer, error) {
	contract, err := bindNegRiskEventOperator(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &NegRiskEventOperatorFilterer{contract: contract}, nil
}

// bindNegRiskEventOperator binds a generic wrapper to an already deployed contract.
func bindNegRiskEventOperator(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := NegRiskEventOperatorMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_NegRiskEventOperator *NegRiskEventOperatorRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _NegRiskEventOperator.Contract.NegRiskEventOperatorCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_NegRiskEventOperator *NegRiskEventOperatorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _NegRiskEventOperator.Contract.NegRiskEventOperatorTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_NegRiskEventOperator *NegRiskEventOperatorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _NegRiskEventOperator.Contract.NegRiskEventOperatorTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_NegRiskEventOperator *NegRiskEventOperatorCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _NegRiskEventOperator.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_NegRiskEventOperator *NegRiskEventOperatorTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _NegRiskEventOperator.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_NegRiskEventOperator *NegRiskEventOperatorTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _NegRiskEventOperator.Contract.contract.Transact(opts, method, params...)
}

// DELAYPERIOD is a free data retrieval call binding the contract method 0xe71a02e1.
//
// Solidity: function DELAY_PERIOD() view returns(uint256)
func (_NegRiskEventOperator *NegRiskEventOperatorCaller) DELAYPERIOD(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _NegRiskEventOperator.contract.Call(opts, &out, "DELAY_PERIOD")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// DELAYPERIOD is a free data retrieval call binding the contract method 0xe71a02e1.
//
// Solidity: function DELAY_PERIOD() view returns(uint256)
func (_NegRiskEventOperator *NegRiskEventOperatorSession) DELAYPERIOD() (*big.Int, error) {
	return _NegRiskEventOperator.Contract.DELAYPERIOD(&_NegRiskEventOperator.CallOpts)
}

// DELAYPERIOD is a free data retrieval call binding the contract method 0xe71a02e1.
//
// Solidity: function DELAY_PERIOD() view returns(uint256)
func (_NegRiskEventOperator *NegRiskEventOperatorCallerSession) DELAYPERIOD() (*big.Int, error) {
	return _NegRiskEventOperator.Contract.DELAYPERIOD(&_NegRiskEventOperator.CallOpts)
}

// EMERGENCYSAFETYPERIOD is a free data retrieval call binding the contract method 0x1cfaeaaf.
//
// Solidity: function EMERGENCY_SAFETY_PERIOD() view returns(uint256)
func (_NegRiskEventOperator *NegRiskEventOperatorCaller) EMERGENCYSAFETYPERIOD(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _NegRiskEventOperator.contract.Call(opts, &out, "EMERGENCY_SAFETY_PERIOD")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// EMERGENCYSAFETYPERIOD is a free data retrieval call binding the contract method 0x1cfaeaaf.
//
// Solidity: function EMERGENCY_SAFETY_PERIOD() view returns(uint256)
func (_NegRiskEventOperator *NegRiskEventOperatorSession) EMERGENCYSAFETYPERIOD() (*big.Int, error) {
	return _NegRiskEventOperator.Contract.EMERGENCYSAFETYPERIOD(&_NegRiskEventOperator.CallOpts)
}

// EMERGENCYSAFETYPERIOD is a free data retrieval call binding the contract method 0x1cfaeaaf.
//
// Solidity: function EMERGENCY_SAFETY_PERIOD() view returns(uint256)
func (_NegRiskEventOperator *NegRiskEventOperatorCallerSession) EMERGENCYSAFETYPERIOD() (*big.Int, error) {
	return _NegRiskEventOperator.Contract.EMERGENCYSAFETYPERIOD(&_NegRiskEventOperator.CallOpts)
}

// EmergencyAdmin is a free data retrieval call binding the contract method 0x70905dce.
//
// Solidity: function emergencyAdmin() view returns(address)
func (_NegRiskEventOperator *NegRiskEventOperatorCaller) EmergencyAdmin(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _NegRiskEventOperator.contract.Call(opts, &out, "emergencyAdmin")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// EmergencyAdmin is a free data retrieval call binding the contract method 0x70905dce.
//
// Solidity: function emergencyAdmin() view returns(address)
func (_NegRiskEventOperator *NegRiskEventOperatorSession) EmergencyAdmin() (common.Address, error) {
	return _NegRiskEventOperator.Contract.EmergencyAdmin(&_NegRiskEventOperator.CallOpts)
}

// EmergencyAdmin is a free data retrieval call binding the contract method 0x70905dce.
//
// Solidity: function emergencyAdmin() view returns(address)
func (_NegRiskEventOperator *NegRiskEventOperatorCallerSession) EmergencyAdmin() (common.Address, error) {
	return _NegRiskEventOperator.Contract.EmergencyAdmin(&_NegRiskEventOperator.CallOpts)
}

// Events is a free data retrieval call binding the contract method 0xbfdc4a61.
//
// Solidity: function events(bytes32 marketId) view returns(uint64 closeTime, uint8 optionCount, uint8 emergencyWinner, bool finalized, uint256 emergencyReadyAt)
func (_NegRiskEventOperator *NegRiskEventOperatorCaller) Events(opts *bind.CallOpts, marketId [32]byte) (struct {
	CloseTime        uint64
	OptionCount      uint8
	EmergencyWinner  uint8
	Finalized        bool
	EmergencyReadyAt *big.Int
}, error) {
	var out []interface{}
	err := _NegRiskEventOperator.contract.Call(opts, &out, "events", marketId)

	outstruct := new(struct {
		CloseTime        uint64
		OptionCount      uint8
		EmergencyWinner  uint8
		Finalized        bool
		EmergencyReadyAt *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.CloseTime = *abi.ConvertType(out[0], new(uint64)).(*uint64)
	outstruct.OptionCount = *abi.ConvertType(out[1], new(uint8)).(*uint8)
	outstruct.EmergencyWinner = *abi.ConvertType(out[2], new(uint8)).(*uint8)
	outstruct.Finalized = *abi.ConvertType(out[3], new(bool)).(*bool)
	outstruct.EmergencyReadyAt = *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// Events is a free data retrieval call binding the contract method 0xbfdc4a61.
//
// Solidity: function events(bytes32 marketId) view returns(uint64 closeTime, uint8 optionCount, uint8 emergencyWinner, bool finalized, uint256 emergencyReadyAt)
func (_NegRiskEventOperator *NegRiskEventOperatorSession) Events(marketId [32]byte) (struct {
	CloseTime        uint64
	OptionCount      uint8
	EmergencyWinner  uint8
	Finalized        bool
	EmergencyReadyAt *big.Int
}, error) {
	return _NegRiskEventOperator.Contract.Events(&_NegRiskEventOperator.CallOpts, marketId)
}

// Events is a free data retrieval call binding the contract method 0xbfdc4a61.
//
// Solidity: function events(bytes32 marketId) view returns(uint64 closeTime, uint8 optionCount, uint8 emergencyWinner, bool finalized, uint256 emergencyReadyAt)
func (_NegRiskEventOperator *NegRiskEventOperatorCallerSession) Events(marketId [32]byte) (struct {
	CloseTime        uint64
	OptionCount      uint8
	EmergencyWinner  uint8
	Finalized        bool
	EmergencyReadyAt *big.Int
}, error) {
	return _NegRiskEventOperator.Contract.Events(&_NegRiskEventOperator.CallOpts, marketId)
}

// NrAdapter is a free data retrieval call binding the contract method 0x25c0520a.
//
// Solidity: function nrAdapter() view returns(address)
func (_NegRiskEventOperator *NegRiskEventOperatorCaller) NrAdapter(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _NegRiskEventOperator.contract.Call(opts, &out, "nrAdapter")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// NrAdapter is a free data retrieval call binding the contract method 0x25c0520a.
//
// Solidity: function nrAdapter() view returns(address)
func (_NegRiskEventOperator *NegRiskEventOperatorSession) NrAdapter() (common.Address, error) {
	return _NegRiskEventOperator.Contract.NrAdapter(&_NegRiskEventOperator.CallOpts)
}

// NrAdapter is a free data retrieval call binding the contract method 0x25c0520a.
//
// Solidity: function nrAdapter() view returns(address)
func (_NegRiskEventOperator *NegRiskEventOperatorCallerSession) NrAdapter() (common.Address, error) {
	return _NegRiskEventOperator.Contract.NrAdapter(&_NegRiskEventOperator.CallOpts)
}

// Oracle is a free data retrieval call binding the contract method 0x7dc0d1d0.
//
// Solidity: function oracle() view returns(address)
func (_NegRiskEventOperator *NegRiskEventOperatorCaller) Oracle(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _NegRiskEventOperator.contract.Call(opts, &out, "oracle")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Oracle is a free data retrieval call binding the contract method 0x7dc0d1d0.
//
// Solidity: function oracle() view returns(address)
func (_NegRiskEventOperator *NegRiskEventOperatorSession) Oracle() (common.Address, error) {
	return _NegRiskEventOperator.Contract.Oracle(&_NegRiskEventOperator.CallOpts)
}

// Oracle is a free data retrieval call binding the contract method 0x7dc0d1d0.
//
// Solidity: function oracle() view returns(address)
func (_NegRiskEventOperator *NegRiskEventOperatorCallerSession) Oracle() (common.Address, error) {
	return _NegRiskEventOperator.Contract.Oracle(&_NegRiskEventOperator.CallOpts)
}

// QuestionIds is a free data retrieval call binding the contract method 0xdc89a198.
//
// Solidity: function questionIds(bytes32 requestId) view returns(bytes32)
func (_NegRiskEventOperator *NegRiskEventOperatorCaller) QuestionIds(opts *bind.CallOpts, requestId [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _NegRiskEventOperator.contract.Call(opts, &out, "questionIds", requestId)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// QuestionIds is a free data retrieval call binding the contract method 0xdc89a198.
//
// Solidity: function questionIds(bytes32 requestId) view returns(bytes32)
func (_NegRiskEventOperator *NegRiskEventOperatorSession) QuestionIds(requestId [32]byte) ([32]byte, error) {
	return _NegRiskEventOperator.Contract.QuestionIds(&_NegRiskEventOperator.CallOpts, requestId)
}

// QuestionIds is a free data retrieval call binding the contract method 0xdc89a198.
//
// Solidity: function questionIds(bytes32 requestId) view returns(bytes32)
func (_NegRiskEventOperator *NegRiskEventOperatorCallerSession) QuestionIds(requestId [32]byte) ([32]byte, error) {
	return _NegRiskEventOperator.Contract.QuestionIds(&_NegRiskEventOperator.CallOpts, requestId)
}

// Registry is a free data retrieval call binding the contract method 0x7b103999.
//
// Solidity: function registry() view returns(address)
func (_NegRiskEventOperator *NegRiskEventOperatorCaller) Registry(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _NegRiskEventOperator.contract.Call(opts, &out, "registry")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Registry is a free data retrieval call binding the contract method 0x7b103999.
//
// Solidity: function registry() view returns(address)
func (_NegRiskEventOperator *NegRiskEventOperatorSession) Registry() (common.Address, error) {
	return _NegRiskEventOperator.Contract.Registry(&_NegRiskEventOperator.CallOpts)
}

// Registry is a free data retrieval call binding the contract method 0x7b103999.
//
// Solidity: function registry() view returns(address)
func (_NegRiskEventOperator *NegRiskEventOperatorCallerSession) Registry() (common.Address, error) {
	return _NegRiskEventOperator.Contract.Registry(&_NegRiskEventOperator.CallOpts)
}

// ReportedAt is a free data retrieval call binding the contract method 0x6e88c8fd.
//
// Solidity: function reportedAt(bytes32 questionId) view returns(uint256)
func (_NegRiskEventOperator *NegRiskEventOperatorCaller) ReportedAt(opts *bind.CallOpts, questionId [32]byte) (*big.Int, error) {
	var out []interface{}
	err := _NegRiskEventOperator.contract.Call(opts, &out, "reportedAt", questionId)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ReportedAt is a free data retrieval call binding the contract method 0x6e88c8fd.
//
// Solidity: function reportedAt(bytes32 questionId) view returns(uint256)
func (_NegRiskEventOperator *NegRiskEventOperatorSession) ReportedAt(questionId [32]byte) (*big.Int, error) {
	return _NegRiskEventOperator.Contract.ReportedAt(&_NegRiskEventOperator.CallOpts, questionId)
}

// ReportedAt is a free data retrieval call binding the contract method 0x6e88c8fd.
//
// Solidity: function reportedAt(bytes32 questionId) view returns(uint256)
func (_NegRiskEventOperator *NegRiskEventOperatorCallerSession) ReportedAt(questionId [32]byte) (*big.Int, error) {
	return _NegRiskEventOperator.Contract.ReportedAt(&_NegRiskEventOperator.CallOpts, questionId)
}

// Results is a free data retrieval call binding the contract method 0x4c6b25b1.
//
// Solidity: function results(bytes32 questionId) view returns(bool)
func (_NegRiskEventOperator *NegRiskEventOperatorCaller) Results(opts *bind.CallOpts, questionId [32]byte) (bool, error) {
	var out []interface{}
	err := _NegRiskEventOperator.contract.Call(opts, &out, "results", questionId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Results is a free data retrieval call binding the contract method 0x4c6b25b1.
//
// Solidity: function results(bytes32 questionId) view returns(bool)
func (_NegRiskEventOperator *NegRiskEventOperatorSession) Results(questionId [32]byte) (bool, error) {
	return _NegRiskEventOperator.Contract.Results(&_NegRiskEventOperator.CallOpts, questionId)
}

// Results is a free data retrieval call binding the contract method 0x4c6b25b1.
//
// Solidity: function results(bytes32 questionId) view returns(bool)
func (_NegRiskEventOperator *NegRiskEventOperatorCallerSession) Results(questionId [32]byte) (bool, error) {
	return _NegRiskEventOperator.Contract.Results(&_NegRiskEventOperator.CallOpts, questionId)
}

// CancelEmergencyResolution is a paid mutator transaction binding the contract method 0x602659f7.
//
// Solidity: function cancelEmergencyResolution(bytes32 marketId) returns()
func (_NegRiskEventOperator *NegRiskEventOperatorTransactor) CancelEmergencyResolution(opts *bind.TransactOpts, marketId [32]byte) (*types.Transaction, error) {
	return _NegRiskEventOperator.contract.Transact(opts, "cancelEmergencyResolution", marketId)
}

// CancelEmergencyResolution is a paid mutator transaction binding the contract method 0x602659f7.
//
// Solidity: function cancelEmergencyResolution(bytes32 marketId) returns()
func (_NegRiskEventOperator *NegRiskEventOperatorSession) CancelEmergencyResolution(marketId [32]byte) (*types.Transaction, error) {
	return _NegRiskEventOperator.Contract.CancelEmergencyResolution(&_NegRiskEventOperator.TransactOpts, marketId)
}

// CancelEmergencyResolution is a paid mutator transaction binding the contract method 0x602659f7.
//
// Solidity: function cancelEmergencyResolution(bytes32 marketId) returns()
func (_NegRiskEventOperator *NegRiskEventOperatorTransactorSession) CancelEmergencyResolution(marketId [32]byte) (*types.Transaction, error) {
	return _NegRiskEventOperator.Contract.CancelEmergencyResolution(&_NegRiskEventOperator.TransactOpts, marketId)
}

// FinalizeEmergencyResolution is a paid mutator transaction binding the contract method 0x289bab76.
//
// Solidity: function finalizeEmergencyResolution(bytes32 marketId) returns()
func (_NegRiskEventOperator *NegRiskEventOperatorTransactor) FinalizeEmergencyResolution(opts *bind.TransactOpts, marketId [32]byte) (*types.Transaction, error) {
	return _NegRiskEventOperator.contract.Transact(opts, "finalizeEmergencyResolution", marketId)
}

// FinalizeEmergencyResolution is a paid mutator transaction binding the contract method 0x289bab76.
//
// Solidity: function finalizeEmergencyResolution(bytes32 marketId) returns()
func (_NegRiskEventOperator *NegRiskEventOperatorSession) FinalizeEmergencyResolution(marketId [32]byte) (*types.Transaction, error) {
	return _NegRiskEventOperator.Contract.FinalizeEmergencyResolution(&_NegRiskEventOperator.TransactOpts, marketId)
}

// FinalizeEmergencyResolution is a paid mutator transaction binding the contract method 0x289bab76.
//
// Solidity: function finalizeEmergencyResolution(bytes32 marketId) returns()
func (_NegRiskEventOperator *NegRiskEventOperatorTransactorSession) FinalizeEmergencyResolution(marketId [32]byte) (*types.Transaction, error) {
	return _NegRiskEventOperator.Contract.FinalizeEmergencyResolution(&_NegRiskEventOperator.TransactOpts, marketId)
}

// FinalizeEvent is a paid mutator transaction binding the contract method 0x13f20459.
//
// Solidity: function finalizeEvent(bytes32 marketId) returns()
func (_NegRiskEventOperator *NegRiskEventOperatorTransactor) FinalizeEvent(opts *bind.TransactOpts, marketId [32]byte) (*types.Transaction, error) {
	return _NegRiskEventOperator.contract.Transact(opts, "finalizeEvent", marketId)
}

// FinalizeEvent is a paid mutator transaction binding the contract method 0x13f20459.
//
// Solidity: function finalizeEvent(bytes32 marketId) returns()
func (_NegRiskEventOperator *NegRiskEventOperatorSession) FinalizeEvent(marketId [32]byte) (*types.Transaction, error) {
	return _NegRiskEventOperator.Contract.FinalizeEvent(&_NegRiskEventOperator.TransactOpts, marketId)
}

// FinalizeEvent is a paid mutator transaction binding the contract method 0x13f20459.
//
// Solidity: function finalizeEvent(bytes32 marketId) returns()
func (_NegRiskEventOperator *NegRiskEventOperatorTransactorSession) FinalizeEvent(marketId [32]byte) (*types.Transaction, error) {
	return _NegRiskEventOperator.Contract.FinalizeEvent(&_NegRiskEventOperator.TransactOpts, marketId)
}

// PrepareMarket is a paid mutator transaction binding the contract method 0x3c5bd2f6.
//
// Solidity: function prepareMarket(uint64 closeTime, uint8 optionCount, bytes data) returns(bytes32 marketId)
func (_NegRiskEventOperator *NegRiskEventOperatorTransactor) PrepareMarket(opts *bind.TransactOpts, closeTime uint64, optionCount uint8, data []byte) (*types.Transaction, error) {
	return _NegRiskEventOperator.contract.Transact(opts, "prepareMarket", closeTime, optionCount, data)
}

// PrepareMarket is a paid mutator transaction binding the contract method 0x3c5bd2f6.
//
// Solidity: function prepareMarket(uint64 closeTime, uint8 optionCount, bytes data) returns(bytes32 marketId)
func (_NegRiskEventOperator *NegRiskEventOperatorSession) PrepareMarket(closeTime uint64, optionCount uint8, data []byte) (*types.Transaction, error) {
	return _NegRiskEventOperator.Contract.PrepareMarket(&_NegRiskEventOperator.TransactOpts, closeTime, optionCount, data)
}

// PrepareMarket is a paid mutator transaction binding the contract method 0x3c5bd2f6.
//
// Solidity: function prepareMarket(uint64 closeTime, uint8 optionCount, bytes data) returns(bytes32 marketId)
func (_NegRiskEventOperator *NegRiskEventOperatorTransactorSession) PrepareMarket(closeTime uint64, optionCount uint8, data []byte) (*types.Transaction, error) {
	return _NegRiskEventOperator.Contract.PrepareMarket(&_NegRiskEventOperator.TransactOpts, closeTime, optionCount, data)
}

// PrepareQuestion is a paid mutator transaction binding the contract method 0xead41243.
//
// Solidity: function prepareQuestion(bytes32 marketId, bytes data, bytes32 requestId) returns(bytes32 questionId)
func (_NegRiskEventOperator *NegRiskEventOperatorTransactor) PrepareQuestion(opts *bind.TransactOpts, marketId [32]byte, data []byte, requestId [32]byte) (*types.Transaction, error) {
	return _NegRiskEventOperator.contract.Transact(opts, "prepareQuestion", marketId, data, requestId)
}

// PrepareQuestion is a paid mutator transaction binding the contract method 0xead41243.
//
// Solidity: function prepareQuestion(bytes32 marketId, bytes data, bytes32 requestId) returns(bytes32 questionId)
func (_NegRiskEventOperator *NegRiskEventOperatorSession) PrepareQuestion(marketId [32]byte, data []byte, requestId [32]byte) (*types.Transaction, error) {
	return _NegRiskEventOperator.Contract.PrepareQuestion(&_NegRiskEventOperator.TransactOpts, marketId, data, requestId)
}

// PrepareQuestion is a paid mutator transaction binding the contract method 0xead41243.
//
// Solidity: function prepareQuestion(bytes32 marketId, bytes data, bytes32 requestId) returns(bytes32 questionId)
func (_NegRiskEventOperator *NegRiskEventOperatorTransactorSession) PrepareQuestion(marketId [32]byte, data []byte, requestId [32]byte) (*types.Transaction, error) {
	return _NegRiskEventOperator.Contract.PrepareQuestion(&_NegRiskEventOperator.TransactOpts, marketId, data, requestId)
}

// ReportPayouts is a paid mutator transaction binding the contract method 0xc49298ac.
//
// Solidity: function reportPayouts(bytes32 requestId, uint256[] payouts) returns()
func (_NegRiskEventOperator *NegRiskEventOperatorTransactor) ReportPayouts(opts *bind.TransactOpts, requestId [32]byte, payouts []*big.Int) (*types.Transaction, error) {
	return _NegRiskEventOperator.contract.Transact(opts, "reportPayouts", requestId, payouts)
}

// ReportPayouts is a paid mutator transaction binding the contract method 0xc49298ac.
//
// Solidity: function reportPayouts(bytes32 requestId, uint256[] payouts) returns()
func (_NegRiskEventOperator *NegRiskEventOperatorSession) ReportPayouts(requestId [32]byte, payouts []*big.Int) (*types.Transaction, error) {
	return _NegRiskEventOperator.Contract.ReportPayouts(&_NegRiskEventOperator.TransactOpts, requestId, payouts)
}

// ReportPayouts is a paid mutator transaction binding the contract method 0xc49298ac.
//
// Solidity: function reportPayouts(bytes32 requestId, uint256[] payouts) returns()
func (_NegRiskEventOperator *NegRiskEventOperatorTransactorSession) ReportPayouts(requestId [32]byte, payouts []*big.Int) (*types.Transaction, error) {
	return _NegRiskEventOperator.Contract.ReportPayouts(&_NegRiskEventOperator.TransactOpts, requestId, payouts)
}

// ScheduleEmergencyResolution is a paid mutator transaction binding the contract method 0xea3904c2.
//
// Solidity: function scheduleEmergencyResolution(bytes32 marketId, uint8 winner) returns()
func (_NegRiskEventOperator *NegRiskEventOperatorTransactor) ScheduleEmergencyResolution(opts *bind.TransactOpts, marketId [32]byte, winner uint8) (*types.Transaction, error) {
	return _NegRiskEventOperator.contract.Transact(opts, "scheduleEmergencyResolution", marketId, winner)
}

// ScheduleEmergencyResolution is a paid mutator transaction binding the contract method 0xea3904c2.
//
// Solidity: function scheduleEmergencyResolution(bytes32 marketId, uint8 winner) returns()
func (_NegRiskEventOperator *NegRiskEventOperatorSession) ScheduleEmergencyResolution(marketId [32]byte, winner uint8) (*types.Transaction, error) {
	return _NegRiskEventOperator.Contract.ScheduleEmergencyResolution(&_NegRiskEventOperator.TransactOpts, marketId, winner)
}

// ScheduleEmergencyResolution is a paid mutator transaction binding the contract method 0xea3904c2.
//
// Solidity: function scheduleEmergencyResolution(bytes32 marketId, uint8 winner) returns()
func (_NegRiskEventOperator *NegRiskEventOperatorTransactorSession) ScheduleEmergencyResolution(marketId [32]byte, winner uint8) (*types.Transaction, error) {
	return _NegRiskEventOperator.Contract.ScheduleEmergencyResolution(&_NegRiskEventOperator.TransactOpts, marketId, winner)
}

// SetOracle is a paid mutator transaction binding the contract method 0x7adbf973.
//
// Solidity: function setOracle(address oracle_) returns()
func (_NegRiskEventOperator *NegRiskEventOperatorTransactor) SetOracle(opts *bind.TransactOpts, oracle_ common.Address) (*types.Transaction, error) {
	return _NegRiskEventOperator.contract.Transact(opts, "setOracle", oracle_)
}

// SetOracle is a paid mutator transaction binding the contract method 0x7adbf973.
//
// Solidity: function setOracle(address oracle_) returns()
func (_NegRiskEventOperator *NegRiskEventOperatorSession) SetOracle(oracle_ common.Address) (*types.Transaction, error) {
	return _NegRiskEventOperator.Contract.SetOracle(&_NegRiskEventOperator.TransactOpts, oracle_)
}

// SetOracle is a paid mutator transaction binding the contract method 0x7adbf973.
//
// Solidity: function setOracle(address oracle_) returns()
func (_NegRiskEventOperator *NegRiskEventOperatorTransactorSession) SetOracle(oracle_ common.Address) (*types.Transaction, error) {
	return _NegRiskEventOperator.Contract.SetOracle(&_NegRiskEventOperator.TransactOpts, oracle_)
}

// SetRegistry is a paid mutator transaction binding the contract method 0xa91ee0dc.
//
// Solidity: function setRegistry(address registry_) returns()
func (_NegRiskEventOperator *NegRiskEventOperatorTransactor) SetRegistry(opts *bind.TransactOpts, registry_ common.Address) (*types.Transaction, error) {
	return _NegRiskEventOperator.contract.Transact(opts, "setRegistry", registry_)
}

// SetRegistry is a paid mutator transaction binding the contract method 0xa91ee0dc.
//
// Solidity: function setRegistry(address registry_) returns()
func (_NegRiskEventOperator *NegRiskEventOperatorSession) SetRegistry(registry_ common.Address) (*types.Transaction, error) {
	return _NegRiskEventOperator.Contract.SetRegistry(&_NegRiskEventOperator.TransactOpts, registry_)
}

// SetRegistry is a paid mutator transaction binding the contract method 0xa91ee0dc.
//
// Solidity: function setRegistry(address registry_) returns()
func (_NegRiskEventOperator *NegRiskEventOperatorTransactorSession) SetRegistry(registry_ common.Address) (*types.Transaction, error) {
	return _NegRiskEventOperator.Contract.SetRegistry(&_NegRiskEventOperator.TransactOpts, registry_)
}

// NegRiskEventOperatorEmergencyResolutionCancelledIterator is returned from FilterEmergencyResolutionCancelled and is used to iterate over the raw logs and unpacked data for EmergencyResolutionCancelled events raised by the NegRiskEventOperator contract.
type NegRiskEventOperatorEmergencyResolutionCancelledIterator struct {
	Event *NegRiskEventOperatorEmergencyResolutionCancelled // Event containing the contract specifics and raw log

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
func (it *NegRiskEventOperatorEmergencyResolutionCancelledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(NegRiskEventOperatorEmergencyResolutionCancelled)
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
		it.Event = new(NegRiskEventOperatorEmergencyResolutionCancelled)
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
func (it *NegRiskEventOperatorEmergencyResolutionCancelledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *NegRiskEventOperatorEmergencyResolutionCancelledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// NegRiskEventOperatorEmergencyResolutionCancelled represents a EmergencyResolutionCancelled event raised by the NegRiskEventOperator contract.
type NegRiskEventOperatorEmergencyResolutionCancelled struct {
	MarketId [32]byte
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterEmergencyResolutionCancelled is a free log retrieval operation binding the contract event 0x66c11788e4bbb57bed45dbded820479415276e8c6cfac197d04a400ea6e547a2.
//
// Solidity: event EmergencyResolutionCancelled(bytes32 indexed marketId)
func (_NegRiskEventOperator *NegRiskEventOperatorFilterer) FilterEmergencyResolutionCancelled(opts *bind.FilterOpts, marketId [][32]byte) (*NegRiskEventOperatorEmergencyResolutionCancelledIterator, error) {

	var marketIdRule []interface{}
	for _, marketIdItem := range marketId {
		marketIdRule = append(marketIdRule, marketIdItem)
	}

	logs, sub, err := _NegRiskEventOperator.contract.FilterLogs(opts, "EmergencyResolutionCancelled", marketIdRule)
	if err != nil {
		return nil, err
	}
	return &NegRiskEventOperatorEmergencyResolutionCancelledIterator{contract: _NegRiskEventOperator.contract, event: "EmergencyResolutionCancelled", logs: logs, sub: sub}, nil
}

// WatchEmergencyResolutionCancelled is a free log subscription operation binding the contract event 0x66c11788e4bbb57bed45dbded820479415276e8c6cfac197d04a400ea6e547a2.
//
// Solidity: event EmergencyResolutionCancelled(bytes32 indexed marketId)
func (_NegRiskEventOperator *NegRiskEventOperatorFilterer) WatchEmergencyResolutionCancelled(opts *bind.WatchOpts, sink chan<- *NegRiskEventOperatorEmergencyResolutionCancelled, marketId [][32]byte) (event.Subscription, error) {

	var marketIdRule []interface{}
	for _, marketIdItem := range marketId {
		marketIdRule = append(marketIdRule, marketIdItem)
	}

	logs, sub, err := _NegRiskEventOperator.contract.WatchLogs(opts, "EmergencyResolutionCancelled", marketIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(NegRiskEventOperatorEmergencyResolutionCancelled)
				if err := _NegRiskEventOperator.contract.UnpackLog(event, "EmergencyResolutionCancelled", log); err != nil {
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

// ParseEmergencyResolutionCancelled is a log parse operation binding the contract event 0x66c11788e4bbb57bed45dbded820479415276e8c6cfac197d04a400ea6e547a2.
//
// Solidity: event EmergencyResolutionCancelled(bytes32 indexed marketId)
func (_NegRiskEventOperator *NegRiskEventOperatorFilterer) ParseEmergencyResolutionCancelled(log types.Log) (*NegRiskEventOperatorEmergencyResolutionCancelled, error) {
	event := new(NegRiskEventOperatorEmergencyResolutionCancelled)
	if err := _NegRiskEventOperator.contract.UnpackLog(event, "EmergencyResolutionCancelled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// NegRiskEventOperatorEmergencyResolutionScheduledIterator is returned from FilterEmergencyResolutionScheduled and is used to iterate over the raw logs and unpacked data for EmergencyResolutionScheduled events raised by the NegRiskEventOperator contract.
type NegRiskEventOperatorEmergencyResolutionScheduledIterator struct {
	Event *NegRiskEventOperatorEmergencyResolutionScheduled // Event containing the contract specifics and raw log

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
func (it *NegRiskEventOperatorEmergencyResolutionScheduledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(NegRiskEventOperatorEmergencyResolutionScheduled)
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
		it.Event = new(NegRiskEventOperatorEmergencyResolutionScheduled)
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
func (it *NegRiskEventOperatorEmergencyResolutionScheduledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *NegRiskEventOperatorEmergencyResolutionScheduledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// NegRiskEventOperatorEmergencyResolutionScheduled represents a EmergencyResolutionScheduled event raised by the NegRiskEventOperator contract.
type NegRiskEventOperatorEmergencyResolutionScheduled struct {
	MarketId [32]byte
	Winner   uint8
	ReadyAt  *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterEmergencyResolutionScheduled is a free log retrieval operation binding the contract event 0xb74ef33bded86a638d3c427e7a2bd8ccf03b171c962be5977c87758bfdd497b1.
//
// Solidity: event EmergencyResolutionScheduled(bytes32 indexed marketId, uint8 indexed winner, uint256 readyAt)
func (_NegRiskEventOperator *NegRiskEventOperatorFilterer) FilterEmergencyResolutionScheduled(opts *bind.FilterOpts, marketId [][32]byte, winner []uint8) (*NegRiskEventOperatorEmergencyResolutionScheduledIterator, error) {

	var marketIdRule []interface{}
	for _, marketIdItem := range marketId {
		marketIdRule = append(marketIdRule, marketIdItem)
	}
	var winnerRule []interface{}
	for _, winnerItem := range winner {
		winnerRule = append(winnerRule, winnerItem)
	}

	logs, sub, err := _NegRiskEventOperator.contract.FilterLogs(opts, "EmergencyResolutionScheduled", marketIdRule, winnerRule)
	if err != nil {
		return nil, err
	}
	return &NegRiskEventOperatorEmergencyResolutionScheduledIterator{contract: _NegRiskEventOperator.contract, event: "EmergencyResolutionScheduled", logs: logs, sub: sub}, nil
}

// WatchEmergencyResolutionScheduled is a free log subscription operation binding the contract event 0xb74ef33bded86a638d3c427e7a2bd8ccf03b171c962be5977c87758bfdd497b1.
//
// Solidity: event EmergencyResolutionScheduled(bytes32 indexed marketId, uint8 indexed winner, uint256 readyAt)
func (_NegRiskEventOperator *NegRiskEventOperatorFilterer) WatchEmergencyResolutionScheduled(opts *bind.WatchOpts, sink chan<- *NegRiskEventOperatorEmergencyResolutionScheduled, marketId [][32]byte, winner []uint8) (event.Subscription, error) {

	var marketIdRule []interface{}
	for _, marketIdItem := range marketId {
		marketIdRule = append(marketIdRule, marketIdItem)
	}
	var winnerRule []interface{}
	for _, winnerItem := range winner {
		winnerRule = append(winnerRule, winnerItem)
	}

	logs, sub, err := _NegRiskEventOperator.contract.WatchLogs(opts, "EmergencyResolutionScheduled", marketIdRule, winnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(NegRiskEventOperatorEmergencyResolutionScheduled)
				if err := _NegRiskEventOperator.contract.UnpackLog(event, "EmergencyResolutionScheduled", log); err != nil {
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

// ParseEmergencyResolutionScheduled is a log parse operation binding the contract event 0xb74ef33bded86a638d3c427e7a2bd8ccf03b171c962be5977c87758bfdd497b1.
//
// Solidity: event EmergencyResolutionScheduled(bytes32 indexed marketId, uint8 indexed winner, uint256 readyAt)
func (_NegRiskEventOperator *NegRiskEventOperatorFilterer) ParseEmergencyResolutionScheduled(log types.Log) (*NegRiskEventOperatorEmergencyResolutionScheduled, error) {
	event := new(NegRiskEventOperatorEmergencyResolutionScheduled)
	if err := _NegRiskEventOperator.contract.UnpackLog(event, "EmergencyResolutionScheduled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// NegRiskEventOperatorEventFinalizedIterator is returned from FilterEventFinalized and is used to iterate over the raw logs and unpacked data for EventFinalized events raised by the NegRiskEventOperator contract.
type NegRiskEventOperatorEventFinalizedIterator struct {
	Event *NegRiskEventOperatorEventFinalized // Event containing the contract specifics and raw log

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
func (it *NegRiskEventOperatorEventFinalizedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(NegRiskEventOperatorEventFinalized)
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
		it.Event = new(NegRiskEventOperatorEventFinalized)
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
func (it *NegRiskEventOperatorEventFinalizedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *NegRiskEventOperatorEventFinalizedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// NegRiskEventOperatorEventFinalized represents a EventFinalized event raised by the NegRiskEventOperator contract.
type NegRiskEventOperatorEventFinalized struct {
	MarketId  [32]byte
	Winner    uint8
	Emergency bool
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterEventFinalized is a free log retrieval operation binding the contract event 0xf6504b3961ee01910e40945daaec984e6e6bc4b7c8b84a1d261591b0e8baee01.
//
// Solidity: event EventFinalized(bytes32 indexed marketId, uint8 indexed winner, bool emergency)
func (_NegRiskEventOperator *NegRiskEventOperatorFilterer) FilterEventFinalized(opts *bind.FilterOpts, marketId [][32]byte, winner []uint8) (*NegRiskEventOperatorEventFinalizedIterator, error) {

	var marketIdRule []interface{}
	for _, marketIdItem := range marketId {
		marketIdRule = append(marketIdRule, marketIdItem)
	}
	var winnerRule []interface{}
	for _, winnerItem := range winner {
		winnerRule = append(winnerRule, winnerItem)
	}

	logs, sub, err := _NegRiskEventOperator.contract.FilterLogs(opts, "EventFinalized", marketIdRule, winnerRule)
	if err != nil {
		return nil, err
	}
	return &NegRiskEventOperatorEventFinalizedIterator{contract: _NegRiskEventOperator.contract, event: "EventFinalized", logs: logs, sub: sub}, nil
}

// WatchEventFinalized is a free log subscription operation binding the contract event 0xf6504b3961ee01910e40945daaec984e6e6bc4b7c8b84a1d261591b0e8baee01.
//
// Solidity: event EventFinalized(bytes32 indexed marketId, uint8 indexed winner, bool emergency)
func (_NegRiskEventOperator *NegRiskEventOperatorFilterer) WatchEventFinalized(opts *bind.WatchOpts, sink chan<- *NegRiskEventOperatorEventFinalized, marketId [][32]byte, winner []uint8) (event.Subscription, error) {

	var marketIdRule []interface{}
	for _, marketIdItem := range marketId {
		marketIdRule = append(marketIdRule, marketIdItem)
	}
	var winnerRule []interface{}
	for _, winnerItem := range winner {
		winnerRule = append(winnerRule, winnerItem)
	}

	logs, sub, err := _NegRiskEventOperator.contract.WatchLogs(opts, "EventFinalized", marketIdRule, winnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(NegRiskEventOperatorEventFinalized)
				if err := _NegRiskEventOperator.contract.UnpackLog(event, "EventFinalized", log); err != nil {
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

// ParseEventFinalized is a log parse operation binding the contract event 0xf6504b3961ee01910e40945daaec984e6e6bc4b7c8b84a1d261591b0e8baee01.
//
// Solidity: event EventFinalized(bytes32 indexed marketId, uint8 indexed winner, bool emergency)
func (_NegRiskEventOperator *NegRiskEventOperatorFilterer) ParseEventFinalized(log types.Log) (*NegRiskEventOperatorEventFinalized, error) {
	event := new(NegRiskEventOperatorEventFinalized)
	if err := _NegRiskEventOperator.contract.UnpackLog(event, "EventFinalized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// NegRiskEventOperatorQuestionReportedIterator is returned from FilterQuestionReported and is used to iterate over the raw logs and unpacked data for QuestionReported events raised by the NegRiskEventOperator contract.
type NegRiskEventOperatorQuestionReportedIterator struct {
	Event *NegRiskEventOperatorQuestionReported // Event containing the contract specifics and raw log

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
func (it *NegRiskEventOperatorQuestionReportedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(NegRiskEventOperatorQuestionReported)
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
		it.Event = new(NegRiskEventOperatorQuestionReported)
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
func (it *NegRiskEventOperatorQuestionReportedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *NegRiskEventOperatorQuestionReportedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// NegRiskEventOperatorQuestionReported represents a QuestionReported event raised by the NegRiskEventOperator contract.
type NegRiskEventOperatorQuestionReported struct {
	MarketId   [32]byte
	QuestionId [32]byte
	RequestId  [32]byte
	Result     bool
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterQuestionReported is a free log retrieval operation binding the contract event 0x9c25a4f8fdba8ae8b2bb7abddcebb006b7c54c811f0a397a9ae1e712b318e294.
//
// Solidity: event QuestionReported(bytes32 indexed marketId, bytes32 indexed questionId, bytes32 indexed requestId, bool result)
func (_NegRiskEventOperator *NegRiskEventOperatorFilterer) FilterQuestionReported(opts *bind.FilterOpts, marketId [][32]byte, questionId [][32]byte, requestId [][32]byte) (*NegRiskEventOperatorQuestionReportedIterator, error) {

	var marketIdRule []interface{}
	for _, marketIdItem := range marketId {
		marketIdRule = append(marketIdRule, marketIdItem)
	}
	var questionIdRule []interface{}
	for _, questionIdItem := range questionId {
		questionIdRule = append(questionIdRule, questionIdItem)
	}
	var requestIdRule []interface{}
	for _, requestIdItem := range requestId {
		requestIdRule = append(requestIdRule, requestIdItem)
	}

	logs, sub, err := _NegRiskEventOperator.contract.FilterLogs(opts, "QuestionReported", marketIdRule, questionIdRule, requestIdRule)
	if err != nil {
		return nil, err
	}
	return &NegRiskEventOperatorQuestionReportedIterator{contract: _NegRiskEventOperator.contract, event: "QuestionReported", logs: logs, sub: sub}, nil
}

// WatchQuestionReported is a free log subscription operation binding the contract event 0x9c25a4f8fdba8ae8b2bb7abddcebb006b7c54c811f0a397a9ae1e712b318e294.
//
// Solidity: event QuestionReported(bytes32 indexed marketId, bytes32 indexed questionId, bytes32 indexed requestId, bool result)
func (_NegRiskEventOperator *NegRiskEventOperatorFilterer) WatchQuestionReported(opts *bind.WatchOpts, sink chan<- *NegRiskEventOperatorQuestionReported, marketId [][32]byte, questionId [][32]byte, requestId [][32]byte) (event.Subscription, error) {

	var marketIdRule []interface{}
	for _, marketIdItem := range marketId {
		marketIdRule = append(marketIdRule, marketIdItem)
	}
	var questionIdRule []interface{}
	for _, questionIdItem := range questionId {
		questionIdRule = append(questionIdRule, questionIdItem)
	}
	var requestIdRule []interface{}
	for _, requestIdItem := range requestId {
		requestIdRule = append(requestIdRule, requestIdItem)
	}

	logs, sub, err := _NegRiskEventOperator.contract.WatchLogs(opts, "QuestionReported", marketIdRule, questionIdRule, requestIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(NegRiskEventOperatorQuestionReported)
				if err := _NegRiskEventOperator.contract.UnpackLog(event, "QuestionReported", log); err != nil {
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

// ParseQuestionReported is a log parse operation binding the contract event 0x9c25a4f8fdba8ae8b2bb7abddcebb006b7c54c811f0a397a9ae1e712b318e294.
//
// Solidity: event QuestionReported(bytes32 indexed marketId, bytes32 indexed questionId, bytes32 indexed requestId, bool result)
func (_NegRiskEventOperator *NegRiskEventOperatorFilterer) ParseQuestionReported(log types.Log) (*NegRiskEventOperatorQuestionReported, error) {
	event := new(NegRiskEventOperatorQuestionReported)
	if err := _NegRiskEventOperator.contract.UnpackLog(event, "QuestionReported", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
