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

// BinaryMarketRegistryMarket is an auto generated low-level Go binding around an user-defined struct.
type BinaryMarketRegistryMarket struct {
	MarketKey [32]byte
	RulesHash [32]byte
	CloseTime uint64
}

// BinaryMarketRegistryMetaData contains all meta data concerning the BinaryMarketRegistry contract.
var BinaryMarketRegistryMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[{\"name\":\"ctf_\",\"type\":\"address\",\"internalType\":\"contractIConditionalTokens\"},{\"name\":\"collateral_\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"umaCtfAdapter_\",\"type\":\"address\",\"internalType\":\"contractIUmaCtfAdapter\"},{\"name\":\"marketAdmin_\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"reward_\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"proposalBond_\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"liveness_\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"collateral\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"createMarket\",\"inputs\":[{\"name\":\"marketKey\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"question\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"resolutionSource\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"rulesHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"closeTime\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"outputs\":[{\"name\":\"questionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"conditionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"ctf\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIConditionalTokens\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getMarket\",\"inputs\":[{\"name\":\"questionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"tuple\",\"internalType\":\"structBinaryMarketRegistry.Market\",\"components\":[{\"name\":\"marketKey\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"rulesHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"closeTime\",\"type\":\"uint64\",\"internalType\":\"uint64\"}]}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getMarketCloseTime\",\"inputs\":[{\"name\":\"questionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getMarketIds\",\"inputs\":[{\"name\":\"questionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"conditionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"yesTokenId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"noTokenId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"liveness\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"marketAdmin\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"marketForKey\",\"inputs\":[{\"name\":\"marketKey\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"questionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"negRiskAdapter\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractINegRiskAdapter\"}],\"stateMutability\":\"pure\"},{\"type\":\"function\",\"name\":\"proposalBond\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"reward\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"sweepRewardToken\",\"inputs\":[{\"name\":\"to\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"umaCtfAdapter\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIUmaCtfAdapter\"}],\"stateMutability\":\"view\"},{\"type\":\"event\",\"name\":\"MarketCreated\",\"inputs\":[{\"name\":\"questionId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"marketKey\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"conditionId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"rulesHash\",\"type\":\"bytes32\",\"indexed\":false,\"internalType\":\"bytes32\"},{\"name\":\"closeTime\",\"type\":\"uint64\",\"indexed\":false,\"internalType\":\"uint64\"},{\"name\":\"ancillaryData\",\"type\":\"bytes\",\"indexed\":false,\"internalType\":\"bytes\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"AncillaryDataTooLong\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidAncillaryInput\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidConfiguration\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"MarketAlreadyExists\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"Unauthorized\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"UnknownMarket\",\"inputs\":[]}]",
}

// BinaryMarketRegistryABI is the input ABI used to generate the binding from.
// Deprecated: Use BinaryMarketRegistryMetaData.ABI instead.
var BinaryMarketRegistryABI = BinaryMarketRegistryMetaData.ABI

// BinaryMarketRegistry is an auto generated Go binding around an Ethereum contract.
type BinaryMarketRegistry struct {
	BinaryMarketRegistryCaller     // Read-only binding to the contract
	BinaryMarketRegistryTransactor // Write-only binding to the contract
	BinaryMarketRegistryFilterer   // Log filterer for contract events
}

// BinaryMarketRegistryCaller is an auto generated read-only Go binding around an Ethereum contract.
type BinaryMarketRegistryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BinaryMarketRegistryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type BinaryMarketRegistryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BinaryMarketRegistryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type BinaryMarketRegistryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BinaryMarketRegistrySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type BinaryMarketRegistrySession struct {
	Contract     *BinaryMarketRegistry // Generic contract binding to set the session for
	CallOpts     bind.CallOpts         // Call options to use throughout this session
	TransactOpts bind.TransactOpts     // Transaction auth options to use throughout this session
}

// BinaryMarketRegistryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type BinaryMarketRegistryCallerSession struct {
	Contract *BinaryMarketRegistryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts               // Call options to use throughout this session
}

// BinaryMarketRegistryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type BinaryMarketRegistryTransactorSession struct {
	Contract     *BinaryMarketRegistryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts               // Transaction auth options to use throughout this session
}

// BinaryMarketRegistryRaw is an auto generated low-level Go binding around an Ethereum contract.
type BinaryMarketRegistryRaw struct {
	Contract *BinaryMarketRegistry // Generic contract binding to access the raw methods on
}

// BinaryMarketRegistryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type BinaryMarketRegistryCallerRaw struct {
	Contract *BinaryMarketRegistryCaller // Generic read-only contract binding to access the raw methods on
}

// BinaryMarketRegistryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type BinaryMarketRegistryTransactorRaw struct {
	Contract *BinaryMarketRegistryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewBinaryMarketRegistry creates a new instance of BinaryMarketRegistry, bound to a specific deployed contract.
func NewBinaryMarketRegistry(address common.Address, backend bind.ContractBackend) (*BinaryMarketRegistry, error) {
	contract, err := bindBinaryMarketRegistry(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &BinaryMarketRegistry{BinaryMarketRegistryCaller: BinaryMarketRegistryCaller{contract: contract}, BinaryMarketRegistryTransactor: BinaryMarketRegistryTransactor{contract: contract}, BinaryMarketRegistryFilterer: BinaryMarketRegistryFilterer{contract: contract}}, nil
}

// NewBinaryMarketRegistryCaller creates a new read-only instance of BinaryMarketRegistry, bound to a specific deployed contract.
func NewBinaryMarketRegistryCaller(address common.Address, caller bind.ContractCaller) (*BinaryMarketRegistryCaller, error) {
	contract, err := bindBinaryMarketRegistry(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &BinaryMarketRegistryCaller{contract: contract}, nil
}

// NewBinaryMarketRegistryTransactor creates a new write-only instance of BinaryMarketRegistry, bound to a specific deployed contract.
func NewBinaryMarketRegistryTransactor(address common.Address, transactor bind.ContractTransactor) (*BinaryMarketRegistryTransactor, error) {
	contract, err := bindBinaryMarketRegistry(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &BinaryMarketRegistryTransactor{contract: contract}, nil
}

// NewBinaryMarketRegistryFilterer creates a new log filterer instance of BinaryMarketRegistry, bound to a specific deployed contract.
func NewBinaryMarketRegistryFilterer(address common.Address, filterer bind.ContractFilterer) (*BinaryMarketRegistryFilterer, error) {
	contract, err := bindBinaryMarketRegistry(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &BinaryMarketRegistryFilterer{contract: contract}, nil
}

// bindBinaryMarketRegistry binds a generic wrapper to an already deployed contract.
func bindBinaryMarketRegistry(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := BinaryMarketRegistryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_BinaryMarketRegistry *BinaryMarketRegistryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _BinaryMarketRegistry.Contract.BinaryMarketRegistryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_BinaryMarketRegistry *BinaryMarketRegistryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BinaryMarketRegistry.Contract.BinaryMarketRegistryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_BinaryMarketRegistry *BinaryMarketRegistryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _BinaryMarketRegistry.Contract.BinaryMarketRegistryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_BinaryMarketRegistry *BinaryMarketRegistryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _BinaryMarketRegistry.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_BinaryMarketRegistry *BinaryMarketRegistryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BinaryMarketRegistry.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_BinaryMarketRegistry *BinaryMarketRegistryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _BinaryMarketRegistry.Contract.contract.Transact(opts, method, params...)
}

// Collateral is a free data retrieval call binding the contract method 0xd8dfeb45.
//
// Solidity: function collateral() view returns(address)
func (_BinaryMarketRegistry *BinaryMarketRegistryCaller) Collateral(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BinaryMarketRegistry.contract.Call(opts, &out, "collateral")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Collateral is a free data retrieval call binding the contract method 0xd8dfeb45.
//
// Solidity: function collateral() view returns(address)
func (_BinaryMarketRegistry *BinaryMarketRegistrySession) Collateral() (common.Address, error) {
	return _BinaryMarketRegistry.Contract.Collateral(&_BinaryMarketRegistry.CallOpts)
}

// Collateral is a free data retrieval call binding the contract method 0xd8dfeb45.
//
// Solidity: function collateral() view returns(address)
func (_BinaryMarketRegistry *BinaryMarketRegistryCallerSession) Collateral() (common.Address, error) {
	return _BinaryMarketRegistry.Contract.Collateral(&_BinaryMarketRegistry.CallOpts)
}

// Ctf is a free data retrieval call binding the contract method 0x22a9339f.
//
// Solidity: function ctf() view returns(address)
func (_BinaryMarketRegistry *BinaryMarketRegistryCaller) Ctf(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BinaryMarketRegistry.contract.Call(opts, &out, "ctf")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Ctf is a free data retrieval call binding the contract method 0x22a9339f.
//
// Solidity: function ctf() view returns(address)
func (_BinaryMarketRegistry *BinaryMarketRegistrySession) Ctf() (common.Address, error) {
	return _BinaryMarketRegistry.Contract.Ctf(&_BinaryMarketRegistry.CallOpts)
}

// Ctf is a free data retrieval call binding the contract method 0x22a9339f.
//
// Solidity: function ctf() view returns(address)
func (_BinaryMarketRegistry *BinaryMarketRegistryCallerSession) Ctf() (common.Address, error) {
	return _BinaryMarketRegistry.Contract.Ctf(&_BinaryMarketRegistry.CallOpts)
}

// GetMarket is a free data retrieval call binding the contract method 0xc3c95c7b.
//
// Solidity: function getMarket(bytes32 questionId) view returns((bytes32,bytes32,uint64))
func (_BinaryMarketRegistry *BinaryMarketRegistryCaller) GetMarket(opts *bind.CallOpts, questionId [32]byte) (BinaryMarketRegistryMarket, error) {
	var out []interface{}
	err := _BinaryMarketRegistry.contract.Call(opts, &out, "getMarket", questionId)

	if err != nil {
		return *new(BinaryMarketRegistryMarket), err
	}

	out0 := *abi.ConvertType(out[0], new(BinaryMarketRegistryMarket)).(*BinaryMarketRegistryMarket)

	return out0, err

}

// GetMarket is a free data retrieval call binding the contract method 0xc3c95c7b.
//
// Solidity: function getMarket(bytes32 questionId) view returns((bytes32,bytes32,uint64))
func (_BinaryMarketRegistry *BinaryMarketRegistrySession) GetMarket(questionId [32]byte) (BinaryMarketRegistryMarket, error) {
	return _BinaryMarketRegistry.Contract.GetMarket(&_BinaryMarketRegistry.CallOpts, questionId)
}

// GetMarket is a free data retrieval call binding the contract method 0xc3c95c7b.
//
// Solidity: function getMarket(bytes32 questionId) view returns((bytes32,bytes32,uint64))
func (_BinaryMarketRegistry *BinaryMarketRegistryCallerSession) GetMarket(questionId [32]byte) (BinaryMarketRegistryMarket, error) {
	return _BinaryMarketRegistry.Contract.GetMarket(&_BinaryMarketRegistry.CallOpts, questionId)
}

// GetMarketCloseTime is a free data retrieval call binding the contract method 0x6cf200a6.
//
// Solidity: function getMarketCloseTime(bytes32 questionId) view returns(uint64)
func (_BinaryMarketRegistry *BinaryMarketRegistryCaller) GetMarketCloseTime(opts *bind.CallOpts, questionId [32]byte) (uint64, error) {
	var out []interface{}
	err := _BinaryMarketRegistry.contract.Call(opts, &out, "getMarketCloseTime", questionId)

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// GetMarketCloseTime is a free data retrieval call binding the contract method 0x6cf200a6.
//
// Solidity: function getMarketCloseTime(bytes32 questionId) view returns(uint64)
func (_BinaryMarketRegistry *BinaryMarketRegistrySession) GetMarketCloseTime(questionId [32]byte) (uint64, error) {
	return _BinaryMarketRegistry.Contract.GetMarketCloseTime(&_BinaryMarketRegistry.CallOpts, questionId)
}

// GetMarketCloseTime is a free data retrieval call binding the contract method 0x6cf200a6.
//
// Solidity: function getMarketCloseTime(bytes32 questionId) view returns(uint64)
func (_BinaryMarketRegistry *BinaryMarketRegistryCallerSession) GetMarketCloseTime(questionId [32]byte) (uint64, error) {
	return _BinaryMarketRegistry.Contract.GetMarketCloseTime(&_BinaryMarketRegistry.CallOpts, questionId)
}

// GetMarketIds is a free data retrieval call binding the contract method 0x8bdb7fb5.
//
// Solidity: function getMarketIds(bytes32 questionId) view returns(bytes32 conditionId, uint256 yesTokenId, uint256 noTokenId)
func (_BinaryMarketRegistry *BinaryMarketRegistryCaller) GetMarketIds(opts *bind.CallOpts, questionId [32]byte) (struct {
	ConditionId [32]byte
	YesTokenId  *big.Int
	NoTokenId   *big.Int
}, error) {
	var out []interface{}
	err := _BinaryMarketRegistry.contract.Call(opts, &out, "getMarketIds", questionId)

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
func (_BinaryMarketRegistry *BinaryMarketRegistrySession) GetMarketIds(questionId [32]byte) (struct {
	ConditionId [32]byte
	YesTokenId  *big.Int
	NoTokenId   *big.Int
}, error) {
	return _BinaryMarketRegistry.Contract.GetMarketIds(&_BinaryMarketRegistry.CallOpts, questionId)
}

// GetMarketIds is a free data retrieval call binding the contract method 0x8bdb7fb5.
//
// Solidity: function getMarketIds(bytes32 questionId) view returns(bytes32 conditionId, uint256 yesTokenId, uint256 noTokenId)
func (_BinaryMarketRegistry *BinaryMarketRegistryCallerSession) GetMarketIds(questionId [32]byte) (struct {
	ConditionId [32]byte
	YesTokenId  *big.Int
	NoTokenId   *big.Int
}, error) {
	return _BinaryMarketRegistry.Contract.GetMarketIds(&_BinaryMarketRegistry.CallOpts, questionId)
}

// Liveness is a free data retrieval call binding the contract method 0x6ad0690a.
//
// Solidity: function liveness() view returns(uint256)
func (_BinaryMarketRegistry *BinaryMarketRegistryCaller) Liveness(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BinaryMarketRegistry.contract.Call(opts, &out, "liveness")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Liveness is a free data retrieval call binding the contract method 0x6ad0690a.
//
// Solidity: function liveness() view returns(uint256)
func (_BinaryMarketRegistry *BinaryMarketRegistrySession) Liveness() (*big.Int, error) {
	return _BinaryMarketRegistry.Contract.Liveness(&_BinaryMarketRegistry.CallOpts)
}

// Liveness is a free data retrieval call binding the contract method 0x6ad0690a.
//
// Solidity: function liveness() view returns(uint256)
func (_BinaryMarketRegistry *BinaryMarketRegistryCallerSession) Liveness() (*big.Int, error) {
	return _BinaryMarketRegistry.Contract.Liveness(&_BinaryMarketRegistry.CallOpts)
}

// MarketAdmin is a free data retrieval call binding the contract method 0x0592bdc8.
//
// Solidity: function marketAdmin() view returns(address)
func (_BinaryMarketRegistry *BinaryMarketRegistryCaller) MarketAdmin(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BinaryMarketRegistry.contract.Call(opts, &out, "marketAdmin")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// MarketAdmin is a free data retrieval call binding the contract method 0x0592bdc8.
//
// Solidity: function marketAdmin() view returns(address)
func (_BinaryMarketRegistry *BinaryMarketRegistrySession) MarketAdmin() (common.Address, error) {
	return _BinaryMarketRegistry.Contract.MarketAdmin(&_BinaryMarketRegistry.CallOpts)
}

// MarketAdmin is a free data retrieval call binding the contract method 0x0592bdc8.
//
// Solidity: function marketAdmin() view returns(address)
func (_BinaryMarketRegistry *BinaryMarketRegistryCallerSession) MarketAdmin() (common.Address, error) {
	return _BinaryMarketRegistry.Contract.MarketAdmin(&_BinaryMarketRegistry.CallOpts)
}

// MarketForKey is a free data retrieval call binding the contract method 0xe63bfadb.
//
// Solidity: function marketForKey(bytes32 marketKey) view returns(bytes32 questionId)
func (_BinaryMarketRegistry *BinaryMarketRegistryCaller) MarketForKey(opts *bind.CallOpts, marketKey [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _BinaryMarketRegistry.contract.Call(opts, &out, "marketForKey", marketKey)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// MarketForKey is a free data retrieval call binding the contract method 0xe63bfadb.
//
// Solidity: function marketForKey(bytes32 marketKey) view returns(bytes32 questionId)
func (_BinaryMarketRegistry *BinaryMarketRegistrySession) MarketForKey(marketKey [32]byte) ([32]byte, error) {
	return _BinaryMarketRegistry.Contract.MarketForKey(&_BinaryMarketRegistry.CallOpts, marketKey)
}

// MarketForKey is a free data retrieval call binding the contract method 0xe63bfadb.
//
// Solidity: function marketForKey(bytes32 marketKey) view returns(bytes32 questionId)
func (_BinaryMarketRegistry *BinaryMarketRegistryCallerSession) MarketForKey(marketKey [32]byte) ([32]byte, error) {
	return _BinaryMarketRegistry.Contract.MarketForKey(&_BinaryMarketRegistry.CallOpts, marketKey)
}

// NegRiskAdapter is a free data retrieval call binding the contract method 0xf6ef95a1.
//
// Solidity: function negRiskAdapter() pure returns(address)
func (_BinaryMarketRegistry *BinaryMarketRegistryCaller) NegRiskAdapter(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BinaryMarketRegistry.contract.Call(opts, &out, "negRiskAdapter")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// NegRiskAdapter is a free data retrieval call binding the contract method 0xf6ef95a1.
//
// Solidity: function negRiskAdapter() pure returns(address)
func (_BinaryMarketRegistry *BinaryMarketRegistrySession) NegRiskAdapter() (common.Address, error) {
	return _BinaryMarketRegistry.Contract.NegRiskAdapter(&_BinaryMarketRegistry.CallOpts)
}

// NegRiskAdapter is a free data retrieval call binding the contract method 0xf6ef95a1.
//
// Solidity: function negRiskAdapter() pure returns(address)
func (_BinaryMarketRegistry *BinaryMarketRegistryCallerSession) NegRiskAdapter() (common.Address, error) {
	return _BinaryMarketRegistry.Contract.NegRiskAdapter(&_BinaryMarketRegistry.CallOpts)
}

// ProposalBond is a free data retrieval call binding the contract method 0xb756414b.
//
// Solidity: function proposalBond() view returns(uint256)
func (_BinaryMarketRegistry *BinaryMarketRegistryCaller) ProposalBond(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BinaryMarketRegistry.contract.Call(opts, &out, "proposalBond")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ProposalBond is a free data retrieval call binding the contract method 0xb756414b.
//
// Solidity: function proposalBond() view returns(uint256)
func (_BinaryMarketRegistry *BinaryMarketRegistrySession) ProposalBond() (*big.Int, error) {
	return _BinaryMarketRegistry.Contract.ProposalBond(&_BinaryMarketRegistry.CallOpts)
}

// ProposalBond is a free data retrieval call binding the contract method 0xb756414b.
//
// Solidity: function proposalBond() view returns(uint256)
func (_BinaryMarketRegistry *BinaryMarketRegistryCallerSession) ProposalBond() (*big.Int, error) {
	return _BinaryMarketRegistry.Contract.ProposalBond(&_BinaryMarketRegistry.CallOpts)
}

// Reward is a free data retrieval call binding the contract method 0x228cb733.
//
// Solidity: function reward() view returns(uint256)
func (_BinaryMarketRegistry *BinaryMarketRegistryCaller) Reward(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BinaryMarketRegistry.contract.Call(opts, &out, "reward")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Reward is a free data retrieval call binding the contract method 0x228cb733.
//
// Solidity: function reward() view returns(uint256)
func (_BinaryMarketRegistry *BinaryMarketRegistrySession) Reward() (*big.Int, error) {
	return _BinaryMarketRegistry.Contract.Reward(&_BinaryMarketRegistry.CallOpts)
}

// Reward is a free data retrieval call binding the contract method 0x228cb733.
//
// Solidity: function reward() view returns(uint256)
func (_BinaryMarketRegistry *BinaryMarketRegistryCallerSession) Reward() (*big.Int, error) {
	return _BinaryMarketRegistry.Contract.Reward(&_BinaryMarketRegistry.CallOpts)
}

// UmaCtfAdapter is a free data retrieval call binding the contract method 0x912355a9.
//
// Solidity: function umaCtfAdapter() view returns(address)
func (_BinaryMarketRegistry *BinaryMarketRegistryCaller) UmaCtfAdapter(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BinaryMarketRegistry.contract.Call(opts, &out, "umaCtfAdapter")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// UmaCtfAdapter is a free data retrieval call binding the contract method 0x912355a9.
//
// Solidity: function umaCtfAdapter() view returns(address)
func (_BinaryMarketRegistry *BinaryMarketRegistrySession) UmaCtfAdapter() (common.Address, error) {
	return _BinaryMarketRegistry.Contract.UmaCtfAdapter(&_BinaryMarketRegistry.CallOpts)
}

// UmaCtfAdapter is a free data retrieval call binding the contract method 0x912355a9.
//
// Solidity: function umaCtfAdapter() view returns(address)
func (_BinaryMarketRegistry *BinaryMarketRegistryCallerSession) UmaCtfAdapter() (common.Address, error) {
	return _BinaryMarketRegistry.Contract.UmaCtfAdapter(&_BinaryMarketRegistry.CallOpts)
}

// CreateMarket is a paid mutator transaction binding the contract method 0x217cdf97.
//
// Solidity: function createMarket(bytes32 marketKey, string question, string resolutionSource, bytes32 rulesHash, uint64 closeTime) returns(bytes32 questionId, bytes32 conditionId)
func (_BinaryMarketRegistry *BinaryMarketRegistryTransactor) CreateMarket(opts *bind.TransactOpts, marketKey [32]byte, question string, resolutionSource string, rulesHash [32]byte, closeTime uint64) (*types.Transaction, error) {
	return _BinaryMarketRegistry.contract.Transact(opts, "createMarket", marketKey, question, resolutionSource, rulesHash, closeTime)
}

// CreateMarket is a paid mutator transaction binding the contract method 0x217cdf97.
//
// Solidity: function createMarket(bytes32 marketKey, string question, string resolutionSource, bytes32 rulesHash, uint64 closeTime) returns(bytes32 questionId, bytes32 conditionId)
func (_BinaryMarketRegistry *BinaryMarketRegistrySession) CreateMarket(marketKey [32]byte, question string, resolutionSource string, rulesHash [32]byte, closeTime uint64) (*types.Transaction, error) {
	return _BinaryMarketRegistry.Contract.CreateMarket(&_BinaryMarketRegistry.TransactOpts, marketKey, question, resolutionSource, rulesHash, closeTime)
}

// CreateMarket is a paid mutator transaction binding the contract method 0x217cdf97.
//
// Solidity: function createMarket(bytes32 marketKey, string question, string resolutionSource, bytes32 rulesHash, uint64 closeTime) returns(bytes32 questionId, bytes32 conditionId)
func (_BinaryMarketRegistry *BinaryMarketRegistryTransactorSession) CreateMarket(marketKey [32]byte, question string, resolutionSource string, rulesHash [32]byte, closeTime uint64) (*types.Transaction, error) {
	return _BinaryMarketRegistry.Contract.CreateMarket(&_BinaryMarketRegistry.TransactOpts, marketKey, question, resolutionSource, rulesHash, closeTime)
}

// SweepRewardToken is a paid mutator transaction binding the contract method 0xd7bb0197.
//
// Solidity: function sweepRewardToken(address to, uint256 amount) returns()
func (_BinaryMarketRegistry *BinaryMarketRegistryTransactor) SweepRewardToken(opts *bind.TransactOpts, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BinaryMarketRegistry.contract.Transact(opts, "sweepRewardToken", to, amount)
}

// SweepRewardToken is a paid mutator transaction binding the contract method 0xd7bb0197.
//
// Solidity: function sweepRewardToken(address to, uint256 amount) returns()
func (_BinaryMarketRegistry *BinaryMarketRegistrySession) SweepRewardToken(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BinaryMarketRegistry.Contract.SweepRewardToken(&_BinaryMarketRegistry.TransactOpts, to, amount)
}

// SweepRewardToken is a paid mutator transaction binding the contract method 0xd7bb0197.
//
// Solidity: function sweepRewardToken(address to, uint256 amount) returns()
func (_BinaryMarketRegistry *BinaryMarketRegistryTransactorSession) SweepRewardToken(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BinaryMarketRegistry.Contract.SweepRewardToken(&_BinaryMarketRegistry.TransactOpts, to, amount)
}

// BinaryMarketRegistryMarketCreatedIterator is returned from FilterMarketCreated and is used to iterate over the raw logs and unpacked data for MarketCreated events raised by the BinaryMarketRegistry contract.
type BinaryMarketRegistryMarketCreatedIterator struct {
	Event *BinaryMarketRegistryMarketCreated // Event containing the contract specifics and raw log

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
func (it *BinaryMarketRegistryMarketCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BinaryMarketRegistryMarketCreated)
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
		it.Event = new(BinaryMarketRegistryMarketCreated)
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
func (it *BinaryMarketRegistryMarketCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BinaryMarketRegistryMarketCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BinaryMarketRegistryMarketCreated represents a MarketCreated event raised by the BinaryMarketRegistry contract.
type BinaryMarketRegistryMarketCreated struct {
	QuestionId    [32]byte
	MarketKey     [32]byte
	ConditionId   [32]byte
	RulesHash     [32]byte
	CloseTime     uint64
	AncillaryData []byte
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterMarketCreated is a free log retrieval operation binding the contract event 0x344f8dd04588cfe2b56159b28dfba35afbbb2f827c999be30e0869d42ddb6421.
//
// Solidity: event MarketCreated(bytes32 indexed questionId, bytes32 indexed marketKey, bytes32 indexed conditionId, bytes32 rulesHash, uint64 closeTime, bytes ancillaryData)
func (_BinaryMarketRegistry *BinaryMarketRegistryFilterer) FilterMarketCreated(opts *bind.FilterOpts, questionId [][32]byte, marketKey [][32]byte, conditionId [][32]byte) (*BinaryMarketRegistryMarketCreatedIterator, error) {

	var questionIdRule []interface{}
	for _, questionIdItem := range questionId {
		questionIdRule = append(questionIdRule, questionIdItem)
	}
	var marketKeyRule []interface{}
	for _, marketKeyItem := range marketKey {
		marketKeyRule = append(marketKeyRule, marketKeyItem)
	}
	var conditionIdRule []interface{}
	for _, conditionIdItem := range conditionId {
		conditionIdRule = append(conditionIdRule, conditionIdItem)
	}

	logs, sub, err := _BinaryMarketRegistry.contract.FilterLogs(opts, "MarketCreated", questionIdRule, marketKeyRule, conditionIdRule)
	if err != nil {
		return nil, err
	}
	return &BinaryMarketRegistryMarketCreatedIterator{contract: _BinaryMarketRegistry.contract, event: "MarketCreated", logs: logs, sub: sub}, nil
}

// WatchMarketCreated is a free log subscription operation binding the contract event 0x344f8dd04588cfe2b56159b28dfba35afbbb2f827c999be30e0869d42ddb6421.
//
// Solidity: event MarketCreated(bytes32 indexed questionId, bytes32 indexed marketKey, bytes32 indexed conditionId, bytes32 rulesHash, uint64 closeTime, bytes ancillaryData)
func (_BinaryMarketRegistry *BinaryMarketRegistryFilterer) WatchMarketCreated(opts *bind.WatchOpts, sink chan<- *BinaryMarketRegistryMarketCreated, questionId [][32]byte, marketKey [][32]byte, conditionId [][32]byte) (event.Subscription, error) {

	var questionIdRule []interface{}
	for _, questionIdItem := range questionId {
		questionIdRule = append(questionIdRule, questionIdItem)
	}
	var marketKeyRule []interface{}
	for _, marketKeyItem := range marketKey {
		marketKeyRule = append(marketKeyRule, marketKeyItem)
	}
	var conditionIdRule []interface{}
	for _, conditionIdItem := range conditionId {
		conditionIdRule = append(conditionIdRule, conditionIdItem)
	}

	logs, sub, err := _BinaryMarketRegistry.contract.WatchLogs(opts, "MarketCreated", questionIdRule, marketKeyRule, conditionIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BinaryMarketRegistryMarketCreated)
				if err := _BinaryMarketRegistry.contract.UnpackLog(event, "MarketCreated", log); err != nil {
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

// ParseMarketCreated is a log parse operation binding the contract event 0x344f8dd04588cfe2b56159b28dfba35afbbb2f827c999be30e0869d42ddb6421.
//
// Solidity: event MarketCreated(bytes32 indexed questionId, bytes32 indexed marketKey, bytes32 indexed conditionId, bytes32 rulesHash, uint64 closeTime, bytes ancillaryData)
func (_BinaryMarketRegistry *BinaryMarketRegistryFilterer) ParseMarketCreated(log types.Log) (*BinaryMarketRegistryMarketCreated, error) {
	event := new(BinaryMarketRegistryMarketCreated)
	if err := _BinaryMarketRegistry.contract.UnpackLog(event, "MarketCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
