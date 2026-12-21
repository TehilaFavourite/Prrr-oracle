// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package chain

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

// FraudProofMetaData contains all meta data concerning the FraudProof contract.
var FraudProofMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"receive\",\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"challenge\",\"inputs\":[{\"name\":\"epochId\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"excludedHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"deployer\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"pendingBounty\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"prrr\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractPrrr\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"setPrrr\",\"inputs\":[{\"name\":\"_prrr\",\"type\":\"address\",\"internalType\":\"addresspayable\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"totalPendingBounty\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"withdrawBounty\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"withdrawRemainder\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"event\",\"name\":\"BountyWithdrawn\",\"inputs\":[{\"name\":\"challenger\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"FraudChallenged\",\"inputs\":[{\"name\":\"epochId\",\"type\":\"uint64\",\"indexed\":true,\"internalType\":\"uint64\"},{\"name\":\"challenger\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"excludedHash\",\"type\":\"bytes32\",\"indexed\":false,\"internalType\":\"bytes32\"},{\"name\":\"excludedScore\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"rank2Score\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"PrrrAddressSet\",\"inputs\":[{\"name\":\"prrr\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"AlreadyFraudProven\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"AlreadySet\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"HashNotYours\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"NoBounty\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"NotChallengePhase\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"NotDeployer\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"NotExcluded\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"PrrrNotSet\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"ScoreTooLow\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"TransferFailed\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"ZeroAddress\",\"inputs\":[]}]",
}

// FraudProofABI is the input ABI used to generate the binding from.
// Deprecated: Use FraudProofMetaData.ABI instead.
var FraudProofABI = FraudProofMetaData.ABI

// FraudProof is an auto generated Go binding around an Ethereum contract.
type FraudProof struct {
	FraudProofCaller     // Read-only binding to the contract
	FraudProofTransactor // Write-only binding to the contract
	FraudProofFilterer   // Log filterer for contract events
}

// FraudProofCaller is an auto generated read-only Go binding around an Ethereum contract.
type FraudProofCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// FraudProofTransactor is an auto generated write-only Go binding around an Ethereum contract.
type FraudProofTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// FraudProofFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type FraudProofFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// FraudProofSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type FraudProofSession struct {
	Contract     *FraudProof       // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// FraudProofCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type FraudProofCallerSession struct {
	Contract *FraudProofCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts     // Call options to use throughout this session
}

// FraudProofTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type FraudProofTransactorSession struct {
	Contract     *FraudProofTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts     // Transaction auth options to use throughout this session
}

// FraudProofRaw is an auto generated low-level Go binding around an Ethereum contract.
type FraudProofRaw struct {
	Contract *FraudProof // Generic contract binding to access the raw methods on
}

// FraudProofCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type FraudProofCallerRaw struct {
	Contract *FraudProofCaller // Generic read-only contract binding to access the raw methods on
}

// FraudProofTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type FraudProofTransactorRaw struct {
	Contract *FraudProofTransactor // Generic write-only contract binding to access the raw methods on
}

// NewFraudProof creates a new instance of FraudProof, bound to a specific deployed contract.
func NewFraudProof(address common.Address, backend bind.ContractBackend) (*FraudProof, error) {
	contract, err := bindFraudProof(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &FraudProof{FraudProofCaller: FraudProofCaller{contract: contract}, FraudProofTransactor: FraudProofTransactor{contract: contract}, FraudProofFilterer: FraudProofFilterer{contract: contract}}, nil
}

// NewFraudProofCaller creates a new read-only instance of FraudProof, bound to a specific deployed contract.
func NewFraudProofCaller(address common.Address, caller bind.ContractCaller) (*FraudProofCaller, error) {
	contract, err := bindFraudProof(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &FraudProofCaller{contract: contract}, nil
}

// NewFraudProofTransactor creates a new write-only instance of FraudProof, bound to a specific deployed contract.
func NewFraudProofTransactor(address common.Address, transactor bind.ContractTransactor) (*FraudProofTransactor, error) {
	contract, err := bindFraudProof(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &FraudProofTransactor{contract: contract}, nil
}

// NewFraudProofFilterer creates a new log filterer instance of FraudProof, bound to a specific deployed contract.
func NewFraudProofFilterer(address common.Address, filterer bind.ContractFilterer) (*FraudProofFilterer, error) {
	contract, err := bindFraudProof(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &FraudProofFilterer{contract: contract}, nil
}

// bindFraudProof binds a generic wrapper to an already deployed contract.
func bindFraudProof(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := FraudProofMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_FraudProof *FraudProofRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _FraudProof.Contract.FraudProofCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_FraudProof *FraudProofRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _FraudProof.Contract.FraudProofTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_FraudProof *FraudProofRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _FraudProof.Contract.FraudProofTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_FraudProof *FraudProofCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _FraudProof.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_FraudProof *FraudProofTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _FraudProof.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_FraudProof *FraudProofTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _FraudProof.Contract.contract.Transact(opts, method, params...)
}

// Deployer is a free data retrieval call binding the contract method 0xd5f39488.
//
// Solidity: function deployer() view returns(address)
func (_FraudProof *FraudProofCaller) Deployer(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _FraudProof.contract.Call(opts, &out, "deployer")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Deployer is a free data retrieval call binding the contract method 0xd5f39488.
//
// Solidity: function deployer() view returns(address)
func (_FraudProof *FraudProofSession) Deployer() (common.Address, error) {
	return _FraudProof.Contract.Deployer(&_FraudProof.CallOpts)
}

// Deployer is a free data retrieval call binding the contract method 0xd5f39488.
//
// Solidity: function deployer() view returns(address)
func (_FraudProof *FraudProofCallerSession) Deployer() (common.Address, error) {
	return _FraudProof.Contract.Deployer(&_FraudProof.CallOpts)
}

// PendingBounty is a free data retrieval call binding the contract method 0x6c9d9054.
//
// Solidity: function pendingBounty(address ) view returns(uint256)
func (_FraudProof *FraudProofCaller) PendingBounty(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _FraudProof.contract.Call(opts, &out, "pendingBounty", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PendingBounty is a free data retrieval call binding the contract method 0x6c9d9054.
//
// Solidity: function pendingBounty(address ) view returns(uint256)
func (_FraudProof *FraudProofSession) PendingBounty(arg0 common.Address) (*big.Int, error) {
	return _FraudProof.Contract.PendingBounty(&_FraudProof.CallOpts, arg0)
}

// PendingBounty is a free data retrieval call binding the contract method 0x6c9d9054.
//
// Solidity: function pendingBounty(address ) view returns(uint256)
func (_FraudProof *FraudProofCallerSession) PendingBounty(arg0 common.Address) (*big.Int, error) {
	return _FraudProof.Contract.PendingBounty(&_FraudProof.CallOpts, arg0)
}

// Prrr is a free data retrieval call binding the contract method 0xb55c6a04.
//
// Solidity: function prrr() view returns(address)
func (_FraudProof *FraudProofCaller) Prrr(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _FraudProof.contract.Call(opts, &out, "prrr")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Prrr is a free data retrieval call binding the contract method 0xb55c6a04.
//
// Solidity: function prrr() view returns(address)
func (_FraudProof *FraudProofSession) Prrr() (common.Address, error) {
	return _FraudProof.Contract.Prrr(&_FraudProof.CallOpts)
}

// Prrr is a free data retrieval call binding the contract method 0xb55c6a04.
//
// Solidity: function prrr() view returns(address)
func (_FraudProof *FraudProofCallerSession) Prrr() (common.Address, error) {
	return _FraudProof.Contract.Prrr(&_FraudProof.CallOpts)
}

// TotalPendingBounty is a free data retrieval call binding the contract method 0xe74f71c5.
//
// Solidity: function totalPendingBounty() view returns(uint256)
func (_FraudProof *FraudProofCaller) TotalPendingBounty(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _FraudProof.contract.Call(opts, &out, "totalPendingBounty")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalPendingBounty is a free data retrieval call binding the contract method 0xe74f71c5.
//
// Solidity: function totalPendingBounty() view returns(uint256)
func (_FraudProof *FraudProofSession) TotalPendingBounty() (*big.Int, error) {
	return _FraudProof.Contract.TotalPendingBounty(&_FraudProof.CallOpts)
}

// TotalPendingBounty is a free data retrieval call binding the contract method 0xe74f71c5.
//
// Solidity: function totalPendingBounty() view returns(uint256)
func (_FraudProof *FraudProofCallerSession) TotalPendingBounty() (*big.Int, error) {
	return _FraudProof.Contract.TotalPendingBounty(&_FraudProof.CallOpts)
}

// Challenge is a paid mutator transaction binding the contract method 0x866ce3aa.
//
// Solidity: function challenge(uint64 epochId, bytes32 excludedHash) returns()
func (_FraudProof *FraudProofTransactor) Challenge(opts *bind.TransactOpts, epochId uint64, excludedHash [32]byte) (*types.Transaction, error) {
	return _FraudProof.contract.Transact(opts, "challenge", epochId, excludedHash)
}

// Challenge is a paid mutator transaction binding the contract method 0x866ce3aa.
//
// Solidity: function challenge(uint64 epochId, bytes32 excludedHash) returns()
func (_FraudProof *FraudProofSession) Challenge(epochId uint64, excludedHash [32]byte) (*types.Transaction, error) {
	return _FraudProof.Contract.Challenge(&_FraudProof.TransactOpts, epochId, excludedHash)
}

// Challenge is a paid mutator transaction binding the contract method 0x866ce3aa.
//
// Solidity: function challenge(uint64 epochId, bytes32 excludedHash) returns()
func (_FraudProof *FraudProofTransactorSession) Challenge(epochId uint64, excludedHash [32]byte) (*types.Transaction, error) {
	return _FraudProof.Contract.Challenge(&_FraudProof.TransactOpts, epochId, excludedHash)
}

// SetPrrr is a paid mutator transaction binding the contract method 0x04036096.
//
// Solidity: function setPrrr(address _prrr) returns()
func (_FraudProof *FraudProofTransactor) SetPrrr(opts *bind.TransactOpts, _prrr common.Address) (*types.Transaction, error) {
	return _FraudProof.contract.Transact(opts, "setPrrr", _prrr)
}

// SetPrrr is a paid mutator transaction binding the contract method 0x04036096.
//
// Solidity: function setPrrr(address _prrr) returns()
func (_FraudProof *FraudProofSession) SetPrrr(_prrr common.Address) (*types.Transaction, error) {
	return _FraudProof.Contract.SetPrrr(&_FraudProof.TransactOpts, _prrr)
}

// SetPrrr is a paid mutator transaction binding the contract method 0x04036096.
//
// Solidity: function setPrrr(address _prrr) returns()
func (_FraudProof *FraudProofTransactorSession) SetPrrr(_prrr common.Address) (*types.Transaction, error) {
	return _FraudProof.Contract.SetPrrr(&_FraudProof.TransactOpts, _prrr)
}

// WithdrawBounty is a paid mutator transaction binding the contract method 0x2cf4e56f.
//
// Solidity: function withdrawBounty() returns()
func (_FraudProof *FraudProofTransactor) WithdrawBounty(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _FraudProof.contract.Transact(opts, "withdrawBounty")
}

// WithdrawBounty is a paid mutator transaction binding the contract method 0x2cf4e56f.
//
// Solidity: function withdrawBounty() returns()
func (_FraudProof *FraudProofSession) WithdrawBounty() (*types.Transaction, error) {
	return _FraudProof.Contract.WithdrawBounty(&_FraudProof.TransactOpts)
}

// WithdrawBounty is a paid mutator transaction binding the contract method 0x2cf4e56f.
//
// Solidity: function withdrawBounty() returns()
func (_FraudProof *FraudProofTransactorSession) WithdrawBounty() (*types.Transaction, error) {
	return _FraudProof.Contract.WithdrawBounty(&_FraudProof.TransactOpts)
}

// WithdrawRemainder is a paid mutator transaction binding the contract method 0x8b9b1cbd.
//
// Solidity: function withdrawRemainder() returns()
func (_FraudProof *FraudProofTransactor) WithdrawRemainder(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _FraudProof.contract.Transact(opts, "withdrawRemainder")
}

// WithdrawRemainder is a paid mutator transaction binding the contract method 0x8b9b1cbd.
//
// Solidity: function withdrawRemainder() returns()
func (_FraudProof *FraudProofSession) WithdrawRemainder() (*types.Transaction, error) {
	return _FraudProof.Contract.WithdrawRemainder(&_FraudProof.TransactOpts)
}

// WithdrawRemainder is a paid mutator transaction binding the contract method 0x8b9b1cbd.
//
// Solidity: function withdrawRemainder() returns()
func (_FraudProof *FraudProofTransactorSession) WithdrawRemainder() (*types.Transaction, error) {
	return _FraudProof.Contract.WithdrawRemainder(&_FraudProof.TransactOpts)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_FraudProof *FraudProofTransactor) Receive(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _FraudProof.contract.RawTransact(opts, nil) // calldata is disallowed for receive function
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_FraudProof *FraudProofSession) Receive() (*types.Transaction, error) {
	return _FraudProof.Contract.Receive(&_FraudProof.TransactOpts)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_FraudProof *FraudProofTransactorSession) Receive() (*types.Transaction, error) {
	return _FraudProof.Contract.Receive(&_FraudProof.TransactOpts)
}

// FraudProofBountyWithdrawnIterator is returned from FilterBountyWithdrawn and is used to iterate over the raw logs and unpacked data for BountyWithdrawn events raised by the FraudProof contract.
type FraudProofBountyWithdrawnIterator struct {
	Event *FraudProofBountyWithdrawn // Event containing the contract specifics and raw log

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
func (it *FraudProofBountyWithdrawnIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FraudProofBountyWithdrawn)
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
		it.Event = new(FraudProofBountyWithdrawn)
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
func (it *FraudProofBountyWithdrawnIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FraudProofBountyWithdrawnIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FraudProofBountyWithdrawn represents a BountyWithdrawn event raised by the FraudProof contract.
type FraudProofBountyWithdrawn struct {
	Challenger common.Address
	Amount     *big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterBountyWithdrawn is a free log retrieval operation binding the contract event 0xfbb199240588d6cfa082d033fe56e2b66ee60cd1f6077f995df828dcb20ed104.
//
// Solidity: event BountyWithdrawn(address indexed challenger, uint256 amount)
func (_FraudProof *FraudProofFilterer) FilterBountyWithdrawn(opts *bind.FilterOpts, challenger []common.Address) (*FraudProofBountyWithdrawnIterator, error) {

	var challengerRule []interface{}
	for _, challengerItem := range challenger {
		challengerRule = append(challengerRule, challengerItem)
	}

	logs, sub, err := _FraudProof.contract.FilterLogs(opts, "BountyWithdrawn", challengerRule)
	if err != nil {
		return nil, err
	}
	return &FraudProofBountyWithdrawnIterator{contract: _FraudProof.contract, event: "BountyWithdrawn", logs: logs, sub: sub}, nil
}

// WatchBountyWithdrawn is a free log subscription operation binding the contract event 0xfbb199240588d6cfa082d033fe56e2b66ee60cd1f6077f995df828dcb20ed104.
//
// Solidity: event BountyWithdrawn(address indexed challenger, uint256 amount)
func (_FraudProof *FraudProofFilterer) WatchBountyWithdrawn(opts *bind.WatchOpts, sink chan<- *FraudProofBountyWithdrawn, challenger []common.Address) (event.Subscription, error) {

	var challengerRule []interface{}
	for _, challengerItem := range challenger {
		challengerRule = append(challengerRule, challengerItem)
	}

	logs, sub, err := _FraudProof.contract.WatchLogs(opts, "BountyWithdrawn", challengerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FraudProofBountyWithdrawn)
				if err := _FraudProof.contract.UnpackLog(event, "BountyWithdrawn", log); err != nil {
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

// ParseBountyWithdrawn is a log parse operation binding the contract event 0xfbb199240588d6cfa082d033fe56e2b66ee60cd1f6077f995df828dcb20ed104.
//
// Solidity: event BountyWithdrawn(address indexed challenger, uint256 amount)
func (_FraudProof *FraudProofFilterer) ParseBountyWithdrawn(log types.Log) (*FraudProofBountyWithdrawn, error) {
	event := new(FraudProofBountyWithdrawn)
	if err := _FraudProof.contract.UnpackLog(event, "BountyWithdrawn", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FraudProofFraudChallengedIterator is returned from FilterFraudChallenged and is used to iterate over the raw logs and unpacked data for FraudChallenged events raised by the FraudProof contract.
type FraudProofFraudChallengedIterator struct {
	Event *FraudProofFraudChallenged // Event containing the contract specifics and raw log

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
func (it *FraudProofFraudChallengedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FraudProofFraudChallenged)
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
		it.Event = new(FraudProofFraudChallenged)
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
func (it *FraudProofFraudChallengedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FraudProofFraudChallengedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FraudProofFraudChallenged represents a FraudChallenged event raised by the FraudProof contract.
type FraudProofFraudChallenged struct {
	EpochId       uint64
	Challenger    common.Address
	ExcludedHash  [32]byte
	ExcludedScore *big.Int
	Rank2Score    *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterFraudChallenged is a free log retrieval operation binding the contract event 0x1fdeec2d7200c44687ada904cecdd3a2c6f791509869eddab0b81ac64997d92c.
//
// Solidity: event FraudChallenged(uint64 indexed epochId, address indexed challenger, bytes32 excludedHash, uint256 excludedScore, uint256 rank2Score)
func (_FraudProof *FraudProofFilterer) FilterFraudChallenged(opts *bind.FilterOpts, epochId []uint64, challenger []common.Address) (*FraudProofFraudChallengedIterator, error) {

	var epochIdRule []interface{}
	for _, epochIdItem := range epochId {
		epochIdRule = append(epochIdRule, epochIdItem)
	}
	var challengerRule []interface{}
	for _, challengerItem := range challenger {
		challengerRule = append(challengerRule, challengerItem)
	}

	logs, sub, err := _FraudProof.contract.FilterLogs(opts, "FraudChallenged", epochIdRule, challengerRule)
	if err != nil {
		return nil, err
	}
	return &FraudProofFraudChallengedIterator{contract: _FraudProof.contract, event: "FraudChallenged", logs: logs, sub: sub}, nil
}

// WatchFraudChallenged is a free log subscription operation binding the contract event 0x1fdeec2d7200c44687ada904cecdd3a2c6f791509869eddab0b81ac64997d92c.
//
// Solidity: event FraudChallenged(uint64 indexed epochId, address indexed challenger, bytes32 excludedHash, uint256 excludedScore, uint256 rank2Score)
func (_FraudProof *FraudProofFilterer) WatchFraudChallenged(opts *bind.WatchOpts, sink chan<- *FraudProofFraudChallenged, epochId []uint64, challenger []common.Address) (event.Subscription, error) {

	var epochIdRule []interface{}
	for _, epochIdItem := range epochId {
		epochIdRule = append(epochIdRule, epochIdItem)
	}
	var challengerRule []interface{}
	for _, challengerItem := range challenger {
		challengerRule = append(challengerRule, challengerItem)
	}

	logs, sub, err := _FraudProof.contract.WatchLogs(opts, "FraudChallenged", epochIdRule, challengerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FraudProofFraudChallenged)
				if err := _FraudProof.contract.UnpackLog(event, "FraudChallenged", log); err != nil {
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

// ParseFraudChallenged is a log parse operation binding the contract event 0x1fdeec2d7200c44687ada904cecdd3a2c6f791509869eddab0b81ac64997d92c.
//
// Solidity: event FraudChallenged(uint64 indexed epochId, address indexed challenger, bytes32 excludedHash, uint256 excludedScore, uint256 rank2Score)
func (_FraudProof *FraudProofFilterer) ParseFraudChallenged(log types.Log) (*FraudProofFraudChallenged, error) {
	event := new(FraudProofFraudChallenged)
	if err := _FraudProof.contract.UnpackLog(event, "FraudChallenged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FraudProofPrrrAddressSetIterator is returned from FilterPrrrAddressSet and is used to iterate over the raw logs and unpacked data for PrrrAddressSet events raised by the FraudProof contract.
type FraudProofPrrrAddressSetIterator struct {
	Event *FraudProofPrrrAddressSet // Event containing the contract specifics and raw log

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
func (it *FraudProofPrrrAddressSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FraudProofPrrrAddressSet)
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
		it.Event = new(FraudProofPrrrAddressSet)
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
func (it *FraudProofPrrrAddressSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FraudProofPrrrAddressSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FraudProofPrrrAddressSet represents a PrrrAddressSet event raised by the FraudProof contract.
type FraudProofPrrrAddressSet struct {
	Prrr common.Address
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterPrrrAddressSet is a free log retrieval operation binding the contract event 0xf746647df44c544141b26072bc1200afa38878237d467768412dc00c02bbc445.
//
// Solidity: event PrrrAddressSet(address indexed prrr)
func (_FraudProof *FraudProofFilterer) FilterPrrrAddressSet(opts *bind.FilterOpts, prrr []common.Address) (*FraudProofPrrrAddressSetIterator, error) {

	var prrrRule []interface{}
	for _, prrrItem := range prrr {
		prrrRule = append(prrrRule, prrrItem)
	}

	logs, sub, err := _FraudProof.contract.FilterLogs(opts, "PrrrAddressSet", prrrRule)
	if err != nil {
		return nil, err
	}
	return &FraudProofPrrrAddressSetIterator{contract: _FraudProof.contract, event: "PrrrAddressSet", logs: logs, sub: sub}, nil
}

// WatchPrrrAddressSet is a free log subscription operation binding the contract event 0xf746647df44c544141b26072bc1200afa38878237d467768412dc00c02bbc445.
//
// Solidity: event PrrrAddressSet(address indexed prrr)
func (_FraudProof *FraudProofFilterer) WatchPrrrAddressSet(opts *bind.WatchOpts, sink chan<- *FraudProofPrrrAddressSet, prrr []common.Address) (event.Subscription, error) {

	var prrrRule []interface{}
	for _, prrrItem := range prrr {
		prrrRule = append(prrrRule, prrrItem)
	}

	logs, sub, err := _FraudProof.contract.WatchLogs(opts, "PrrrAddressSet", prrrRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FraudProofPrrrAddressSet)
				if err := _FraudProof.contract.UnpackLog(event, "PrrrAddressSet", log); err != nil {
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

// ParsePrrrAddressSet is a log parse operation binding the contract event 0xf746647df44c544141b26072bc1200afa38878237d467768412dc00c02bbc445.
//
// Solidity: event PrrrAddressSet(address indexed prrr)
func (_FraudProof *FraudProofFilterer) ParsePrrrAddressSet(log types.Log) (*FraudProofPrrrAddressSet, error) {
	event := new(FraudProofPrrrAddressSet)
	if err := _FraudProof.contract.UnpackLog(event, "PrrrAddressSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
