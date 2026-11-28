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

// FixedEventRegistryEventData is an auto generated low-level Go binding around an user-defined struct.
type FixedEventRegistryEventData struct {
	EventKey    [32]byte
	RulesHash   [32]byte
	OptionsHash [32]byte
	CloseTime   uint64
	OptionCount uint8
}

// FixedEventRegistryOptionData is an auto generated low-level Go binding around an user-defined struct.
type FixedEventRegistryOptionData struct {
	QuestionId [32]byte
	RequestId  [32]byte
	RulesHash  [32]byte
}

// FixedEventRegistryOptionInput is an auto generated low-level Go binding around an user-defined struct.
type FixedEventRegistryOptionInput struct {
	Question         string
	ResolutionSource string
	RulesHash        [32]byte
}

// FixedEventRegistryMetaData contains all meta data concerning the FixedEventRegistry contract.
var FixedEventRegistryMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[{\"name\":\"adapter_\",\"type\":\"address\",\"internalType\":\"contractINegRiskAdapter\"},{\"name\":\"operator_\",\"type\":\"address\",\"internalType\":\"contractINegRiskOperator\"},{\"name\":\"umaCtfAdapter_\",\"type\":\"address\",\"internalType\":\"contractIUmaCtfAdapter\"},{\"name\":\"marketAdmin_\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"reward_\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"proposalBond_\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"liveness_\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"MAX_OPTIONS\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint8\",\"internalType\":\"uint8\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"collateral\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"createEvent\",\"inputs\":[{\"name\":\"eventKey\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"rulesHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"closeTime\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"options\",\"type\":\"tuple[]\",\"internalType\":\"structFixedEventRegistry.OptionInput[]\",\"components\":[{\"name\":\"question\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"resolutionSource\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"rulesHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]}],\"outputs\":[{\"name\":\"marketId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"ctf\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIConditionalTokens\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getEvent\",\"inputs\":[{\"name\":\"marketId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"tuple\",\"internalType\":\"structFixedEventRegistry.EventData\",\"components\":[{\"name\":\"eventKey\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"rulesHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"optionsHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"closeTime\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"optionCount\",\"type\":\"uint8\",\"internalType\":\"uint8\"}]}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getEventId\",\"inputs\":[{\"name\":\"questionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"marketId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getMarketCloseTime\",\"inputs\":[{\"name\":\"questionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getMarketIds\",\"inputs\":[{\"name\":\"questionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"conditionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"yesTokenId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"noTokenId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getOptionByQuestion\",\"inputs\":[{\"name\":\"questionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"marketId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"optionIndex\",\"type\":\"uint8\",\"internalType\":\"uint8\"},{\"name\":\"requestId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"rulesHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getOptionCount\",\"inputs\":[{\"name\":\"marketId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint8\",\"internalType\":\"uint8\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getOptions\",\"inputs\":[{\"name\":\"marketId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"tuple[]\",\"internalType\":\"structFixedEventRegistry.OptionData[]\",\"components\":[{\"name\":\"questionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"requestId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"rulesHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getQuestionIdForRequest\",\"inputs\":[{\"name\":\"requestId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"questionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getQuestionIds\",\"inputs\":[{\"name\":\"marketId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"questionIds\",\"type\":\"bytes32[]\",\"internalType\":\"bytes32[]\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getRequestId\",\"inputs\":[{\"name\":\"questionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getRequestIds\",\"inputs\":[{\"name\":\"marketId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"requestIds\",\"type\":\"bytes32[]\",\"internalType\":\"bytes32[]\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"liveness\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"marketAdmin\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"marketForEventKey\",\"inputs\":[{\"name\":\"eventKey\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"marketId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"negRiskAdapter\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractINegRiskAdapter\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"negRiskOperator\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractINegRiskOperator\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"proposalBond\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"reward\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"sweepRewardToken\",\"inputs\":[{\"name\":\"to\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"umaCtfAdapter\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIUmaCtfAdapter\"}],\"stateMutability\":\"view\"},{\"type\":\"event\",\"name\":\"EventCreated\",\"inputs\":[{\"name\":\"marketId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"eventKey\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"rulesHash\",\"type\":\"bytes32\",\"indexed\":false,\"internalType\":\"bytes32\"},{\"name\":\"optionsHash\",\"type\":\"bytes32\",\"indexed\":false,\"internalType\":\"bytes32\"},{\"name\":\"closeTime\",\"type\":\"uint64\",\"indexed\":false,\"internalType\":\"uint64\"},{\"name\":\"optionCount\",\"type\":\"uint8\",\"indexed\":false,\"internalType\":\"uint8\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OptionCreated\",\"inputs\":[{\"name\":\"marketId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"questionId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"requestId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"optionIndex\",\"type\":\"uint8\",\"indexed\":false,\"internalType\":\"uint8\"},{\"name\":\"optionRulesHash\",\"type\":\"bytes32\",\"indexed\":false,\"internalType\":\"bytes32\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"AncillaryDataTooLong\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"EventAlreadyExists\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidAncillaryInput\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidConfiguration\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"Unauthorized\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"UnknownEvent\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"UnknownQuestion\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"UnknownRequest\",\"inputs\":[]}]",
}

// FixedEventRegistryABI is the input ABI used to generate the binding from.
// Deprecated: Use FixedEventRegistryMetaData.ABI instead.
var FixedEventRegistryABI = FixedEventRegistryMetaData.ABI

// FixedEventRegistry is an auto generated Go binding around an Ethereum contract.
type FixedEventRegistry struct {
	FixedEventRegistryCaller     // Read-only binding to the contract
	FixedEventRegistryTransactor // Write-only binding to the contract
	FixedEventRegistryFilterer   // Log filterer for contract events
}

// FixedEventRegistryCaller is an auto generated read-only Go binding around an Ethereum contract.
type FixedEventRegistryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// FixedEventRegistryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type FixedEventRegistryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// FixedEventRegistryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type FixedEventRegistryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// FixedEventRegistrySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type FixedEventRegistrySession struct {
	Contract     *FixedEventRegistry // Generic contract binding to set the session for
	CallOpts     bind.CallOpts       // Call options to use throughout this session
	TransactOpts bind.TransactOpts   // Transaction auth options to use throughout this session
}

// FixedEventRegistryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type FixedEventRegistryCallerSession struct {
	Contract *FixedEventRegistryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts             // Call options to use throughout this session
}

// FixedEventRegistryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type FixedEventRegistryTransactorSession struct {
	Contract     *FixedEventRegistryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts             // Transaction auth options to use throughout this session
}

// FixedEventRegistryRaw is an auto generated low-level Go binding around an Ethereum contract.
type FixedEventRegistryRaw struct {
	Contract *FixedEventRegistry // Generic contract binding to access the raw methods on
}

// FixedEventRegistryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type FixedEventRegistryCallerRaw struct {
	Contract *FixedEventRegistryCaller // Generic read-only contract binding to access the raw methods on
}

// FixedEventRegistryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type FixedEventRegistryTransactorRaw struct {
	Contract *FixedEventRegistryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewFixedEventRegistry creates a new instance of FixedEventRegistry, bound to a specific deployed contract.
func NewFixedEventRegistry(address common.Address, backend bind.ContractBackend) (*FixedEventRegistry, error) {
	contract, err := bindFixedEventRegistry(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &FixedEventRegistry{FixedEventRegistryCaller: FixedEventRegistryCaller{contract: contract}, FixedEventRegistryTransactor: FixedEventRegistryTransactor{contract: contract}, FixedEventRegistryFilterer: FixedEventRegistryFilterer{contract: contract}}, nil
}

// NewFixedEventRegistryCaller creates a new read-only instance of FixedEventRegistry, bound to a specific deployed contract.
func NewFixedEventRegistryCaller(address common.Address, caller bind.ContractCaller) (*FixedEventRegistryCaller, error) {
	contract, err := bindFixedEventRegistry(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &FixedEventRegistryCaller{contract: contract}, nil
}

// NewFixedEventRegistryTransactor creates a new write-only instance of FixedEventRegistry, bound to a specific deployed contract.
func NewFixedEventRegistryTransactor(address common.Address, transactor bind.ContractTransactor) (*FixedEventRegistryTransactor, error) {
	contract, err := bindFixedEventRegistry(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &FixedEventRegistryTransactor{contract: contract}, nil
}

// NewFixedEventRegistryFilterer creates a new log filterer instance of FixedEventRegistry, bound to a specific deployed contract.
func NewFixedEventRegistryFilterer(address common.Address, filterer bind.ContractFilterer) (*FixedEventRegistryFilterer, error) {
	contract, err := bindFixedEventRegistry(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &FixedEventRegistryFilterer{contract: contract}, nil
}

// bindFixedEventRegistry binds a generic wrapper to an already deployed contract.
func bindFixedEventRegistry(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := FixedEventRegistryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_FixedEventRegistry *FixedEventRegistryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _FixedEventRegistry.Contract.FixedEventRegistryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_FixedEventRegistry *FixedEventRegistryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _FixedEventRegistry.Contract.FixedEventRegistryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_FixedEventRegistry *FixedEventRegistryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _FixedEventRegistry.Contract.FixedEventRegistryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_FixedEventRegistry *FixedEventRegistryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _FixedEventRegistry.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_FixedEventRegistry *FixedEventRegistryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _FixedEventRegistry.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_FixedEventRegistry *FixedEventRegistryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _FixedEventRegistry.Contract.contract.Transact(opts, method, params...)
}

// MAXOPTIONS is a free data retrieval call binding the contract method 0x0da183d6.
//
// Solidity: function MAX_OPTIONS() view returns(uint8)
func (_FixedEventRegistry *FixedEventRegistryCaller) MAXOPTIONS(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _FixedEventRegistry.contract.Call(opts, &out, "MAX_OPTIONS")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// MAXOPTIONS is a free data retrieval call binding the contract method 0x0da183d6.
//
// Solidity: function MAX_OPTIONS() view returns(uint8)
func (_FixedEventRegistry *FixedEventRegistrySession) MAXOPTIONS() (uint8, error) {
	return _FixedEventRegistry.Contract.MAXOPTIONS(&_FixedEventRegistry.CallOpts)
}

// MAXOPTIONS is a free data retrieval call binding the contract method 0x0da183d6.
//
// Solidity: function MAX_OPTIONS() view returns(uint8)
func (_FixedEventRegistry *FixedEventRegistryCallerSession) MAXOPTIONS() (uint8, error) {
	return _FixedEventRegistry.Contract.MAXOPTIONS(&_FixedEventRegistry.CallOpts)
}

// Collateral is a free data retrieval call binding the contract method 0xd8dfeb45.
//
// Solidity: function collateral() view returns(address)
func (_FixedEventRegistry *FixedEventRegistryCaller) Collateral(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _FixedEventRegistry.contract.Call(opts, &out, "collateral")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Collateral is a free data retrieval call binding the contract method 0xd8dfeb45.
//
// Solidity: function collateral() view returns(address)
func (_FixedEventRegistry *FixedEventRegistrySession) Collateral() (common.Address, error) {
	return _FixedEventRegistry.Contract.Collateral(&_FixedEventRegistry.CallOpts)
}

// Collateral is a free data retrieval call binding the contract method 0xd8dfeb45.
//
// Solidity: function collateral() view returns(address)
func (_FixedEventRegistry *FixedEventRegistryCallerSession) Collateral() (common.Address, error) {
	return _FixedEventRegistry.Contract.Collateral(&_FixedEventRegistry.CallOpts)
}

// Ctf is a free data retrieval call binding the contract method 0x22a9339f.
//
// Solidity: function ctf() view returns(address)
func (_FixedEventRegistry *FixedEventRegistryCaller) Ctf(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _FixedEventRegistry.contract.Call(opts, &out, "ctf")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Ctf is a free data retrieval call binding the contract method 0x22a9339f.
//
// Solidity: function ctf() view returns(address)
func (_FixedEventRegistry *FixedEventRegistrySession) Ctf() (common.Address, error) {
	return _FixedEventRegistry.Contract.Ctf(&_FixedEventRegistry.CallOpts)
}

// Ctf is a free data retrieval call binding the contract method 0x22a9339f.
//
// Solidity: function ctf() view returns(address)
func (_FixedEventRegistry *FixedEventRegistryCallerSession) Ctf() (common.Address, error) {
	return _FixedEventRegistry.Contract.Ctf(&_FixedEventRegistry.CallOpts)
}

// GetEvent is a free data retrieval call binding the contract method 0x8c172fa2.
//
// Solidity: function getEvent(bytes32 marketId) view returns((bytes32,bytes32,bytes32,uint64,uint8))
func (_FixedEventRegistry *FixedEventRegistryCaller) GetEvent(opts *bind.CallOpts, marketId [32]byte) (FixedEventRegistryEventData, error) {
	var out []interface{}
	err := _FixedEventRegistry.contract.Call(opts, &out, "getEvent", marketId)

	if err != nil {
		return *new(FixedEventRegistryEventData), err
	}

	out0 := *abi.ConvertType(out[0], new(FixedEventRegistryEventData)).(*FixedEventRegistryEventData)

	return out0, err

}

// GetEvent is a free data retrieval call binding the contract method 0x8c172fa2.
//
// Solidity: function getEvent(bytes32 marketId) view returns((bytes32,bytes32,bytes32,uint64,uint8))
func (_FixedEventRegistry *FixedEventRegistrySession) GetEvent(marketId [32]byte) (FixedEventRegistryEventData, error) {
	return _FixedEventRegistry.Contract.GetEvent(&_FixedEventRegistry.CallOpts, marketId)
}

// GetEvent is a free data retrieval call binding the contract method 0x8c172fa2.
//
// Solidity: function getEvent(bytes32 marketId) view returns((bytes32,bytes32,bytes32,uint64,uint8))
func (_FixedEventRegistry *FixedEventRegistryCallerSession) GetEvent(marketId [32]byte) (FixedEventRegistryEventData, error) {
	return _FixedEventRegistry.Contract.GetEvent(&_FixedEventRegistry.CallOpts, marketId)
}

// GetEventId is a free data retrieval call binding the contract method 0x0a0c7753.
//
// Solidity: function getEventId(bytes32 questionId) view returns(bytes32 marketId)
func (_FixedEventRegistry *FixedEventRegistryCaller) GetEventId(opts *bind.CallOpts, questionId [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _FixedEventRegistry.contract.Call(opts, &out, "getEventId", questionId)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetEventId is a free data retrieval call binding the contract method 0x0a0c7753.
//
// Solidity: function getEventId(bytes32 questionId) view returns(bytes32 marketId)
func (_FixedEventRegistry *FixedEventRegistrySession) GetEventId(questionId [32]byte) ([32]byte, error) {
	return _FixedEventRegistry.Contract.GetEventId(&_FixedEventRegistry.CallOpts, questionId)
}

// GetEventId is a free data retrieval call binding the contract method 0x0a0c7753.
//
// Solidity: function getEventId(bytes32 questionId) view returns(bytes32 marketId)
func (_FixedEventRegistry *FixedEventRegistryCallerSession) GetEventId(questionId [32]byte) ([32]byte, error) {
	return _FixedEventRegistry.Contract.GetEventId(&_FixedEventRegistry.CallOpts, questionId)
}

// GetMarketCloseTime is a free data retrieval call binding the contract method 0x6cf200a6.
//
// Solidity: function getMarketCloseTime(bytes32 questionId) view returns(uint64)
func (_FixedEventRegistry *FixedEventRegistryCaller) GetMarketCloseTime(opts *bind.CallOpts, questionId [32]byte) (uint64, error) {
	var out []interface{}
	err := _FixedEventRegistry.contract.Call(opts, &out, "getMarketCloseTime", questionId)

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// GetMarketCloseTime is a free data retrieval call binding the contract method 0x6cf200a6.
//
// Solidity: function getMarketCloseTime(bytes32 questionId) view returns(uint64)
func (_FixedEventRegistry *FixedEventRegistrySession) GetMarketCloseTime(questionId [32]byte) (uint64, error) {
	return _FixedEventRegistry.Contract.GetMarketCloseTime(&_FixedEventRegistry.CallOpts, questionId)
}

// GetMarketCloseTime is a free data retrieval call binding the contract method 0x6cf200a6.
//
// Solidity: function getMarketCloseTime(bytes32 questionId) view returns(uint64)
func (_FixedEventRegistry *FixedEventRegistryCallerSession) GetMarketCloseTime(questionId [32]byte) (uint64, error) {
	return _FixedEventRegistry.Contract.GetMarketCloseTime(&_FixedEventRegistry.CallOpts, questionId)
}

// GetMarketIds is a free data retrieval call binding the contract method 0x8bdb7fb5.
//
// Solidity: function getMarketIds(bytes32 questionId) view returns(bytes32 conditionId, uint256 yesTokenId, uint256 noTokenId)
func (_FixedEventRegistry *FixedEventRegistryCaller) GetMarketIds(opts *bind.CallOpts, questionId [32]byte) (struct {
	ConditionId [32]byte
	YesTokenId  *big.Int
	NoTokenId   *big.Int
}, error) {
	var out []interface{}
	err := _FixedEventRegistry.contract.Call(opts, &out, "getMarketIds", questionId)

	outstruct := new(struct {
		ConditionId [32]byte
		YesTokenId  *big.Int
		NoTokenId   *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.ConditionId = *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)
	outstruct.YesTokenId = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.NoTokenId = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetMarketIds is a free data retrieval call binding the contract method 0x8bdb7fb5.
//
// Solidity: function getMarketIds(bytes32 questionId) view returns(bytes32 conditionId, uint256 yesTokenId, uint256 noTokenId)
func (_FixedEventRegistry *FixedEventRegistrySession) GetMarketIds(questionId [32]byte) (struct {
	ConditionId [32]byte
	YesTokenId  *big.Int
	NoTokenId   *big.Int
}, error) {
	return _FixedEventRegistry.Contract.GetMarketIds(&_FixedEventRegistry.CallOpts, questionId)
}

// GetMarketIds is a free data retrieval call binding the contract method 0x8bdb7fb5.
//
// Solidity: function getMarketIds(bytes32 questionId) view returns(bytes32 conditionId, uint256 yesTokenId, uint256 noTokenId)
func (_FixedEventRegistry *FixedEventRegistryCallerSession) GetMarketIds(questionId [32]byte) (struct {
	ConditionId [32]byte
	YesTokenId  *big.Int
	NoTokenId   *big.Int
}, error) {
	return _FixedEventRegistry.Contract.GetMarketIds(&_FixedEventRegistry.CallOpts, questionId)
}

// GetOptionByQuestion is a free data retrieval call binding the contract method 0xae27b0d1.
//
// Solidity: function getOptionByQuestion(bytes32 questionId) view returns(bytes32 marketId, uint8 optionIndex, bytes32 requestId, bytes32 rulesHash)
func (_FixedEventRegistry *FixedEventRegistryCaller) GetOptionByQuestion(opts *bind.CallOpts, questionId [32]byte) (struct {
	MarketId    [32]byte
	OptionIndex uint8
	RequestId   [32]byte
	RulesHash   [32]byte
}, error) {
	var out []interface{}
	err := _FixedEventRegistry.contract.Call(opts, &out, "getOptionByQuestion", questionId)

	outstruct := new(struct {
		MarketId    [32]byte
		OptionIndex uint8
		RequestId   [32]byte
		RulesHash   [32]byte
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.MarketId = *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)
	outstruct.OptionIndex = *abi.ConvertType(out[1], new(uint8)).(*uint8)
	outstruct.RequestId = *abi.ConvertType(out[2], new([32]byte)).(*[32]byte)
	outstruct.RulesHash = *abi.ConvertType(out[3], new([32]byte)).(*[32]byte)

	return *outstruct, err

}

// GetOptionByQuestion is a free data retrieval call binding the contract method 0xae27b0d1.
//
// Solidity: function getOptionByQuestion(bytes32 questionId) view returns(bytes32 marketId, uint8 optionIndex, bytes32 requestId, bytes32 rulesHash)
func (_FixedEventRegistry *FixedEventRegistrySession) GetOptionByQuestion(questionId [32]byte) (struct {
	MarketId    [32]byte
	OptionIndex uint8
	RequestId   [32]byte
	RulesHash   [32]byte
}, error) {
	return _FixedEventRegistry.Contract.GetOptionByQuestion(&_FixedEventRegistry.CallOpts, questionId)
}

// GetOptionByQuestion is a free data retrieval call binding the contract method 0xae27b0d1.
//
// Solidity: function getOptionByQuestion(bytes32 questionId) view returns(bytes32 marketId, uint8 optionIndex, bytes32 requestId, bytes32 rulesHash)
func (_FixedEventRegistry *FixedEventRegistryCallerSession) GetOptionByQuestion(questionId [32]byte) (struct {
	MarketId    [32]byte
	OptionIndex uint8
	RequestId   [32]byte
	RulesHash   [32]byte
}, error) {
	return _FixedEventRegistry.Contract.GetOptionByQuestion(&_FixedEventRegistry.CallOpts, questionId)
}

// GetOptionCount is a free data retrieval call binding the contract method 0x87dd56f3.
//
// Solidity: function getOptionCount(bytes32 marketId) view returns(uint8)
func (_FixedEventRegistry *FixedEventRegistryCaller) GetOptionCount(opts *bind.CallOpts, marketId [32]byte) (uint8, error) {
	var out []interface{}
	err := _FixedEventRegistry.contract.Call(opts, &out, "getOptionCount", marketId)

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// GetOptionCount is a free data retrieval call binding the contract method 0x87dd56f3.
//
// Solidity: function getOptionCount(bytes32 marketId) view returns(uint8)
func (_FixedEventRegistry *FixedEventRegistrySession) GetOptionCount(marketId [32]byte) (uint8, error) {
	return _FixedEventRegistry.Contract.GetOptionCount(&_FixedEventRegistry.CallOpts, marketId)
}

// GetOptionCount is a free data retrieval call binding the contract method 0x87dd56f3.
//
// Solidity: function getOptionCount(bytes32 marketId) view returns(uint8)
func (_FixedEventRegistry *FixedEventRegistryCallerSession) GetOptionCount(marketId [32]byte) (uint8, error) {
	return _FixedEventRegistry.Contract.GetOptionCount(&_FixedEventRegistry.CallOpts, marketId)
}

// GetOptions is a free data retrieval call binding the contract method 0xbbb6f843.
//
// Solidity: function getOptions(bytes32 marketId) view returns((bytes32,bytes32,bytes32)[])
func (_FixedEventRegistry *FixedEventRegistryCaller) GetOptions(opts *bind.CallOpts, marketId [32]byte) ([]FixedEventRegistryOptionData, error) {
	var out []interface{}
	err := _FixedEventRegistry.contract.Call(opts, &out, "getOptions", marketId)

	if err != nil {
		return *new([]FixedEventRegistryOptionData), err
	}

	out0 := *abi.ConvertType(out[0], new([]FixedEventRegistryOptionData)).(*[]FixedEventRegistryOptionData)

	return out0, err

}

// GetOptions is a free data retrieval call binding the contract method 0xbbb6f843.
//
// Solidity: function getOptions(bytes32 marketId) view returns((bytes32,bytes32,bytes32)[])
func (_FixedEventRegistry *FixedEventRegistrySession) GetOptions(marketId [32]byte) ([]FixedEventRegistryOptionData, error) {
	return _FixedEventRegistry.Contract.GetOptions(&_FixedEventRegistry.CallOpts, marketId)
}

// GetOptions is a free data retrieval call binding the contract method 0xbbb6f843.
//
// Solidity: function getOptions(bytes32 marketId) view returns((bytes32,bytes32,bytes32)[])
func (_FixedEventRegistry *FixedEventRegistryCallerSession) GetOptions(marketId [32]byte) ([]FixedEventRegistryOptionData, error) {
	return _FixedEventRegistry.Contract.GetOptions(&_FixedEventRegistry.CallOpts, marketId)
}

// GetQuestionIdForRequest is a free data retrieval call binding the contract method 0xa04c57bc.
//
// Solidity: function getQuestionIdForRequest(bytes32 requestId) view returns(bytes32 questionId)
func (_FixedEventRegistry *FixedEventRegistryCaller) GetQuestionIdForRequest(opts *bind.CallOpts, requestId [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _FixedEventRegistry.contract.Call(opts, &out, "getQuestionIdForRequest", requestId)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetQuestionIdForRequest is a free data retrieval call binding the contract method 0xa04c57bc.
//
// Solidity: function getQuestionIdForRequest(bytes32 requestId) view returns(bytes32 questionId)
func (_FixedEventRegistry *FixedEventRegistrySession) GetQuestionIdForRequest(requestId [32]byte) ([32]byte, error) {
	return _FixedEventRegistry.Contract.GetQuestionIdForRequest(&_FixedEventRegistry.CallOpts, requestId)
}

// GetQuestionIdForRequest is a free data retrieval call binding the contract method 0xa04c57bc.
//
// Solidity: function getQuestionIdForRequest(bytes32 requestId) view returns(bytes32 questionId)
func (_FixedEventRegistry *FixedEventRegistryCallerSession) GetQuestionIdForRequest(requestId [32]byte) ([32]byte, error) {
	return _FixedEventRegistry.Contract.GetQuestionIdForRequest(&_FixedEventRegistry.CallOpts, requestId)
}

// GetQuestionIds is a free data retrieval call binding the contract method 0x2681296a.
//
// Solidity: function getQuestionIds(bytes32 marketId) view returns(bytes32[] questionIds)
func (_FixedEventRegistry *FixedEventRegistryCaller) GetQuestionIds(opts *bind.CallOpts, marketId [32]byte) ([][32]byte, error) {
	var out []interface{}
	err := _FixedEventRegistry.contract.Call(opts, &out, "getQuestionIds", marketId)

	if err != nil {
		return *new([][32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([][32]byte)).(*[][32]byte)

	return out0, err

}

// GetQuestionIds is a free data retrieval call binding the contract method 0x2681296a.
//
// Solidity: function getQuestionIds(bytes32 marketId) view returns(bytes32[] questionIds)
func (_FixedEventRegistry *FixedEventRegistrySession) GetQuestionIds(marketId [32]byte) ([][32]byte, error) {
	return _FixedEventRegistry.Contract.GetQuestionIds(&_FixedEventRegistry.CallOpts, marketId)
}

// GetQuestionIds is a free data retrieval call binding the contract method 0x2681296a.
//
// Solidity: function getQuestionIds(bytes32 marketId) view returns(bytes32[] questionIds)
func (_FixedEventRegistry *FixedEventRegistryCallerSession) GetQuestionIds(marketId [32]byte) ([][32]byte, error) {
	return _FixedEventRegistry.Contract.GetQuestionIds(&_FixedEventRegistry.CallOpts, marketId)
}

// GetRequestId is a free data retrieval call binding the contract method 0x9d8b43a5.
//
// Solidity: function getRequestId(bytes32 questionId) view returns(bytes32)
func (_FixedEventRegistry *FixedEventRegistryCaller) GetRequestId(opts *bind.CallOpts, questionId [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _FixedEventRegistry.contract.Call(opts, &out, "getRequestId", questionId)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetRequestId is a free data retrieval call binding the contract method 0x9d8b43a5.
//
// Solidity: function getRequestId(bytes32 questionId) view returns(bytes32)
func (_FixedEventRegistry *FixedEventRegistrySession) GetRequestId(questionId [32]byte) ([32]byte, error) {
	return _FixedEventRegistry.Contract.GetRequestId(&_FixedEventRegistry.CallOpts, questionId)
}

// GetRequestId is a free data retrieval call binding the contract method 0x9d8b43a5.
//
// Solidity: function getRequestId(bytes32 questionId) view returns(bytes32)
func (_FixedEventRegistry *FixedEventRegistryCallerSession) GetRequestId(questionId [32]byte) ([32]byte, error) {
	return _FixedEventRegistry.Contract.GetRequestId(&_FixedEventRegistry.CallOpts, questionId)
}

// GetRequestIds is a free data retrieval call binding the contract method 0x52997ab4.
//
// Solidity: function getRequestIds(bytes32 marketId) view returns(bytes32[] requestIds)
func (_FixedEventRegistry *FixedEventRegistryCaller) GetRequestIds(opts *bind.CallOpts, marketId [32]byte) ([][32]byte, error) {
	var out []interface{}
	err := _FixedEventRegistry.contract.Call(opts, &out, "getRequestIds", marketId)

	if err != nil {
		return *new([][32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([][32]byte)).(*[][32]byte)

	return out0, err

}

// GetRequestIds is a free data retrieval call binding the contract method 0x52997ab4.
//
// Solidity: function getRequestIds(bytes32 marketId) view returns(bytes32[] requestIds)
func (_FixedEventRegistry *FixedEventRegistrySession) GetRequestIds(marketId [32]byte) ([][32]byte, error) {
	return _FixedEventRegistry.Contract.GetRequestIds(&_FixedEventRegistry.CallOpts, marketId)
}

// GetRequestIds is a free data retrieval call binding the contract method 0x52997ab4.
//
// Solidity: function getRequestIds(bytes32 marketId) view returns(bytes32[] requestIds)
func (_FixedEventRegistry *FixedEventRegistryCallerSession) GetRequestIds(marketId [32]byte) ([][32]byte, error) {
	return _FixedEventRegistry.Contract.GetRequestIds(&_FixedEventRegistry.CallOpts, marketId)
}

// Liveness is a free data retrieval call binding the contract method 0x6ad0690a.
//
// Solidity: function liveness() view returns(uint256)
func (_FixedEventRegistry *FixedEventRegistryCaller) Liveness(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _FixedEventRegistry.contract.Call(opts, &out, "liveness")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Liveness is a free data retrieval call binding the contract method 0x6ad0690a.
//
// Solidity: function liveness() view returns(uint256)
func (_FixedEventRegistry *FixedEventRegistrySession) Liveness() (*big.Int, error) {
	return _FixedEventRegistry.Contract.Liveness(&_FixedEventRegistry.CallOpts)
}

// Liveness is a free data retrieval call binding the contract method 0x6ad0690a.
//
// Solidity: function liveness() view returns(uint256)
func (_FixedEventRegistry *FixedEventRegistryCallerSession) Liveness() (*big.Int, error) {
	return _FixedEventRegistry.Contract.Liveness(&_FixedEventRegistry.CallOpts)
}

// MarketAdmin is a free data retrieval call binding the contract method 0x0592bdc8.
//
// Solidity: function marketAdmin() view returns(address)
func (_FixedEventRegistry *FixedEventRegistryCaller) MarketAdmin(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _FixedEventRegistry.contract.Call(opts, &out, "marketAdmin")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// MarketAdmin is a free data retrieval call binding the contract method 0x0592bdc8.
//
// Solidity: function marketAdmin() view returns(address)
func (_FixedEventRegistry *FixedEventRegistrySession) MarketAdmin() (common.Address, error) {
	return _FixedEventRegistry.Contract.MarketAdmin(&_FixedEventRegistry.CallOpts)
}

// MarketAdmin is a free data retrieval call binding the contract method 0x0592bdc8.
//
// Solidity: function marketAdmin() view returns(address)
func (_FixedEventRegistry *FixedEventRegistryCallerSession) MarketAdmin() (common.Address, error) {
	return _FixedEventRegistry.Contract.MarketAdmin(&_FixedEventRegistry.CallOpts)
}

// MarketForEventKey is a free data retrieval call binding the contract method 0x4476280d.
//
// Solidity: function marketForEventKey(bytes32 eventKey) view returns(bytes32 marketId)
func (_FixedEventRegistry *FixedEventRegistryCaller) MarketForEventKey(opts *bind.CallOpts, eventKey [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _FixedEventRegistry.contract.Call(opts, &out, "marketForEventKey", eventKey)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// MarketForEventKey is a free data retrieval call binding the contract method 0x4476280d.
//
// Solidity: function marketForEventKey(bytes32 eventKey) view returns(bytes32 marketId)
func (_FixedEventRegistry *FixedEventRegistrySession) MarketForEventKey(eventKey [32]byte) ([32]byte, error) {
	return _FixedEventRegistry.Contract.MarketForEventKey(&_FixedEventRegistry.CallOpts, eventKey)
}

// MarketForEventKey is a free data retrieval call binding the contract method 0x4476280d.
//
// Solidity: function marketForEventKey(bytes32 eventKey) view returns(bytes32 marketId)
func (_FixedEventRegistry *FixedEventRegistryCallerSession) MarketForEventKey(eventKey [32]byte) ([32]byte, error) {
	return _FixedEventRegistry.Contract.MarketForEventKey(&_FixedEventRegistry.CallOpts, eventKey)
}

// NegRiskAdapter is a free data retrieval call binding the contract method 0xf6ef95a1.
//
// Solidity: function negRiskAdapter() view returns(address)
func (_FixedEventRegistry *FixedEventRegistryCaller) NegRiskAdapter(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _FixedEventRegistry.contract.Call(opts, &out, "negRiskAdapter")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// NegRiskAdapter is a free data retrieval call binding the contract method 0xf6ef95a1.
//
// Solidity: function negRiskAdapter() view returns(address)
func (_FixedEventRegistry *FixedEventRegistrySession) NegRiskAdapter() (common.Address, error) {
	return _FixedEventRegistry.Contract.NegRiskAdapter(&_FixedEventRegistry.CallOpts)
}

// NegRiskAdapter is a free data retrieval call binding the contract method 0xf6ef95a1.
//
// Solidity: function negRiskAdapter() view returns(address)
func (_FixedEventRegistry *FixedEventRegistryCallerSession) NegRiskAdapter() (common.Address, error) {
	return _FixedEventRegistry.Contract.NegRiskAdapter(&_FixedEventRegistry.CallOpts)
}

// NegRiskOperator is a free data retrieval call binding the contract method 0x56c14df8.
//
// Solidity: function negRiskOperator() view returns(address)
func (_FixedEventRegistry *FixedEventRegistryCaller) NegRiskOperator(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _FixedEventRegistry.contract.Call(opts, &out, "negRiskOperator")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// NegRiskOperator is a free data retrieval call binding the contract method 0x56c14df8.
//
// Solidity: function negRiskOperator() view returns(address)
func (_FixedEventRegistry *FixedEventRegistrySession) NegRiskOperator() (common.Address, error) {
	return _FixedEventRegistry.Contract.NegRiskOperator(&_FixedEventRegistry.CallOpts)
}

// NegRiskOperator is a free data retrieval call binding the contract method 0x56c14df8.
//
// Solidity: function negRiskOperator() view returns(address)
func (_FixedEventRegistry *FixedEventRegistryCallerSession) NegRiskOperator() (common.Address, error) {
	return _FixedEventRegistry.Contract.NegRiskOperator(&_FixedEventRegistry.CallOpts)
}

// ProposalBond is a free data retrieval call binding the contract method 0xb756414b.
//
// Solidity: function proposalBond() view returns(uint256)
func (_FixedEventRegistry *FixedEventRegistryCaller) ProposalBond(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _FixedEventRegistry.contract.Call(opts, &out, "proposalBond")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ProposalBond is a free data retrieval call binding the contract method 0xb756414b.
//
// Solidity: function proposalBond() view returns(uint256)
func (_FixedEventRegistry *FixedEventRegistrySession) ProposalBond() (*big.Int, error) {
	return _FixedEventRegistry.Contract.ProposalBond(&_FixedEventRegistry.CallOpts)
}

// ProposalBond is a free data retrieval call binding the contract method 0xb756414b.
//
// Solidity: function proposalBond() view returns(uint256)
func (_FixedEventRegistry *FixedEventRegistryCallerSession) ProposalBond() (*big.Int, error) {
	return _FixedEventRegistry.Contract.ProposalBond(&_FixedEventRegistry.CallOpts)
}

// Reward is a free data retrieval call binding the contract method 0x228cb733.
//
// Solidity: function reward() view returns(uint256)
func (_FixedEventRegistry *FixedEventRegistryCaller) Reward(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _FixedEventRegistry.contract.Call(opts, &out, "reward")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Reward is a free data retrieval call binding the contract method 0x228cb733.
//
// Solidity: function reward() view returns(uint256)
func (_FixedEventRegistry *FixedEventRegistrySession) Reward() (*big.Int, error) {
	return _FixedEventRegistry.Contract.Reward(&_FixedEventRegistry.CallOpts)
}

// Reward is a free data retrieval call binding the contract method 0x228cb733.
//
// Solidity: function reward() view returns(uint256)
func (_FixedEventRegistry *FixedEventRegistryCallerSession) Reward() (*big.Int, error) {
	return _FixedEventRegistry.Contract.Reward(&_FixedEventRegistry.CallOpts)
}

// UmaCtfAdapter is a free data retrieval call binding the contract method 0x912355a9.
//
// Solidity: function umaCtfAdapter() view returns(address)
func (_FixedEventRegistry *FixedEventRegistryCaller) UmaCtfAdapter(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _FixedEventRegistry.contract.Call(opts, &out, "umaCtfAdapter")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// UmaCtfAdapter is a free data retrieval call binding the contract method 0x912355a9.
//
// Solidity: function umaCtfAdapter() view returns(address)
func (_FixedEventRegistry *FixedEventRegistrySession) UmaCtfAdapter() (common.Address, error) {
	return _FixedEventRegistry.Contract.UmaCtfAdapter(&_FixedEventRegistry.CallOpts)
}

// UmaCtfAdapter is a free data retrieval call binding the contract method 0x912355a9.
//
// Solidity: function umaCtfAdapter() view returns(address)
func (_FixedEventRegistry *FixedEventRegistryCallerSession) UmaCtfAdapter() (common.Address, error) {
	return _FixedEventRegistry.Contract.UmaCtfAdapter(&_FixedEventRegistry.CallOpts)
}

// CreateEvent is a paid mutator transaction binding the contract method 0x04b05366.
//
// Solidity: function createEvent(bytes32 eventKey, bytes32 rulesHash, uint64 closeTime, (string,string,bytes32)[] options) returns(bytes32 marketId)
func (_FixedEventRegistry *FixedEventRegistryTransactor) CreateEvent(opts *bind.TransactOpts, eventKey [32]byte, rulesHash [32]byte, closeTime uint64, options []FixedEventRegistryOptionInput) (*types.Transaction, error) {
	return _FixedEventRegistry.contract.Transact(opts, "createEvent", eventKey, rulesHash, closeTime, options)
}

// CreateEvent is a paid mutator transaction binding the contract method 0x04b05366.
//
// Solidity: function createEvent(bytes32 eventKey, bytes32 rulesHash, uint64 closeTime, (string,string,bytes32)[] options) returns(bytes32 marketId)
func (_FixedEventRegistry *FixedEventRegistrySession) CreateEvent(eventKey [32]byte, rulesHash [32]byte, closeTime uint64, options []FixedEventRegistryOptionInput) (*types.Transaction, error) {
	return _FixedEventRegistry.Contract.CreateEvent(&_FixedEventRegistry.TransactOpts, eventKey, rulesHash, closeTime, options)
}

// CreateEvent is a paid mutator transaction binding the contract method 0x04b05366.
//
// Solidity: function createEvent(bytes32 eventKey, bytes32 rulesHash, uint64 closeTime, (string,string,bytes32)[] options) returns(bytes32 marketId)
func (_FixedEventRegistry *FixedEventRegistryTransactorSession) CreateEvent(eventKey [32]byte, rulesHash [32]byte, closeTime uint64, options []FixedEventRegistryOptionInput) (*types.Transaction, error) {
	return _FixedEventRegistry.Contract.CreateEvent(&_FixedEventRegistry.TransactOpts, eventKey, rulesHash, closeTime, options)
}

// SweepRewardToken is a paid mutator transaction binding the contract method 0xd7bb0197.
//
// Solidity: function sweepRewardToken(address to, uint256 amount) returns()
func (_FixedEventRegistry *FixedEventRegistryTransactor) SweepRewardToken(opts *bind.TransactOpts, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _FixedEventRegistry.contract.Transact(opts, "sweepRewardToken", to, amount)
}

// SweepRewardToken is a paid mutator transaction binding the contract method 0xd7bb0197.
//
// Solidity: function sweepRewardToken(address to, uint256 amount) returns()
func (_FixedEventRegistry *FixedEventRegistrySession) SweepRewardToken(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _FixedEventRegistry.Contract.SweepRewardToken(&_FixedEventRegistry.TransactOpts, to, amount)
}

// SweepRewardToken is a paid mutator transaction binding the contract method 0xd7bb0197.
//
// Solidity: function sweepRewardToken(address to, uint256 amount) returns()
func (_FixedEventRegistry *FixedEventRegistryTransactorSession) SweepRewardToken(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _FixedEventRegistry.Contract.SweepRewardToken(&_FixedEventRegistry.TransactOpts, to, amount)
}

// FixedEventRegistryEventCreatedIterator is returned from FilterEventCreated and is used to iterate over the raw logs and unpacked data for EventCreated events raised by the FixedEventRegistry contract.
type FixedEventRegistryEventCreatedIterator struct {
	Event *FixedEventRegistryEventCreated // Event containing the contract specifics and raw log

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
func (it *FixedEventRegistryEventCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FixedEventRegistryEventCreated)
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
		it.Event = new(FixedEventRegistryEventCreated)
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
func (it *FixedEventRegistryEventCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FixedEventRegistryEventCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FixedEventRegistryEventCreated represents a EventCreated event raised by the FixedEventRegistry contract.
type FixedEventRegistryEventCreated struct {
	MarketId    [32]byte
	EventKey    [32]byte
	RulesHash   [32]byte
	OptionsHash [32]byte
	CloseTime   uint64
	OptionCount uint8
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterEventCreated is a free log retrieval operation binding the contract event 0x71efc6ee07c1db163e34d551218bbed291c75ccee46e8b58a27397a17e73ffc5.
//
// Solidity: event EventCreated(bytes32 indexed marketId, bytes32 indexed eventKey, bytes32 rulesHash, bytes32 optionsHash, uint64 closeTime, uint8 optionCount)
func (_FixedEventRegistry *FixedEventRegistryFilterer) FilterEventCreated(opts *bind.FilterOpts, marketId [][32]byte, eventKey [][32]byte) (*FixedEventRegistryEventCreatedIterator, error) {

	var marketIdRule []interface{}
	for _, marketIdItem := range marketId {
		marketIdRule = append(marketIdRule, marketIdItem)
	}
	var eventKeyRule []interface{}
	for _, eventKeyItem := range eventKey {
		eventKeyRule = append(eventKeyRule, eventKeyItem)
	}

	logs, sub, err := _FixedEventRegistry.contract.FilterLogs(opts, "EventCreated", marketIdRule, eventKeyRule)
	if err != nil {
		return nil, err
	}
	return &FixedEventRegistryEventCreatedIterator{contract: _FixedEventRegistry.contract, event: "EventCreated", logs: logs, sub: sub}, nil
}

// WatchEventCreated is a free log subscription operation binding the contract event 0x71efc6ee07c1db163e34d551218bbed291c75ccee46e8b58a27397a17e73ffc5.
//
// Solidity: event EventCreated(bytes32 indexed marketId, bytes32 indexed eventKey, bytes32 rulesHash, bytes32 optionsHash, uint64 closeTime, uint8 optionCount)
func (_FixedEventRegistry *FixedEventRegistryFilterer) WatchEventCreated(opts *bind.WatchOpts, sink chan<- *FixedEventRegistryEventCreated, marketId [][32]byte, eventKey [][32]byte) (event.Subscription, error) {

	var marketIdRule []interface{}
	for _, marketIdItem := range marketId {
		marketIdRule = append(marketIdRule, marketIdItem)
	}
	var eventKeyRule []interface{}
	for _, eventKeyItem := range eventKey {
		eventKeyRule = append(eventKeyRule, eventKeyItem)
	}

	logs, sub, err := _FixedEventRegistry.contract.WatchLogs(opts, "EventCreated", marketIdRule, eventKeyRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FixedEventRegistryEventCreated)
				if err := _FixedEventRegistry.contract.UnpackLog(event, "EventCreated", log); err != nil {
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

// ParseEventCreated is a log parse operation binding the contract event 0x71efc6ee07c1db163e34d551218bbed291c75ccee46e8b58a27397a17e73ffc5.
//
// Solidity: event EventCreated(bytes32 indexed marketId, bytes32 indexed eventKey, bytes32 rulesHash, bytes32 optionsHash, uint64 closeTime, uint8 optionCount)
func (_FixedEventRegistry *FixedEventRegistryFilterer) ParseEventCreated(log types.Log) (*FixedEventRegistryEventCreated, error) {
	event := new(FixedEventRegistryEventCreated)
	if err := _FixedEventRegistry.contract.UnpackLog(event, "EventCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FixedEventRegistryOptionCreatedIterator is returned from FilterOptionCreated and is used to iterate over the raw logs and unpacked data for OptionCreated events raised by the FixedEventRegistry contract.
type FixedEventRegistryOptionCreatedIterator struct {
	Event *FixedEventRegistryOptionCreated // Event containing the contract specifics and raw log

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
func (it *FixedEventRegistryOptionCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FixedEventRegistryOptionCreated)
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
		it.Event = new(FixedEventRegistryOptionCreated)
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
func (it *FixedEventRegistryOptionCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FixedEventRegistryOptionCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FixedEventRegistryOptionCreated represents a OptionCreated event raised by the FixedEventRegistry contract.
type FixedEventRegistryOptionCreated struct {
	MarketId        [32]byte
	QuestionId      [32]byte
	RequestId       [32]byte
	OptionIndex     uint8
	OptionRulesHash [32]byte
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterOptionCreated is a free log retrieval operation binding the contract event 0x038f48a093e65fa90f469954d8c9747616eacfce81ce94344699147e9dc9c613.
//
// Solidity: event OptionCreated(bytes32 indexed marketId, bytes32 indexed questionId, bytes32 indexed requestId, uint8 optionIndex, bytes32 optionRulesHash)
func (_FixedEventRegistry *FixedEventRegistryFilterer) FilterOptionCreated(opts *bind.FilterOpts, marketId [][32]byte, questionId [][32]byte, requestId [][32]byte) (*FixedEventRegistryOptionCreatedIterator, error) {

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

	logs, sub, err := _FixedEventRegistry.contract.FilterLogs(opts, "OptionCreated", marketIdRule, questionIdRule, requestIdRule)
	if err != nil {
		return nil, err
	}
	return &FixedEventRegistryOptionCreatedIterator{contract: _FixedEventRegistry.contract, event: "OptionCreated", logs: logs, sub: sub}, nil
}

// WatchOptionCreated is a free log subscription operation binding the contract event 0x038f48a093e65fa90f469954d8c9747616eacfce81ce94344699147e9dc9c613.
//
// Solidity: event OptionCreated(bytes32 indexed marketId, bytes32 indexed questionId, bytes32 indexed requestId, uint8 optionIndex, bytes32 optionRulesHash)
func (_FixedEventRegistry *FixedEventRegistryFilterer) WatchOptionCreated(opts *bind.WatchOpts, sink chan<- *FixedEventRegistryOptionCreated, marketId [][32]byte, questionId [][32]byte, requestId [][32]byte) (event.Subscription, error) {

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

	logs, sub, err := _FixedEventRegistry.contract.WatchLogs(opts, "OptionCreated", marketIdRule, questionIdRule, requestIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FixedEventRegistryOptionCreated)
				if err := _FixedEventRegistry.contract.UnpackLog(event, "OptionCreated", log); err != nil {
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

// ParseOptionCreated is a log parse operation binding the contract event 0x038f48a093e65fa90f469954d8c9747616eacfce81ce94344699147e9dc9c613.
//
// Solidity: event OptionCreated(bytes32 indexed marketId, bytes32 indexed questionId, bytes32 indexed requestId, uint8 optionIndex, bytes32 optionRulesHash)
func (_FixedEventRegistry *FixedEventRegistryFilterer) ParseOptionCreated(log types.Log) (*FixedEventRegistryOptionCreated, error) {
	event := new(FixedEventRegistryOptionCreated)
	if err := _FixedEventRegistry.contract.UnpackLog(event, "OptionCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
