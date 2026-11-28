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

// IDemoExchangeMakerFill is an auto generated low-level Go binding around an user-defined struct.
type IDemoExchangeMakerFill struct {
	Maker        IDemoExchangeOrder
	Signature    []byte
	Shares       *big.Int
	YesPriceTick uint8
}

// IDemoExchangeOrder is an auto generated low-level Go binding around an user-defined struct.
type IDemoExchangeOrder struct {
	Salt          *big.Int
	Maker         common.Address
	TokenId       *big.Int
	Side          uint8
	MakerAmount   *big.Int
	TakerAmount   *big.Int
	Deadline      *big.Int
	MaxFeeRateBps uint16
}

// DemoExchangeMetaData contains all meta data concerning the DemoExchange contract.
var DemoExchangeMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[{\"name\":\"marketRegistry_\",\"type\":\"address\",\"internalType\":\"contractIMarketRegistry\"},{\"name\":\"marketAdmin_\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"operator_\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"smartAccounts_\",\"type\":\"address\",\"internalType\":\"contractISmartAccountRegistry\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"MAX_FEE_RATE_BPS\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint16\",\"internalType\":\"uint16\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"MAX_FILLS\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"ORDER_TYPEHASH\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"SIZE_STEP\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"cancelOrder\",\"inputs\":[{\"name\":\"order\",\"type\":\"tuple\",\"internalType\":\"structIDemoExchange.Order\",\"components\":[{\"name\":\"salt\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"maker\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"tokenId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"side\",\"type\":\"uint8\",\"internalType\":\"uint8\"},{\"name\":\"makerAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"takerAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"deadline\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"maxFeeRateBps\",\"type\":\"uint16\",\"internalType\":\"uint16\"}]}],\"outputs\":[{\"name\":\"orderHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"cancelled\",\"inputs\":[{\"name\":\"orderHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"collateral\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIERC20\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"ctf\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIConditionalTokens\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"eip712Domain\",\"inputs\":[],\"outputs\":[{\"name\":\"fields\",\"type\":\"bytes1\",\"internalType\":\"bytes1\"},{\"name\":\"name\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"version\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"chainId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"verifyingContract\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"salt\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"extensions\",\"type\":\"uint256[]\",\"internalType\":\"uint256[]\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"filledShares\",\"inputs\":[{\"name\":\"orderHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"hashOrder\",\"inputs\":[{\"name\":\"order\",\"type\":\"tuple\",\"internalType\":\"structIDemoExchange.Order\",\"components\":[{\"name\":\"salt\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"maker\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"tokenId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"side\",\"type\":\"uint8\",\"internalType\":\"uint8\"},{\"name\":\"makerAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"takerAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"deadline\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"maxFeeRateBps\",\"type\":\"uint16\",\"internalType\":\"uint16\"}]}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"isMarketRegistered\",\"inputs\":[{\"name\":\"conditionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"marketAdmin\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"marketRegistry\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIMarketRegistry\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"markets\",\"inputs\":[{\"name\":\"conditionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"yesTokenId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"noTokenId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"closeTime\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"feeRateBps\",\"type\":\"uint16\",\"internalType\":\"uint16\"},{\"name\":\"feeReceiver\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"matchOrders\",\"inputs\":[{\"name\":\"conditionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"taker\",\"type\":\"tuple\",\"internalType\":\"structIDemoExchange.Order\",\"components\":[{\"name\":\"salt\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"maker\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"tokenId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"side\",\"type\":\"uint8\",\"internalType\":\"uint8\"},{\"name\":\"makerAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"takerAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"deadline\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"maxFeeRateBps\",\"type\":\"uint16\",\"internalType\":\"uint16\"}]},{\"name\":\"takerSignature\",\"type\":\"bytes\",\"internalType\":\"bytes\"},{\"name\":\"fills\",\"type\":\"tuple[]\",\"internalType\":\"structIDemoExchange.MakerFill[]\",\"components\":[{\"name\":\"maker\",\"type\":\"tuple\",\"internalType\":\"structIDemoExchange.Order\",\"components\":[{\"name\":\"salt\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"maker\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"tokenId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"side\",\"type\":\"uint8\",\"internalType\":\"uint8\"},{\"name\":\"makerAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"takerAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"deadline\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"maxFeeRateBps\",\"type\":\"uint16\",\"internalType\":\"uint16\"}]},{\"name\":\"signature\",\"type\":\"bytes\",\"internalType\":\"bytes\"},{\"name\":\"shares\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"yesPriceTick\",\"type\":\"uint8\",\"internalType\":\"uint8\"}]}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"negRiskAdapter\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractINegRiskAdapter\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"onERC1155BatchReceived\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"\",\"type\":\"uint256[]\",\"internalType\":\"uint256[]\"},{\"name\":\"\",\"type\":\"uint256[]\",\"internalType\":\"uint256[]\"},{\"name\":\"\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes4\",\"internalType\":\"bytes4\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"onERC1155Received\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes4\",\"internalType\":\"bytes4\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"operator\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"positionCollateral\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"registerMarket\",\"inputs\":[{\"name\":\"questionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"feeRateBps\",\"type\":\"uint16\",\"internalType\":\"uint16\"},{\"name\":\"feeReceiver\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"conditionId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"smartAccounts\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractISmartAccountRegistry\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"supportsInterface\",\"inputs\":[{\"name\":\"interfaceId\",\"type\":\"bytes4\",\"internalType\":\"bytes4\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"event\",\"name\":\"EIP712DomainChanged\",\"inputs\":[],\"anonymous\":false},{\"type\":\"event\",\"name\":\"MarketRegistered\",\"inputs\":[{\"name\":\"conditionId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"questionId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"yesTokenId\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"noTokenId\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"closeTime\",\"type\":\"uint64\",\"indexed\":false,\"internalType\":\"uint64\"},{\"name\":\"feeRateBps\",\"type\":\"uint16\",\"indexed\":false,\"internalType\":\"uint16\"},{\"name\":\"feeReceiver\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OrderCancelled\",\"inputs\":[{\"name\":\"orderHash\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"maker\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OrderFill\",\"inputs\":[{\"name\":\"conditionId\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"takerOrderHash\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"makerOrderHash\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"kind\",\"type\":\"uint8\",\"indexed\":false,\"internalType\":\"uint8\"},{\"name\":\"yesPriceTick\",\"type\":\"uint8\",\"indexed\":false,\"internalType\":\"uint8\"},{\"name\":\"shares\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"feeAmount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"FeeExceedsLimit\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"IncompatibleOrders\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidBatchSize\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidConfiguration\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidFill\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidOrder\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidShortString\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidSignature\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"MarketAlreadyRegistered\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"MarketClosed\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"OrderExpired\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"OrderIsCancelled\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"Overfill\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"PriceOutsideLimit\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"StringTooLong\",\"inputs\":[{\"name\":\"str\",\"type\":\"string\",\"internalType\":\"string\"}]},{\"type\":\"error\",\"name\":\"Unauthorized\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"UnknownMarket\",\"inputs\":[]}]",
}

// DemoExchangeABI is the input ABI used to generate the binding from.
// Deprecated: Use DemoExchangeMetaData.ABI instead.
var DemoExchangeABI = DemoExchangeMetaData.ABI

// DemoExchange is an auto generated Go binding around an Ethereum contract.
type DemoExchange struct {
	DemoExchangeCaller     // Read-only binding to the contract
	DemoExchangeTransactor // Write-only binding to the contract
	DemoExchangeFilterer   // Log filterer for contract events
}

// DemoExchangeCaller is an auto generated read-only Go binding around an Ethereum contract.
type DemoExchangeCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// DemoExchangeTransactor is an auto generated write-only Go binding around an Ethereum contract.
type DemoExchangeTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// DemoExchangeFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type DemoExchangeFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// DemoExchangeSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type DemoExchangeSession struct {
	Contract     *DemoExchange     // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// DemoExchangeCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type DemoExchangeCallerSession struct {
	Contract *DemoExchangeCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts       // Call options to use throughout this session
}

// DemoExchangeTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type DemoExchangeTransactorSession struct {
	Contract     *DemoExchangeTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts       // Transaction auth options to use throughout this session
}

// DemoExchangeRaw is an auto generated low-level Go binding around an Ethereum contract.
type DemoExchangeRaw struct {
	Contract *DemoExchange // Generic contract binding to access the raw methods on
}

// DemoExchangeCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type DemoExchangeCallerRaw struct {
	Contract *DemoExchangeCaller // Generic read-only contract binding to access the raw methods on
}

// DemoExchangeTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type DemoExchangeTransactorRaw struct {
	Contract *DemoExchangeTransactor // Generic write-only contract binding to access the raw methods on
}

// NewDemoExchange creates a new instance of DemoExchange, bound to a specific deployed contract.
func NewDemoExchange(address common.Address, backend bind.ContractBackend) (*DemoExchange, error) {
	contract, err := bindDemoExchange(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &DemoExchange{DemoExchangeCaller: DemoExchangeCaller{contract: contract}, DemoExchangeTransactor: DemoExchangeTransactor{contract: contract}, DemoExchangeFilterer: DemoExchangeFilterer{contract: contract}}, nil
}

// NewDemoExchangeCaller creates a new read-only instance of DemoExchange, bound to a specific deployed contract.
func NewDemoExchangeCaller(address common.Address, caller bind.ContractCaller) (*DemoExchangeCaller, error) {
	contract, err := bindDemoExchange(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &DemoExchangeCaller{contract: contract}, nil
}

// NewDemoExchangeTransactor creates a new write-only instance of DemoExchange, bound to a specific deployed contract.
func NewDemoExchangeTransactor(address common.Address, transactor bind.ContractTransactor) (*DemoExchangeTransactor, error) {
	contract, err := bindDemoExchange(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &DemoExchangeTransactor{contract: contract}, nil
}

// NewDemoExchangeFilterer creates a new log filterer instance of DemoExchange, bound to a specific deployed contract.
func NewDemoExchangeFilterer(address common.Address, filterer bind.ContractFilterer) (*DemoExchangeFilterer, error) {
	contract, err := bindDemoExchange(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &DemoExchangeFilterer{contract: contract}, nil
}

// bindDemoExchange binds a generic wrapper to an already deployed contract.
func bindDemoExchange(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := DemoExchangeMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_DemoExchange *DemoExchangeRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _DemoExchange.Contract.DemoExchangeCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_DemoExchange *DemoExchangeRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DemoExchange.Contract.DemoExchangeTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_DemoExchange *DemoExchangeRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _DemoExchange.Contract.DemoExchangeTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_DemoExchange *DemoExchangeCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _DemoExchange.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_DemoExchange *DemoExchangeTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DemoExchange.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_DemoExchange *DemoExchangeTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _DemoExchange.Contract.contract.Transact(opts, method, params...)
}

// MAXFEERATEBPS is a free data retrieval call binding the contract method 0x328467a7.
//
// Solidity: function MAX_FEE_RATE_BPS() view returns(uint16)
func (_DemoExchange *DemoExchangeCaller) MAXFEERATEBPS(opts *bind.CallOpts) (uint16, error) {
	var out []interface{}
	err := _DemoExchange.contract.Call(opts, &out, "MAX_FEE_RATE_BPS")

	if err != nil {
		return *new(uint16), err
	}

	out0 := *abi.ConvertType(out[0], new(uint16)).(*uint16)

	return out0, err

}

// MAXFEERATEBPS is a free data retrieval call binding the contract method 0x328467a7.
//
// Solidity: function MAX_FEE_RATE_BPS() view returns(uint16)
func (_DemoExchange *DemoExchangeSession) MAXFEERATEBPS() (uint16, error) {
	return _DemoExchange.Contract.MAXFEERATEBPS(&_DemoExchange.CallOpts)
}

// MAXFEERATEBPS is a free data retrieval call binding the contract method 0x328467a7.
//
// Solidity: function MAX_FEE_RATE_BPS() view returns(uint16)
func (_DemoExchange *DemoExchangeCallerSession) MAXFEERATEBPS() (uint16, error) {
	return _DemoExchange.Contract.MAXFEERATEBPS(&_DemoExchange.CallOpts)
}

// MAXFILLS is a free data retrieval call binding the contract method 0x2f779805.
//
// Solidity: function MAX_FILLS() view returns(uint256)
func (_DemoExchange *DemoExchangeCaller) MAXFILLS(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _DemoExchange.contract.Call(opts, &out, "MAX_FILLS")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MAXFILLS is a free data retrieval call binding the contract method 0x2f779805.
//
// Solidity: function MAX_FILLS() view returns(uint256)
func (_DemoExchange *DemoExchangeSession) MAXFILLS() (*big.Int, error) {
	return _DemoExchange.Contract.MAXFILLS(&_DemoExchange.CallOpts)
}

// MAXFILLS is a free data retrieval call binding the contract method 0x2f779805.
//
// Solidity: function MAX_FILLS() view returns(uint256)
func (_DemoExchange *DemoExchangeCallerSession) MAXFILLS() (*big.Int, error) {
	return _DemoExchange.Contract.MAXFILLS(&_DemoExchange.CallOpts)
}

// ORDERTYPEHASH is a free data retrieval call binding the contract method 0xf973a209.
//
// Solidity: function ORDER_TYPEHASH() view returns(bytes32)
func (_DemoExchange *DemoExchangeCaller) ORDERTYPEHASH(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _DemoExchange.contract.Call(opts, &out, "ORDER_TYPEHASH")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// ORDERTYPEHASH is a free data retrieval call binding the contract method 0xf973a209.
//
// Solidity: function ORDER_TYPEHASH() view returns(bytes32)
func (_DemoExchange *DemoExchangeSession) ORDERTYPEHASH() ([32]byte, error) {
	return _DemoExchange.Contract.ORDERTYPEHASH(&_DemoExchange.CallOpts)
}

// ORDERTYPEHASH is a free data retrieval call binding the contract method 0xf973a209.
//
// Solidity: function ORDER_TYPEHASH() view returns(bytes32)
func (_DemoExchange *DemoExchangeCallerSession) ORDERTYPEHASH() ([32]byte, error) {
	return _DemoExchange.Contract.ORDERTYPEHASH(&_DemoExchange.CallOpts)
}

// SIZESTEP is a free data retrieval call binding the contract method 0xc980ffb5.
//
// Solidity: function SIZE_STEP() view returns(uint256)
func (_DemoExchange *DemoExchangeCaller) SIZESTEP(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _DemoExchange.contract.Call(opts, &out, "SIZE_STEP")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// SIZESTEP is a free data retrieval call binding the contract method 0xc980ffb5.
//
// Solidity: function SIZE_STEP() view returns(uint256)
func (_DemoExchange *DemoExchangeSession) SIZESTEP() (*big.Int, error) {
	return _DemoExchange.Contract.SIZESTEP(&_DemoExchange.CallOpts)
}

// SIZESTEP is a free data retrieval call binding the contract method 0xc980ffb5.
//
// Solidity: function SIZE_STEP() view returns(uint256)
func (_DemoExchange *DemoExchangeCallerSession) SIZESTEP() (*big.Int, error) {
	return _DemoExchange.Contract.SIZESTEP(&_DemoExchange.CallOpts)
}

// Cancelled is a free data retrieval call binding the contract method 0x2ac12622.
//
// Solidity: function cancelled(bytes32 orderHash) view returns(bool)
func (_DemoExchange *DemoExchangeCaller) Cancelled(opts *bind.CallOpts, orderHash [32]byte) (bool, error) {
	var out []interface{}
	err := _DemoExchange.contract.Call(opts, &out, "cancelled", orderHash)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Cancelled is a free data retrieval call binding the contract method 0x2ac12622.
//
// Solidity: function cancelled(bytes32 orderHash) view returns(bool)
func (_DemoExchange *DemoExchangeSession) Cancelled(orderHash [32]byte) (bool, error) {
	return _DemoExchange.Contract.Cancelled(&_DemoExchange.CallOpts, orderHash)
}

// Cancelled is a free data retrieval call binding the contract method 0x2ac12622.
//
// Solidity: function cancelled(bytes32 orderHash) view returns(bool)
func (_DemoExchange *DemoExchangeCallerSession) Cancelled(orderHash [32]byte) (bool, error) {
	return _DemoExchange.Contract.Cancelled(&_DemoExchange.CallOpts, orderHash)
}

// Collateral is a free data retrieval call binding the contract method 0xd8dfeb45.
//
// Solidity: function collateral() view returns(address)
func (_DemoExchange *DemoExchangeCaller) Collateral(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DemoExchange.contract.Call(opts, &out, "collateral")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Collateral is a free data retrieval call binding the contract method 0xd8dfeb45.
//
// Solidity: function collateral() view returns(address)
func (_DemoExchange *DemoExchangeSession) Collateral() (common.Address, error) {
	return _DemoExchange.Contract.Collateral(&_DemoExchange.CallOpts)
}

// Collateral is a free data retrieval call binding the contract method 0xd8dfeb45.
//
// Solidity: function collateral() view returns(address)
func (_DemoExchange *DemoExchangeCallerSession) Collateral() (common.Address, error) {
	return _DemoExchange.Contract.Collateral(&_DemoExchange.CallOpts)
}

// Ctf is a free data retrieval call binding the contract method 0x22a9339f.
//
// Solidity: function ctf() view returns(address)
func (_DemoExchange *DemoExchangeCaller) Ctf(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DemoExchange.contract.Call(opts, &out, "ctf")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Ctf is a free data retrieval call binding the contract method 0x22a9339f.
//
// Solidity: function ctf() view returns(address)
func (_DemoExchange *DemoExchangeSession) Ctf() (common.Address, error) {
	return _DemoExchange.Contract.Ctf(&_DemoExchange.CallOpts)
}

// Ctf is a free data retrieval call binding the contract method 0x22a9339f.
//
// Solidity: function ctf() view returns(address)
func (_DemoExchange *DemoExchangeCallerSession) Ctf() (common.Address, error) {
	return _DemoExchange.Contract.Ctf(&_DemoExchange.CallOpts)
}

// Eip712Domain is a free data retrieval call binding the contract method 0x84b0196e.
//
// Solidity: function eip712Domain() view returns(bytes1 fields, string name, string version, uint256 chainId, address verifyingContract, bytes32 salt, uint256[] extensions)
func (_DemoExchange *DemoExchangeCaller) Eip712Domain(opts *bind.CallOpts) (struct {
	Fields            [1]byte
	Name              string
	Version           string
	ChainId           *big.Int
	VerifyingContract common.Address
	Salt              [32]byte
	Extensions        []*big.Int
}, error) {
	var out []interface{}
	err := _DemoExchange.contract.Call(opts, &out, "eip712Domain")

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
func (_DemoExchange *DemoExchangeSession) Eip712Domain() (struct {
	Fields            [1]byte
	Name              string
	Version           string
	ChainId           *big.Int
	VerifyingContract common.Address
	Salt              [32]byte
	Extensions        []*big.Int
}, error) {
	return _DemoExchange.Contract.Eip712Domain(&_DemoExchange.CallOpts)
}

// Eip712Domain is a free data retrieval call binding the contract method 0x84b0196e.
//
// Solidity: function eip712Domain() view returns(bytes1 fields, string name, string version, uint256 chainId, address verifyingContract, bytes32 salt, uint256[] extensions)
func (_DemoExchange *DemoExchangeCallerSession) Eip712Domain() (struct {
	Fields            [1]byte
	Name              string
	Version           string
	ChainId           *big.Int
	VerifyingContract common.Address
	Salt              [32]byte
	Extensions        []*big.Int
}, error) {
	return _DemoExchange.Contract.Eip712Domain(&_DemoExchange.CallOpts)
}

// FilledShares is a free data retrieval call binding the contract method 0xeef914d5.
//
// Solidity: function filledShares(bytes32 orderHash) view returns(uint256)
func (_DemoExchange *DemoExchangeCaller) FilledShares(opts *bind.CallOpts, orderHash [32]byte) (*big.Int, error) {
	var out []interface{}
	err := _DemoExchange.contract.Call(opts, &out, "filledShares", orderHash)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// FilledShares is a free data retrieval call binding the contract method 0xeef914d5.
//
// Solidity: function filledShares(bytes32 orderHash) view returns(uint256)
func (_DemoExchange *DemoExchangeSession) FilledShares(orderHash [32]byte) (*big.Int, error) {
	return _DemoExchange.Contract.FilledShares(&_DemoExchange.CallOpts, orderHash)
}

// FilledShares is a free data retrieval call binding the contract method 0xeef914d5.
//
// Solidity: function filledShares(bytes32 orderHash) view returns(uint256)
func (_DemoExchange *DemoExchangeCallerSession) FilledShares(orderHash [32]byte) (*big.Int, error) {
	return _DemoExchange.Contract.FilledShares(&_DemoExchange.CallOpts, orderHash)
}

// HashOrder is a free data retrieval call binding the contract method 0x07badfa4.
//
// Solidity: function hashOrder((uint256,address,uint256,uint8,uint256,uint256,uint256,uint16) order) view returns(bytes32)
func (_DemoExchange *DemoExchangeCaller) HashOrder(opts *bind.CallOpts, order IDemoExchangeOrder) ([32]byte, error) {
	var out []interface{}
	err := _DemoExchange.contract.Call(opts, &out, "hashOrder", order)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// HashOrder is a free data retrieval call binding the contract method 0x07badfa4.
//
// Solidity: function hashOrder((uint256,address,uint256,uint8,uint256,uint256,uint256,uint16) order) view returns(bytes32)
func (_DemoExchange *DemoExchangeSession) HashOrder(order IDemoExchangeOrder) ([32]byte, error) {
	return _DemoExchange.Contract.HashOrder(&_DemoExchange.CallOpts, order)
}

// HashOrder is a free data retrieval call binding the contract method 0x07badfa4.
//
// Solidity: function hashOrder((uint256,address,uint256,uint8,uint256,uint256,uint256,uint16) order) view returns(bytes32)
func (_DemoExchange *DemoExchangeCallerSession) HashOrder(order IDemoExchangeOrder) ([32]byte, error) {
	return _DemoExchange.Contract.HashOrder(&_DemoExchange.CallOpts, order)
}

// IsMarketRegistered is a free data retrieval call binding the contract method 0x385ec17e.
//
// Solidity: function isMarketRegistered(bytes32 conditionId) view returns(bool)
func (_DemoExchange *DemoExchangeCaller) IsMarketRegistered(opts *bind.CallOpts, conditionId [32]byte) (bool, error) {
	var out []interface{}
	err := _DemoExchange.contract.Call(opts, &out, "isMarketRegistered", conditionId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsMarketRegistered is a free data retrieval call binding the contract method 0x385ec17e.
//
// Solidity: function isMarketRegistered(bytes32 conditionId) view returns(bool)
func (_DemoExchange *DemoExchangeSession) IsMarketRegistered(conditionId [32]byte) (bool, error) {
	return _DemoExchange.Contract.IsMarketRegistered(&_DemoExchange.CallOpts, conditionId)
}

// IsMarketRegistered is a free data retrieval call binding the contract method 0x385ec17e.
//
// Solidity: function isMarketRegistered(bytes32 conditionId) view returns(bool)
func (_DemoExchange *DemoExchangeCallerSession) IsMarketRegistered(conditionId [32]byte) (bool, error) {
	return _DemoExchange.Contract.IsMarketRegistered(&_DemoExchange.CallOpts, conditionId)
}

// MarketAdmin is a free data retrieval call binding the contract method 0x0592bdc8.
//
// Solidity: function marketAdmin() view returns(address)
func (_DemoExchange *DemoExchangeCaller) MarketAdmin(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DemoExchange.contract.Call(opts, &out, "marketAdmin")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// MarketAdmin is a free data retrieval call binding the contract method 0x0592bdc8.
//
// Solidity: function marketAdmin() view returns(address)
func (_DemoExchange *DemoExchangeSession) MarketAdmin() (common.Address, error) {
	return _DemoExchange.Contract.MarketAdmin(&_DemoExchange.CallOpts)
}

// MarketAdmin is a free data retrieval call binding the contract method 0x0592bdc8.
//
// Solidity: function marketAdmin() view returns(address)
func (_DemoExchange *DemoExchangeCallerSession) MarketAdmin() (common.Address, error) {
	return _DemoExchange.Contract.MarketAdmin(&_DemoExchange.CallOpts)
}

// MarketRegistry is a free data retrieval call binding the contract method 0xecb96fe6.
//
// Solidity: function marketRegistry() view returns(address)
func (_DemoExchange *DemoExchangeCaller) MarketRegistry(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DemoExchange.contract.Call(opts, &out, "marketRegistry")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// MarketRegistry is a free data retrieval call binding the contract method 0xecb96fe6.
//
// Solidity: function marketRegistry() view returns(address)
func (_DemoExchange *DemoExchangeSession) MarketRegistry() (common.Address, error) {
	return _DemoExchange.Contract.MarketRegistry(&_DemoExchange.CallOpts)
}

// MarketRegistry is a free data retrieval call binding the contract method 0xecb96fe6.
//
// Solidity: function marketRegistry() view returns(address)
func (_DemoExchange *DemoExchangeCallerSession) MarketRegistry() (common.Address, error) {
	return _DemoExchange.Contract.MarketRegistry(&_DemoExchange.CallOpts)
}

// Markets is a free data retrieval call binding the contract method 0x7564912b.
//
// Solidity: function markets(bytes32 conditionId) view returns(uint256 yesTokenId, uint256 noTokenId, uint64 closeTime, uint16 feeRateBps, address feeReceiver)
func (_DemoExchange *DemoExchangeCaller) Markets(opts *bind.CallOpts, conditionId [32]byte) (struct {
	YesTokenId  *big.Int
	NoTokenId   *big.Int
	CloseTime   uint64
	FeeRateBps  uint16
	FeeReceiver common.Address
}, error) {
	var out []interface{}
	err := _DemoExchange.contract.Call(opts, &out, "markets", conditionId)

	outstruct := new(struct {
		YesTokenId  *big.Int
		NoTokenId   *big.Int
		CloseTime   uint64
		FeeRateBps  uint16
		FeeReceiver common.Address
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.YesTokenId = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.NoTokenId = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.CloseTime = *abi.ConvertType(out[2], new(uint64)).(*uint64)
	outstruct.FeeRateBps = *abi.ConvertType(out[3], new(uint16)).(*uint16)
	outstruct.FeeReceiver = *abi.ConvertType(out[4], new(common.Address)).(*common.Address)

	return *outstruct, err

}

// Markets is a free data retrieval call binding the contract method 0x7564912b.
//
// Solidity: function markets(bytes32 conditionId) view returns(uint256 yesTokenId, uint256 noTokenId, uint64 closeTime, uint16 feeRateBps, address feeReceiver)
func (_DemoExchange *DemoExchangeSession) Markets(conditionId [32]byte) (struct {
	YesTokenId  *big.Int
	NoTokenId   *big.Int
	CloseTime   uint64
	FeeRateBps  uint16
	FeeReceiver common.Address
}, error) {
	return _DemoExchange.Contract.Markets(&_DemoExchange.CallOpts, conditionId)
}

// Markets is a free data retrieval call binding the contract method 0x7564912b.
//
// Solidity: function markets(bytes32 conditionId) view returns(uint256 yesTokenId, uint256 noTokenId, uint64 closeTime, uint16 feeRateBps, address feeReceiver)
func (_DemoExchange *DemoExchangeCallerSession) Markets(conditionId [32]byte) (struct {
	YesTokenId  *big.Int
	NoTokenId   *big.Int
	CloseTime   uint64
	FeeRateBps  uint16
	FeeReceiver common.Address
}, error) {
	return _DemoExchange.Contract.Markets(&_DemoExchange.CallOpts, conditionId)
}

// NegRiskAdapter is a free data retrieval call binding the contract method 0xf6ef95a1.
//
// Solidity: function negRiskAdapter() view returns(address)
func (_DemoExchange *DemoExchangeCaller) NegRiskAdapter(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DemoExchange.contract.Call(opts, &out, "negRiskAdapter")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// NegRiskAdapter is a free data retrieval call binding the contract method 0xf6ef95a1.
//
// Solidity: function negRiskAdapter() view returns(address)
func (_DemoExchange *DemoExchangeSession) NegRiskAdapter() (common.Address, error) {
	return _DemoExchange.Contract.NegRiskAdapter(&_DemoExchange.CallOpts)
}

// NegRiskAdapter is a free data retrieval call binding the contract method 0xf6ef95a1.
//
// Solidity: function negRiskAdapter() view returns(address)
func (_DemoExchange *DemoExchangeCallerSession) NegRiskAdapter() (common.Address, error) {
	return _DemoExchange.Contract.NegRiskAdapter(&_DemoExchange.CallOpts)
}

// Operator is a free data retrieval call binding the contract method 0x570ca735.
//
// Solidity: function operator() view returns(address)
func (_DemoExchange *DemoExchangeCaller) Operator(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DemoExchange.contract.Call(opts, &out, "operator")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Operator is a free data retrieval call binding the contract method 0x570ca735.
//
// Solidity: function operator() view returns(address)
func (_DemoExchange *DemoExchangeSession) Operator() (common.Address, error) {
	return _DemoExchange.Contract.Operator(&_DemoExchange.CallOpts)
}

// Operator is a free data retrieval call binding the contract method 0x570ca735.
//
// Solidity: function operator() view returns(address)
func (_DemoExchange *DemoExchangeCallerSession) Operator() (common.Address, error) {
	return _DemoExchange.Contract.Operator(&_DemoExchange.CallOpts)
}

// PositionCollateral is a free data retrieval call binding the contract method 0xe380420d.
//
// Solidity: function positionCollateral() view returns(address)
func (_DemoExchange *DemoExchangeCaller) PositionCollateral(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DemoExchange.contract.Call(opts, &out, "positionCollateral")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PositionCollateral is a free data retrieval call binding the contract method 0xe380420d.
//
// Solidity: function positionCollateral() view returns(address)
func (_DemoExchange *DemoExchangeSession) PositionCollateral() (common.Address, error) {
	return _DemoExchange.Contract.PositionCollateral(&_DemoExchange.CallOpts)
}

// PositionCollateral is a free data retrieval call binding the contract method 0xe380420d.
//
// Solidity: function positionCollateral() view returns(address)
func (_DemoExchange *DemoExchangeCallerSession) PositionCollateral() (common.Address, error) {
	return _DemoExchange.Contract.PositionCollateral(&_DemoExchange.CallOpts)
}

// SmartAccounts is a free data retrieval call binding the contract method 0x69aa7d3c.
//
// Solidity: function smartAccounts() view returns(address)
func (_DemoExchange *DemoExchangeCaller) SmartAccounts(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DemoExchange.contract.Call(opts, &out, "smartAccounts")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// SmartAccounts is a free data retrieval call binding the contract method 0x69aa7d3c.
//
// Solidity: function smartAccounts() view returns(address)
func (_DemoExchange *DemoExchangeSession) SmartAccounts() (common.Address, error) {
	return _DemoExchange.Contract.SmartAccounts(&_DemoExchange.CallOpts)
}

// SmartAccounts is a free data retrieval call binding the contract method 0x69aa7d3c.
//
// Solidity: function smartAccounts() view returns(address)
func (_DemoExchange *DemoExchangeCallerSession) SmartAccounts() (common.Address, error) {
	return _DemoExchange.Contract.SmartAccounts(&_DemoExchange.CallOpts)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_DemoExchange *DemoExchangeCaller) SupportsInterface(opts *bind.CallOpts, interfaceId [4]byte) (bool, error) {
	var out []interface{}
	err := _DemoExchange.contract.Call(opts, &out, "supportsInterface", interfaceId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_DemoExchange *DemoExchangeSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _DemoExchange.Contract.SupportsInterface(&_DemoExchange.CallOpts, interfaceId)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_DemoExchange *DemoExchangeCallerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _DemoExchange.Contract.SupportsInterface(&_DemoExchange.CallOpts, interfaceId)
}

// CancelOrder is a paid mutator transaction binding the contract method 0xcd1ddd71.
//
// Solidity: function cancelOrder((uint256,address,uint256,uint8,uint256,uint256,uint256,uint16) order) returns(bytes32 orderHash)
func (_DemoExchange *DemoExchangeTransactor) CancelOrder(opts *bind.TransactOpts, order IDemoExchangeOrder) (*types.Transaction, error) {
	return _DemoExchange.contract.Transact(opts, "cancelOrder", order)
}

// CancelOrder is a paid mutator transaction binding the contract method 0xcd1ddd71.
//
// Solidity: function cancelOrder((uint256,address,uint256,uint8,uint256,uint256,uint256,uint16) order) returns(bytes32 orderHash)
func (_DemoExchange *DemoExchangeSession) CancelOrder(order IDemoExchangeOrder) (*types.Transaction, error) {
	return _DemoExchange.Contract.CancelOrder(&_DemoExchange.TransactOpts, order)
}

// CancelOrder is a paid mutator transaction binding the contract method 0xcd1ddd71.
//
// Solidity: function cancelOrder((uint256,address,uint256,uint8,uint256,uint256,uint256,uint16) order) returns(bytes32 orderHash)
func (_DemoExchange *DemoExchangeTransactorSession) CancelOrder(order IDemoExchangeOrder) (*types.Transaction, error) {
	return _DemoExchange.Contract.CancelOrder(&_DemoExchange.TransactOpts, order)
}

// MatchOrders is a paid mutator transaction binding the contract method 0x5fd8df21.
//
// Solidity: function matchOrders(bytes32 conditionId, (uint256,address,uint256,uint8,uint256,uint256,uint256,uint16) taker, bytes takerSignature, ((uint256,address,uint256,uint8,uint256,uint256,uint256,uint16),bytes,uint256,uint8)[] fills) returns()
func (_DemoExchange *DemoExchangeTransactor) MatchOrders(opts *bind.TransactOpts, conditionId [32]byte, taker IDemoExchangeOrder, takerSignature []byte, fills []IDemoExchangeMakerFill) (*types.Transaction, error) {
	return _DemoExchange.contract.Transact(opts, "matchOrders", conditionId, taker, takerSignature, fills)
}

// MatchOrders is a paid mutator transaction binding the contract method 0x5fd8df21.
//
// Solidity: function matchOrders(bytes32 conditionId, (uint256,address,uint256,uint8,uint256,uint256,uint256,uint16) taker, bytes takerSignature, ((uint256,address,uint256,uint8,uint256,uint256,uint256,uint16),bytes,uint256,uint8)[] fills) returns()
func (_DemoExchange *DemoExchangeSession) MatchOrders(conditionId [32]byte, taker IDemoExchangeOrder, takerSignature []byte, fills []IDemoExchangeMakerFill) (*types.Transaction, error) {
	return _DemoExchange.Contract.MatchOrders(&_DemoExchange.TransactOpts, conditionId, taker, takerSignature, fills)
}

// MatchOrders is a paid mutator transaction binding the contract method 0x5fd8df21.
//
// Solidity: function matchOrders(bytes32 conditionId, (uint256,address,uint256,uint8,uint256,uint256,uint256,uint16) taker, bytes takerSignature, ((uint256,address,uint256,uint8,uint256,uint256,uint256,uint16),bytes,uint256,uint8)[] fills) returns()
func (_DemoExchange *DemoExchangeTransactorSession) MatchOrders(conditionId [32]byte, taker IDemoExchangeOrder, takerSignature []byte, fills []IDemoExchangeMakerFill) (*types.Transaction, error) {
	return _DemoExchange.Contract.MatchOrders(&_DemoExchange.TransactOpts, conditionId, taker, takerSignature, fills)
}

// OnERC1155BatchReceived is a paid mutator transaction binding the contract method 0xbc197c81.
//
// Solidity: function onERC1155BatchReceived(address , address , uint256[] , uint256[] , bytes ) returns(bytes4)
func (_DemoExchange *DemoExchangeTransactor) OnERC1155BatchReceived(opts *bind.TransactOpts, arg0 common.Address, arg1 common.Address, arg2 []*big.Int, arg3 []*big.Int, arg4 []byte) (*types.Transaction, error) {
	return _DemoExchange.contract.Transact(opts, "onERC1155BatchReceived", arg0, arg1, arg2, arg3, arg4)
}

// OnERC1155BatchReceived is a paid mutator transaction binding the contract method 0xbc197c81.
//
// Solidity: function onERC1155BatchReceived(address , address , uint256[] , uint256[] , bytes ) returns(bytes4)
func (_DemoExchange *DemoExchangeSession) OnERC1155BatchReceived(arg0 common.Address, arg1 common.Address, arg2 []*big.Int, arg3 []*big.Int, arg4 []byte) (*types.Transaction, error) {
	return _DemoExchange.Contract.OnERC1155BatchReceived(&_DemoExchange.TransactOpts, arg0, arg1, arg2, arg3, arg4)
}

// OnERC1155BatchReceived is a paid mutator transaction binding the contract method 0xbc197c81.
//
// Solidity: function onERC1155BatchReceived(address , address , uint256[] , uint256[] , bytes ) returns(bytes4)
func (_DemoExchange *DemoExchangeTransactorSession) OnERC1155BatchReceived(arg0 common.Address, arg1 common.Address, arg2 []*big.Int, arg3 []*big.Int, arg4 []byte) (*types.Transaction, error) {
	return _DemoExchange.Contract.OnERC1155BatchReceived(&_DemoExchange.TransactOpts, arg0, arg1, arg2, arg3, arg4)
}

// OnERC1155Received is a paid mutator transaction binding the contract method 0xf23a6e61.
//
// Solidity: function onERC1155Received(address , address , uint256 , uint256 , bytes ) returns(bytes4)
func (_DemoExchange *DemoExchangeTransactor) OnERC1155Received(opts *bind.TransactOpts, arg0 common.Address, arg1 common.Address, arg2 *big.Int, arg3 *big.Int, arg4 []byte) (*types.Transaction, error) {
	return _DemoExchange.contract.Transact(opts, "onERC1155Received", arg0, arg1, arg2, arg3, arg4)
}

// OnERC1155Received is a paid mutator transaction binding the contract method 0xf23a6e61.
//
// Solidity: function onERC1155Received(address , address , uint256 , uint256 , bytes ) returns(bytes4)
func (_DemoExchange *DemoExchangeSession) OnERC1155Received(arg0 common.Address, arg1 common.Address, arg2 *big.Int, arg3 *big.Int, arg4 []byte) (*types.Transaction, error) {
	return _DemoExchange.Contract.OnERC1155Received(&_DemoExchange.TransactOpts, arg0, arg1, arg2, arg3, arg4)
}

// OnERC1155Received is a paid mutator transaction binding the contract method 0xf23a6e61.
//
// Solidity: function onERC1155Received(address , address , uint256 , uint256 , bytes ) returns(bytes4)
func (_DemoExchange *DemoExchangeTransactorSession) OnERC1155Received(arg0 common.Address, arg1 common.Address, arg2 *big.Int, arg3 *big.Int, arg4 []byte) (*types.Transaction, error) {
	return _DemoExchange.Contract.OnERC1155Received(&_DemoExchange.TransactOpts, arg0, arg1, arg2, arg3, arg4)
}

// RegisterMarket is a paid mutator transaction binding the contract method 0x7cb8ae01.
//
// Solidity: function registerMarket(bytes32 questionId, uint16 feeRateBps, address feeReceiver) returns(bytes32 conditionId)
func (_DemoExchange *DemoExchangeTransactor) RegisterMarket(opts *bind.TransactOpts, questionId [32]byte, feeRateBps uint16, feeReceiver common.Address) (*types.Transaction, error) {
	return _DemoExchange.contract.Transact(opts, "registerMarket", questionId, feeRateBps, feeReceiver)
}

// RegisterMarket is a paid mutator transaction binding the contract method 0x7cb8ae01.
//
// Solidity: function registerMarket(bytes32 questionId, uint16 feeRateBps, address feeReceiver) returns(bytes32 conditionId)
func (_DemoExchange *DemoExchangeSession) RegisterMarket(questionId [32]byte, feeRateBps uint16, feeReceiver common.Address) (*types.Transaction, error) {
	return _DemoExchange.Contract.RegisterMarket(&_DemoExchange.TransactOpts, questionId, feeRateBps, feeReceiver)
}

// RegisterMarket is a paid mutator transaction binding the contract method 0x7cb8ae01.
//
// Solidity: function registerMarket(bytes32 questionId, uint16 feeRateBps, address feeReceiver) returns(bytes32 conditionId)
func (_DemoExchange *DemoExchangeTransactorSession) RegisterMarket(questionId [32]byte, feeRateBps uint16, feeReceiver common.Address) (*types.Transaction, error) {
	return _DemoExchange.Contract.RegisterMarket(&_DemoExchange.TransactOpts, questionId, feeRateBps, feeReceiver)
}

// DemoExchangeEIP712DomainChangedIterator is returned from FilterEIP712DomainChanged and is used to iterate over the raw logs and unpacked data for EIP712DomainChanged events raised by the DemoExchange contract.
type DemoExchangeEIP712DomainChangedIterator struct {
	Event *DemoExchangeEIP712DomainChanged // Event containing the contract specifics and raw log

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
func (it *DemoExchangeEIP712DomainChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DemoExchangeEIP712DomainChanged)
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
		it.Event = new(DemoExchangeEIP712DomainChanged)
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
func (it *DemoExchangeEIP712DomainChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DemoExchangeEIP712DomainChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DemoExchangeEIP712DomainChanged represents a EIP712DomainChanged event raised by the DemoExchange contract.
type DemoExchangeEIP712DomainChanged struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterEIP712DomainChanged is a free log retrieval operation binding the contract event 0x0a6387c9ea3628b88a633bb4f3b151770f70085117a15f9bf3787cda53f13d31.
//
// Solidity: event EIP712DomainChanged()
func (_DemoExchange *DemoExchangeFilterer) FilterEIP712DomainChanged(opts *bind.FilterOpts) (*DemoExchangeEIP712DomainChangedIterator, error) {

	logs, sub, err := _DemoExchange.contract.FilterLogs(opts, "EIP712DomainChanged")
	if err != nil {
		return nil, err
	}
	return &DemoExchangeEIP712DomainChangedIterator{contract: _DemoExchange.contract, event: "EIP712DomainChanged", logs: logs, sub: sub}, nil
}

// WatchEIP712DomainChanged is a free log subscription operation binding the contract event 0x0a6387c9ea3628b88a633bb4f3b151770f70085117a15f9bf3787cda53f13d31.
//
// Solidity: event EIP712DomainChanged()
func (_DemoExchange *DemoExchangeFilterer) WatchEIP712DomainChanged(opts *bind.WatchOpts, sink chan<- *DemoExchangeEIP712DomainChanged) (event.Subscription, error) {

	logs, sub, err := _DemoExchange.contract.WatchLogs(opts, "EIP712DomainChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DemoExchangeEIP712DomainChanged)
				if err := _DemoExchange.contract.UnpackLog(event, "EIP712DomainChanged", log); err != nil {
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
func (_DemoExchange *DemoExchangeFilterer) ParseEIP712DomainChanged(log types.Log) (*DemoExchangeEIP712DomainChanged, error) {
	event := new(DemoExchangeEIP712DomainChanged)
	if err := _DemoExchange.contract.UnpackLog(event, "EIP712DomainChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DemoExchangeMarketRegisteredIterator is returned from FilterMarketRegistered and is used to iterate over the raw logs and unpacked data for MarketRegistered events raised by the DemoExchange contract.
type DemoExchangeMarketRegisteredIterator struct {
	Event *DemoExchangeMarketRegistered // Event containing the contract specifics and raw log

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
func (it *DemoExchangeMarketRegisteredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DemoExchangeMarketRegistered)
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
		it.Event = new(DemoExchangeMarketRegistered)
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
func (it *DemoExchangeMarketRegisteredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DemoExchangeMarketRegisteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DemoExchangeMarketRegistered represents a MarketRegistered event raised by the DemoExchange contract.
type DemoExchangeMarketRegistered struct {
	ConditionId [32]byte
	QuestionId  [32]byte
	YesTokenId  *big.Int
	NoTokenId   *big.Int
	CloseTime   uint64
	FeeRateBps  uint16
	FeeReceiver common.Address
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterMarketRegistered is a free log retrieval operation binding the contract event 0xa6fe65996ecd4bc2de0e72652d23c2c72afbbde8a7409bc041a6ad385bd6cf3d.
//
// Solidity: event MarketRegistered(bytes32 indexed conditionId, bytes32 indexed questionId, uint256 yesTokenId, uint256 noTokenId, uint64 closeTime, uint16 feeRateBps, address feeReceiver)
func (_DemoExchange *DemoExchangeFilterer) FilterMarketRegistered(opts *bind.FilterOpts, conditionId [][32]byte, questionId [][32]byte) (*DemoExchangeMarketRegisteredIterator, error) {

	var conditionIdRule []interface{}
	for _, conditionIdItem := range conditionId {
		conditionIdRule = append(conditionIdRule, conditionIdItem)
	}
	var questionIdRule []interface{}
	for _, questionIdItem := range questionId {
		questionIdRule = append(questionIdRule, questionIdItem)
	}

	logs, sub, err := _DemoExchange.contract.FilterLogs(opts, "MarketRegistered", conditionIdRule, questionIdRule)
	if err != nil {
		return nil, err
	}
	return &DemoExchangeMarketRegisteredIterator{contract: _DemoExchange.contract, event: "MarketRegistered", logs: logs, sub: sub}, nil
}

// WatchMarketRegistered is a free log subscription operation binding the contract event 0xa6fe65996ecd4bc2de0e72652d23c2c72afbbde8a7409bc041a6ad385bd6cf3d.
//
// Solidity: event MarketRegistered(bytes32 indexed conditionId, bytes32 indexed questionId, uint256 yesTokenId, uint256 noTokenId, uint64 closeTime, uint16 feeRateBps, address feeReceiver)
func (_DemoExchange *DemoExchangeFilterer) WatchMarketRegistered(opts *bind.WatchOpts, sink chan<- *DemoExchangeMarketRegistered, conditionId [][32]byte, questionId [][32]byte) (event.Subscription, error) {

	var conditionIdRule []interface{}
	for _, conditionIdItem := range conditionId {
		conditionIdRule = append(conditionIdRule, conditionIdItem)
	}
	var questionIdRule []interface{}
	for _, questionIdItem := range questionId {
		questionIdRule = append(questionIdRule, questionIdItem)
	}

	logs, sub, err := _DemoExchange.contract.WatchLogs(opts, "MarketRegistered", conditionIdRule, questionIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DemoExchangeMarketRegistered)
				if err := _DemoExchange.contract.UnpackLog(event, "MarketRegistered", log); err != nil {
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

// ParseMarketRegistered is a log parse operation binding the contract event 0xa6fe65996ecd4bc2de0e72652d23c2c72afbbde8a7409bc041a6ad385bd6cf3d.
//
// Solidity: event MarketRegistered(bytes32 indexed conditionId, bytes32 indexed questionId, uint256 yesTokenId, uint256 noTokenId, uint64 closeTime, uint16 feeRateBps, address feeReceiver)
func (_DemoExchange *DemoExchangeFilterer) ParseMarketRegistered(log types.Log) (*DemoExchangeMarketRegistered, error) {
	event := new(DemoExchangeMarketRegistered)
	if err := _DemoExchange.contract.UnpackLog(event, "MarketRegistered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DemoExchangeOrderCancelledIterator is returned from FilterOrderCancelled and is used to iterate over the raw logs and unpacked data for OrderCancelled events raised by the DemoExchange contract.
type DemoExchangeOrderCancelledIterator struct {
	Event *DemoExchangeOrderCancelled // Event containing the contract specifics and raw log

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
func (it *DemoExchangeOrderCancelledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DemoExchangeOrderCancelled)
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
		it.Event = new(DemoExchangeOrderCancelled)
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
func (it *DemoExchangeOrderCancelledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DemoExchangeOrderCancelledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DemoExchangeOrderCancelled represents a OrderCancelled event raised by the DemoExchange contract.
type DemoExchangeOrderCancelled struct {
	OrderHash [32]byte
	Maker     common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterOrderCancelled is a free log retrieval operation binding the contract event 0xa6eb7cdc219e1518ced964e9a34e61d68a94e4f1569db3e84256ba981ba52753.
//
// Solidity: event OrderCancelled(bytes32 indexed orderHash, address indexed maker)
func (_DemoExchange *DemoExchangeFilterer) FilterOrderCancelled(opts *bind.FilterOpts, orderHash [][32]byte, maker []common.Address) (*DemoExchangeOrderCancelledIterator, error) {

	var orderHashRule []interface{}
	for _, orderHashItem := range orderHash {
		orderHashRule = append(orderHashRule, orderHashItem)
	}
	var makerRule []interface{}
	for _, makerItem := range maker {
		makerRule = append(makerRule, makerItem)
	}

	logs, sub, err := _DemoExchange.contract.FilterLogs(opts, "OrderCancelled", orderHashRule, makerRule)
	if err != nil {
		return nil, err
	}
	return &DemoExchangeOrderCancelledIterator{contract: _DemoExchange.contract, event: "OrderCancelled", logs: logs, sub: sub}, nil
}

// WatchOrderCancelled is a free log subscription operation binding the contract event 0xa6eb7cdc219e1518ced964e9a34e61d68a94e4f1569db3e84256ba981ba52753.
//
// Solidity: event OrderCancelled(bytes32 indexed orderHash, address indexed maker)
func (_DemoExchange *DemoExchangeFilterer) WatchOrderCancelled(opts *bind.WatchOpts, sink chan<- *DemoExchangeOrderCancelled, orderHash [][32]byte, maker []common.Address) (event.Subscription, error) {

	var orderHashRule []interface{}
	for _, orderHashItem := range orderHash {
		orderHashRule = append(orderHashRule, orderHashItem)
	}
	var makerRule []interface{}
	for _, makerItem := range maker {
		makerRule = append(makerRule, makerItem)
	}

	logs, sub, err := _DemoExchange.contract.WatchLogs(opts, "OrderCancelled", orderHashRule, makerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DemoExchangeOrderCancelled)
				if err := _DemoExchange.contract.UnpackLog(event, "OrderCancelled", log); err != nil {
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

// ParseOrderCancelled is a log parse operation binding the contract event 0xa6eb7cdc219e1518ced964e9a34e61d68a94e4f1569db3e84256ba981ba52753.
//
// Solidity: event OrderCancelled(bytes32 indexed orderHash, address indexed maker)
func (_DemoExchange *DemoExchangeFilterer) ParseOrderCancelled(log types.Log) (*DemoExchangeOrderCancelled, error) {
	event := new(DemoExchangeOrderCancelled)
	if err := _DemoExchange.contract.UnpackLog(event, "OrderCancelled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DemoExchangeOrderFillIterator is returned from FilterOrderFill and is used to iterate over the raw logs and unpacked data for OrderFill events raised by the DemoExchange contract.
type DemoExchangeOrderFillIterator struct {
	Event *DemoExchangeOrderFill // Event containing the contract specifics and raw log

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
func (it *DemoExchangeOrderFillIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DemoExchangeOrderFill)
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
		it.Event = new(DemoExchangeOrderFill)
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
func (it *DemoExchangeOrderFillIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DemoExchangeOrderFillIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DemoExchangeOrderFill represents a OrderFill event raised by the DemoExchange contract.
type DemoExchangeOrderFill struct {
	ConditionId    [32]byte
	TakerOrderHash [32]byte
	MakerOrderHash [32]byte
	Kind           uint8
	YesPriceTick   uint8
	Shares         *big.Int
	FeeAmount      *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterOrderFill is a free log retrieval operation binding the contract event 0x12f54b5dd7edc4bc1a017cdf7768b549acac093865650bcae14d43e566d96222.
//
// Solidity: event OrderFill(bytes32 indexed conditionId, bytes32 indexed takerOrderHash, bytes32 indexed makerOrderHash, uint8 kind, uint8 yesPriceTick, uint256 shares, uint256 feeAmount)
func (_DemoExchange *DemoExchangeFilterer) FilterOrderFill(opts *bind.FilterOpts, conditionId [][32]byte, takerOrderHash [][32]byte, makerOrderHash [][32]byte) (*DemoExchangeOrderFillIterator, error) {

	var conditionIdRule []interface{}
	for _, conditionIdItem := range conditionId {
		conditionIdRule = append(conditionIdRule, conditionIdItem)
	}
	var takerOrderHashRule []interface{}
	for _, takerOrderHashItem := range takerOrderHash {
		takerOrderHashRule = append(takerOrderHashRule, takerOrderHashItem)
	}
	var makerOrderHashRule []interface{}
	for _, makerOrderHashItem := range makerOrderHash {
		makerOrderHashRule = append(makerOrderHashRule, makerOrderHashItem)
	}

	logs, sub, err := _DemoExchange.contract.FilterLogs(opts, "OrderFill", conditionIdRule, takerOrderHashRule, makerOrderHashRule)
	if err != nil {
		return nil, err
	}
	return &DemoExchangeOrderFillIterator{contract: _DemoExchange.contract, event: "OrderFill", logs: logs, sub: sub}, nil
}

// WatchOrderFill is a free log subscription operation binding the contract event 0x12f54b5dd7edc4bc1a017cdf7768b549acac093865650bcae14d43e566d96222.
//
// Solidity: event OrderFill(bytes32 indexed conditionId, bytes32 indexed takerOrderHash, bytes32 indexed makerOrderHash, uint8 kind, uint8 yesPriceTick, uint256 shares, uint256 feeAmount)
func (_DemoExchange *DemoExchangeFilterer) WatchOrderFill(opts *bind.WatchOpts, sink chan<- *DemoExchangeOrderFill, conditionId [][32]byte, takerOrderHash [][32]byte, makerOrderHash [][32]byte) (event.Subscription, error) {

	var conditionIdRule []interface{}
	for _, conditionIdItem := range conditionId {
		conditionIdRule = append(conditionIdRule, conditionIdItem)
	}
	var takerOrderHashRule []interface{}
	for _, takerOrderHashItem := range takerOrderHash {
		takerOrderHashRule = append(takerOrderHashRule, takerOrderHashItem)
	}
	var makerOrderHashRule []interface{}
	for _, makerOrderHashItem := range makerOrderHash {
		makerOrderHashRule = append(makerOrderHashRule, makerOrderHashItem)
	}

	logs, sub, err := _DemoExchange.contract.WatchLogs(opts, "OrderFill", conditionIdRule, takerOrderHashRule, makerOrderHashRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DemoExchangeOrderFill)
				if err := _DemoExchange.contract.UnpackLog(event, "OrderFill", log); err != nil {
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

// ParseOrderFill is a log parse operation binding the contract event 0x12f54b5dd7edc4bc1a017cdf7768b549acac093865650bcae14d43e566d96222.
//
// Solidity: event OrderFill(bytes32 indexed conditionId, bytes32 indexed takerOrderHash, bytes32 indexed makerOrderHash, uint8 kind, uint8 yesPriceTick, uint256 shares, uint256 feeAmount)
func (_DemoExchange *DemoExchangeFilterer) ParseOrderFill(log types.Log) (*DemoExchangeOrderFill, error) {
	event := new(DemoExchangeOrderFill)
	if err := _DemoExchange.contract.UnpackLog(event, "OrderFill", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
