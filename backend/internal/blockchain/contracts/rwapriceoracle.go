// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package contracts

import (
	"errors"
	"math/big"
	"strings"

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
)

// RWAPriceOraclePriceData is an auto generated low-level Go binding around an user-defined struct.
type RWAPriceOraclePriceData struct {
	Price     *big.Int
	Timestamp *big.Int
	RoundId   *big.Int
}

// RWAPriceOracleMetaData contains all meta data concerning the RWAPriceOracle contract.
var RWAPriceOracleMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"function\",\"name\":\"getLatestPriceData\",\"inputs\":[{\"name\":\"_token\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"tuple\",\"internalType\":\"structRWAPriceOracle.PriceData\",\"components\":[{\"name\":\"price\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"timestamp\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"roundId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getPrice\",\"inputs\":[{\"name\":\"_token\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"owner\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"prices\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"price\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"timestamp\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"roundId\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"renounceOwnership\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"transferOwnership\",\"inputs\":[{\"name\":\"newOwner\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"updatePrice\",\"inputs\":[{\"name\":\"_token\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_price\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"event\",\"name\":\"NAVUpdated\",\"inputs\":[{\"name\":\"token\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"newPrice\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"timestamp\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OwnershipTransferred\",\"inputs\":[{\"name\":\"previousOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"newOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"PriceUpdated\",\"inputs\":[{\"name\":\"token\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"price\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"timestamp\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"roundId\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false}]",
	Bin: "0x6080806040523461005b5760008054336001600160a01b0319821681178355916001600160a01b03909116907f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e09080a361048190816100618239f35b600080fdfe60806040818152600436101561001457600080fd5b600091823560e01c90816341976e091461036a57508063457972de1461029057806357931c0f14610215578063715018a6146101b85780638da5cb5b14610191578063cfed246b146101325763f2fde38b1461006f57600080fd5b3461012e57602036600319011261012e576100886103a2565b6100906103bd565b6001600160a01b039081169182156100dc575082546001600160a01b0319811683178455167f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e08380a380f35b5162461bcd60e51b815260206004820152602660248201527f4f776e61626c653a206e6577206f776e657220697320746865207a65726f206160448201526564647265737360d01b6064820152608490fd5b5080fd5b503461012e57602036600319011261012e579081906001600160a01b036101576103a2565b1681526001602052209061018d825491600260018501549401549051938493846040919493926060820195825260208201520152565b0390f35b503461012e578160031936011261012e57905490516001600160a01b039091168152602090f35b82346102125780600319360112610212576101d16103bd565b80546001600160a01b03198116825581906001600160a01b03167f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e08280a380f35b80fd5b503461012e57602036600319011261012e57806060926102336103a2565b818361023d610415565b828152826020820152015260018060a01b0316815260016020522090610261610415565b825492838252826002600183015492602085019384520154920191825282519384525160208401525190820152f35b503461012e578060031936011261012e576102a96103a2565b90602435916102b66103bd565b60018060a01b0316918284526001602052600282852082815542600182015501805460001981146103565760010190819055825182815242602082015260408101919091527f264bf8bd3fab760f4e029bea92c9b1d17b337ca38bd14b1fc19ae1281a45c04792919084907f40a2e1011bc4b63fe019abc98ce43b9ae4a22f2072b84f3d14941dc1675979c290606090a28151908152426020820152a280f35b634e487b7160e01b86526011600452602486fd5b9190503461039e57602036600319011261039e576020926001600160a01b036103916103a2565b1681526001845220548152f35b8280fd5b600435906001600160a01b03821682036103b857565b600080fd5b6000546001600160a01b031633036103d157565b606460405162461bcd60e51b815260206004820152602060248201527f4f776e61626c653a2063616c6c6572206973206e6f7420746865206f776e65726044820152fd5b604051906060820182811067ffffffffffffffff82111761043557604052565b634e487b7160e01b600052604160045260246000fdfea2646970667358221220197210596e27e0118f4b3a75d853006663836c79b703f4c791edb1f186c4627664736f6c63430008110033",
}

// RWAPriceOracleABI is the input ABI used to generate the binding from.
// Deprecated: Use RWAPriceOracleMetaData.ABI instead.
var RWAPriceOracleABI = RWAPriceOracleMetaData.ABI

// RWAPriceOracleBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use RWAPriceOracleMetaData.Bin instead.
var RWAPriceOracleBin = RWAPriceOracleMetaData.Bin

// DeployRWAPriceOracle deploys a new Ethereum contract, binding an instance of RWAPriceOracle to it.
func DeployRWAPriceOracle(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *RWAPriceOracle, error) {
	parsed, err := RWAPriceOracleMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(RWAPriceOracleBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &RWAPriceOracle{RWAPriceOracleCaller: RWAPriceOracleCaller{contract: contract}, RWAPriceOracleTransactor: RWAPriceOracleTransactor{contract: contract}, RWAPriceOracleFilterer: RWAPriceOracleFilterer{contract: contract}}, nil
}

// RWAPriceOracle is an auto generated Go binding around an Ethereum contract.
type RWAPriceOracle struct {
	RWAPriceOracleCaller     // Read-only binding to the contract
	RWAPriceOracleTransactor // Write-only binding to the contract
	RWAPriceOracleFilterer   // Log filterer for contract events
}

// RWAPriceOracleCaller is an auto generated read-only Go binding around an Ethereum contract.
type RWAPriceOracleCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RWAPriceOracleTransactor is an auto generated write-only Go binding around an Ethereum contract.
type RWAPriceOracleTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RWAPriceOracleFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type RWAPriceOracleFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RWAPriceOracleSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type RWAPriceOracleSession struct {
	Contract     *RWAPriceOracle   // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// RWAPriceOracleCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type RWAPriceOracleCallerSession struct {
	Contract *RWAPriceOracleCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts         // Call options to use throughout this session
}

// RWAPriceOracleTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type RWAPriceOracleTransactorSession struct {
	Contract     *RWAPriceOracleTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts         // Transaction auth options to use throughout this session
}

// RWAPriceOracleRaw is an auto generated low-level Go binding around an Ethereum contract.
type RWAPriceOracleRaw struct {
	Contract *RWAPriceOracle // Generic contract binding to access the raw methods on
}

// RWAPriceOracleCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type RWAPriceOracleCallerRaw struct {
	Contract *RWAPriceOracleCaller // Generic read-only contract binding to access the raw methods on
}

// RWAPriceOracleTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type RWAPriceOracleTransactorRaw struct {
	Contract *RWAPriceOracleTransactor // Generic write-only contract binding to access the raw methods on
}

// NewRWAPriceOracle creates a new instance of RWAPriceOracle, bound to a specific deployed contract.
func NewRWAPriceOracle(address common.Address, backend bind.ContractBackend) (*RWAPriceOracle, error) {
	contract, err := bindRWAPriceOracle(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &RWAPriceOracle{RWAPriceOracleCaller: RWAPriceOracleCaller{contract: contract}, RWAPriceOracleTransactor: RWAPriceOracleTransactor{contract: contract}, RWAPriceOracleFilterer: RWAPriceOracleFilterer{contract: contract}}, nil
}

// NewRWAPriceOracleCaller creates a new read-only instance of RWAPriceOracle, bound to a specific deployed contract.
func NewRWAPriceOracleCaller(address common.Address, caller bind.ContractCaller) (*RWAPriceOracleCaller, error) {
	contract, err := bindRWAPriceOracle(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &RWAPriceOracleCaller{contract: contract}, nil
}

// NewRWAPriceOracleTransactor creates a new write-only instance of RWAPriceOracle, bound to a specific deployed contract.
func NewRWAPriceOracleTransactor(address common.Address, transactor bind.ContractTransactor) (*RWAPriceOracleTransactor, error) {
	contract, err := bindRWAPriceOracle(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &RWAPriceOracleTransactor{contract: contract}, nil
}

// NewRWAPriceOracleFilterer creates a new log filterer instance of RWAPriceOracle, bound to a specific deployed contract.
func NewRWAPriceOracleFilterer(address common.Address, filterer bind.ContractFilterer) (*RWAPriceOracleFilterer, error) {
	contract, err := bindRWAPriceOracle(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &RWAPriceOracleFilterer{contract: contract}, nil
}

// bindRWAPriceOracle binds a generic wrapper to an already deployed contract.
func bindRWAPriceOracle(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := RWAPriceOracleMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_RWAPriceOracle *RWAPriceOracleRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _RWAPriceOracle.Contract.RWAPriceOracleCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_RWAPriceOracle *RWAPriceOracleRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RWAPriceOracle.Contract.RWAPriceOracleTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_RWAPriceOracle *RWAPriceOracleRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _RWAPriceOracle.Contract.RWAPriceOracleTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_RWAPriceOracle *RWAPriceOracleCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _RWAPriceOracle.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_RWAPriceOracle *RWAPriceOracleTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RWAPriceOracle.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_RWAPriceOracle *RWAPriceOracleTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _RWAPriceOracle.Contract.contract.Transact(opts, method, params...)
}

// GetLatestPriceData is a free data retrieval call binding the contract method 0x57931c0f.
//
// Solidity: function getLatestPriceData(address _token) view returns((uint256,uint256,uint256))
func (_RWAPriceOracle *RWAPriceOracleCaller) GetLatestPriceData(opts *bind.CallOpts, _token common.Address) (RWAPriceOraclePriceData, error) {
	var out []interface{}
	err := _RWAPriceOracle.contract.Call(opts, &out, "getLatestPriceData", _token)

	if err != nil {
		return *new(RWAPriceOraclePriceData), err
	}

	out0 := *abi.ConvertType(out[0], new(RWAPriceOraclePriceData)).(*RWAPriceOraclePriceData)

	return out0, err

}

// GetLatestPriceData is a free data retrieval call binding the contract method 0x57931c0f.
//
// Solidity: function getLatestPriceData(address _token) view returns((uint256,uint256,uint256))
func (_RWAPriceOracle *RWAPriceOracleSession) GetLatestPriceData(_token common.Address) (RWAPriceOraclePriceData, error) {
	return _RWAPriceOracle.Contract.GetLatestPriceData(&_RWAPriceOracle.CallOpts, _token)
}

// GetLatestPriceData is a free data retrieval call binding the contract method 0x57931c0f.
//
// Solidity: function getLatestPriceData(address _token) view returns((uint256,uint256,uint256))
func (_RWAPriceOracle *RWAPriceOracleCallerSession) GetLatestPriceData(_token common.Address) (RWAPriceOraclePriceData, error) {
	return _RWAPriceOracle.Contract.GetLatestPriceData(&_RWAPriceOracle.CallOpts, _token)
}

// GetPrice is a free data retrieval call binding the contract method 0x41976e09.
//
// Solidity: function getPrice(address _token) view returns(uint256)
func (_RWAPriceOracle *RWAPriceOracleCaller) GetPrice(opts *bind.CallOpts, _token common.Address) (*big.Int, error) {
	var out []interface{}
	err := _RWAPriceOracle.contract.Call(opts, &out, "getPrice", _token)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetPrice is a free data retrieval call binding the contract method 0x41976e09.
//
// Solidity: function getPrice(address _token) view returns(uint256)
func (_RWAPriceOracle *RWAPriceOracleSession) GetPrice(_token common.Address) (*big.Int, error) {
	return _RWAPriceOracle.Contract.GetPrice(&_RWAPriceOracle.CallOpts, _token)
}

// GetPrice is a free data retrieval call binding the contract method 0x41976e09.
//
// Solidity: function getPrice(address _token) view returns(uint256)
func (_RWAPriceOracle *RWAPriceOracleCallerSession) GetPrice(_token common.Address) (*big.Int, error) {
	return _RWAPriceOracle.Contract.GetPrice(&_RWAPriceOracle.CallOpts, _token)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_RWAPriceOracle *RWAPriceOracleCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RWAPriceOracle.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_RWAPriceOracle *RWAPriceOracleSession) Owner() (common.Address, error) {
	return _RWAPriceOracle.Contract.Owner(&_RWAPriceOracle.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_RWAPriceOracle *RWAPriceOracleCallerSession) Owner() (common.Address, error) {
	return _RWAPriceOracle.Contract.Owner(&_RWAPriceOracle.CallOpts)
}

// Prices is a free data retrieval call binding the contract method 0xcfed246b.
//
// Solidity: function prices(address ) view returns(uint256 price, uint256 timestamp, uint256 roundId)
func (_RWAPriceOracle *RWAPriceOracleCaller) Prices(opts *bind.CallOpts, arg0 common.Address) (struct {
	Price     *big.Int
	Timestamp *big.Int
	RoundId   *big.Int
}, error) {
	var out []interface{}
	err := _RWAPriceOracle.contract.Call(opts, &out, "prices", arg0)

	outstruct := new(struct {
		Price     *big.Int
		Timestamp *big.Int
		RoundId   *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Price = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Timestamp = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.RoundId = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// Prices is a free data retrieval call binding the contract method 0xcfed246b.
//
// Solidity: function prices(address ) view returns(uint256 price, uint256 timestamp, uint256 roundId)
func (_RWAPriceOracle *RWAPriceOracleSession) Prices(arg0 common.Address) (struct {
	Price     *big.Int
	Timestamp *big.Int
	RoundId   *big.Int
}, error) {
	return _RWAPriceOracle.Contract.Prices(&_RWAPriceOracle.CallOpts, arg0)
}

// Prices is a free data retrieval call binding the contract method 0xcfed246b.
//
// Solidity: function prices(address ) view returns(uint256 price, uint256 timestamp, uint256 roundId)
func (_RWAPriceOracle *RWAPriceOracleCallerSession) Prices(arg0 common.Address) (struct {
	Price     *big.Int
	Timestamp *big.Int
	RoundId   *big.Int
}, error) {
	return _RWAPriceOracle.Contract.Prices(&_RWAPriceOracle.CallOpts, arg0)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_RWAPriceOracle *RWAPriceOracleTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RWAPriceOracle.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_RWAPriceOracle *RWAPriceOracleSession) RenounceOwnership() (*types.Transaction, error) {
	return _RWAPriceOracle.Contract.RenounceOwnership(&_RWAPriceOracle.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_RWAPriceOracle *RWAPriceOracleTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _RWAPriceOracle.Contract.RenounceOwnership(&_RWAPriceOracle.TransactOpts)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_RWAPriceOracle *RWAPriceOracleTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _RWAPriceOracle.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_RWAPriceOracle *RWAPriceOracleSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _RWAPriceOracle.Contract.TransferOwnership(&_RWAPriceOracle.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_RWAPriceOracle *RWAPriceOracleTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _RWAPriceOracle.Contract.TransferOwnership(&_RWAPriceOracle.TransactOpts, newOwner)
}

// UpdatePrice is a paid mutator transaction binding the contract method 0x457972de.
//
// Solidity: function updatePrice(address _token, uint256 _price) returns()
func (_RWAPriceOracle *RWAPriceOracleTransactor) UpdatePrice(opts *bind.TransactOpts, _token common.Address, _price *big.Int) (*types.Transaction, error) {
	return _RWAPriceOracle.contract.Transact(opts, "updatePrice", _token, _price)
}

// UpdatePrice is a paid mutator transaction binding the contract method 0x457972de.
//
// Solidity: function updatePrice(address _token, uint256 _price) returns()
func (_RWAPriceOracle *RWAPriceOracleSession) UpdatePrice(_token common.Address, _price *big.Int) (*types.Transaction, error) {
	return _RWAPriceOracle.Contract.UpdatePrice(&_RWAPriceOracle.TransactOpts, _token, _price)
}

// UpdatePrice is a paid mutator transaction binding the contract method 0x457972de.
//
// Solidity: function updatePrice(address _token, uint256 _price) returns()
func (_RWAPriceOracle *RWAPriceOracleTransactorSession) UpdatePrice(_token common.Address, _price *big.Int) (*types.Transaction, error) {
	return _RWAPriceOracle.Contract.UpdatePrice(&_RWAPriceOracle.TransactOpts, _token, _price)
}

// RWAPriceOracleNAVUpdatedIterator is returned from FilterNAVUpdated and is used to iterate over the raw logs and unpacked data for NAVUpdated events raised by the RWAPriceOracle contract.
type RWAPriceOracleNAVUpdatedIterator struct {
	Event *RWAPriceOracleNAVUpdated // Event containing the contract specifics and raw log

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
func (it *RWAPriceOracleNAVUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RWAPriceOracleNAVUpdated)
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
		it.Event = new(RWAPriceOracleNAVUpdated)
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
func (it *RWAPriceOracleNAVUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RWAPriceOracleNAVUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RWAPriceOracleNAVUpdated represents a NAVUpdated event raised by the RWAPriceOracle contract.
type RWAPriceOracleNAVUpdated struct {
	Token     common.Address
	NewPrice  *big.Int
	Timestamp *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterNAVUpdated is a free log retrieval operation binding the contract event 0x264bf8bd3fab760f4e029bea92c9b1d17b337ca38bd14b1fc19ae1281a45c047.
//
// Solidity: event NAVUpdated(address indexed token, uint256 newPrice, uint256 timestamp)
func (_RWAPriceOracle *RWAPriceOracleFilterer) FilterNAVUpdated(opts *bind.FilterOpts, token []common.Address) (*RWAPriceOracleNAVUpdatedIterator, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _RWAPriceOracle.contract.FilterLogs(opts, "NAVUpdated", tokenRule)
	if err != nil {
		return nil, err
	}
	return &RWAPriceOracleNAVUpdatedIterator{contract: _RWAPriceOracle.contract, event: "NAVUpdated", logs: logs, sub: sub}, nil
}

// WatchNAVUpdated is a free log subscription operation binding the contract event 0x264bf8bd3fab760f4e029bea92c9b1d17b337ca38bd14b1fc19ae1281a45c047.
//
// Solidity: event NAVUpdated(address indexed token, uint256 newPrice, uint256 timestamp)
func (_RWAPriceOracle *RWAPriceOracleFilterer) WatchNAVUpdated(opts *bind.WatchOpts, sink chan<- *RWAPriceOracleNAVUpdated, token []common.Address) (event.Subscription, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _RWAPriceOracle.contract.WatchLogs(opts, "NAVUpdated", tokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RWAPriceOracleNAVUpdated)
				if err := _RWAPriceOracle.contract.UnpackLog(event, "NAVUpdated", log); err != nil {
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

// ParseNAVUpdated is a log parse operation binding the contract event 0x264bf8bd3fab760f4e029bea92c9b1d17b337ca38bd14b1fc19ae1281a45c047.
//
// Solidity: event NAVUpdated(address indexed token, uint256 newPrice, uint256 timestamp)
func (_RWAPriceOracle *RWAPriceOracleFilterer) ParseNAVUpdated(log types.Log) (*RWAPriceOracleNAVUpdated, error) {
	event := new(RWAPriceOracleNAVUpdated)
	if err := _RWAPriceOracle.contract.UnpackLog(event, "NAVUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RWAPriceOracleOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the RWAPriceOracle contract.
type RWAPriceOracleOwnershipTransferredIterator struct {
	Event *RWAPriceOracleOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *RWAPriceOracleOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RWAPriceOracleOwnershipTransferred)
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
		it.Event = new(RWAPriceOracleOwnershipTransferred)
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
func (it *RWAPriceOracleOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RWAPriceOracleOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RWAPriceOracleOwnershipTransferred represents a OwnershipTransferred event raised by the RWAPriceOracle contract.
type RWAPriceOracleOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_RWAPriceOracle *RWAPriceOracleFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*RWAPriceOracleOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _RWAPriceOracle.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &RWAPriceOracleOwnershipTransferredIterator{contract: _RWAPriceOracle.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_RWAPriceOracle *RWAPriceOracleFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *RWAPriceOracleOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _RWAPriceOracle.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RWAPriceOracleOwnershipTransferred)
				if err := _RWAPriceOracle.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_RWAPriceOracle *RWAPriceOracleFilterer) ParseOwnershipTransferred(log types.Log) (*RWAPriceOracleOwnershipTransferred, error) {
	event := new(RWAPriceOracleOwnershipTransferred)
	if err := _RWAPriceOracle.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RWAPriceOraclePriceUpdatedIterator is returned from FilterPriceUpdated and is used to iterate over the raw logs and unpacked data for PriceUpdated events raised by the RWAPriceOracle contract.
type RWAPriceOraclePriceUpdatedIterator struct {
	Event *RWAPriceOraclePriceUpdated // Event containing the contract specifics and raw log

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
func (it *RWAPriceOraclePriceUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RWAPriceOraclePriceUpdated)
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
		it.Event = new(RWAPriceOraclePriceUpdated)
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
func (it *RWAPriceOraclePriceUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RWAPriceOraclePriceUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RWAPriceOraclePriceUpdated represents a PriceUpdated event raised by the RWAPriceOracle contract.
type RWAPriceOraclePriceUpdated struct {
	Token     common.Address
	Price     *big.Int
	Timestamp *big.Int
	RoundId   *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterPriceUpdated is a free log retrieval operation binding the contract event 0x40a2e1011bc4b63fe019abc98ce43b9ae4a22f2072b84f3d14941dc1675979c2.
//
// Solidity: event PriceUpdated(address indexed token, uint256 price, uint256 timestamp, uint256 roundId)
func (_RWAPriceOracle *RWAPriceOracleFilterer) FilterPriceUpdated(opts *bind.FilterOpts, token []common.Address) (*RWAPriceOraclePriceUpdatedIterator, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _RWAPriceOracle.contract.FilterLogs(opts, "PriceUpdated", tokenRule)
	if err != nil {
		return nil, err
	}
	return &RWAPriceOraclePriceUpdatedIterator{contract: _RWAPriceOracle.contract, event: "PriceUpdated", logs: logs, sub: sub}, nil
}

// WatchPriceUpdated is a free log subscription operation binding the contract event 0x40a2e1011bc4b63fe019abc98ce43b9ae4a22f2072b84f3d14941dc1675979c2.
//
// Solidity: event PriceUpdated(address indexed token, uint256 price, uint256 timestamp, uint256 roundId)
func (_RWAPriceOracle *RWAPriceOracleFilterer) WatchPriceUpdated(opts *bind.WatchOpts, sink chan<- *RWAPriceOraclePriceUpdated, token []common.Address) (event.Subscription, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _RWAPriceOracle.contract.WatchLogs(opts, "PriceUpdated", tokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RWAPriceOraclePriceUpdated)
				if err := _RWAPriceOracle.contract.UnpackLog(event, "PriceUpdated", log); err != nil {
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

// ParsePriceUpdated is a log parse operation binding the contract event 0x40a2e1011bc4b63fe019abc98ce43b9ae4a22f2072b84f3d14941dc1675979c2.
//
// Solidity: event PriceUpdated(address indexed token, uint256 price, uint256 timestamp, uint256 roundId)
func (_RWAPriceOracle *RWAPriceOracleFilterer) ParsePriceUpdated(log types.Log) (*RWAPriceOraclePriceUpdated, error) {
	event := new(RWAPriceOraclePriceUpdated)
	if err := _RWAPriceOracle.contract.UnpackLog(event, "PriceUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
