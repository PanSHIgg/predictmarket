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

// VotingTokenMetaData contains all meta data concerning the VotingToken contract.
var VotingTokenMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"addBurner\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"addMember\",\"inputs\":[{\"name\":\"roleId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"newMember\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"addMinter\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"allowance\",\"inputs\":[{\"name\":\"owner\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"spender\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"approve\",\"inputs\":[{\"name\":\"spender\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"balanceOf\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"balanceOfAt\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"snapshotId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"burn\",\"inputs\":[{\"name\":\"value\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"burnFrom\",\"inputs\":[{\"name\":\"recipient\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"value\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"decimals\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint8\",\"internalType\":\"uint8\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"decreaseAllowance\",\"inputs\":[{\"name\":\"spender\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"subtractedValue\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"getMember\",\"inputs\":[{\"name\":\"roleId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"holdsRole\",\"inputs\":[{\"name\":\"roleId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"memberToCheck\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"increaseAllowance\",\"inputs\":[{\"name\":\"spender\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"addedValue\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"mint\",\"inputs\":[{\"name\":\"recipient\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"value\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"name\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"string\",\"internalType\":\"string\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"removeMember\",\"inputs\":[{\"name\":\"roleId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"memberToRemove\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"renounceMembership\",\"inputs\":[{\"name\":\"roleId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"resetMember\",\"inputs\":[{\"name\":\"roleId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"newMember\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"resetOwner\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"snapshot\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"symbol\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"string\",\"internalType\":\"string\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"totalSupply\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"totalSupplyAt\",\"inputs\":[{\"name\":\"snapshotId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"transfer\",\"inputs\":[{\"name\":\"to\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"transferFrom\",\"inputs\":[{\"name\":\"from\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"to\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"event\",\"name\":\"AddedSharedMember\",\"inputs\":[{\"name\":\"roleId\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"newMember\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"manager\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Approval\",\"inputs\":[{\"name\":\"owner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"spender\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"value\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RemovedSharedMember\",\"inputs\":[{\"name\":\"roleId\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"oldMember\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"manager\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"ResetExclusiveMember\",\"inputs\":[{\"name\":\"roleId\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"newMember\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"manager\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Snapshot\",\"inputs\":[{\"name\":\"id\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Transfer\",\"inputs\":[{\"name\":\"from\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"to\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"value\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false}]",
}

// VotingTokenABI is the input ABI used to generate the binding from.
// Deprecated: Use VotingTokenMetaData.ABI instead.
var VotingTokenABI = VotingTokenMetaData.ABI

// VotingToken is an auto generated Go binding around an Ethereum contract.
type VotingToken struct {
	VotingTokenCaller     // Read-only binding to the contract
	VotingTokenTransactor // Write-only binding to the contract
	VotingTokenFilterer   // Log filterer for contract events
}

// VotingTokenCaller is an auto generated read-only Go binding around an Ethereum contract.
type VotingTokenCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VotingTokenTransactor is an auto generated write-only Go binding around an Ethereum contract.
type VotingTokenTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VotingTokenFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type VotingTokenFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VotingTokenSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type VotingTokenSession struct {
	Contract     *VotingToken      // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// VotingTokenCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type VotingTokenCallerSession struct {
	Contract *VotingTokenCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts      // Call options to use throughout this session
}

// VotingTokenTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type VotingTokenTransactorSession struct {
	Contract     *VotingTokenTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts      // Transaction auth options to use throughout this session
}

// VotingTokenRaw is an auto generated low-level Go binding around an Ethereum contract.
type VotingTokenRaw struct {
	Contract *VotingToken // Generic contract binding to access the raw methods on
}

// VotingTokenCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type VotingTokenCallerRaw struct {
	Contract *VotingTokenCaller // Generic read-only contract binding to access the raw methods on
}

// VotingTokenTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type VotingTokenTransactorRaw struct {
	Contract *VotingTokenTransactor // Generic write-only contract binding to access the raw methods on
}

// NewVotingToken creates a new instance of VotingToken, bound to a specific deployed contract.
func NewVotingToken(address common.Address, backend bind.ContractBackend) (*VotingToken, error) {
	contract, err := bindVotingToken(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &VotingToken{VotingTokenCaller: VotingTokenCaller{contract: contract}, VotingTokenTransactor: VotingTokenTransactor{contract: contract}, VotingTokenFilterer: VotingTokenFilterer{contract: contract}}, nil
}

// NewVotingTokenCaller creates a new read-only instance of VotingToken, bound to a specific deployed contract.
func NewVotingTokenCaller(address common.Address, caller bind.ContractCaller) (*VotingTokenCaller, error) {
	contract, err := bindVotingToken(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &VotingTokenCaller{contract: contract}, nil
}

// NewVotingTokenTransactor creates a new write-only instance of VotingToken, bound to a specific deployed contract.
func NewVotingTokenTransactor(address common.Address, transactor bind.ContractTransactor) (*VotingTokenTransactor, error) {
	contract, err := bindVotingToken(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &VotingTokenTransactor{contract: contract}, nil
}

// NewVotingTokenFilterer creates a new log filterer instance of VotingToken, bound to a specific deployed contract.
func NewVotingTokenFilterer(address common.Address, filterer bind.ContractFilterer) (*VotingTokenFilterer, error) {
	contract, err := bindVotingToken(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &VotingTokenFilterer{contract: contract}, nil
}

// bindVotingToken binds a generic wrapper to an already deployed contract.
func bindVotingToken(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := VotingTokenMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_VotingToken *VotingTokenRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _VotingToken.Contract.VotingTokenCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_VotingToken *VotingTokenRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VotingToken.Contract.VotingTokenTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_VotingToken *VotingTokenRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _VotingToken.Contract.VotingTokenTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_VotingToken *VotingTokenCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _VotingToken.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_VotingToken *VotingTokenTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VotingToken.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_VotingToken *VotingTokenTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _VotingToken.Contract.contract.Transact(opts, method, params...)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_VotingToken *VotingTokenCaller) Allowance(opts *bind.CallOpts, owner common.Address, spender common.Address) (*big.Int, error) {
	var out []interface{}
	err := _VotingToken.contract.Call(opts, &out, "allowance", owner, spender)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_VotingToken *VotingTokenSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _VotingToken.Contract.Allowance(&_VotingToken.CallOpts, owner, spender)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_VotingToken *VotingTokenCallerSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _VotingToken.Contract.Allowance(&_VotingToken.CallOpts, owner, spender)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_VotingToken *VotingTokenCaller) BalanceOf(opts *bind.CallOpts, account common.Address) (*big.Int, error) {
	var out []interface{}
	err := _VotingToken.contract.Call(opts, &out, "balanceOf", account)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_VotingToken *VotingTokenSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _VotingToken.Contract.BalanceOf(&_VotingToken.CallOpts, account)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_VotingToken *VotingTokenCallerSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _VotingToken.Contract.BalanceOf(&_VotingToken.CallOpts, account)
}

// BalanceOfAt is a free data retrieval call binding the contract method 0x4ee2cd7e.
//
// Solidity: function balanceOfAt(address account, uint256 snapshotId) view returns(uint256)
func (_VotingToken *VotingTokenCaller) BalanceOfAt(opts *bind.CallOpts, account common.Address, snapshotId *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _VotingToken.contract.Call(opts, &out, "balanceOfAt", account, snapshotId)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOfAt is a free data retrieval call binding the contract method 0x4ee2cd7e.
//
// Solidity: function balanceOfAt(address account, uint256 snapshotId) view returns(uint256)
func (_VotingToken *VotingTokenSession) BalanceOfAt(account common.Address, snapshotId *big.Int) (*big.Int, error) {
	return _VotingToken.Contract.BalanceOfAt(&_VotingToken.CallOpts, account, snapshotId)
}

// BalanceOfAt is a free data retrieval call binding the contract method 0x4ee2cd7e.
//
// Solidity: function balanceOfAt(address account, uint256 snapshotId) view returns(uint256)
func (_VotingToken *VotingTokenCallerSession) BalanceOfAt(account common.Address, snapshotId *big.Int) (*big.Int, error) {
	return _VotingToken.Contract.BalanceOfAt(&_VotingToken.CallOpts, account, snapshotId)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_VotingToken *VotingTokenCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _VotingToken.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_VotingToken *VotingTokenSession) Decimals() (uint8, error) {
	return _VotingToken.Contract.Decimals(&_VotingToken.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_VotingToken *VotingTokenCallerSession) Decimals() (uint8, error) {
	return _VotingToken.Contract.Decimals(&_VotingToken.CallOpts)
}

// GetMember is a free data retrieval call binding the contract method 0xab3545e5.
//
// Solidity: function getMember(uint256 roleId) view returns(address)
func (_VotingToken *VotingTokenCaller) GetMember(opts *bind.CallOpts, roleId *big.Int) (common.Address, error) {
	var out []interface{}
	err := _VotingToken.contract.Call(opts, &out, "getMember", roleId)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetMember is a free data retrieval call binding the contract method 0xab3545e5.
//
// Solidity: function getMember(uint256 roleId) view returns(address)
func (_VotingToken *VotingTokenSession) GetMember(roleId *big.Int) (common.Address, error) {
	return _VotingToken.Contract.GetMember(&_VotingToken.CallOpts, roleId)
}

// GetMember is a free data retrieval call binding the contract method 0xab3545e5.
//
// Solidity: function getMember(uint256 roleId) view returns(address)
func (_VotingToken *VotingTokenCallerSession) GetMember(roleId *big.Int) (common.Address, error) {
	return _VotingToken.Contract.GetMember(&_VotingToken.CallOpts, roleId)
}

// HoldsRole is a free data retrieval call binding the contract method 0x7cdc1cb9.
//
// Solidity: function holdsRole(uint256 roleId, address memberToCheck) view returns(bool)
func (_VotingToken *VotingTokenCaller) HoldsRole(opts *bind.CallOpts, roleId *big.Int, memberToCheck common.Address) (bool, error) {
	var out []interface{}
	err := _VotingToken.contract.Call(opts, &out, "holdsRole", roleId, memberToCheck)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HoldsRole is a free data retrieval call binding the contract method 0x7cdc1cb9.
//
// Solidity: function holdsRole(uint256 roleId, address memberToCheck) view returns(bool)
func (_VotingToken *VotingTokenSession) HoldsRole(roleId *big.Int, memberToCheck common.Address) (bool, error) {
	return _VotingToken.Contract.HoldsRole(&_VotingToken.CallOpts, roleId, memberToCheck)
}

// HoldsRole is a free data retrieval call binding the contract method 0x7cdc1cb9.
//
// Solidity: function holdsRole(uint256 roleId, address memberToCheck) view returns(bool)
func (_VotingToken *VotingTokenCallerSession) HoldsRole(roleId *big.Int, memberToCheck common.Address) (bool, error) {
	return _VotingToken.Contract.HoldsRole(&_VotingToken.CallOpts, roleId, memberToCheck)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_VotingToken *VotingTokenCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _VotingToken.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_VotingToken *VotingTokenSession) Name() (string, error) {
	return _VotingToken.Contract.Name(&_VotingToken.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_VotingToken *VotingTokenCallerSession) Name() (string, error) {
	return _VotingToken.Contract.Name(&_VotingToken.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_VotingToken *VotingTokenCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _VotingToken.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_VotingToken *VotingTokenSession) Symbol() (string, error) {
	return _VotingToken.Contract.Symbol(&_VotingToken.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_VotingToken *VotingTokenCallerSession) Symbol() (string, error) {
	return _VotingToken.Contract.Symbol(&_VotingToken.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_VotingToken *VotingTokenCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VotingToken.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_VotingToken *VotingTokenSession) TotalSupply() (*big.Int, error) {
	return _VotingToken.Contract.TotalSupply(&_VotingToken.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_VotingToken *VotingTokenCallerSession) TotalSupply() (*big.Int, error) {
	return _VotingToken.Contract.TotalSupply(&_VotingToken.CallOpts)
}

// TotalSupplyAt is a free data retrieval call binding the contract method 0x981b24d0.
//
// Solidity: function totalSupplyAt(uint256 snapshotId) view returns(uint256)
func (_VotingToken *VotingTokenCaller) TotalSupplyAt(opts *bind.CallOpts, snapshotId *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _VotingToken.contract.Call(opts, &out, "totalSupplyAt", snapshotId)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupplyAt is a free data retrieval call binding the contract method 0x981b24d0.
//
// Solidity: function totalSupplyAt(uint256 snapshotId) view returns(uint256)
func (_VotingToken *VotingTokenSession) TotalSupplyAt(snapshotId *big.Int) (*big.Int, error) {
	return _VotingToken.Contract.TotalSupplyAt(&_VotingToken.CallOpts, snapshotId)
}

// TotalSupplyAt is a free data retrieval call binding the contract method 0x981b24d0.
//
// Solidity: function totalSupplyAt(uint256 snapshotId) view returns(uint256)
func (_VotingToken *VotingTokenCallerSession) TotalSupplyAt(snapshotId *big.Int) (*big.Int, error) {
	return _VotingToken.Contract.TotalSupplyAt(&_VotingToken.CallOpts, snapshotId)
}

// AddBurner is a paid mutator transaction binding the contract method 0xf44637ba.
//
// Solidity: function addBurner(address account) returns()
func (_VotingToken *VotingTokenTransactor) AddBurner(opts *bind.TransactOpts, account common.Address) (*types.Transaction, error) {
	return _VotingToken.contract.Transact(opts, "addBurner", account)
}

// AddBurner is a paid mutator transaction binding the contract method 0xf44637ba.
//
// Solidity: function addBurner(address account) returns()
func (_VotingToken *VotingTokenSession) AddBurner(account common.Address) (*types.Transaction, error) {
	return _VotingToken.Contract.AddBurner(&_VotingToken.TransactOpts, account)
}

// AddBurner is a paid mutator transaction binding the contract method 0xf44637ba.
//
// Solidity: function addBurner(address account) returns()
func (_VotingToken *VotingTokenTransactorSession) AddBurner(account common.Address) (*types.Transaction, error) {
	return _VotingToken.Contract.AddBurner(&_VotingToken.TransactOpts, account)
}

// AddMember is a paid mutator transaction binding the contract method 0x74d0a676.
//
// Solidity: function addMember(uint256 roleId, address newMember) returns()
func (_VotingToken *VotingTokenTransactor) AddMember(opts *bind.TransactOpts, roleId *big.Int, newMember common.Address) (*types.Transaction, error) {
	return _VotingToken.contract.Transact(opts, "addMember", roleId, newMember)
}

// AddMember is a paid mutator transaction binding the contract method 0x74d0a676.
//
// Solidity: function addMember(uint256 roleId, address newMember) returns()
func (_VotingToken *VotingTokenSession) AddMember(roleId *big.Int, newMember common.Address) (*types.Transaction, error) {
	return _VotingToken.Contract.AddMember(&_VotingToken.TransactOpts, roleId, newMember)
}

// AddMember is a paid mutator transaction binding the contract method 0x74d0a676.
//
// Solidity: function addMember(uint256 roleId, address newMember) returns()
func (_VotingToken *VotingTokenTransactorSession) AddMember(roleId *big.Int, newMember common.Address) (*types.Transaction, error) {
	return _VotingToken.Contract.AddMember(&_VotingToken.TransactOpts, roleId, newMember)
}

// AddMinter is a paid mutator transaction binding the contract method 0x983b2d56.
//
// Solidity: function addMinter(address account) returns()
func (_VotingToken *VotingTokenTransactor) AddMinter(opts *bind.TransactOpts, account common.Address) (*types.Transaction, error) {
	return _VotingToken.contract.Transact(opts, "addMinter", account)
}

// AddMinter is a paid mutator transaction binding the contract method 0x983b2d56.
//
// Solidity: function addMinter(address account) returns()
func (_VotingToken *VotingTokenSession) AddMinter(account common.Address) (*types.Transaction, error) {
	return _VotingToken.Contract.AddMinter(&_VotingToken.TransactOpts, account)
}

// AddMinter is a paid mutator transaction binding the contract method 0x983b2d56.
//
// Solidity: function addMinter(address account) returns()
func (_VotingToken *VotingTokenTransactorSession) AddMinter(account common.Address) (*types.Transaction, error) {
	return _VotingToken.Contract.AddMinter(&_VotingToken.TransactOpts, account)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_VotingToken *VotingTokenTransactor) Approve(opts *bind.TransactOpts, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VotingToken.contract.Transact(opts, "approve", spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_VotingToken *VotingTokenSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VotingToken.Contract.Approve(&_VotingToken.TransactOpts, spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_VotingToken *VotingTokenTransactorSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VotingToken.Contract.Approve(&_VotingToken.TransactOpts, spender, amount)
}

// Burn is a paid mutator transaction binding the contract method 0x42966c68.
//
// Solidity: function burn(uint256 value) returns()
func (_VotingToken *VotingTokenTransactor) Burn(opts *bind.TransactOpts, value *big.Int) (*types.Transaction, error) {
	return _VotingToken.contract.Transact(opts, "burn", value)
}

// Burn is a paid mutator transaction binding the contract method 0x42966c68.
//
// Solidity: function burn(uint256 value) returns()
func (_VotingToken *VotingTokenSession) Burn(value *big.Int) (*types.Transaction, error) {
	return _VotingToken.Contract.Burn(&_VotingToken.TransactOpts, value)
}

// Burn is a paid mutator transaction binding the contract method 0x42966c68.
//
// Solidity: function burn(uint256 value) returns()
func (_VotingToken *VotingTokenTransactorSession) Burn(value *big.Int) (*types.Transaction, error) {
	return _VotingToken.Contract.Burn(&_VotingToken.TransactOpts, value)
}

// BurnFrom is a paid mutator transaction binding the contract method 0x79cc6790.
//
// Solidity: function burnFrom(address recipient, uint256 value) returns(bool)
func (_VotingToken *VotingTokenTransactor) BurnFrom(opts *bind.TransactOpts, recipient common.Address, value *big.Int) (*types.Transaction, error) {
	return _VotingToken.contract.Transact(opts, "burnFrom", recipient, value)
}

// BurnFrom is a paid mutator transaction binding the contract method 0x79cc6790.
//
// Solidity: function burnFrom(address recipient, uint256 value) returns(bool)
func (_VotingToken *VotingTokenSession) BurnFrom(recipient common.Address, value *big.Int) (*types.Transaction, error) {
	return _VotingToken.Contract.BurnFrom(&_VotingToken.TransactOpts, recipient, value)
}

// BurnFrom is a paid mutator transaction binding the contract method 0x79cc6790.
//
// Solidity: function burnFrom(address recipient, uint256 value) returns(bool)
func (_VotingToken *VotingTokenTransactorSession) BurnFrom(recipient common.Address, value *big.Int) (*types.Transaction, error) {
	return _VotingToken.Contract.BurnFrom(&_VotingToken.TransactOpts, recipient, value)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool)
func (_VotingToken *VotingTokenTransactor) DecreaseAllowance(opts *bind.TransactOpts, spender common.Address, subtractedValue *big.Int) (*types.Transaction, error) {
	return _VotingToken.contract.Transact(opts, "decreaseAllowance", spender, subtractedValue)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool)
func (_VotingToken *VotingTokenSession) DecreaseAllowance(spender common.Address, subtractedValue *big.Int) (*types.Transaction, error) {
	return _VotingToken.Contract.DecreaseAllowance(&_VotingToken.TransactOpts, spender, subtractedValue)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool)
func (_VotingToken *VotingTokenTransactorSession) DecreaseAllowance(spender common.Address, subtractedValue *big.Int) (*types.Transaction, error) {
	return _VotingToken.Contract.DecreaseAllowance(&_VotingToken.TransactOpts, spender, subtractedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_VotingToken *VotingTokenTransactor) IncreaseAllowance(opts *bind.TransactOpts, spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _VotingToken.contract.Transact(opts, "increaseAllowance", spender, addedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_VotingToken *VotingTokenSession) IncreaseAllowance(spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _VotingToken.Contract.IncreaseAllowance(&_VotingToken.TransactOpts, spender, addedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_VotingToken *VotingTokenTransactorSession) IncreaseAllowance(spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _VotingToken.Contract.IncreaseAllowance(&_VotingToken.TransactOpts, spender, addedValue)
}

// Mint is a paid mutator transaction binding the contract method 0x40c10f19.
//
// Solidity: function mint(address recipient, uint256 value) returns(bool)
func (_VotingToken *VotingTokenTransactor) Mint(opts *bind.TransactOpts, recipient common.Address, value *big.Int) (*types.Transaction, error) {
	return _VotingToken.contract.Transact(opts, "mint", recipient, value)
}

// Mint is a paid mutator transaction binding the contract method 0x40c10f19.
//
// Solidity: function mint(address recipient, uint256 value) returns(bool)
func (_VotingToken *VotingTokenSession) Mint(recipient common.Address, value *big.Int) (*types.Transaction, error) {
	return _VotingToken.Contract.Mint(&_VotingToken.TransactOpts, recipient, value)
}

// Mint is a paid mutator transaction binding the contract method 0x40c10f19.
//
// Solidity: function mint(address recipient, uint256 value) returns(bool)
func (_VotingToken *VotingTokenTransactorSession) Mint(recipient common.Address, value *big.Int) (*types.Transaction, error) {
	return _VotingToken.Contract.Mint(&_VotingToken.TransactOpts, recipient, value)
}

// RemoveMember is a paid mutator transaction binding the contract method 0x6be7658b.
//
// Solidity: function removeMember(uint256 roleId, address memberToRemove) returns()
func (_VotingToken *VotingTokenTransactor) RemoveMember(opts *bind.TransactOpts, roleId *big.Int, memberToRemove common.Address) (*types.Transaction, error) {
	return _VotingToken.contract.Transact(opts, "removeMember", roleId, memberToRemove)
}

// RemoveMember is a paid mutator transaction binding the contract method 0x6be7658b.
//
// Solidity: function removeMember(uint256 roleId, address memberToRemove) returns()
func (_VotingToken *VotingTokenSession) RemoveMember(roleId *big.Int, memberToRemove common.Address) (*types.Transaction, error) {
	return _VotingToken.Contract.RemoveMember(&_VotingToken.TransactOpts, roleId, memberToRemove)
}

// RemoveMember is a paid mutator transaction binding the contract method 0x6be7658b.
//
// Solidity: function removeMember(uint256 roleId, address memberToRemove) returns()
func (_VotingToken *VotingTokenTransactorSession) RemoveMember(roleId *big.Int, memberToRemove common.Address) (*types.Transaction, error) {
	return _VotingToken.Contract.RemoveMember(&_VotingToken.TransactOpts, roleId, memberToRemove)
}

// RenounceMembership is a paid mutator transaction binding the contract method 0xaaa14ca3.
//
// Solidity: function renounceMembership(uint256 roleId) returns()
func (_VotingToken *VotingTokenTransactor) RenounceMembership(opts *bind.TransactOpts, roleId *big.Int) (*types.Transaction, error) {
	return _VotingToken.contract.Transact(opts, "renounceMembership", roleId)
}

// RenounceMembership is a paid mutator transaction binding the contract method 0xaaa14ca3.
//
// Solidity: function renounceMembership(uint256 roleId) returns()
func (_VotingToken *VotingTokenSession) RenounceMembership(roleId *big.Int) (*types.Transaction, error) {
	return _VotingToken.Contract.RenounceMembership(&_VotingToken.TransactOpts, roleId)
}

// RenounceMembership is a paid mutator transaction binding the contract method 0xaaa14ca3.
//
// Solidity: function renounceMembership(uint256 roleId) returns()
func (_VotingToken *VotingTokenTransactorSession) RenounceMembership(roleId *big.Int) (*types.Transaction, error) {
	return _VotingToken.Contract.RenounceMembership(&_VotingToken.TransactOpts, roleId)
}

// ResetMember is a paid mutator transaction binding the contract method 0xd97c05be.
//
// Solidity: function resetMember(uint256 roleId, address newMember) returns()
func (_VotingToken *VotingTokenTransactor) ResetMember(opts *bind.TransactOpts, roleId *big.Int, newMember common.Address) (*types.Transaction, error) {
	return _VotingToken.contract.Transact(opts, "resetMember", roleId, newMember)
}

// ResetMember is a paid mutator transaction binding the contract method 0xd97c05be.
//
// Solidity: function resetMember(uint256 roleId, address newMember) returns()
func (_VotingToken *VotingTokenSession) ResetMember(roleId *big.Int, newMember common.Address) (*types.Transaction, error) {
	return _VotingToken.Contract.ResetMember(&_VotingToken.TransactOpts, roleId, newMember)
}

// ResetMember is a paid mutator transaction binding the contract method 0xd97c05be.
//
// Solidity: function resetMember(uint256 roleId, address newMember) returns()
func (_VotingToken *VotingTokenTransactorSession) ResetMember(roleId *big.Int, newMember common.Address) (*types.Transaction, error) {
	return _VotingToken.Contract.ResetMember(&_VotingToken.TransactOpts, roleId, newMember)
}

// ResetOwner is a paid mutator transaction binding the contract method 0x73cc802a.
//
// Solidity: function resetOwner(address account) returns()
func (_VotingToken *VotingTokenTransactor) ResetOwner(opts *bind.TransactOpts, account common.Address) (*types.Transaction, error) {
	return _VotingToken.contract.Transact(opts, "resetOwner", account)
}

// ResetOwner is a paid mutator transaction binding the contract method 0x73cc802a.
//
// Solidity: function resetOwner(address account) returns()
func (_VotingToken *VotingTokenSession) ResetOwner(account common.Address) (*types.Transaction, error) {
	return _VotingToken.Contract.ResetOwner(&_VotingToken.TransactOpts, account)
}

// ResetOwner is a paid mutator transaction binding the contract method 0x73cc802a.
//
// Solidity: function resetOwner(address account) returns()
func (_VotingToken *VotingTokenTransactorSession) ResetOwner(account common.Address) (*types.Transaction, error) {
	return _VotingToken.Contract.ResetOwner(&_VotingToken.TransactOpts, account)
}

// Snapshot is a paid mutator transaction binding the contract method 0x9711715a.
//
// Solidity: function snapshot() returns(uint256)
func (_VotingToken *VotingTokenTransactor) Snapshot(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VotingToken.contract.Transact(opts, "snapshot")
}

// Snapshot is a paid mutator transaction binding the contract method 0x9711715a.
//
// Solidity: function snapshot() returns(uint256)
func (_VotingToken *VotingTokenSession) Snapshot() (*types.Transaction, error) {
	return _VotingToken.Contract.Snapshot(&_VotingToken.TransactOpts)
}

// Snapshot is a paid mutator transaction binding the contract method 0x9711715a.
//
// Solidity: function snapshot() returns(uint256)
func (_VotingToken *VotingTokenTransactorSession) Snapshot() (*types.Transaction, error) {
	return _VotingToken.Contract.Snapshot(&_VotingToken.TransactOpts)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_VotingToken *VotingTokenTransactor) Transfer(opts *bind.TransactOpts, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VotingToken.contract.Transact(opts, "transfer", to, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_VotingToken *VotingTokenSession) Transfer(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VotingToken.Contract.Transfer(&_VotingToken.TransactOpts, to, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_VotingToken *VotingTokenTransactorSession) Transfer(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VotingToken.Contract.Transfer(&_VotingToken.TransactOpts, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_VotingToken *VotingTokenTransactor) TransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VotingToken.contract.Transact(opts, "transferFrom", from, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_VotingToken *VotingTokenSession) TransferFrom(from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VotingToken.Contract.TransferFrom(&_VotingToken.TransactOpts, from, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_VotingToken *VotingTokenTransactorSession) TransferFrom(from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VotingToken.Contract.TransferFrom(&_VotingToken.TransactOpts, from, to, amount)
}

// VotingTokenAddedSharedMemberIterator is returned from FilterAddedSharedMember and is used to iterate over the raw logs and unpacked data for AddedSharedMember events raised by the VotingToken contract.
type VotingTokenAddedSharedMemberIterator struct {
	Event *VotingTokenAddedSharedMember // Event containing the contract specifics and raw log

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
func (it *VotingTokenAddedSharedMemberIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VotingTokenAddedSharedMember)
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
		it.Event = new(VotingTokenAddedSharedMember)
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
func (it *VotingTokenAddedSharedMemberIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VotingTokenAddedSharedMemberIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VotingTokenAddedSharedMember represents a AddedSharedMember event raised by the VotingToken contract.
type VotingTokenAddedSharedMember struct {
	RoleId    *big.Int
	NewMember common.Address
	Manager   common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterAddedSharedMember is a free log retrieval operation binding the contract event 0x63502af7324ff6db91ab38f8236a648727d9385ea6c782073dd4882d8a61a48f.
//
// Solidity: event AddedSharedMember(uint256 indexed roleId, address indexed newMember, address indexed manager)
func (_VotingToken *VotingTokenFilterer) FilterAddedSharedMember(opts *bind.FilterOpts, roleId []*big.Int, newMember []common.Address, manager []common.Address) (*VotingTokenAddedSharedMemberIterator, error) {

	var roleIdRule []interface{}
	for _, roleIdItem := range roleId {
		roleIdRule = append(roleIdRule, roleIdItem)
	}
	var newMemberRule []interface{}
	for _, newMemberItem := range newMember {
		newMemberRule = append(newMemberRule, newMemberItem)
	}
	var managerRule []interface{}
	for _, managerItem := range manager {
		managerRule = append(managerRule, managerItem)
	}

	logs, sub, err := _VotingToken.contract.FilterLogs(opts, "AddedSharedMember", roleIdRule, newMemberRule, managerRule)
	if err != nil {
		return nil, err
	}
	return &VotingTokenAddedSharedMemberIterator{contract: _VotingToken.contract, event: "AddedSharedMember", logs: logs, sub: sub}, nil
}

// WatchAddedSharedMember is a free log subscription operation binding the contract event 0x63502af7324ff6db91ab38f8236a648727d9385ea6c782073dd4882d8a61a48f.
//
// Solidity: event AddedSharedMember(uint256 indexed roleId, address indexed newMember, address indexed manager)
func (_VotingToken *VotingTokenFilterer) WatchAddedSharedMember(opts *bind.WatchOpts, sink chan<- *VotingTokenAddedSharedMember, roleId []*big.Int, newMember []common.Address, manager []common.Address) (event.Subscription, error) {

	var roleIdRule []interface{}
	for _, roleIdItem := range roleId {
		roleIdRule = append(roleIdRule, roleIdItem)
	}
	var newMemberRule []interface{}
	for _, newMemberItem := range newMember {
		newMemberRule = append(newMemberRule, newMemberItem)
	}
	var managerRule []interface{}
	for _, managerItem := range manager {
		managerRule = append(managerRule, managerItem)
	}

	logs, sub, err := _VotingToken.contract.WatchLogs(opts, "AddedSharedMember", roleIdRule, newMemberRule, managerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VotingTokenAddedSharedMember)
				if err := _VotingToken.contract.UnpackLog(event, "AddedSharedMember", log); err != nil {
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

// ParseAddedSharedMember is a log parse operation binding the contract event 0x63502af7324ff6db91ab38f8236a648727d9385ea6c782073dd4882d8a61a48f.
//
// Solidity: event AddedSharedMember(uint256 indexed roleId, address indexed newMember, address indexed manager)
func (_VotingToken *VotingTokenFilterer) ParseAddedSharedMember(log types.Log) (*VotingTokenAddedSharedMember, error) {
	event := new(VotingTokenAddedSharedMember)
	if err := _VotingToken.contract.UnpackLog(event, "AddedSharedMember", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VotingTokenApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the VotingToken contract.
type VotingTokenApprovalIterator struct {
	Event *VotingTokenApproval // Event containing the contract specifics and raw log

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
func (it *VotingTokenApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VotingTokenApproval)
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
		it.Event = new(VotingTokenApproval)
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
func (it *VotingTokenApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VotingTokenApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VotingTokenApproval represents a Approval event raised by the VotingToken contract.
type VotingTokenApproval struct {
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_VotingToken *VotingTokenFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*VotingTokenApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _VotingToken.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &VotingTokenApprovalIterator{contract: _VotingToken.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_VotingToken *VotingTokenFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *VotingTokenApproval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _VotingToken.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VotingTokenApproval)
				if err := _VotingToken.contract.UnpackLog(event, "Approval", log); err != nil {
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
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_VotingToken *VotingTokenFilterer) ParseApproval(log types.Log) (*VotingTokenApproval, error) {
	event := new(VotingTokenApproval)
	if err := _VotingToken.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VotingTokenRemovedSharedMemberIterator is returned from FilterRemovedSharedMember and is used to iterate over the raw logs and unpacked data for RemovedSharedMember events raised by the VotingToken contract.
type VotingTokenRemovedSharedMemberIterator struct {
	Event *VotingTokenRemovedSharedMember // Event containing the contract specifics and raw log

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
func (it *VotingTokenRemovedSharedMemberIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VotingTokenRemovedSharedMember)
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
		it.Event = new(VotingTokenRemovedSharedMember)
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
func (it *VotingTokenRemovedSharedMemberIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VotingTokenRemovedSharedMemberIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VotingTokenRemovedSharedMember represents a RemovedSharedMember event raised by the VotingToken contract.
type VotingTokenRemovedSharedMember struct {
	RoleId    *big.Int
	OldMember common.Address
	Manager   common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterRemovedSharedMember is a free log retrieval operation binding the contract event 0xeb3e33034c392e69263b04ec0fa376dc12784a41b6676c7f31b936cbc0fbb5af.
//
// Solidity: event RemovedSharedMember(uint256 indexed roleId, address indexed oldMember, address indexed manager)
func (_VotingToken *VotingTokenFilterer) FilterRemovedSharedMember(opts *bind.FilterOpts, roleId []*big.Int, oldMember []common.Address, manager []common.Address) (*VotingTokenRemovedSharedMemberIterator, error) {

	var roleIdRule []interface{}
	for _, roleIdItem := range roleId {
		roleIdRule = append(roleIdRule, roleIdItem)
	}
	var oldMemberRule []interface{}
	for _, oldMemberItem := range oldMember {
		oldMemberRule = append(oldMemberRule, oldMemberItem)
	}
	var managerRule []interface{}
	for _, managerItem := range manager {
		managerRule = append(managerRule, managerItem)
	}

	logs, sub, err := _VotingToken.contract.FilterLogs(opts, "RemovedSharedMember", roleIdRule, oldMemberRule, managerRule)
	if err != nil {
		return nil, err
	}
	return &VotingTokenRemovedSharedMemberIterator{contract: _VotingToken.contract, event: "RemovedSharedMember", logs: logs, sub: sub}, nil
}

// WatchRemovedSharedMember is a free log subscription operation binding the contract event 0xeb3e33034c392e69263b04ec0fa376dc12784a41b6676c7f31b936cbc0fbb5af.
//
// Solidity: event RemovedSharedMember(uint256 indexed roleId, address indexed oldMember, address indexed manager)
func (_VotingToken *VotingTokenFilterer) WatchRemovedSharedMember(opts *bind.WatchOpts, sink chan<- *VotingTokenRemovedSharedMember, roleId []*big.Int, oldMember []common.Address, manager []common.Address) (event.Subscription, error) {

	var roleIdRule []interface{}
	for _, roleIdItem := range roleId {
		roleIdRule = append(roleIdRule, roleIdItem)
	}
	var oldMemberRule []interface{}
	for _, oldMemberItem := range oldMember {
		oldMemberRule = append(oldMemberRule, oldMemberItem)
	}
	var managerRule []interface{}
	for _, managerItem := range manager {
		managerRule = append(managerRule, managerItem)
	}

	logs, sub, err := _VotingToken.contract.WatchLogs(opts, "RemovedSharedMember", roleIdRule, oldMemberRule, managerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VotingTokenRemovedSharedMember)
				if err := _VotingToken.contract.UnpackLog(event, "RemovedSharedMember", log); err != nil {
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

// ParseRemovedSharedMember is a log parse operation binding the contract event 0xeb3e33034c392e69263b04ec0fa376dc12784a41b6676c7f31b936cbc0fbb5af.
//
// Solidity: event RemovedSharedMember(uint256 indexed roleId, address indexed oldMember, address indexed manager)
func (_VotingToken *VotingTokenFilterer) ParseRemovedSharedMember(log types.Log) (*VotingTokenRemovedSharedMember, error) {
	event := new(VotingTokenRemovedSharedMember)
	if err := _VotingToken.contract.UnpackLog(event, "RemovedSharedMember", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VotingTokenResetExclusiveMemberIterator is returned from FilterResetExclusiveMember and is used to iterate over the raw logs and unpacked data for ResetExclusiveMember events raised by the VotingToken contract.
type VotingTokenResetExclusiveMemberIterator struct {
	Event *VotingTokenResetExclusiveMember // Event containing the contract specifics and raw log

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
func (it *VotingTokenResetExclusiveMemberIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VotingTokenResetExclusiveMember)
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
		it.Event = new(VotingTokenResetExclusiveMember)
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
func (it *VotingTokenResetExclusiveMemberIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VotingTokenResetExclusiveMemberIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VotingTokenResetExclusiveMember represents a ResetExclusiveMember event raised by the VotingToken contract.
type VotingTokenResetExclusiveMember struct {
	RoleId    *big.Int
	NewMember common.Address
	Manager   common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterResetExclusiveMember is a free log retrieval operation binding the contract event 0x3b855c56b409b671c7112789d022675eb639d0bcb8896f1b6197c132f799e746.
//
// Solidity: event ResetExclusiveMember(uint256 indexed roleId, address indexed newMember, address indexed manager)
func (_VotingToken *VotingTokenFilterer) FilterResetExclusiveMember(opts *bind.FilterOpts, roleId []*big.Int, newMember []common.Address, manager []common.Address) (*VotingTokenResetExclusiveMemberIterator, error) {

	var roleIdRule []interface{}
	for _, roleIdItem := range roleId {
		roleIdRule = append(roleIdRule, roleIdItem)
	}
	var newMemberRule []interface{}
	for _, newMemberItem := range newMember {
		newMemberRule = append(newMemberRule, newMemberItem)
	}
	var managerRule []interface{}
	for _, managerItem := range manager {
		managerRule = append(managerRule, managerItem)
	}

	logs, sub, err := _VotingToken.contract.FilterLogs(opts, "ResetExclusiveMember", roleIdRule, newMemberRule, managerRule)
	if err != nil {
		return nil, err
	}
	return &VotingTokenResetExclusiveMemberIterator{contract: _VotingToken.contract, event: "ResetExclusiveMember", logs: logs, sub: sub}, nil
}

// WatchResetExclusiveMember is a free log subscription operation binding the contract event 0x3b855c56b409b671c7112789d022675eb639d0bcb8896f1b6197c132f799e746.
//
// Solidity: event ResetExclusiveMember(uint256 indexed roleId, address indexed newMember, address indexed manager)
func (_VotingToken *VotingTokenFilterer) WatchResetExclusiveMember(opts *bind.WatchOpts, sink chan<- *VotingTokenResetExclusiveMember, roleId []*big.Int, newMember []common.Address, manager []common.Address) (event.Subscription, error) {

	var roleIdRule []interface{}
	for _, roleIdItem := range roleId {
		roleIdRule = append(roleIdRule, roleIdItem)
	}
	var newMemberRule []interface{}
	for _, newMemberItem := range newMember {
		newMemberRule = append(newMemberRule, newMemberItem)
	}
	var managerRule []interface{}
	for _, managerItem := range manager {
		managerRule = append(managerRule, managerItem)
	}

	logs, sub, err := _VotingToken.contract.WatchLogs(opts, "ResetExclusiveMember", roleIdRule, newMemberRule, managerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VotingTokenResetExclusiveMember)
				if err := _VotingToken.contract.UnpackLog(event, "ResetExclusiveMember", log); err != nil {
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

// ParseResetExclusiveMember is a log parse operation binding the contract event 0x3b855c56b409b671c7112789d022675eb639d0bcb8896f1b6197c132f799e746.
//
// Solidity: event ResetExclusiveMember(uint256 indexed roleId, address indexed newMember, address indexed manager)
func (_VotingToken *VotingTokenFilterer) ParseResetExclusiveMember(log types.Log) (*VotingTokenResetExclusiveMember, error) {
	event := new(VotingTokenResetExclusiveMember)
	if err := _VotingToken.contract.UnpackLog(event, "ResetExclusiveMember", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VotingTokenSnapshotIterator is returned from FilterSnapshot and is used to iterate over the raw logs and unpacked data for Snapshot events raised by the VotingToken contract.
type VotingTokenSnapshotIterator struct {
	Event *VotingTokenSnapshot // Event containing the contract specifics and raw log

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
func (it *VotingTokenSnapshotIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VotingTokenSnapshot)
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
		it.Event = new(VotingTokenSnapshot)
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
func (it *VotingTokenSnapshotIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VotingTokenSnapshotIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VotingTokenSnapshot represents a Snapshot event raised by the VotingToken contract.
type VotingTokenSnapshot struct {
	Id  *big.Int
	Raw types.Log // Blockchain specific contextual infos
}

// FilterSnapshot is a free log retrieval operation binding the contract event 0x8030e83b04d87bef53480e26263266d6ca66863aa8506aca6f2559d18aa1cb67.
//
// Solidity: event Snapshot(uint256 id)
func (_VotingToken *VotingTokenFilterer) FilterSnapshot(opts *bind.FilterOpts) (*VotingTokenSnapshotIterator, error) {

	logs, sub, err := _VotingToken.contract.FilterLogs(opts, "Snapshot")
	if err != nil {
		return nil, err
	}
	return &VotingTokenSnapshotIterator{contract: _VotingToken.contract, event: "Snapshot", logs: logs, sub: sub}, nil
}

// WatchSnapshot is a free log subscription operation binding the contract event 0x8030e83b04d87bef53480e26263266d6ca66863aa8506aca6f2559d18aa1cb67.
//
// Solidity: event Snapshot(uint256 id)
func (_VotingToken *VotingTokenFilterer) WatchSnapshot(opts *bind.WatchOpts, sink chan<- *VotingTokenSnapshot) (event.Subscription, error) {

	logs, sub, err := _VotingToken.contract.WatchLogs(opts, "Snapshot")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VotingTokenSnapshot)
				if err := _VotingToken.contract.UnpackLog(event, "Snapshot", log); err != nil {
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

// ParseSnapshot is a log parse operation binding the contract event 0x8030e83b04d87bef53480e26263266d6ca66863aa8506aca6f2559d18aa1cb67.
//
// Solidity: event Snapshot(uint256 id)
func (_VotingToken *VotingTokenFilterer) ParseSnapshot(log types.Log) (*VotingTokenSnapshot, error) {
	event := new(VotingTokenSnapshot)
	if err := _VotingToken.contract.UnpackLog(event, "Snapshot", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VotingTokenTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the VotingToken contract.
type VotingTokenTransferIterator struct {
	Event *VotingTokenTransfer // Event containing the contract specifics and raw log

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
func (it *VotingTokenTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VotingTokenTransfer)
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
		it.Event = new(VotingTokenTransfer)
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
func (it *VotingTokenTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VotingTokenTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VotingTokenTransfer represents a Transfer event raised by the VotingToken contract.
type VotingTokenTransfer struct {
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_VotingToken *VotingTokenFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*VotingTokenTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _VotingToken.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &VotingTokenTransferIterator{contract: _VotingToken.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_VotingToken *VotingTokenFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *VotingTokenTransfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _VotingToken.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VotingTokenTransfer)
				if err := _VotingToken.contract.UnpackLog(event, "Transfer", log); err != nil {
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
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_VotingToken *VotingTokenFilterer) ParseTransfer(log types.Log) (*VotingTokenTransfer, error) {
	event := new(VotingTokenTransfer)
	if err := _VotingToken.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
