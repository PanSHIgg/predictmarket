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

// SmartAccountMetaData contains all meta data concerning the SmartAccount contract.
var SmartAccountMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[{\"name\":\"owner_\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"receive\",\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"WALLET_CALL_TYPEHASH\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"eip712Domain\",\"inputs\":[],\"outputs\":[{\"name\":\"fields\",\"type\":\"bytes1\",\"internalType\":\"bytes1\"},{\"name\":\"name\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"version\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"chainId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"verifyingContract\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"salt\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"extensions\",\"type\":\"uint256[]\",\"internalType\":\"uint256[]\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"execute\",\"inputs\":[{\"name\":\"target\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"value\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"data\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"executeRelayed\",\"inputs\":[{\"name\":\"target\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"data\",\"type\":\"bytes\",\"internalType\":\"bytes\"},{\"name\":\"nonce\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"deadline\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"relayer\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"signature\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"factory\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIRelayCallPolicy\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"hashWalletCall\",\"inputs\":[{\"name\":\"target\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"dataHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"nonce\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"deadline\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"relayer\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"invalidateRelayNonce\",\"inputs\":[{\"name\":\"newNonce\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"isValidSignature\",\"inputs\":[{\"name\":\"digest\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"signature\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes4\",\"internalType\":\"bytes4\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"onERC1155BatchReceived\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"\",\"type\":\"uint256[]\",\"internalType\":\"uint256[]\"},{\"name\":\"\",\"type\":\"uint256[]\",\"internalType\":\"uint256[]\"},{\"name\":\"\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes4\",\"internalType\":\"bytes4\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"onERC1155Received\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes4\",\"internalType\":\"bytes4\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"owner\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"relayNonce\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"supportsInterface\",\"inputs\":[{\"name\":\"interfaceId\",\"type\":\"bytes4\",\"internalType\":\"bytes4\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"event\",\"name\":\"EIP712DomainChanged\",\"inputs\":[],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RelayNonceInvalidated\",\"inputs\":[{\"name\":\"previousNonce\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"newNonce\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RelayedCall\",\"inputs\":[{\"name\":\"nonce\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"relayer\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"target\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"dataHash\",\"type\":\"bytes32\",\"indexed\":false,\"internalType\":\"bytes32\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"ExpiredAuthorization\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidNonce\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidShortString\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidSignature\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"StringTooLong\",\"inputs\":[{\"name\":\"str\",\"type\":\"string\",\"internalType\":\"string\"}]},{\"type\":\"error\",\"name\":\"Unauthorized\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"WrongRelayer\",\"inputs\":[]}]",
}

// SmartAccountABI is the input ABI used to generate the binding from.
// Deprecated: Use SmartAccountMetaData.ABI instead.
var SmartAccountABI = SmartAccountMetaData.ABI

// SmartAccount is an auto generated Go binding around an Ethereum contract.
type SmartAccount struct {
	SmartAccountCaller     // Read-only binding to the contract
	SmartAccountTransactor // Write-only binding to the contract
	SmartAccountFilterer   // Log filterer for contract events
}

// SmartAccountCaller is an auto generated read-only Go binding around an Ethereum contract.
type SmartAccountCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SmartAccountTransactor is an auto generated write-only Go binding around an Ethereum contract.
type SmartAccountTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SmartAccountFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type SmartAccountFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SmartAccountSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type SmartAccountSession struct {
	Contract     *SmartAccount     // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// SmartAccountCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type SmartAccountCallerSession struct {
	Contract *SmartAccountCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts       // Call options to use throughout this session
}

// SmartAccountTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type SmartAccountTransactorSession struct {
	Contract     *SmartAccountTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts       // Transaction auth options to use throughout this session
}

// SmartAccountRaw is an auto generated low-level Go binding around an Ethereum contract.
type SmartAccountRaw struct {
	Contract *SmartAccount // Generic contract binding to access the raw methods on
}

// SmartAccountCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type SmartAccountCallerRaw struct {
	Contract *SmartAccountCaller // Generic read-only contract binding to access the raw methods on
}

// SmartAccountTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type SmartAccountTransactorRaw struct {
	Contract *SmartAccountTransactor // Generic write-only contract binding to access the raw methods on
}

// NewSmartAccount creates a new instance of SmartAccount, bound to a specific deployed contract.
func NewSmartAccount(address common.Address, backend bind.ContractBackend) (*SmartAccount, error) {
	contract, err := bindSmartAccount(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &SmartAccount{SmartAccountCaller: SmartAccountCaller{contract: contract}, SmartAccountTransactor: SmartAccountTransactor{contract: contract}, SmartAccountFilterer: SmartAccountFilterer{contract: contract}}, nil
}

// NewSmartAccountCaller creates a new read-only instance of SmartAccount, bound to a specific deployed contract.
func NewSmartAccountCaller(address common.Address, caller bind.ContractCaller) (*SmartAccountCaller, error) {
	contract, err := bindSmartAccount(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &SmartAccountCaller{contract: contract}, nil
}

// NewSmartAccountTransactor creates a new write-only instance of SmartAccount, bound to a specific deployed contract.
func NewSmartAccountTransactor(address common.Address, transactor bind.ContractTransactor) (*SmartAccountTransactor, error) {
	contract, err := bindSmartAccount(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &SmartAccountTransactor{contract: contract}, nil
}

// NewSmartAccountFilterer creates a new log filterer instance of SmartAccount, bound to a specific deployed contract.
func NewSmartAccountFilterer(address common.Address, filterer bind.ContractFilterer) (*SmartAccountFilterer, error) {
	contract, err := bindSmartAccount(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &SmartAccountFilterer{contract: contract}, nil
}

// bindSmartAccount binds a generic wrapper to an already deployed contract.
func bindSmartAccount(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := SmartAccountMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_SmartAccount *SmartAccountRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _SmartAccount.Contract.SmartAccountCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_SmartAccount *SmartAccountRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SmartAccount.Contract.SmartAccountTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_SmartAccount *SmartAccountRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _SmartAccount.Contract.SmartAccountTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_SmartAccount *SmartAccountCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _SmartAccount.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_SmartAccount *SmartAccountTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SmartAccount.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_SmartAccount *SmartAccountTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _SmartAccount.Contract.contract.Transact(opts, method, params...)
}

// WALLETCALLTYPEHASH is a free data retrieval call binding the contract method 0xbff7e278.
//
// Solidity: function WALLET_CALL_TYPEHASH() view returns(bytes32)
func (_SmartAccount *SmartAccountCaller) WALLETCALLTYPEHASH(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _SmartAccount.contract.Call(opts, &out, "WALLET_CALL_TYPEHASH")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// WALLETCALLTYPEHASH is a free data retrieval call binding the contract method 0xbff7e278.
//
// Solidity: function WALLET_CALL_TYPEHASH() view returns(bytes32)
func (_SmartAccount *SmartAccountSession) WALLETCALLTYPEHASH() ([32]byte, error) {
	return _SmartAccount.Contract.WALLETCALLTYPEHASH(&_SmartAccount.CallOpts)
}

// WALLETCALLTYPEHASH is a free data retrieval call binding the contract method 0xbff7e278.
//
// Solidity: function WALLET_CALL_TYPEHASH() view returns(bytes32)
func (_SmartAccount *SmartAccountCallerSession) WALLETCALLTYPEHASH() ([32]byte, error) {
	return _SmartAccount.Contract.WALLETCALLTYPEHASH(&_SmartAccount.CallOpts)
}

// Eip712Domain is a free data retrieval call binding the contract method 0x84b0196e.
//
// Solidity: function eip712Domain() view returns(bytes1 fields, string name, string version, uint256 chainId, address verifyingContract, bytes32 salt, uint256[] extensions)
func (_SmartAccount *SmartAccountCaller) Eip712Domain(opts *bind.CallOpts) (struct {
	Fields            [1]byte
	Name              string
	Version           string
	ChainId           *big.Int
	VerifyingContract common.Address
	Salt              [32]byte
	Extensions        []*big.Int
}, error) {
	var out []interface{}
	err := _SmartAccount.contract.Call(opts, &out, "eip712Domain")

	outstruct := new(struct {
		Fields            [1]byte
		Name              string
		Version           string
		ChainId           *big.Int
		VerifyingContract common.Address
		Salt              [32]byte
		Extensions        []*big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Fields = *abi.ConvertType(out[0], new([1]byte)).(*[1]byte)
	outstruct.Name = *abi.ConvertType(out[1], new(string)).(*string)
	outstruct.Version = *abi.ConvertType(out[2], new(string)).(*string)
	outstruct.ChainId = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.VerifyingContract = *abi.ConvertType(out[4], new(common.Address)).(*common.Address)
	outstruct.Salt = *abi.ConvertType(out[5], new([32]byte)).(*[32]byte)
	outstruct.Extensions = *abi.ConvertType(out[6], new([]*big.Int)).(*[]*big.Int)

	return *outstruct, err

}

// Eip712Domain is a free data retrieval call binding the contract method 0x84b0196e.
//
// Solidity: function eip712Domain() view returns(bytes1 fields, string name, string version, uint256 chainId, address verifyingContract, bytes32 salt, uint256[] extensions)
func (_SmartAccount *SmartAccountSession) Eip712Domain() (struct {
	Fields            [1]byte
	Name              string
	Version           string
	ChainId           *big.Int
	VerifyingContract common.Address
	Salt              [32]byte
	Extensions        []*big.Int
}, error) {
	return _SmartAccount.Contract.Eip712Domain(&_SmartAccount.CallOpts)
}

// Eip712Domain is a free data retrieval call binding the contract method 0x84b0196e.
//
// Solidity: function eip712Domain() view returns(bytes1 fields, string name, string version, uint256 chainId, address verifyingContract, bytes32 salt, uint256[] extensions)
func (_SmartAccount *SmartAccountCallerSession) Eip712Domain() (struct {
	Fields            [1]byte
	Name              string
	Version           string
	ChainId           *big.Int
	VerifyingContract common.Address
	Salt              [32]byte
	Extensions        []*big.Int
}, error) {
	return _SmartAccount.Contract.Eip712Domain(&_SmartAccount.CallOpts)
}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_SmartAccount *SmartAccountCaller) Factory(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SmartAccount.contract.Call(opts, &out, "factory")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_SmartAccount *SmartAccountSession) Factory() (common.Address, error) {
	return _SmartAccount.Contract.Factory(&_SmartAccount.CallOpts)
}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_SmartAccount *SmartAccountCallerSession) Factory() (common.Address, error) {
	return _SmartAccount.Contract.Factory(&_SmartAccount.CallOpts)
}

// HashWalletCall is a free data retrieval call binding the contract method 0x669d6ee0.
//
// Solidity: function hashWalletCall(address target, bytes32 dataHash, uint256 nonce, uint256 deadline, address relayer) view returns(bytes32)
func (_SmartAccount *SmartAccountCaller) HashWalletCall(opts *bind.CallOpts, target common.Address, dataHash [32]byte, nonce *big.Int, deadline *big.Int, relayer common.Address) ([32]byte, error) {
	var out []interface{}
	err := _SmartAccount.contract.Call(opts, &out, "hashWalletCall", target, dataHash, nonce, deadline, relayer)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// HashWalletCall is a free data retrieval call binding the contract method 0x669d6ee0.
//
// Solidity: function hashWalletCall(address target, bytes32 dataHash, uint256 nonce, uint256 deadline, address relayer) view returns(bytes32)
func (_SmartAccount *SmartAccountSession) HashWalletCall(target common.Address, dataHash [32]byte, nonce *big.Int, deadline *big.Int, relayer common.Address) ([32]byte, error) {
	return _SmartAccount.Contract.HashWalletCall(&_SmartAccount.CallOpts, target, dataHash, nonce, deadline, relayer)
}

// HashWalletCall is a free data retrieval call binding the contract method 0x669d6ee0.
//
// Solidity: function hashWalletCall(address target, bytes32 dataHash, uint256 nonce, uint256 deadline, address relayer) view returns(bytes32)
func (_SmartAccount *SmartAccountCallerSession) HashWalletCall(target common.Address, dataHash [32]byte, nonce *big.Int, deadline *big.Int, relayer common.Address) ([32]byte, error) {
	return _SmartAccount.Contract.HashWalletCall(&_SmartAccount.CallOpts, target, dataHash, nonce, deadline, relayer)
}

// IsValidSignature is a free data retrieval call binding the contract method 0x1626ba7e.
//
// Solidity: function isValidSignature(bytes32 digest, bytes signature) view returns(bytes4)
func (_SmartAccount *SmartAccountCaller) IsValidSignature(opts *bind.CallOpts, digest [32]byte, signature []byte) ([4]byte, error) {
	var out []interface{}
	err := _SmartAccount.contract.Call(opts, &out, "isValidSignature", digest, signature)

	if err != nil {
		return *new([4]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([4]byte)).(*[4]byte)

	return out0, err

}

// IsValidSignature is a free data retrieval call binding the contract method 0x1626ba7e.
//
// Solidity: function isValidSignature(bytes32 digest, bytes signature) view returns(bytes4)
func (_SmartAccount *SmartAccountSession) IsValidSignature(digest [32]byte, signature []byte) ([4]byte, error) {
	return _SmartAccount.Contract.IsValidSignature(&_SmartAccount.CallOpts, digest, signature)
}

// IsValidSignature is a free data retrieval call binding the contract method 0x1626ba7e.
//
// Solidity: function isValidSignature(bytes32 digest, bytes signature) view returns(bytes4)
func (_SmartAccount *SmartAccountCallerSession) IsValidSignature(digest [32]byte, signature []byte) ([4]byte, error) {
	return _SmartAccount.Contract.IsValidSignature(&_SmartAccount.CallOpts, digest, signature)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_SmartAccount *SmartAccountCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SmartAccount.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_SmartAccount *SmartAccountSession) Owner() (common.Address, error) {
	return _SmartAccount.Contract.Owner(&_SmartAccount.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_SmartAccount *SmartAccountCallerSession) Owner() (common.Address, error) {
	return _SmartAccount.Contract.Owner(&_SmartAccount.CallOpts)
}

// RelayNonce is a free data retrieval call binding the contract method 0xcccdc556.
//
// Solidity: function relayNonce() view returns(uint256)
func (_SmartAccount *SmartAccountCaller) RelayNonce(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SmartAccount.contract.Call(opts, &out, "relayNonce")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// RelayNonce is a free data retrieval call binding the contract method 0xcccdc556.
//
// Solidity: function relayNonce() view returns(uint256)
func (_SmartAccount *SmartAccountSession) RelayNonce() (*big.Int, error) {
	return _SmartAccount.Contract.RelayNonce(&_SmartAccount.CallOpts)
}

// RelayNonce is a free data retrieval call binding the contract method 0xcccdc556.
//
// Solidity: function relayNonce() view returns(uint256)
func (_SmartAccount *SmartAccountCallerSession) RelayNonce() (*big.Int, error) {
	return _SmartAccount.Contract.RelayNonce(&_SmartAccount.CallOpts)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_SmartAccount *SmartAccountCaller) SupportsInterface(opts *bind.CallOpts, interfaceId [4]byte) (bool, error) {
	var out []interface{}
	err := _SmartAccount.contract.Call(opts, &out, "supportsInterface", interfaceId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_SmartAccount *SmartAccountSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _SmartAccount.Contract.SupportsInterface(&_SmartAccount.CallOpts, interfaceId)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_SmartAccount *SmartAccountCallerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _SmartAccount.Contract.SupportsInterface(&_SmartAccount.CallOpts, interfaceId)
}

// Execute is a paid mutator transaction binding the contract method 0xb61d27f6.
//
// Solidity: function execute(address target, uint256 value, bytes data) payable returns(bytes)
func (_SmartAccount *SmartAccountTransactor) Execute(opts *bind.TransactOpts, target common.Address, value *big.Int, data []byte) (*types.Transaction, error) {
	return _SmartAccount.contract.Transact(opts, "execute", target, value, data)
}

// Execute is a paid mutator transaction binding the contract method 0xb61d27f6.
//
// Solidity: function execute(address target, uint256 value, bytes data) payable returns(bytes)
func (_SmartAccount *SmartAccountSession) Execute(target common.Address, value *big.Int, data []byte) (*types.Transaction, error) {
	return _SmartAccount.Contract.Execute(&_SmartAccount.TransactOpts, target, value, data)
}

// Execute is a paid mutator transaction binding the contract method 0xb61d27f6.
//
// Solidity: function execute(address target, uint256 value, bytes data) payable returns(bytes)
func (_SmartAccount *SmartAccountTransactorSession) Execute(target common.Address, value *big.Int, data []byte) (*types.Transaction, error) {
	return _SmartAccount.Contract.Execute(&_SmartAccount.TransactOpts, target, value, data)
}

// ExecuteRelayed is a paid mutator transaction binding the contract method 0x8f141cb0.
//
// Solidity: function executeRelayed(address target, bytes data, uint256 nonce, uint256 deadline, address relayer, bytes signature) returns(bytes)
func (_SmartAccount *SmartAccountTransactor) ExecuteRelayed(opts *bind.TransactOpts, target common.Address, data []byte, nonce *big.Int, deadline *big.Int, relayer common.Address, signature []byte) (*types.Transaction, error) {
	return _SmartAccount.contract.Transact(opts, "executeRelayed", target, data, nonce, deadline, relayer, signature)
}

// ExecuteRelayed is a paid mutator transaction binding the contract method 0x8f141cb0.
//
// Solidity: function executeRelayed(address target, bytes data, uint256 nonce, uint256 deadline, address relayer, bytes signature) returns(bytes)
func (_SmartAccount *SmartAccountSession) ExecuteRelayed(target common.Address, data []byte, nonce *big.Int, deadline *big.Int, relayer common.Address, signature []byte) (*types.Transaction, error) {
	return _SmartAccount.Contract.ExecuteRelayed(&_SmartAccount.TransactOpts, target, data, nonce, deadline, relayer, signature)
}

// ExecuteRelayed is a paid mutator transaction binding the contract method 0x8f141cb0.
//
// Solidity: function executeRelayed(address target, bytes data, uint256 nonce, uint256 deadline, address relayer, bytes signature) returns(bytes)
func (_SmartAccount *SmartAccountTransactorSession) ExecuteRelayed(target common.Address, data []byte, nonce *big.Int, deadline *big.Int, relayer common.Address, signature []byte) (*types.Transaction, error) {
	return _SmartAccount.Contract.ExecuteRelayed(&_SmartAccount.TransactOpts, target, data, nonce, deadline, relayer, signature)
}

// InvalidateRelayNonce is a paid mutator transaction binding the contract method 0x64f9e690.
//
// Solidity: function invalidateRelayNonce(uint256 newNonce) returns()
func (_SmartAccount *SmartAccountTransactor) InvalidateRelayNonce(opts *bind.TransactOpts, newNonce *big.Int) (*types.Transaction, error) {
	return _SmartAccount.contract.Transact(opts, "invalidateRelayNonce", newNonce)
}

// InvalidateRelayNonce is a paid mutator transaction binding the contract method 0x64f9e690.
//
// Solidity: function invalidateRelayNonce(uint256 newNonce) returns()
func (_SmartAccount *SmartAccountSession) InvalidateRelayNonce(newNonce *big.Int) (*types.Transaction, error) {
	return _SmartAccount.Contract.InvalidateRelayNonce(&_SmartAccount.TransactOpts, newNonce)
}

// InvalidateRelayNonce is a paid mutator transaction binding the contract method 0x64f9e690.
//
// Solidity: function invalidateRelayNonce(uint256 newNonce) returns()
func (_SmartAccount *SmartAccountTransactorSession) InvalidateRelayNonce(newNonce *big.Int) (*types.Transaction, error) {
	return _SmartAccount.Contract.InvalidateRelayNonce(&_SmartAccount.TransactOpts, newNonce)
}

// OnERC1155BatchReceived is a paid mutator transaction binding the contract method 0xbc197c81.
//
// Solidity: function onERC1155BatchReceived(address , address , uint256[] , uint256[] , bytes ) returns(bytes4)
func (_SmartAccount *SmartAccountTransactor) OnERC1155BatchReceived(opts *bind.TransactOpts, arg0 common.Address, arg1 common.Address, arg2 []*big.Int, arg3 []*big.Int, arg4 []byte) (*types.Transaction, error) {
	return _SmartAccount.contract.Transact(opts, "onERC1155BatchReceived", arg0, arg1, arg2, arg3, arg4)
}

// OnERC1155BatchReceived is a paid mutator transaction binding the contract method 0xbc197c81.
//
// Solidity: function onERC1155BatchReceived(address , address , uint256[] , uint256[] , bytes ) returns(bytes4)
func (_SmartAccount *SmartAccountSession) OnERC1155BatchReceived(arg0 common.Address, arg1 common.Address, arg2 []*big.Int, arg3 []*big.Int, arg4 []byte) (*types.Transaction, error) {
	return _SmartAccount.Contract.OnERC1155BatchReceived(&_SmartAccount.TransactOpts, arg0, arg1, arg2, arg3, arg4)
}

// OnERC1155BatchReceived is a paid mutator transaction binding the contract method 0xbc197c81.
//
// Solidity: function onERC1155BatchReceived(address , address , uint256[] , uint256[] , bytes ) returns(bytes4)
func (_SmartAccount *SmartAccountTransactorSession) OnERC1155BatchReceived(arg0 common.Address, arg1 common.Address, arg2 []*big.Int, arg3 []*big.Int, arg4 []byte) (*types.Transaction, error) {
	return _SmartAccount.Contract.OnERC1155BatchReceived(&_SmartAccount.TransactOpts, arg0, arg1, arg2, arg3, arg4)
}

// OnERC1155Received is a paid mutator transaction binding the contract method 0xf23a6e61.
//
// Solidity: function onERC1155Received(address , address , uint256 , uint256 , bytes ) returns(bytes4)
func (_SmartAccount *SmartAccountTransactor) OnERC1155Received(opts *bind.TransactOpts, arg0 common.Address, arg1 common.Address, arg2 *big.Int, arg3 *big.Int, arg4 []byte) (*types.Transaction, error) {
	return _SmartAccount.contract.Transact(opts, "onERC1155Received", arg0, arg1, arg2, arg3, arg4)
}

// OnERC1155Received is a paid mutator transaction binding the contract method 0xf23a6e61.
//
// Solidity: function onERC1155Received(address , address , uint256 , uint256 , bytes ) returns(bytes4)
func (_SmartAccount *SmartAccountSession) OnERC1155Received(arg0 common.Address, arg1 common.Address, arg2 *big.Int, arg3 *big.Int, arg4 []byte) (*types.Transaction, error) {
	return _SmartAccount.Contract.OnERC1155Received(&_SmartAccount.TransactOpts, arg0, arg1, arg2, arg3, arg4)
}

// OnERC1155Received is a paid mutator transaction binding the contract method 0xf23a6e61.
//
// Solidity: function onERC1155Received(address , address , uint256 , uint256 , bytes ) returns(bytes4)
func (_SmartAccount *SmartAccountTransactorSession) OnERC1155Received(arg0 common.Address, arg1 common.Address, arg2 *big.Int, arg3 *big.Int, arg4 []byte) (*types.Transaction, error) {
	return _SmartAccount.Contract.OnERC1155Received(&_SmartAccount.TransactOpts, arg0, arg1, arg2, arg3, arg4)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_SmartAccount *SmartAccountTransactor) Receive(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SmartAccount.contract.RawTransact(opts, nil) // calldata is disallowed for receive function
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_SmartAccount *SmartAccountSession) Receive() (*types.Transaction, error) {
	return _SmartAccount.Contract.Receive(&_SmartAccount.TransactOpts)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_SmartAccount *SmartAccountTransactorSession) Receive() (*types.Transaction, error) {
	return _SmartAccount.Contract.Receive(&_SmartAccount.TransactOpts)
}

// SmartAccountEIP712DomainChangedIterator is returned from FilterEIP712DomainChanged and is used to iterate over the raw logs and unpacked data for EIP712DomainChanged events raised by the SmartAccount contract.
type SmartAccountEIP712DomainChangedIterator struct {
	Event *SmartAccountEIP712DomainChanged // Event containing the contract specifics and raw log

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
func (it *SmartAccountEIP712DomainChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SmartAccountEIP712DomainChanged)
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
		it.Event = new(SmartAccountEIP712DomainChanged)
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
func (it *SmartAccountEIP712DomainChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SmartAccountEIP712DomainChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SmartAccountEIP712DomainChanged represents a EIP712DomainChanged event raised by the SmartAccount contract.
type SmartAccountEIP712DomainChanged struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterEIP712DomainChanged is a free log retrieval operation binding the contract event 0x0a6387c9ea3628b88a633bb4f3b151770f70085117a15f9bf3787cda53f13d31.
//
// Solidity: event EIP712DomainChanged()
func (_SmartAccount *SmartAccountFilterer) FilterEIP712DomainChanged(opts *bind.FilterOpts) (*SmartAccountEIP712DomainChangedIterator, error) {

	logs, sub, err := _SmartAccount.contract.FilterLogs(opts, "EIP712DomainChanged")
	if err != nil {
		return nil, err
	}
	return &SmartAccountEIP712DomainChangedIterator{contract: _SmartAccount.contract, event: "EIP712DomainChanged", logs: logs, sub: sub}, nil
}

// WatchEIP712DomainChanged is a free log subscription operation binding the contract event 0x0a6387c9ea3628b88a633bb4f3b151770f70085117a15f9bf3787cda53f13d31.
//
// Solidity: event EIP712DomainChanged()
func (_SmartAccount *SmartAccountFilterer) WatchEIP712DomainChanged(opts *bind.WatchOpts, sink chan<- *SmartAccountEIP712DomainChanged) (event.Subscription, error) {

	logs, sub, err := _SmartAccount.contract.WatchLogs(opts, "EIP712DomainChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SmartAccountEIP712DomainChanged)
				if err := _SmartAccount.contract.UnpackLog(event, "EIP712DomainChanged", log); err != nil {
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

// ParseEIP712DomainChanged is a log parse operation binding the contract event 0x0a6387c9ea3628b88a633bb4f3b151770f70085117a15f9bf3787cda53f13d31.
//
// Solidity: event EIP712DomainChanged()
func (_SmartAccount *SmartAccountFilterer) ParseEIP712DomainChanged(log types.Log) (*SmartAccountEIP712DomainChanged, error) {
	event := new(SmartAccountEIP712DomainChanged)
	if err := _SmartAccount.contract.UnpackLog(event, "EIP712DomainChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SmartAccountRelayNonceInvalidatedIterator is returned from FilterRelayNonceInvalidated and is used to iterate over the raw logs and unpacked data for RelayNonceInvalidated events raised by the SmartAccount contract.
type SmartAccountRelayNonceInvalidatedIterator struct {
	Event *SmartAccountRelayNonceInvalidated // Event containing the contract specifics and raw log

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
func (it *SmartAccountRelayNonceInvalidatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SmartAccountRelayNonceInvalidated)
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
		it.Event = new(SmartAccountRelayNonceInvalidated)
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
func (it *SmartAccountRelayNonceInvalidatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SmartAccountRelayNonceInvalidatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SmartAccountRelayNonceInvalidated represents a RelayNonceInvalidated event raised by the SmartAccount contract.
type SmartAccountRelayNonceInvalidated struct {
	PreviousNonce *big.Int
	NewNonce      *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterRelayNonceInvalidated is a free log retrieval operation binding the contract event 0x288a02a4b7f0dbb6ea5486be82a571b16da580917c1b2e201a141c70ac48eb02.
//
// Solidity: event RelayNonceInvalidated(uint256 previousNonce, uint256 newNonce)
func (_SmartAccount *SmartAccountFilterer) FilterRelayNonceInvalidated(opts *bind.FilterOpts) (*SmartAccountRelayNonceInvalidatedIterator, error) {

	logs, sub, err := _SmartAccount.contract.FilterLogs(opts, "RelayNonceInvalidated")
	if err != nil {
		return nil, err
	}
	return &SmartAccountRelayNonceInvalidatedIterator{contract: _SmartAccount.contract, event: "RelayNonceInvalidated", logs: logs, sub: sub}, nil
}

// WatchRelayNonceInvalidated is a free log subscription operation binding the contract event 0x288a02a4b7f0dbb6ea5486be82a571b16da580917c1b2e201a141c70ac48eb02.
//
// Solidity: event RelayNonceInvalidated(uint256 previousNonce, uint256 newNonce)
func (_SmartAccount *SmartAccountFilterer) WatchRelayNonceInvalidated(opts *bind.WatchOpts, sink chan<- *SmartAccountRelayNonceInvalidated) (event.Subscription, error) {

	logs, sub, err := _SmartAccount.contract.WatchLogs(opts, "RelayNonceInvalidated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SmartAccountRelayNonceInvalidated)
				if err := _SmartAccount.contract.UnpackLog(event, "RelayNonceInvalidated", log); err != nil {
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

// ParseRelayNonceInvalidated is a log parse operation binding the contract event 0x288a02a4b7f0dbb6ea5486be82a571b16da580917c1b2e201a141c70ac48eb02.
//
// Solidity: event RelayNonceInvalidated(uint256 previousNonce, uint256 newNonce)
func (_SmartAccount *SmartAccountFilterer) ParseRelayNonceInvalidated(log types.Log) (*SmartAccountRelayNonceInvalidated, error) {
	event := new(SmartAccountRelayNonceInvalidated)
	if err := _SmartAccount.contract.UnpackLog(event, "RelayNonceInvalidated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SmartAccountRelayedCallIterator is returned from FilterRelayedCall and is used to iterate over the raw logs and unpacked data for RelayedCall events raised by the SmartAccount contract.
type SmartAccountRelayedCallIterator struct {
	Event *SmartAccountRelayedCall // Event containing the contract specifics and raw log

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
func (it *SmartAccountRelayedCallIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SmartAccountRelayedCall)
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
		it.Event = new(SmartAccountRelayedCall)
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
func (it *SmartAccountRelayedCallIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SmartAccountRelayedCallIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SmartAccountRelayedCall represents a RelayedCall event raised by the SmartAccount contract.
type SmartAccountRelayedCall struct {
	Nonce    *big.Int
	Relayer  common.Address
	Target   common.Address
	DataHash [32]byte
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterRelayedCall is a free log retrieval operation binding the contract event 0x8fae522214dec990089919d893d563b1b62da03ef4a8cd5a039a8f22cca066ad.
//
// Solidity: event RelayedCall(uint256 indexed nonce, address indexed relayer, address indexed target, bytes32 dataHash)
func (_SmartAccount *SmartAccountFilterer) FilterRelayedCall(opts *bind.FilterOpts, nonce []*big.Int, relayer []common.Address, target []common.Address) (*SmartAccountRelayedCallIterator, error) {

	var nonceRule []interface{}
	for _, nonceItem := range nonce {
		nonceRule = append(nonceRule, nonceItem)
	}
	var relayerRule []interface{}
	for _, relayerItem := range relayer {
		relayerRule = append(relayerRule, relayerItem)
	}
	var targetRule []interface{}
	for _, targetItem := range target {
		targetRule = append(targetRule, targetItem)
	}

	logs, sub, err := _SmartAccount.contract.FilterLogs(opts, "RelayedCall", nonceRule, relayerRule, targetRule)
	if err != nil {
		return nil, err
	}
	return &SmartAccountRelayedCallIterator{contract: _SmartAccount.contract, event: "RelayedCall", logs: logs, sub: sub}, nil
}

// WatchRelayedCall is a free log subscription operation binding the contract event 0x8fae522214dec990089919d893d563b1b62da03ef4a8cd5a039a8f22cca066ad.
//
// Solidity: event RelayedCall(uint256 indexed nonce, address indexed relayer, address indexed target, bytes32 dataHash)
func (_SmartAccount *SmartAccountFilterer) WatchRelayedCall(opts *bind.WatchOpts, sink chan<- *SmartAccountRelayedCall, nonce []*big.Int, relayer []common.Address, target []common.Address) (event.Subscription, error) {

	var nonceRule []interface{}
	for _, nonceItem := range nonce {
		nonceRule = append(nonceRule, nonceItem)
	}
	var relayerRule []interface{}
	for _, relayerItem := range relayer {
		relayerRule = append(relayerRule, relayerItem)
	}
	var targetRule []interface{}
	for _, targetItem := range target {
		targetRule = append(targetRule, targetItem)
	}

	logs, sub, err := _SmartAccount.contract.WatchLogs(opts, "RelayedCall", nonceRule, relayerRule, targetRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SmartAccountRelayedCall)
				if err := _SmartAccount.contract.UnpackLog(event, "RelayedCall", log); err != nil {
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

// ParseRelayedCall is a log parse operation binding the contract event 0x8fae522214dec990089919d893d563b1b62da03ef4a8cd5a039a8f22cca066ad.
//
// Solidity: event RelayedCall(uint256 indexed nonce, address indexed relayer, address indexed target, bytes32 dataHash)
func (_SmartAccount *SmartAccountFilterer) ParseRelayedCall(log types.Log) (*SmartAccountRelayedCall, error) {
	event := new(SmartAccountRelayedCall)
	if err := _SmartAccount.contract.UnpackLog(event, "RelayedCall", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
