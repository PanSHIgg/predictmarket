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

// SmartAccountFactoryMetaData contains all meta data concerning the SmartAccountFactory contract.
var SmartAccountFactoryMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"function\",\"name\":\"accountAddress\",\"inputs\":[{\"name\":\"owner\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"binaryExchange\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractDemoExchange\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"collateral\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIERC20\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"configureExchanges\",\"inputs\":[{\"name\":\"binary\",\"type\":\"address\",\"internalType\":\"contractDemoExchange\"},{\"name\":\"negRisk\",\"type\":\"address\",\"internalType\":\"contractDemoExchange\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"createAccount\",\"inputs\":[{\"name\":\"owner\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"contractSmartAccount\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"ctf\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIConditionalTokens\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"fixedEventRegistry\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractFixedEventRegistry\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"initializer\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"isAccount\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"negRiskAdapter\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractINegRiskAdapter\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"negRiskExchange\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractDemoExchange\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"ownerOf\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"owner\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"validateRelayCall\",\"inputs\":[{\"name\":\"target\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"data\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[],\"stateMutability\":\"view\"},{\"type\":\"event\",\"name\":\"AccountDeployed\",\"inputs\":[{\"name\":\"owner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"account\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"ExchangesConfigured\",\"inputs\":[{\"name\":\"binaryExchange\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"negRiskExchange\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"AlreadyConfigured\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"DisallowedRelayCall\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidConfiguration\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidOwner\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"NotConfigured\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"Unauthorized\",\"inputs\":[]}]",
}

// SmartAccountFactoryABI is the input ABI used to generate the binding from.
// Deprecated: Use SmartAccountFactoryMetaData.ABI instead.
var SmartAccountFactoryABI = SmartAccountFactoryMetaData.ABI

// SmartAccountFactory is an auto generated Go binding around an Ethereum contract.
type SmartAccountFactory struct {
	SmartAccountFactoryCaller     // Read-only binding to the contract
	SmartAccountFactoryTransactor // Write-only binding to the contract
	SmartAccountFactoryFilterer   // Log filterer for contract events
}

// SmartAccountFactoryCaller is an auto generated read-only Go binding around an Ethereum contract.
type SmartAccountFactoryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SmartAccountFactoryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type SmartAccountFactoryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SmartAccountFactoryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type SmartAccountFactoryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SmartAccountFactorySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type SmartAccountFactorySession struct {
	Contract     *SmartAccountFactory // Generic contract binding to set the session for
	CallOpts     bind.CallOpts        // Call options to use throughout this session
	TransactOpts bind.TransactOpts    // Transaction auth options to use throughout this session
}

// SmartAccountFactoryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type SmartAccountFactoryCallerSession struct {
	Contract *SmartAccountFactoryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts              // Call options to use throughout this session
}

// SmartAccountFactoryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type SmartAccountFactoryTransactorSession struct {
	Contract     *SmartAccountFactoryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts              // Transaction auth options to use throughout this session
}

// SmartAccountFactoryRaw is an auto generated low-level Go binding around an Ethereum contract.
type SmartAccountFactoryRaw struct {
	Contract *SmartAccountFactory // Generic contract binding to access the raw methods on
}

// SmartAccountFactoryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type SmartAccountFactoryCallerRaw struct {
	Contract *SmartAccountFactoryCaller // Generic read-only contract binding to access the raw methods on
}

// SmartAccountFactoryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type SmartAccountFactoryTransactorRaw struct {
	Contract *SmartAccountFactoryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewSmartAccountFactory creates a new instance of SmartAccountFactory, bound to a specific deployed contract.
func NewSmartAccountFactory(address common.Address, backend bind.ContractBackend) (*SmartAccountFactory, error) {
	contract, err := bindSmartAccountFactory(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &SmartAccountFactory{SmartAccountFactoryCaller: SmartAccountFactoryCaller{contract: contract}, SmartAccountFactoryTransactor: SmartAccountFactoryTransactor{contract: contract}, SmartAccountFactoryFilterer: SmartAccountFactoryFilterer{contract: contract}}, nil
}

// NewSmartAccountFactoryCaller creates a new read-only instance of SmartAccountFactory, bound to a specific deployed contract.
func NewSmartAccountFactoryCaller(address common.Address, caller bind.ContractCaller) (*SmartAccountFactoryCaller, error) {
	contract, err := bindSmartAccountFactory(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &SmartAccountFactoryCaller{contract: contract}, nil
}

// NewSmartAccountFactoryTransactor creates a new write-only instance of SmartAccountFactory, bound to a specific deployed contract.
func NewSmartAccountFactoryTransactor(address common.Address, transactor bind.ContractTransactor) (*SmartAccountFactoryTransactor, error) {
	contract, err := bindSmartAccountFactory(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &SmartAccountFactoryTransactor{contract: contract}, nil
}

// NewSmartAccountFactoryFilterer creates a new log filterer instance of SmartAccountFactory, bound to a specific deployed contract.
func NewSmartAccountFactoryFilterer(address common.Address, filterer bind.ContractFilterer) (*SmartAccountFactoryFilterer, error) {
	contract, err := bindSmartAccountFactory(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &SmartAccountFactoryFilterer{contract: contract}, nil
}

// bindSmartAccountFactory binds a generic wrapper to an already deployed contract.
func bindSmartAccountFactory(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := SmartAccountFactoryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_SmartAccountFactory *SmartAccountFactoryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _SmartAccountFactory.Contract.SmartAccountFactoryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_SmartAccountFactory *SmartAccountFactoryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SmartAccountFactory.Contract.SmartAccountFactoryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_SmartAccountFactory *SmartAccountFactoryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _SmartAccountFactory.Contract.SmartAccountFactoryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_SmartAccountFactory *SmartAccountFactoryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _SmartAccountFactory.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_SmartAccountFactory *SmartAccountFactoryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SmartAccountFactory.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_SmartAccountFactory *SmartAccountFactoryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _SmartAccountFactory.Contract.contract.Transact(opts, method, params...)
}

// AccountAddress is a free data retrieval call binding the contract method 0xa84a776d.
//
// Solidity: function accountAddress(address owner) view returns(address)
func (_SmartAccountFactory *SmartAccountFactoryCaller) AccountAddress(opts *bind.CallOpts, owner common.Address) (common.Address, error) {
	var out []interface{}
	err := _SmartAccountFactory.contract.Call(opts, &out, "accountAddress", owner)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// AccountAddress is a free data retrieval call binding the contract method 0xa84a776d.
//
// Solidity: function accountAddress(address owner) view returns(address)
func (_SmartAccountFactory *SmartAccountFactorySession) AccountAddress(owner common.Address) (common.Address, error) {
	return _SmartAccountFactory.Contract.AccountAddress(&_SmartAccountFactory.CallOpts, owner)
}

// AccountAddress is a free data retrieval call binding the contract method 0xa84a776d.
//
// Solidity: function accountAddress(address owner) view returns(address)
func (_SmartAccountFactory *SmartAccountFactoryCallerSession) AccountAddress(owner common.Address) (common.Address, error) {
	return _SmartAccountFactory.Contract.AccountAddress(&_SmartAccountFactory.CallOpts, owner)
}

// BinaryExchange is a free data retrieval call binding the contract method 0x5a9afa6c.
//
// Solidity: function binaryExchange() view returns(address)
func (_SmartAccountFactory *SmartAccountFactoryCaller) BinaryExchange(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SmartAccountFactory.contract.Call(opts, &out, "binaryExchange")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// BinaryExchange is a free data retrieval call binding the contract method 0x5a9afa6c.
//
// Solidity: function binaryExchange() view returns(address)
func (_SmartAccountFactory *SmartAccountFactorySession) BinaryExchange() (common.Address, error) {
	return _SmartAccountFactory.Contract.BinaryExchange(&_SmartAccountFactory.CallOpts)
}

// BinaryExchange is a free data retrieval call binding the contract method 0x5a9afa6c.
//
// Solidity: function binaryExchange() view returns(address)
func (_SmartAccountFactory *SmartAccountFactoryCallerSession) BinaryExchange() (common.Address, error) {
	return _SmartAccountFactory.Contract.BinaryExchange(&_SmartAccountFactory.CallOpts)
}

// Collateral is a free data retrieval call binding the contract method 0xd8dfeb45.
//
// Solidity: function collateral() view returns(address)
func (_SmartAccountFactory *SmartAccountFactoryCaller) Collateral(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SmartAccountFactory.contract.Call(opts, &out, "collateral")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Collateral is a free data retrieval call binding the contract method 0xd8dfeb45.
//
// Solidity: function collateral() view returns(address)
func (_SmartAccountFactory *SmartAccountFactorySession) Collateral() (common.Address, error) {
	return _SmartAccountFactory.Contract.Collateral(&_SmartAccountFactory.CallOpts)
}

// Collateral is a free data retrieval call binding the contract method 0xd8dfeb45.
//
// Solidity: function collateral() view returns(address)
func (_SmartAccountFactory *SmartAccountFactoryCallerSession) Collateral() (common.Address, error) {
	return _SmartAccountFactory.Contract.Collateral(&_SmartAccountFactory.CallOpts)
}

// Ctf is a free data retrieval call binding the contract method 0x22a9339f.
//
// Solidity: function ctf() view returns(address)
func (_SmartAccountFactory *SmartAccountFactoryCaller) Ctf(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SmartAccountFactory.contract.Call(opts, &out, "ctf")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Ctf is a free data retrieval call binding the contract method 0x22a9339f.
//
// Solidity: function ctf() view returns(address)
func (_SmartAccountFactory *SmartAccountFactorySession) Ctf() (common.Address, error) {
	return _SmartAccountFactory.Contract.Ctf(&_SmartAccountFactory.CallOpts)
}

// Ctf is a free data retrieval call binding the contract method 0x22a9339f.
//
// Solidity: function ctf() view returns(address)
func (_SmartAccountFactory *SmartAccountFactoryCallerSession) Ctf() (common.Address, error) {
	return _SmartAccountFactory.Contract.Ctf(&_SmartAccountFactory.CallOpts)
}

// FixedEventRegistry is a free data retrieval call binding the contract method 0x92678093.
//
// Solidity: function fixedEventRegistry() view returns(address)
func (_SmartAccountFactory *SmartAccountFactoryCaller) FixedEventRegistry(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SmartAccountFactory.contract.Call(opts, &out, "fixedEventRegistry")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// FixedEventRegistry is a free data retrieval call binding the contract method 0x92678093.
//
// Solidity: function fixedEventRegistry() view returns(address)
func (_SmartAccountFactory *SmartAccountFactorySession) FixedEventRegistry() (common.Address, error) {
	return _SmartAccountFactory.Contract.FixedEventRegistry(&_SmartAccountFactory.CallOpts)
}

// FixedEventRegistry is a free data retrieval call binding the contract method 0x92678093.
//
// Solidity: function fixedEventRegistry() view returns(address)
func (_SmartAccountFactory *SmartAccountFactoryCallerSession) FixedEventRegistry() (common.Address, error) {
	return _SmartAccountFactory.Contract.FixedEventRegistry(&_SmartAccountFactory.CallOpts)
}

// Initializer is a free data retrieval call binding the contract method 0x9ce110d7.
//
// Solidity: function initializer() view returns(address)
func (_SmartAccountFactory *SmartAccountFactoryCaller) Initializer(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SmartAccountFactory.contract.Call(opts, &out, "initializer")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Initializer is a free data retrieval call binding the contract method 0x9ce110d7.
//
// Solidity: function initializer() view returns(address)
func (_SmartAccountFactory *SmartAccountFactorySession) Initializer() (common.Address, error) {
	return _SmartAccountFactory.Contract.Initializer(&_SmartAccountFactory.CallOpts)
}

// Initializer is a free data retrieval call binding the contract method 0x9ce110d7.
//
// Solidity: function initializer() view returns(address)
func (_SmartAccountFactory *SmartAccountFactoryCallerSession) Initializer() (common.Address, error) {
	return _SmartAccountFactory.Contract.Initializer(&_SmartAccountFactory.CallOpts)
}

// IsAccount is a free data retrieval call binding the contract method 0x25ca4c9c.
//
// Solidity: function isAccount(address account) view returns(bool)
func (_SmartAccountFactory *SmartAccountFactoryCaller) IsAccount(opts *bind.CallOpts, account common.Address) (bool, error) {
	var out []interface{}
	err := _SmartAccountFactory.contract.Call(opts, &out, "isAccount", account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsAccount is a free data retrieval call binding the contract method 0x25ca4c9c.
//
// Solidity: function isAccount(address account) view returns(bool)
func (_SmartAccountFactory *SmartAccountFactorySession) IsAccount(account common.Address) (bool, error) {
	return _SmartAccountFactory.Contract.IsAccount(&_SmartAccountFactory.CallOpts, account)
}

// IsAccount is a free data retrieval call binding the contract method 0x25ca4c9c.
//
// Solidity: function isAccount(address account) view returns(bool)
func (_SmartAccountFactory *SmartAccountFactoryCallerSession) IsAccount(account common.Address) (bool, error) {
	return _SmartAccountFactory.Contract.IsAccount(&_SmartAccountFactory.CallOpts, account)
}

// NegRiskAdapter is a free data retrieval call binding the contract method 0xf6ef95a1.
//
// Solidity: function negRiskAdapter() view returns(address)
func (_SmartAccountFactory *SmartAccountFactoryCaller) NegRiskAdapter(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SmartAccountFactory.contract.Call(opts, &out, "negRiskAdapter")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// NegRiskAdapter is a free data retrieval call binding the contract method 0xf6ef95a1.
//
// Solidity: function negRiskAdapter() view returns(address)
func (_SmartAccountFactory *SmartAccountFactorySession) NegRiskAdapter() (common.Address, error) {
	return _SmartAccountFactory.Contract.NegRiskAdapter(&_SmartAccountFactory.CallOpts)
}

// NegRiskAdapter is a free data retrieval call binding the contract method 0xf6ef95a1.
//
// Solidity: function negRiskAdapter() view returns(address)
func (_SmartAccountFactory *SmartAccountFactoryCallerSession) NegRiskAdapter() (common.Address, error) {
	return _SmartAccountFactory.Contract.NegRiskAdapter(&_SmartAccountFactory.CallOpts)
}

// NegRiskExchange is a free data retrieval call binding the contract method 0x272cc722.
//
// Solidity: function negRiskExchange() view returns(address)
func (_SmartAccountFactory *SmartAccountFactoryCaller) NegRiskExchange(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SmartAccountFactory.contract.Call(opts, &out, "negRiskExchange")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// NegRiskExchange is a free data retrieval call binding the contract method 0x272cc722.
//
// Solidity: function negRiskExchange() view returns(address)
func (_SmartAccountFactory *SmartAccountFactorySession) NegRiskExchange() (common.Address, error) {
	return _SmartAccountFactory.Contract.NegRiskExchange(&_SmartAccountFactory.CallOpts)
}

// NegRiskExchange is a free data retrieval call binding the contract method 0x272cc722.
//
// Solidity: function negRiskExchange() view returns(address)
func (_SmartAccountFactory *SmartAccountFactoryCallerSession) NegRiskExchange() (common.Address, error) {
	return _SmartAccountFactory.Contract.NegRiskExchange(&_SmartAccountFactory.CallOpts)
}

// OwnerOf is a free data retrieval call binding the contract method 0x14afd79e.
//
// Solidity: function ownerOf(address account) view returns(address owner)
func (_SmartAccountFactory *SmartAccountFactoryCaller) OwnerOf(opts *bind.CallOpts, account common.Address) (common.Address, error) {
	var out []interface{}
	err := _SmartAccountFactory.contract.Call(opts, &out, "ownerOf", account)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// OwnerOf is a free data retrieval call binding the contract method 0x14afd79e.
//
// Solidity: function ownerOf(address account) view returns(address owner)
func (_SmartAccountFactory *SmartAccountFactorySession) OwnerOf(account common.Address) (common.Address, error) {
	return _SmartAccountFactory.Contract.OwnerOf(&_SmartAccountFactory.CallOpts, account)
}

// OwnerOf is a free data retrieval call binding the contract method 0x14afd79e.
//
// Solidity: function ownerOf(address account) view returns(address owner)
func (_SmartAccountFactory *SmartAccountFactoryCallerSession) OwnerOf(account common.Address) (common.Address, error) {
	return _SmartAccountFactory.Contract.OwnerOf(&_SmartAccountFactory.CallOpts, account)
}

// ValidateRelayCall is a free data retrieval call binding the contract method 0x45a998a0.
//
// Solidity: function validateRelayCall(address target, bytes data) view returns()
func (_SmartAccountFactory *SmartAccountFactoryCaller) ValidateRelayCall(opts *bind.CallOpts, target common.Address, data []byte) error {
	var out []interface{}
	err := _SmartAccountFactory.contract.Call(opts, &out, "validateRelayCall", target, data)

	if err != nil {
		return err
	}

	return err

}

// ValidateRelayCall is a free data retrieval call binding the contract method 0x45a998a0.
//
// Solidity: function validateRelayCall(address target, bytes data) view returns()
func (_SmartAccountFactory *SmartAccountFactorySession) ValidateRelayCall(target common.Address, data []byte) error {
	return _SmartAccountFactory.Contract.ValidateRelayCall(&_SmartAccountFactory.CallOpts, target, data)
}

// ValidateRelayCall is a free data retrieval call binding the contract method 0x45a998a0.
//
// Solidity: function validateRelayCall(address target, bytes data) view returns()
func (_SmartAccountFactory *SmartAccountFactoryCallerSession) ValidateRelayCall(target common.Address, data []byte) error {
	return _SmartAccountFactory.Contract.ValidateRelayCall(&_SmartAccountFactory.CallOpts, target, data)
}

// ConfigureExchanges is a paid mutator transaction binding the contract method 0x190fd4d0.
//
// Solidity: function configureExchanges(address binary, address negRisk) returns()
func (_SmartAccountFactory *SmartAccountFactoryTransactor) ConfigureExchanges(opts *bind.TransactOpts, binary common.Address, negRisk common.Address) (*types.Transaction, error) {
	return _SmartAccountFactory.contract.Transact(opts, "configureExchanges", binary, negRisk)
}

// ConfigureExchanges is a paid mutator transaction binding the contract method 0x190fd4d0.
//
// Solidity: function configureExchanges(address binary, address negRisk) returns()
func (_SmartAccountFactory *SmartAccountFactorySession) ConfigureExchanges(binary common.Address, negRisk common.Address) (*types.Transaction, error) {
	return _SmartAccountFactory.Contract.ConfigureExchanges(&_SmartAccountFactory.TransactOpts, binary, negRisk)
}

// ConfigureExchanges is a paid mutator transaction binding the contract method 0x190fd4d0.
//
// Solidity: function configureExchanges(address binary, address negRisk) returns()
func (_SmartAccountFactory *SmartAccountFactoryTransactorSession) ConfigureExchanges(binary common.Address, negRisk common.Address) (*types.Transaction, error) {
	return _SmartAccountFactory.Contract.ConfigureExchanges(&_SmartAccountFactory.TransactOpts, binary, negRisk)
}

// CreateAccount is a paid mutator transaction binding the contract method 0x9859387b.
//
// Solidity: function createAccount(address owner) returns(address account)
func (_SmartAccountFactory *SmartAccountFactoryTransactor) CreateAccount(opts *bind.TransactOpts, owner common.Address) (*types.Transaction, error) {
	return _SmartAccountFactory.contract.Transact(opts, "createAccount", owner)
}

// CreateAccount is a paid mutator transaction binding the contract method 0x9859387b.
//
// Solidity: function createAccount(address owner) returns(address account)
func (_SmartAccountFactory *SmartAccountFactorySession) CreateAccount(owner common.Address) (*types.Transaction, error) {
	return _SmartAccountFactory.Contract.CreateAccount(&_SmartAccountFactory.TransactOpts, owner)
}

// CreateAccount is a paid mutator transaction binding the contract method 0x9859387b.
//
// Solidity: function createAccount(address owner) returns(address account)
func (_SmartAccountFactory *SmartAccountFactoryTransactorSession) CreateAccount(owner common.Address) (*types.Transaction, error) {
	return _SmartAccountFactory.Contract.CreateAccount(&_SmartAccountFactory.TransactOpts, owner)
}

// SmartAccountFactoryAccountDeployedIterator is returned from FilterAccountDeployed and is used to iterate over the raw logs and unpacked data for AccountDeployed events raised by the SmartAccountFactory contract.
type SmartAccountFactoryAccountDeployedIterator struct {
	Event *SmartAccountFactoryAccountDeployed // Event containing the contract specifics and raw log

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
func (it *SmartAccountFactoryAccountDeployedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SmartAccountFactoryAccountDeployed)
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
		it.Event = new(SmartAccountFactoryAccountDeployed)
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
func (it *SmartAccountFactoryAccountDeployedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SmartAccountFactoryAccountDeployedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SmartAccountFactoryAccountDeployed represents a AccountDeployed event raised by the SmartAccountFactory contract.
type SmartAccountFactoryAccountDeployed struct {
	Owner   common.Address
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterAccountDeployed is a free log retrieval operation binding the contract event 0x2682a218602b9036c9869f006c5405ee4a1a65267653eb7e286123e5e1afde4c.
//
// Solidity: event AccountDeployed(address indexed owner, address indexed account)
func (_SmartAccountFactory *SmartAccountFactoryFilterer) FilterAccountDeployed(opts *bind.FilterOpts, owner []common.Address, account []common.Address) (*SmartAccountFactoryAccountDeployedIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}

	logs, sub, err := _SmartAccountFactory.contract.FilterLogs(opts, "AccountDeployed", ownerRule, accountRule)
	if err != nil {
		return nil, err
	}
	return &SmartAccountFactoryAccountDeployedIterator{contract: _SmartAccountFactory.contract, event: "AccountDeployed", logs: logs, sub: sub}, nil
}

// WatchAccountDeployed is a free log subscription operation binding the contract event 0x2682a218602b9036c9869f006c5405ee4a1a65267653eb7e286123e5e1afde4c.
//
// Solidity: event AccountDeployed(address indexed owner, address indexed account)
func (_SmartAccountFactory *SmartAccountFactoryFilterer) WatchAccountDeployed(opts *bind.WatchOpts, sink chan<- *SmartAccountFactoryAccountDeployed, owner []common.Address, account []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}

	logs, sub, err := _SmartAccountFactory.contract.WatchLogs(opts, "AccountDeployed", ownerRule, accountRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SmartAccountFactoryAccountDeployed)
				if err := _SmartAccountFactory.contract.UnpackLog(event, "AccountDeployed", log); err != nil {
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

// ParseAccountDeployed is a log parse operation binding the contract event 0x2682a218602b9036c9869f006c5405ee4a1a65267653eb7e286123e5e1afde4c.
//
// Solidity: event AccountDeployed(address indexed owner, address indexed account)
func (_SmartAccountFactory *SmartAccountFactoryFilterer) ParseAccountDeployed(log types.Log) (*SmartAccountFactoryAccountDeployed, error) {
	event := new(SmartAccountFactoryAccountDeployed)
	if err := _SmartAccountFactory.contract.UnpackLog(event, "AccountDeployed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SmartAccountFactoryExchangesConfiguredIterator is returned from FilterExchangesConfigured and is used to iterate over the raw logs and unpacked data for ExchangesConfigured events raised by the SmartAccountFactory contract.
type SmartAccountFactoryExchangesConfiguredIterator struct {
	Event *SmartAccountFactoryExchangesConfigured // Event containing the contract specifics and raw log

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
func (it *SmartAccountFactoryExchangesConfiguredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SmartAccountFactoryExchangesConfigured)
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
		it.Event = new(SmartAccountFactoryExchangesConfigured)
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
func (it *SmartAccountFactoryExchangesConfiguredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SmartAccountFactoryExchangesConfiguredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SmartAccountFactoryExchangesConfigured represents a ExchangesConfigured event raised by the SmartAccountFactory contract.
type SmartAccountFactoryExchangesConfigured struct {
	BinaryExchange  common.Address
	NegRiskExchange common.Address
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterExchangesConfigured is a free log retrieval operation binding the contract event 0xfbfae8fa029a1efa6ce3365f70b29fc35d9e96b06808b394710773f64a5a1716.
//
// Solidity: event ExchangesConfigured(address indexed binaryExchange, address indexed negRiskExchange)
func (_SmartAccountFactory *SmartAccountFactoryFilterer) FilterExchangesConfigured(opts *bind.FilterOpts, binaryExchange []common.Address, negRiskExchange []common.Address) (*SmartAccountFactoryExchangesConfiguredIterator, error) {

	var binaryExchangeRule []interface{}
	for _, binaryExchangeItem := range binaryExchange {
		binaryExchangeRule = append(binaryExchangeRule, binaryExchangeItem)
	}
	var negRiskExchangeRule []interface{}
	for _, negRiskExchangeItem := range negRiskExchange {
		negRiskExchangeRule = append(negRiskExchangeRule, negRiskExchangeItem)
	}

	logs, sub, err := _SmartAccountFactory.contract.FilterLogs(opts, "ExchangesConfigured", binaryExchangeRule, negRiskExchangeRule)
	if err != nil {
		return nil, err
	}
	return &SmartAccountFactoryExchangesConfiguredIterator{contract: _SmartAccountFactory.contract, event: "ExchangesConfigured", logs: logs, sub: sub}, nil
}

// WatchExchangesConfigured is a free log subscription operation binding the contract event 0xfbfae8fa029a1efa6ce3365f70b29fc35d9e96b06808b394710773f64a5a1716.
//
// Solidity: event ExchangesConfigured(address indexed binaryExchange, address indexed negRiskExchange)
func (_SmartAccountFactory *SmartAccountFactoryFilterer) WatchExchangesConfigured(opts *bind.WatchOpts, sink chan<- *SmartAccountFactoryExchangesConfigured, binaryExchange []common.Address, negRiskExchange []common.Address) (event.Subscription, error) {

	var binaryExchangeRule []interface{}
	for _, binaryExchangeItem := range binaryExchange {
		binaryExchangeRule = append(binaryExchangeRule, binaryExchangeItem)
	}
	var negRiskExchangeRule []interface{}
	for _, negRiskExchangeItem := range negRiskExchange {
		negRiskExchangeRule = append(negRiskExchangeRule, negRiskExchangeItem)
	}

	logs, sub, err := _SmartAccountFactory.contract.WatchLogs(opts, "ExchangesConfigured", binaryExchangeRule, negRiskExchangeRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SmartAccountFactoryExchangesConfigured)
				if err := _SmartAccountFactory.contract.UnpackLog(event, "ExchangesConfigured", log); err != nil {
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

// ParseExchangesConfigured is a log parse operation binding the contract event 0xfbfae8fa029a1efa6ce3365f70b29fc35d9e96b06808b394710773f64a5a1716.
//
// Solidity: event ExchangesConfigured(address indexed binaryExchange, address indexed negRiskExchange)
func (_SmartAccountFactory *SmartAccountFactoryFilterer) ParseExchangesConfigured(log types.Log) (*SmartAccountFactoryExchangesConfigured, error) {
	event := new(SmartAccountFactoryExchangesConfigured)
	if err := _SmartAccountFactory.contract.UnpackLog(event, "ExchangesConfigured", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
