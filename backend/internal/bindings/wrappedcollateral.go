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

// WrappedCollateralMetaData contains all meta data concerning the WrappedCollateral contract.
var WrappedCollateralMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[{\"name\":\"_underlying\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_decimals\",\"type\":\"uint8\",\"internalType\":\"uint8\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"DOMAIN_SEPARATOR\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"allowance\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"approve\",\"inputs\":[{\"name\":\"spender\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"balanceOf\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"burn\",\"inputs\":[{\"name\":\"_amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"decimals\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint8\",\"internalType\":\"uint8\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"mint\",\"inputs\":[{\"name\":\"_amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"name\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"string\",\"internalType\":\"string\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"nonces\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"owner\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"permit\",\"inputs\":[{\"name\":\"owner\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"spender\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"value\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"deadline\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"v\",\"type\":\"uint8\",\"internalType\":\"uint8\"},{\"name\":\"r\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"s\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"release\",\"inputs\":[{\"name\":\"_to\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"symbol\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"string\",\"internalType\":\"string\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"totalSupply\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"transfer\",\"inputs\":[{\"name\":\"to\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"transferFrom\",\"inputs\":[{\"name\":\"from\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"to\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"underlying\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"unwrap\",\"inputs\":[{\"name\":\"_to\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"wrap\",\"inputs\":[{\"name\":\"_to\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"event\",\"name\":\"Approval\",\"inputs\":[{\"name\":\"owner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"spender\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Transfer\",\"inputs\":[{\"name\":\"from\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"to\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"OnlyOwner\",\"inputs\":[]}]",
}

// WrappedCollateralABI is the input ABI used to generate the binding from.
// Deprecated: Use WrappedCollateralMetaData.ABI instead.
var WrappedCollateralABI = WrappedCollateralMetaData.ABI

// WrappedCollateral is an auto generated Go binding around an Ethereum contract.
type WrappedCollateral struct {
	WrappedCollateralCaller     // Read-only binding to the contract
	WrappedCollateralTransactor // Write-only binding to the contract
	WrappedCollateralFilterer   // Log filterer for contract events
}

// WrappedCollateralCaller is an auto generated read-only Go binding around an Ethereum contract.
type WrappedCollateralCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// WrappedCollateralTransactor is an auto generated write-only Go binding around an Ethereum contract.
type WrappedCollateralTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// WrappedCollateralFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type WrappedCollateralFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// WrappedCollateralSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type WrappedCollateralSession struct {
	Contract     *WrappedCollateral // Generic contract binding to set the session for
	CallOpts     bind.CallOpts      // Call options to use throughout this session
	TransactOpts bind.TransactOpts  // Transaction auth options to use throughout this session
}

// WrappedCollateralCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type WrappedCollateralCallerSession struct {
	Contract *WrappedCollateralCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts            // Call options to use throughout this session
}

// WrappedCollateralTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type WrappedCollateralTransactorSession struct {
	Contract     *WrappedCollateralTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts            // Transaction auth options to use throughout this session
}

// WrappedCollateralRaw is an auto generated low-level Go binding around an Ethereum contract.
type WrappedCollateralRaw struct {
	Contract *WrappedCollateral // Generic contract binding to access the raw methods on
}

// WrappedCollateralCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type WrappedCollateralCallerRaw struct {
	Contract *WrappedCollateralCaller // Generic read-only contract binding to access the raw methods on
}

// WrappedCollateralTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type WrappedCollateralTransactorRaw struct {
	Contract *WrappedCollateralTransactor // Generic write-only contract binding to access the raw methods on
}

// NewWrappedCollateral creates a new instance of WrappedCollateral, bound to a specific deployed contract.
func NewWrappedCollateral(address common.Address, backend bind.ContractBackend) (*WrappedCollateral, error) {
	contract, err := bindWrappedCollateral(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &WrappedCollateral{WrappedCollateralCaller: WrappedCollateralCaller{contract: contract}, WrappedCollateralTransactor: WrappedCollateralTransactor{contract: contract}, WrappedCollateralFilterer: WrappedCollateralFilterer{contract: contract}}, nil
}

// NewWrappedCollateralCaller creates a new read-only instance of WrappedCollateral, bound to a specific deployed contract.
func NewWrappedCollateralCaller(address common.Address, caller bind.ContractCaller) (*WrappedCollateralCaller, error) {
	contract, err := bindWrappedCollateral(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &WrappedCollateralCaller{contract: contract}, nil
}

// NewWrappedCollateralTransactor creates a new write-only instance of WrappedCollateral, bound to a specific deployed contract.
func NewWrappedCollateralTransactor(address common.Address, transactor bind.ContractTransactor) (*WrappedCollateralTransactor, error) {
	contract, err := bindWrappedCollateral(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &WrappedCollateralTransactor{contract: contract}, nil
}

// NewWrappedCollateralFilterer creates a new log filterer instance of WrappedCollateral, bound to a specific deployed contract.
func NewWrappedCollateralFilterer(address common.Address, filterer bind.ContractFilterer) (*WrappedCollateralFilterer, error) {
	contract, err := bindWrappedCollateral(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &WrappedCollateralFilterer{contract: contract}, nil
}

// bindWrappedCollateral binds a generic wrapper to an already deployed contract.
func bindWrappedCollateral(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := WrappedCollateralMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_WrappedCollateral *WrappedCollateralRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _WrappedCollateral.Contract.WrappedCollateralCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_WrappedCollateral *WrappedCollateralRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _WrappedCollateral.Contract.WrappedCollateralTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_WrappedCollateral *WrappedCollateralRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _WrappedCollateral.Contract.WrappedCollateralTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_WrappedCollateral *WrappedCollateralCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _WrappedCollateral.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_WrappedCollateral *WrappedCollateralTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _WrappedCollateral.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_WrappedCollateral *WrappedCollateralTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _WrappedCollateral.Contract.contract.Transact(opts, method, params...)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_WrappedCollateral *WrappedCollateralCaller) DOMAINSEPARATOR(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _WrappedCollateral.contract.Call(opts, &out, "DOMAIN_SEPARATOR")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_WrappedCollateral *WrappedCollateralSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _WrappedCollateral.Contract.DOMAINSEPARATOR(&_WrappedCollateral.CallOpts)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_WrappedCollateral *WrappedCollateralCallerSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _WrappedCollateral.Contract.DOMAINSEPARATOR(&_WrappedCollateral.CallOpts)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address , address ) view returns(uint256)
func (_WrappedCollateral *WrappedCollateralCaller) Allowance(opts *bind.CallOpts, arg0 common.Address, arg1 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _WrappedCollateral.contract.Call(opts, &out, "allowance", arg0, arg1)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address , address ) view returns(uint256)
func (_WrappedCollateral *WrappedCollateralSession) Allowance(arg0 common.Address, arg1 common.Address) (*big.Int, error) {
	return _WrappedCollateral.Contract.Allowance(&_WrappedCollateral.CallOpts, arg0, arg1)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address , address ) view returns(uint256)
func (_WrappedCollateral *WrappedCollateralCallerSession) Allowance(arg0 common.Address, arg1 common.Address) (*big.Int, error) {
	return _WrappedCollateral.Contract.Allowance(&_WrappedCollateral.CallOpts, arg0, arg1)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address ) view returns(uint256)
func (_WrappedCollateral *WrappedCollateralCaller) BalanceOf(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _WrappedCollateral.contract.Call(opts, &out, "balanceOf", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address ) view returns(uint256)
func (_WrappedCollateral *WrappedCollateralSession) BalanceOf(arg0 common.Address) (*big.Int, error) {
	return _WrappedCollateral.Contract.BalanceOf(&_WrappedCollateral.CallOpts, arg0)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address ) view returns(uint256)
func (_WrappedCollateral *WrappedCollateralCallerSession) BalanceOf(arg0 common.Address) (*big.Int, error) {
	return _WrappedCollateral.Contract.BalanceOf(&_WrappedCollateral.CallOpts, arg0)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_WrappedCollateral *WrappedCollateralCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _WrappedCollateral.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_WrappedCollateral *WrappedCollateralSession) Decimals() (uint8, error) {
	return _WrappedCollateral.Contract.Decimals(&_WrappedCollateral.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_WrappedCollateral *WrappedCollateralCallerSession) Decimals() (uint8, error) {
	return _WrappedCollateral.Contract.Decimals(&_WrappedCollateral.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_WrappedCollateral *WrappedCollateralCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _WrappedCollateral.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_WrappedCollateral *WrappedCollateralSession) Name() (string, error) {
	return _WrappedCollateral.Contract.Name(&_WrappedCollateral.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_WrappedCollateral *WrappedCollateralCallerSession) Name() (string, error) {
	return _WrappedCollateral.Contract.Name(&_WrappedCollateral.CallOpts)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address ) view returns(uint256)
func (_WrappedCollateral *WrappedCollateralCaller) Nonces(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _WrappedCollateral.contract.Call(opts, &out, "nonces", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address ) view returns(uint256)
func (_WrappedCollateral *WrappedCollateralSession) Nonces(arg0 common.Address) (*big.Int, error) {
	return _WrappedCollateral.Contract.Nonces(&_WrappedCollateral.CallOpts, arg0)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address ) view returns(uint256)
func (_WrappedCollateral *WrappedCollateralCallerSession) Nonces(arg0 common.Address) (*big.Int, error) {
	return _WrappedCollateral.Contract.Nonces(&_WrappedCollateral.CallOpts, arg0)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_WrappedCollateral *WrappedCollateralCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _WrappedCollateral.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_WrappedCollateral *WrappedCollateralSession) Owner() (common.Address, error) {
	return _WrappedCollateral.Contract.Owner(&_WrappedCollateral.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_WrappedCollateral *WrappedCollateralCallerSession) Owner() (common.Address, error) {
	return _WrappedCollateral.Contract.Owner(&_WrappedCollateral.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_WrappedCollateral *WrappedCollateralCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _WrappedCollateral.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_WrappedCollateral *WrappedCollateralSession) Symbol() (string, error) {
	return _WrappedCollateral.Contract.Symbol(&_WrappedCollateral.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_WrappedCollateral *WrappedCollateralCallerSession) Symbol() (string, error) {
	return _WrappedCollateral.Contract.Symbol(&_WrappedCollateral.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_WrappedCollateral *WrappedCollateralCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _WrappedCollateral.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_WrappedCollateral *WrappedCollateralSession) TotalSupply() (*big.Int, error) {
	return _WrappedCollateral.Contract.TotalSupply(&_WrappedCollateral.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_WrappedCollateral *WrappedCollateralCallerSession) TotalSupply() (*big.Int, error) {
	return _WrappedCollateral.Contract.TotalSupply(&_WrappedCollateral.CallOpts)
}

// Underlying is a free data retrieval call binding the contract method 0x6f307dc3.
//
// Solidity: function underlying() view returns(address)
func (_WrappedCollateral *WrappedCollateralCaller) Underlying(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _WrappedCollateral.contract.Call(opts, &out, "underlying")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Underlying is a free data retrieval call binding the contract method 0x6f307dc3.
//
// Solidity: function underlying() view returns(address)
func (_WrappedCollateral *WrappedCollateralSession) Underlying() (common.Address, error) {
	return _WrappedCollateral.Contract.Underlying(&_WrappedCollateral.CallOpts)
}

// Underlying is a free data retrieval call binding the contract method 0x6f307dc3.
//
// Solidity: function underlying() view returns(address)
func (_WrappedCollateral *WrappedCollateralCallerSession) Underlying() (common.Address, error) {
	return _WrappedCollateral.Contract.Underlying(&_WrappedCollateral.CallOpts)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_WrappedCollateral *WrappedCollateralTransactor) Approve(opts *bind.TransactOpts, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _WrappedCollateral.contract.Transact(opts, "approve", spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_WrappedCollateral *WrappedCollateralSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _WrappedCollateral.Contract.Approve(&_WrappedCollateral.TransactOpts, spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_WrappedCollateral *WrappedCollateralTransactorSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _WrappedCollateral.Contract.Approve(&_WrappedCollateral.TransactOpts, spender, amount)
}

// Burn is a paid mutator transaction binding the contract method 0x42966c68.
//
// Solidity: function burn(uint256 _amount) returns()
func (_WrappedCollateral *WrappedCollateralTransactor) Burn(opts *bind.TransactOpts, _amount *big.Int) (*types.Transaction, error) {
	return _WrappedCollateral.contract.Transact(opts, "burn", _amount)
}

// Burn is a paid mutator transaction binding the contract method 0x42966c68.
//
// Solidity: function burn(uint256 _amount) returns()
func (_WrappedCollateral *WrappedCollateralSession) Burn(_amount *big.Int) (*types.Transaction, error) {
	return _WrappedCollateral.Contract.Burn(&_WrappedCollateral.TransactOpts, _amount)
}

// Burn is a paid mutator transaction binding the contract method 0x42966c68.
//
// Solidity: function burn(uint256 _amount) returns()
func (_WrappedCollateral *WrappedCollateralTransactorSession) Burn(_amount *big.Int) (*types.Transaction, error) {
	return _WrappedCollateral.Contract.Burn(&_WrappedCollateral.TransactOpts, _amount)
}

// Mint is a paid mutator transaction binding the contract method 0xa0712d68.
//
// Solidity: function mint(uint256 _amount) returns()
func (_WrappedCollateral *WrappedCollateralTransactor) Mint(opts *bind.TransactOpts, _amount *big.Int) (*types.Transaction, error) {
	return _WrappedCollateral.contract.Transact(opts, "mint", _amount)
}

// Mint is a paid mutator transaction binding the contract method 0xa0712d68.
//
// Solidity: function mint(uint256 _amount) returns()
func (_WrappedCollateral *WrappedCollateralSession) Mint(_amount *big.Int) (*types.Transaction, error) {
	return _WrappedCollateral.Contract.Mint(&_WrappedCollateral.TransactOpts, _amount)
}

// Mint is a paid mutator transaction binding the contract method 0xa0712d68.
//
// Solidity: function mint(uint256 _amount) returns()
func (_WrappedCollateral *WrappedCollateralTransactorSession) Mint(_amount *big.Int) (*types.Transaction, error) {
	return _WrappedCollateral.Contract.Mint(&_WrappedCollateral.TransactOpts, _amount)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_WrappedCollateral *WrappedCollateralTransactor) Permit(opts *bind.TransactOpts, owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _WrappedCollateral.contract.Transact(opts, "permit", owner, spender, value, deadline, v, r, s)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_WrappedCollateral *WrappedCollateralSession) Permit(owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _WrappedCollateral.Contract.Permit(&_WrappedCollateral.TransactOpts, owner, spender, value, deadline, v, r, s)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_WrappedCollateral *WrappedCollateralTransactorSession) Permit(owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _WrappedCollateral.Contract.Permit(&_WrappedCollateral.TransactOpts, owner, spender, value, deadline, v, r, s)
}

// Release is a paid mutator transaction binding the contract method 0x0357371d.
//
// Solidity: function release(address _to, uint256 _amount) returns()
func (_WrappedCollateral *WrappedCollateralTransactor) Release(opts *bind.TransactOpts, _to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _WrappedCollateral.contract.Transact(opts, "release", _to, _amount)
}

// Release is a paid mutator transaction binding the contract method 0x0357371d.
//
// Solidity: function release(address _to, uint256 _amount) returns()
func (_WrappedCollateral *WrappedCollateralSession) Release(_to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _WrappedCollateral.Contract.Release(&_WrappedCollateral.TransactOpts, _to, _amount)
}

// Release is a paid mutator transaction binding the contract method 0x0357371d.
//
// Solidity: function release(address _to, uint256 _amount) returns()
func (_WrappedCollateral *WrappedCollateralTransactorSession) Release(_to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _WrappedCollateral.Contract.Release(&_WrappedCollateral.TransactOpts, _to, _amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_WrappedCollateral *WrappedCollateralTransactor) Transfer(opts *bind.TransactOpts, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _WrappedCollateral.contract.Transact(opts, "transfer", to, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_WrappedCollateral *WrappedCollateralSession) Transfer(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _WrappedCollateral.Contract.Transfer(&_WrappedCollateral.TransactOpts, to, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_WrappedCollateral *WrappedCollateralTransactorSession) Transfer(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _WrappedCollateral.Contract.Transfer(&_WrappedCollateral.TransactOpts, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_WrappedCollateral *WrappedCollateralTransactor) TransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _WrappedCollateral.contract.Transact(opts, "transferFrom", from, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_WrappedCollateral *WrappedCollateralSession) TransferFrom(from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _WrappedCollateral.Contract.TransferFrom(&_WrappedCollateral.TransactOpts, from, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_WrappedCollateral *WrappedCollateralTransactorSession) TransferFrom(from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _WrappedCollateral.Contract.TransferFrom(&_WrappedCollateral.TransactOpts, from, to, amount)
}

// Unwrap is a paid mutator transaction binding the contract method 0x39f47693.
//
// Solidity: function unwrap(address _to, uint256 _amount) returns()
func (_WrappedCollateral *WrappedCollateralTransactor) Unwrap(opts *bind.TransactOpts, _to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _WrappedCollateral.contract.Transact(opts, "unwrap", _to, _amount)
}

// Unwrap is a paid mutator transaction binding the contract method 0x39f47693.
//
// Solidity: function unwrap(address _to, uint256 _amount) returns()
func (_WrappedCollateral *WrappedCollateralSession) Unwrap(_to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _WrappedCollateral.Contract.Unwrap(&_WrappedCollateral.TransactOpts, _to, _amount)
}

// Unwrap is a paid mutator transaction binding the contract method 0x39f47693.
//
// Solidity: function unwrap(address _to, uint256 _amount) returns()
func (_WrappedCollateral *WrappedCollateralTransactorSession) Unwrap(_to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _WrappedCollateral.Contract.Unwrap(&_WrappedCollateral.TransactOpts, _to, _amount)
}

// Wrap is a paid mutator transaction binding the contract method 0xbf376c7a.
//
// Solidity: function wrap(address _to, uint256 _amount) returns()
func (_WrappedCollateral *WrappedCollateralTransactor) Wrap(opts *bind.TransactOpts, _to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _WrappedCollateral.contract.Transact(opts, "wrap", _to, _amount)
}

// Wrap is a paid mutator transaction binding the contract method 0xbf376c7a.
//
// Solidity: function wrap(address _to, uint256 _amount) returns()
func (_WrappedCollateral *WrappedCollateralSession) Wrap(_to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _WrappedCollateral.Contract.Wrap(&_WrappedCollateral.TransactOpts, _to, _amount)
}

// Wrap is a paid mutator transaction binding the contract method 0xbf376c7a.
//
// Solidity: function wrap(address _to, uint256 _amount) returns()
func (_WrappedCollateral *WrappedCollateralTransactorSession) Wrap(_to common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _WrappedCollateral.Contract.Wrap(&_WrappedCollateral.TransactOpts, _to, _amount)
}

// WrappedCollateralApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the WrappedCollateral contract.
type WrappedCollateralApprovalIterator struct {
	Event *WrappedCollateralApproval // Event containing the contract specifics and raw log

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
func (it *WrappedCollateralApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WrappedCollateralApproval)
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
		it.Event = new(WrappedCollateralApproval)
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
func (it *WrappedCollateralApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WrappedCollateralApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WrappedCollateralApproval represents a Approval event raised by the WrappedCollateral contract.
type WrappedCollateralApproval struct {
	Owner   common.Address
	Spender common.Address
	Amount  *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 amount)
func (_WrappedCollateral *WrappedCollateralFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*WrappedCollateralApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _WrappedCollateral.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &WrappedCollateralApprovalIterator{contract: _WrappedCollateral.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 amount)
func (_WrappedCollateral *WrappedCollateralFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *WrappedCollateralApproval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _WrappedCollateral.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WrappedCollateralApproval)
				if err := _WrappedCollateral.contract.UnpackLog(event, "Approval", log); err != nil {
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

// ParseApproval is a log parse operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 amount)
func (_WrappedCollateral *WrappedCollateralFilterer) ParseApproval(log types.Log) (*WrappedCollateralApproval, error) {
	event := new(WrappedCollateralApproval)
	if err := _WrappedCollateral.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// WrappedCollateralTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the WrappedCollateral contract.
type WrappedCollateralTransferIterator struct {
	Event *WrappedCollateralTransfer // Event containing the contract specifics and raw log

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
func (it *WrappedCollateralTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(WrappedCollateralTransfer)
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
		it.Event = new(WrappedCollateralTransfer)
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
func (it *WrappedCollateralTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *WrappedCollateralTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// WrappedCollateralTransfer represents a Transfer event raised by the WrappedCollateral contract.
type WrappedCollateralTransfer struct {
	From   common.Address
	To     common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 amount)
func (_WrappedCollateral *WrappedCollateralFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*WrappedCollateralTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _WrappedCollateral.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &WrappedCollateralTransferIterator{contract: _WrappedCollateral.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 amount)
func (_WrappedCollateral *WrappedCollateralFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *WrappedCollateralTransfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _WrappedCollateral.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(WrappedCollateralTransfer)
				if err := _WrappedCollateral.contract.UnpackLog(event, "Transfer", log); err != nil {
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

// ParseTransfer is a log parse operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 amount)
func (_WrappedCollateral *WrappedCollateralFilterer) ParseTransfer(log types.Log) (*WrappedCollateralTransfer, error) {
	event := new(WrappedCollateralTransfer)
	if err := _WrappedCollateral.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
