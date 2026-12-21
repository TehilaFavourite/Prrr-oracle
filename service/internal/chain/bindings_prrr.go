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

// PrrrSubmittedBlock is an auto generated low-level Go binding around an user-defined struct.
type PrrrSubmittedBlock struct {
	Rank1      common.Address
	Rank2      common.Address
	Rank1Score *big.Int
	Rank2Score *big.Int
	Timestamp  *big.Int
}

// PrrrMetaData contains all meta data concerning the Prrr contract.
var PrrrMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"receive\",\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"CHALLENGE_DURATION\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"DEPOSIT\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"MIN_COMMIT_LEAD\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"RANDAO_LOOKAHEAD\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"RMAX\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"RMIN\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"SUBMIT_WINDOW\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"TPUB\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"challengeDeadline\",\"inputs\":[{\"name\":\"\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"commitSk\",\"inputs\":[{\"name\":\"epochId\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"skCommitment\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"commits\",\"inputs\":[{\"name\":\"\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"currentEpochId\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"currentPhase\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint8\",\"internalType\":\"enumPrrr.Phase\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"enter\",\"inputs\":[{\"name\":\"reportHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"epochFutureBlock\",\"inputs\":[{\"name\":\"epochId\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"epochLength\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"epochQk\",\"inputs\":[{\"name\":\"\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"epochSk\",\"inputs\":[{\"name\":\"\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"epochStartBlock\",\"inputs\":[{\"name\":\"epochId\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"fraudProof\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"fraudProven\",\"inputs\":[{\"name\":\"\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getCommit\",\"inputs\":[{\"name\":\"epochId\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"agent\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getScore\",\"inputs\":[{\"name\":\"epochId\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"reportHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getSubmittedBlock\",\"inputs\":[{\"name\":\"epochId\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"outputs\":[{\"name\":\"\",\"type\":\"tuple\",\"internalType\":\"structPrrr.SubmittedBlock\",\"components\":[{\"name\":\"rank1\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"rank2\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"rank1Score\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"rank2Score\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"timestamp\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"hasEntered\",\"inputs\":[{\"name\":\"epochId\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"agent\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"hashToAgent\",\"inputs\":[{\"name\":\"\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"initGame\",\"inputs\":[{\"name\":\"_validator\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_fraudProof\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_startBlock\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"_epochLength\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"initialised\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"markFraudProven\",\"inputs\":[{\"name\":\"epochId\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"excludedHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"owner\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"pendingRewards\",\"inputs\":[{\"name\":\"\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"phaseOf\",\"inputs\":[{\"name\":\"epochId\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint8\",\"internalType\":\"enumPrrr.Phase\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"reclaimDeposit\",\"inputs\":[{\"name\":\"epochId\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setChallengeDuration\",\"inputs\":[{\"name\":\"_duration\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setMinCommitLead\",\"inputs\":[{\"name\":\"_lead\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setRandaoLookahead\",\"inputs\":[{\"name\":\"_lookahead\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setSubmitWindow\",\"inputs\":[{\"name\":\"_window\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setTpub\",\"inputs\":[{\"name\":\"_tpub\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"skCommitments\",\"inputs\":[{\"name\":\"\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"startBlock\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"submitBlock\",\"inputs\":[{\"name\":\"epochId\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"Sk\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"sig\",\"type\":\"bytes\",\"internalType\":\"bytes\"},{\"name\":\"rlpHeader\",\"type\":\"bytes\",\"internalType\":\"bytes\"},{\"name\":\"rank1Hash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"rank2Hash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"submittedBlocks\",\"inputs\":[{\"name\":\"\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"outputs\":[{\"name\":\"rank1\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"rank2\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"rank1Score\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"rank2Score\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"timestamp\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"validator\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"withdrawReward\",\"inputs\":[{\"name\":\"epochId\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"event\",\"name\":\"AgentEntered\",\"inputs\":[{\"name\":\"agent\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"reportHash\",\"type\":\"bytes32\",\"indexed\":false,\"internalType\":\"bytes32\"},{\"name\":\"epochId\",\"type\":\"uint64\",\"indexed\":true,\"internalType\":\"uint64\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"DepositReclaimed\",\"inputs\":[{\"name\":\"agent\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"epochId\",\"type\":\"uint64\",\"indexed\":true,\"internalType\":\"uint64\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"EpochSettled\",\"inputs\":[{\"name\":\"epochId\",\"type\":\"uint64\",\"indexed\":true,\"internalType\":\"uint64\"},{\"name\":\"rank1\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"rank2\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"rank1Score\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"rank2Score\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"FraudConfirmed\",\"inputs\":[{\"name\":\"epochId\",\"type\":\"uint64\",\"indexed\":true,\"internalType\":\"uint64\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"FraudProofSet\",\"inputs\":[{\"name\":\"fraudProof\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"GameInitialised\",\"inputs\":[{\"name\":\"startBlock\",\"type\":\"uint64\",\"indexed\":false,\"internalType\":\"uint64\"},{\"name\":\"interval\",\"type\":\"uint64\",\"indexed\":false,\"internalType\":\"uint64\"},{\"name\":\"deposit\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RewardWithdrawn\",\"inputs\":[{\"name\":\"agent\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"epochId\",\"type\":\"uint64\",\"indexed\":true,\"internalType\":\"uint64\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RewardsLocked\",\"inputs\":[{\"name\":\"epochId\",\"type\":\"uint64\",\"indexed\":true,\"internalType\":\"uint64\"},{\"name\":\"rank1\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"rank1Reward\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"validatorAddr\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"validatorReward\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"SkCommitted\",\"inputs\":[{\"name\":\"epochId\",\"type\":\"uint64\",\"indexed\":true,\"internalType\":\"uint64\"},{\"name\":\"skCommitment\",\"type\":\"bytes32\",\"indexed\":false,\"internalType\":\"bytes32\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"ValidatorSet\",\"inputs\":[{\"name\":\"validator\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"AlreadyCommitted\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"AlreadyEntered\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"AlreadyInitialised\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"ChallengeWindowNotClosed\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"CommitDeadlinePassed\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"CommitTooLate\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"DuplicateRankHashes\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"ECDSAInvalidSignature\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"ECDSAInvalidSignatureLength\",\"inputs\":[{\"name\":\"length\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"ECDSAInvalidSignatureS\",\"inputs\":[{\"name\":\"s\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]},{\"type\":\"error\",\"name\":\"ECDSAVerificationFailed\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"EpochAlreadySettled\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"EpochAlreadySubmitted\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"EpochFraudProven\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"ExcludedScoreNotHighEnough\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"HeaderHashMismatch\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidInterval\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidRank1\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidRank2\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidReportHash\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidSk\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidSkCommitment\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"NoDepositToReclaim\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"NoPendingReward\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"NotFraudProof\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"NotInitialised\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"NotOwner\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"NotValidator\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"NotYetCommitted\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"SubmitWindowNotExpired\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"TransferFailed\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"WindowNotOpen\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"WrongDepositAmount\",\"inputs\":[{\"name\":\"sent\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"required\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"WrongPhase\",\"inputs\":[{\"name\":\"current\",\"type\":\"uint8\",\"internalType\":\"enumPrrr.Phase\"},{\"name\":\"required\",\"type\":\"uint8\",\"internalType\":\"enumPrrr.Phase\"}]},{\"type\":\"error\",\"name\":\"ZeroAddress\",\"inputs\":[]}]",
}

// PrrrABI is the input ABI used to generate the binding from.
// Deprecated: Use PrrrMetaData.ABI instead.
var PrrrABI = PrrrMetaData.ABI

// Prrr is an auto generated Go binding around an Ethereum contract.
type Prrr struct {
	PrrrCaller     // Read-only binding to the contract
	PrrrTransactor // Write-only binding to the contract
	PrrrFilterer   // Log filterer for contract events
}

// PrrrCaller is an auto generated read-only Go binding around an Ethereum contract.
type PrrrCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PrrrTransactor is an auto generated write-only Go binding around an Ethereum contract.
type PrrrTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PrrrFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type PrrrFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PrrrSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type PrrrSession struct {
	Contract     *Prrr             // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// PrrrCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type PrrrCallerSession struct {
	Contract *PrrrCaller   // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts // Call options to use throughout this session
}

// PrrrTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type PrrrTransactorSession struct {
	Contract     *PrrrTransactor   // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// PrrrRaw is an auto generated low-level Go binding around an Ethereum contract.
type PrrrRaw struct {
	Contract *Prrr // Generic contract binding to access the raw methods on
}

// PrrrCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type PrrrCallerRaw struct {
	Contract *PrrrCaller // Generic read-only contract binding to access the raw methods on
}

// PrrrTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type PrrrTransactorRaw struct {
	Contract *PrrrTransactor // Generic write-only contract binding to access the raw methods on
}

// NewPrrr creates a new instance of Prrr, bound to a specific deployed contract.
func NewPrrr(address common.Address, backend bind.ContractBackend) (*Prrr, error) {
	contract, err := bindPrrr(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Prrr{PrrrCaller: PrrrCaller{contract: contract}, PrrrTransactor: PrrrTransactor{contract: contract}, PrrrFilterer: PrrrFilterer{contract: contract}}, nil
}

// NewPrrrCaller creates a new read-only instance of Prrr, bound to a specific deployed contract.
func NewPrrrCaller(address common.Address, caller bind.ContractCaller) (*PrrrCaller, error) {
	contract, err := bindPrrr(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &PrrrCaller{contract: contract}, nil
}

// NewPrrrTransactor creates a new write-only instance of Prrr, bound to a specific deployed contract.
func NewPrrrTransactor(address common.Address, transactor bind.ContractTransactor) (*PrrrTransactor, error) {
	contract, err := bindPrrr(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &PrrrTransactor{contract: contract}, nil
}

// NewPrrrFilterer creates a new log filterer instance of Prrr, bound to a specific deployed contract.
func NewPrrrFilterer(address common.Address, filterer bind.ContractFilterer) (*PrrrFilterer, error) {
	contract, err := bindPrrr(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &PrrrFilterer{contract: contract}, nil
}

// bindPrrr binds a generic wrapper to an already deployed contract.
func bindPrrr(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := PrrrMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Prrr *PrrrRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Prrr.Contract.PrrrCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Prrr *PrrrRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Prrr.Contract.PrrrTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Prrr *PrrrRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Prrr.Contract.PrrrTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Prrr *PrrrCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Prrr.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Prrr *PrrrTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Prrr.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Prrr *PrrrTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Prrr.Contract.contract.Transact(opts, method, params...)
}

// CHALLENGEDURATION is a free data retrieval call binding the contract method 0x67ab845b.
//
// Solidity: function CHALLENGE_DURATION() view returns(uint256)
func (_Prrr *PrrrCaller) CHALLENGEDURATION(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Prrr.contract.Call(opts, &out, "CHALLENGE_DURATION")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// CHALLENGEDURATION is a free data retrieval call binding the contract method 0x67ab845b.
//
// Solidity: function CHALLENGE_DURATION() view returns(uint256)
func (_Prrr *PrrrSession) CHALLENGEDURATION() (*big.Int, error) {
	return _Prrr.Contract.CHALLENGEDURATION(&_Prrr.CallOpts)
}

// CHALLENGEDURATION is a free data retrieval call binding the contract method 0x67ab845b.
//
// Solidity: function CHALLENGE_DURATION() view returns(uint256)
func (_Prrr *PrrrCallerSession) CHALLENGEDURATION() (*big.Int, error) {
	return _Prrr.Contract.CHALLENGEDURATION(&_Prrr.CallOpts)
}

// DEPOSIT is a free data retrieval call binding the contract method 0xd81c8e52.
//
// Solidity: function DEPOSIT() view returns(uint256)
func (_Prrr *PrrrCaller) DEPOSIT(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Prrr.contract.Call(opts, &out, "DEPOSIT")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// DEPOSIT is a free data retrieval call binding the contract method 0xd81c8e52.
//
// Solidity: function DEPOSIT() view returns(uint256)
func (_Prrr *PrrrSession) DEPOSIT() (*big.Int, error) {
	return _Prrr.Contract.DEPOSIT(&_Prrr.CallOpts)
}

// DEPOSIT is a free data retrieval call binding the contract method 0xd81c8e52.
//
// Solidity: function DEPOSIT() view returns(uint256)
func (_Prrr *PrrrCallerSession) DEPOSIT() (*big.Int, error) {
	return _Prrr.Contract.DEPOSIT(&_Prrr.CallOpts)
}

// MINCOMMITLEAD is a free data retrieval call binding the contract method 0x61e284fb.
//
// Solidity: function MIN_COMMIT_LEAD() view returns(uint64)
func (_Prrr *PrrrCaller) MINCOMMITLEAD(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _Prrr.contract.Call(opts, &out, "MIN_COMMIT_LEAD")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// MINCOMMITLEAD is a free data retrieval call binding the contract method 0x61e284fb.
//
// Solidity: function MIN_COMMIT_LEAD() view returns(uint64)
func (_Prrr *PrrrSession) MINCOMMITLEAD() (uint64, error) {
	return _Prrr.Contract.MINCOMMITLEAD(&_Prrr.CallOpts)
}

// MINCOMMITLEAD is a free data retrieval call binding the contract method 0x61e284fb.
//
// Solidity: function MIN_COMMIT_LEAD() view returns(uint64)
func (_Prrr *PrrrCallerSession) MINCOMMITLEAD() (uint64, error) {
	return _Prrr.Contract.MINCOMMITLEAD(&_Prrr.CallOpts)
}

// RANDAOLOOKAHEAD is a free data retrieval call binding the contract method 0xda6b30d1.
//
// Solidity: function RANDAO_LOOKAHEAD() view returns(uint64)
func (_Prrr *PrrrCaller) RANDAOLOOKAHEAD(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _Prrr.contract.Call(opts, &out, "RANDAO_LOOKAHEAD")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// RANDAOLOOKAHEAD is a free data retrieval call binding the contract method 0xda6b30d1.
//
// Solidity: function RANDAO_LOOKAHEAD() view returns(uint64)
func (_Prrr *PrrrSession) RANDAOLOOKAHEAD() (uint64, error) {
	return _Prrr.Contract.RANDAOLOOKAHEAD(&_Prrr.CallOpts)
}

// RANDAOLOOKAHEAD is a free data retrieval call binding the contract method 0xda6b30d1.
//
// Solidity: function RANDAO_LOOKAHEAD() view returns(uint64)
func (_Prrr *PrrrCallerSession) RANDAOLOOKAHEAD() (uint64, error) {
	return _Prrr.Contract.RANDAOLOOKAHEAD(&_Prrr.CallOpts)
}

// RMAX is a free data retrieval call binding the contract method 0x4aeae71b.
//
// Solidity: function RMAX() view returns(uint256)
func (_Prrr *PrrrCaller) RMAX(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Prrr.contract.Call(opts, &out, "RMAX")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// RMAX is a free data retrieval call binding the contract method 0x4aeae71b.
//
// Solidity: function RMAX() view returns(uint256)
func (_Prrr *PrrrSession) RMAX() (*big.Int, error) {
	return _Prrr.Contract.RMAX(&_Prrr.CallOpts)
}

// RMAX is a free data retrieval call binding the contract method 0x4aeae71b.
//
// Solidity: function RMAX() view returns(uint256)
func (_Prrr *PrrrCallerSession) RMAX() (*big.Int, error) {
	return _Prrr.Contract.RMAX(&_Prrr.CallOpts)
}

// RMIN is a free data retrieval call binding the contract method 0x27d7b3bd.
//
// Solidity: function RMIN() view returns(uint256)
func (_Prrr *PrrrCaller) RMIN(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Prrr.contract.Call(opts, &out, "RMIN")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// RMIN is a free data retrieval call binding the contract method 0x27d7b3bd.
//
// Solidity: function RMIN() view returns(uint256)
func (_Prrr *PrrrSession) RMIN() (*big.Int, error) {
	return _Prrr.Contract.RMIN(&_Prrr.CallOpts)
}

// RMIN is a free data retrieval call binding the contract method 0x27d7b3bd.
//
// Solidity: function RMIN() view returns(uint256)
func (_Prrr *PrrrCallerSession) RMIN() (*big.Int, error) {
	return _Prrr.Contract.RMIN(&_Prrr.CallOpts)
}

// SUBMITWINDOW is a free data retrieval call binding the contract method 0xf8619aae.
//
// Solidity: function SUBMIT_WINDOW() view returns(uint64)
func (_Prrr *PrrrCaller) SUBMITWINDOW(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _Prrr.contract.Call(opts, &out, "SUBMIT_WINDOW")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// SUBMITWINDOW is a free data retrieval call binding the contract method 0xf8619aae.
//
// Solidity: function SUBMIT_WINDOW() view returns(uint64)
func (_Prrr *PrrrSession) SUBMITWINDOW() (uint64, error) {
	return _Prrr.Contract.SUBMITWINDOW(&_Prrr.CallOpts)
}

// SUBMITWINDOW is a free data retrieval call binding the contract method 0xf8619aae.
//
// Solidity: function SUBMIT_WINDOW() view returns(uint64)
func (_Prrr *PrrrCallerSession) SUBMITWINDOW() (uint64, error) {
	return _Prrr.Contract.SUBMITWINDOW(&_Prrr.CallOpts)
}

// TPUB is a free data retrieval call binding the contract method 0xde70ff3b.
//
// Solidity: function TPUB() view returns(uint64)
func (_Prrr *PrrrCaller) TPUB(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _Prrr.contract.Call(opts, &out, "TPUB")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// TPUB is a free data retrieval call binding the contract method 0xde70ff3b.
//
// Solidity: function TPUB() view returns(uint64)
func (_Prrr *PrrrSession) TPUB() (uint64, error) {
	return _Prrr.Contract.TPUB(&_Prrr.CallOpts)
}

// TPUB is a free data retrieval call binding the contract method 0xde70ff3b.
//
// Solidity: function TPUB() view returns(uint64)
func (_Prrr *PrrrCallerSession) TPUB() (uint64, error) {
	return _Prrr.Contract.TPUB(&_Prrr.CallOpts)
}

// ChallengeDeadline is a free data retrieval call binding the contract method 0xa50297b6.
//
// Solidity: function challengeDeadline(uint64 ) view returns(uint256)
func (_Prrr *PrrrCaller) ChallengeDeadline(opts *bind.CallOpts, arg0 uint64) (*big.Int, error) {
	var out []interface{}
	err := _Prrr.contract.Call(opts, &out, "challengeDeadline", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ChallengeDeadline is a free data retrieval call binding the contract method 0xa50297b6.
//
// Solidity: function challengeDeadline(uint64 ) view returns(uint256)
func (_Prrr *PrrrSession) ChallengeDeadline(arg0 uint64) (*big.Int, error) {
	return _Prrr.Contract.ChallengeDeadline(&_Prrr.CallOpts, arg0)
}

// ChallengeDeadline is a free data retrieval call binding the contract method 0xa50297b6.
//
// Solidity: function challengeDeadline(uint64 ) view returns(uint256)
func (_Prrr *PrrrCallerSession) ChallengeDeadline(arg0 uint64) (*big.Int, error) {
	return _Prrr.Contract.ChallengeDeadline(&_Prrr.CallOpts, arg0)
}

// Commits is a free data retrieval call binding the contract method 0x18db5661.
//
// Solidity: function commits(uint64 , address ) view returns(bytes32)
func (_Prrr *PrrrCaller) Commits(opts *bind.CallOpts, arg0 uint64, arg1 common.Address) ([32]byte, error) {
	var out []interface{}
	err := _Prrr.contract.Call(opts, &out, "commits", arg0, arg1)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// Commits is a free data retrieval call binding the contract method 0x18db5661.
//
// Solidity: function commits(uint64 , address ) view returns(bytes32)
func (_Prrr *PrrrSession) Commits(arg0 uint64, arg1 common.Address) ([32]byte, error) {
	return _Prrr.Contract.Commits(&_Prrr.CallOpts, arg0, arg1)
}

// Commits is a free data retrieval call binding the contract method 0x18db5661.
//
// Solidity: function commits(uint64 , address ) view returns(bytes32)
func (_Prrr *PrrrCallerSession) Commits(arg0 uint64, arg1 common.Address) ([32]byte, error) {
	return _Prrr.Contract.Commits(&_Prrr.CallOpts, arg0, arg1)
}

// CurrentEpochId is a free data retrieval call binding the contract method 0xeacdc5ff.
//
// Solidity: function currentEpochId() view returns(uint64)
func (_Prrr *PrrrCaller) CurrentEpochId(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _Prrr.contract.Call(opts, &out, "currentEpochId")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// CurrentEpochId is a free data retrieval call binding the contract method 0xeacdc5ff.
//
// Solidity: function currentEpochId() view returns(uint64)
func (_Prrr *PrrrSession) CurrentEpochId() (uint64, error) {
	return _Prrr.Contract.CurrentEpochId(&_Prrr.CallOpts)
}

// CurrentEpochId is a free data retrieval call binding the contract method 0xeacdc5ff.
//
// Solidity: function currentEpochId() view returns(uint64)
func (_Prrr *PrrrCallerSession) CurrentEpochId() (uint64, error) {
	return _Prrr.Contract.CurrentEpochId(&_Prrr.CallOpts)
}

// CurrentPhase is a free data retrieval call binding the contract method 0x055ad42e.
//
// Solidity: function currentPhase() view returns(uint8)
func (_Prrr *PrrrCaller) CurrentPhase(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _Prrr.contract.Call(opts, &out, "currentPhase")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// CurrentPhase is a free data retrieval call binding the contract method 0x055ad42e.
//
// Solidity: function currentPhase() view returns(uint8)
func (_Prrr *PrrrSession) CurrentPhase() (uint8, error) {
	return _Prrr.Contract.CurrentPhase(&_Prrr.CallOpts)
}

// CurrentPhase is a free data retrieval call binding the contract method 0x055ad42e.
//
// Solidity: function currentPhase() view returns(uint8)
func (_Prrr *PrrrCallerSession) CurrentPhase() (uint8, error) {
	return _Prrr.Contract.CurrentPhase(&_Prrr.CallOpts)
}

// EpochFutureBlock is a free data retrieval call binding the contract method 0x828a3b65.
//
// Solidity: function epochFutureBlock(uint64 epochId) view returns(uint64)
func (_Prrr *PrrrCaller) EpochFutureBlock(opts *bind.CallOpts, epochId uint64) (uint64, error) {
	var out []interface{}
	err := _Prrr.contract.Call(opts, &out, "epochFutureBlock", epochId)

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// EpochFutureBlock is a free data retrieval call binding the contract method 0x828a3b65.
//
// Solidity: function epochFutureBlock(uint64 epochId) view returns(uint64)
func (_Prrr *PrrrSession) EpochFutureBlock(epochId uint64) (uint64, error) {
	return _Prrr.Contract.EpochFutureBlock(&_Prrr.CallOpts, epochId)
}

// EpochFutureBlock is a free data retrieval call binding the contract method 0x828a3b65.
//
// Solidity: function epochFutureBlock(uint64 epochId) view returns(uint64)
func (_Prrr *PrrrCallerSession) EpochFutureBlock(epochId uint64) (uint64, error) {
	return _Prrr.Contract.EpochFutureBlock(&_Prrr.CallOpts, epochId)
}

// EpochLength is a free data retrieval call binding the contract method 0x57d775f8.
//
// Solidity: function epochLength() view returns(uint64)
func (_Prrr *PrrrCaller) EpochLength(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _Prrr.contract.Call(opts, &out, "epochLength")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// EpochLength is a free data retrieval call binding the contract method 0x57d775f8.
//
// Solidity: function epochLength() view returns(uint64)
func (_Prrr *PrrrSession) EpochLength() (uint64, error) {
	return _Prrr.Contract.EpochLength(&_Prrr.CallOpts)
}

// EpochLength is a free data retrieval call binding the contract method 0x57d775f8.
//
// Solidity: function epochLength() view returns(uint64)
func (_Prrr *PrrrCallerSession) EpochLength() (uint64, error) {
	return _Prrr.Contract.EpochLength(&_Prrr.CallOpts)
}

// EpochQk is a free data retrieval call binding the contract method 0x52c9c616.
//
// Solidity: function epochQk(uint64 ) view returns(bytes32)
func (_Prrr *PrrrCaller) EpochQk(opts *bind.CallOpts, arg0 uint64) ([32]byte, error) {
	var out []interface{}
	err := _Prrr.contract.Call(opts, &out, "epochQk", arg0)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// EpochQk is a free data retrieval call binding the contract method 0x52c9c616.
//
// Solidity: function epochQk(uint64 ) view returns(bytes32)
func (_Prrr *PrrrSession) EpochQk(arg0 uint64) ([32]byte, error) {
	return _Prrr.Contract.EpochQk(&_Prrr.CallOpts, arg0)
}

// EpochQk is a free data retrieval call binding the contract method 0x52c9c616.
//
// Solidity: function epochQk(uint64 ) view returns(bytes32)
func (_Prrr *PrrrCallerSession) EpochQk(arg0 uint64) ([32]byte, error) {
	return _Prrr.Contract.EpochQk(&_Prrr.CallOpts, arg0)
}

// EpochSk is a free data retrieval call binding the contract method 0x5c1ac381.
//
// Solidity: function epochSk(uint64 ) view returns(bytes32)
func (_Prrr *PrrrCaller) EpochSk(opts *bind.CallOpts, arg0 uint64) ([32]byte, error) {
	var out []interface{}
	err := _Prrr.contract.Call(opts, &out, "epochSk", arg0)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// EpochSk is a free data retrieval call binding the contract method 0x5c1ac381.
//
// Solidity: function epochSk(uint64 ) view returns(bytes32)
func (_Prrr *PrrrSession) EpochSk(arg0 uint64) ([32]byte, error) {
	return _Prrr.Contract.EpochSk(&_Prrr.CallOpts, arg0)
}

// EpochSk is a free data retrieval call binding the contract method 0x5c1ac381.
//
// Solidity: function epochSk(uint64 ) view returns(bytes32)
func (_Prrr *PrrrCallerSession) EpochSk(arg0 uint64) ([32]byte, error) {
	return _Prrr.Contract.EpochSk(&_Prrr.CallOpts, arg0)
}

// EpochStartBlock is a free data retrieval call binding the contract method 0xe12e7be8.
//
// Solidity: function epochStartBlock(uint64 epochId) view returns(uint64)
func (_Prrr *PrrrCaller) EpochStartBlock(opts *bind.CallOpts, epochId uint64) (uint64, error) {
	var out []interface{}
	err := _Prrr.contract.Call(opts, &out, "epochStartBlock", epochId)

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// EpochStartBlock is a free data retrieval call binding the contract method 0xe12e7be8.
//
// Solidity: function epochStartBlock(uint64 epochId) view returns(uint64)
func (_Prrr *PrrrSession) EpochStartBlock(epochId uint64) (uint64, error) {
	return _Prrr.Contract.EpochStartBlock(&_Prrr.CallOpts, epochId)
}

// EpochStartBlock is a free data retrieval call binding the contract method 0xe12e7be8.
//
// Solidity: function epochStartBlock(uint64 epochId) view returns(uint64)
func (_Prrr *PrrrCallerSession) EpochStartBlock(epochId uint64) (uint64, error) {
	return _Prrr.Contract.EpochStartBlock(&_Prrr.CallOpts, epochId)
}

// FraudProof is a free data retrieval call binding the contract method 0x6f5c6efe.
//
// Solidity: function fraudProof() view returns(address)
func (_Prrr *PrrrCaller) FraudProof(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Prrr.contract.Call(opts, &out, "fraudProof")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// FraudProof is a free data retrieval call binding the contract method 0x6f5c6efe.
//
// Solidity: function fraudProof() view returns(address)
func (_Prrr *PrrrSession) FraudProof() (common.Address, error) {
	return _Prrr.Contract.FraudProof(&_Prrr.CallOpts)
}

// FraudProof is a free data retrieval call binding the contract method 0x6f5c6efe.
//
// Solidity: function fraudProof() view returns(address)
func (_Prrr *PrrrCallerSession) FraudProof() (common.Address, error) {
	return _Prrr.Contract.FraudProof(&_Prrr.CallOpts)
}

// FraudProven is a free data retrieval call binding the contract method 0x5867dba4.
//
// Solidity: function fraudProven(uint64 ) view returns(bool)
func (_Prrr *PrrrCaller) FraudProven(opts *bind.CallOpts, arg0 uint64) (bool, error) {
	var out []interface{}
	err := _Prrr.contract.Call(opts, &out, "fraudProven", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// FraudProven is a free data retrieval call binding the contract method 0x5867dba4.
//
// Solidity: function fraudProven(uint64 ) view returns(bool)
func (_Prrr *PrrrSession) FraudProven(arg0 uint64) (bool, error) {
	return _Prrr.Contract.FraudProven(&_Prrr.CallOpts, arg0)
}

// FraudProven is a free data retrieval call binding the contract method 0x5867dba4.
//
// Solidity: function fraudProven(uint64 ) view returns(bool)
func (_Prrr *PrrrCallerSession) FraudProven(arg0 uint64) (bool, error) {
	return _Prrr.Contract.FraudProven(&_Prrr.CallOpts, arg0)
}

// GetCommit is a free data retrieval call binding the contract method 0xa914a6b9.
//
// Solidity: function getCommit(uint64 epochId, address agent) view returns(bytes32)
func (_Prrr *PrrrCaller) GetCommit(opts *bind.CallOpts, epochId uint64, agent common.Address) ([32]byte, error) {
	var out []interface{}
	err := _Prrr.contract.Call(opts, &out, "getCommit", epochId, agent)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetCommit is a free data retrieval call binding the contract method 0xa914a6b9.
//
// Solidity: function getCommit(uint64 epochId, address agent) view returns(bytes32)
func (_Prrr *PrrrSession) GetCommit(epochId uint64, agent common.Address) ([32]byte, error) {
	return _Prrr.Contract.GetCommit(&_Prrr.CallOpts, epochId, agent)
}

// GetCommit is a free data retrieval call binding the contract method 0xa914a6b9.
//
// Solidity: function getCommit(uint64 epochId, address agent) view returns(bytes32)
func (_Prrr *PrrrCallerSession) GetCommit(epochId uint64, agent common.Address) ([32]byte, error) {
	return _Prrr.Contract.GetCommit(&_Prrr.CallOpts, epochId, agent)
}

// GetScore is a free data retrieval call binding the contract method 0x5a8b2fb2.
//
// Solidity: function getScore(uint64 epochId, bytes32 reportHash) view returns(uint256)
func (_Prrr *PrrrCaller) GetScore(opts *bind.CallOpts, epochId uint64, reportHash [32]byte) (*big.Int, error) {
	var out []interface{}
	err := _Prrr.contract.Call(opts, &out, "getScore", epochId, reportHash)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetScore is a free data retrieval call binding the contract method 0x5a8b2fb2.
//
// Solidity: function getScore(uint64 epochId, bytes32 reportHash) view returns(uint256)
func (_Prrr *PrrrSession) GetScore(epochId uint64, reportHash [32]byte) (*big.Int, error) {
	return _Prrr.Contract.GetScore(&_Prrr.CallOpts, epochId, reportHash)
}

// GetScore is a free data retrieval call binding the contract method 0x5a8b2fb2.
//
// Solidity: function getScore(uint64 epochId, bytes32 reportHash) view returns(uint256)
func (_Prrr *PrrrCallerSession) GetScore(epochId uint64, reportHash [32]byte) (*big.Int, error) {
	return _Prrr.Contract.GetScore(&_Prrr.CallOpts, epochId, reportHash)
}

// GetSubmittedBlock is a free data retrieval call binding the contract method 0x584d2958.
//
// Solidity: function getSubmittedBlock(uint64 epochId) view returns((address,address,uint256,uint256,uint256))
func (_Prrr *PrrrCaller) GetSubmittedBlock(opts *bind.CallOpts, epochId uint64) (PrrrSubmittedBlock, error) {
	var out []interface{}
	err := _Prrr.contract.Call(opts, &out, "getSubmittedBlock", epochId)

	if err != nil {
		return *new(PrrrSubmittedBlock), err
	}

	out0 := *abi.ConvertType(out[0], new(PrrrSubmittedBlock)).(*PrrrSubmittedBlock)

	return out0, err

}

// GetSubmittedBlock is a free data retrieval call binding the contract method 0x584d2958.
//
// Solidity: function getSubmittedBlock(uint64 epochId) view returns((address,address,uint256,uint256,uint256))
func (_Prrr *PrrrSession) GetSubmittedBlock(epochId uint64) (PrrrSubmittedBlock, error) {
	return _Prrr.Contract.GetSubmittedBlock(&_Prrr.CallOpts, epochId)
}

// GetSubmittedBlock is a free data retrieval call binding the contract method 0x584d2958.
//
// Solidity: function getSubmittedBlock(uint64 epochId) view returns((address,address,uint256,uint256,uint256))
func (_Prrr *PrrrCallerSession) GetSubmittedBlock(epochId uint64) (PrrrSubmittedBlock, error) {
	return _Prrr.Contract.GetSubmittedBlock(&_Prrr.CallOpts, epochId)
}

// HasEntered is a free data retrieval call binding the contract method 0xcc3b4004.
//
// Solidity: function hasEntered(uint64 epochId, address agent) view returns(bool)
func (_Prrr *PrrrCaller) HasEntered(opts *bind.CallOpts, epochId uint64, agent common.Address) (bool, error) {
	var out []interface{}
	err := _Prrr.contract.Call(opts, &out, "hasEntered", epochId, agent)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasEntered is a free data retrieval call binding the contract method 0xcc3b4004.
//
// Solidity: function hasEntered(uint64 epochId, address agent) view returns(bool)
func (_Prrr *PrrrSession) HasEntered(epochId uint64, agent common.Address) (bool, error) {
	return _Prrr.Contract.HasEntered(&_Prrr.CallOpts, epochId, agent)
}

// HasEntered is a free data retrieval call binding the contract method 0xcc3b4004.
//
// Solidity: function hasEntered(uint64 epochId, address agent) view returns(bool)
func (_Prrr *PrrrCallerSession) HasEntered(epochId uint64, agent common.Address) (bool, error) {
	return _Prrr.Contract.HasEntered(&_Prrr.CallOpts, epochId, agent)
}

// HashToAgent is a free data retrieval call binding the contract method 0x5b1b8159.
//
// Solidity: function hashToAgent(uint64 , bytes32 ) view returns(address)
func (_Prrr *PrrrCaller) HashToAgent(opts *bind.CallOpts, arg0 uint64, arg1 [32]byte) (common.Address, error) {
	var out []interface{}
	err := _Prrr.contract.Call(opts, &out, "hashToAgent", arg0, arg1)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// HashToAgent is a free data retrieval call binding the contract method 0x5b1b8159.
//
// Solidity: function hashToAgent(uint64 , bytes32 ) view returns(address)
func (_Prrr *PrrrSession) HashToAgent(arg0 uint64, arg1 [32]byte) (common.Address, error) {
	return _Prrr.Contract.HashToAgent(&_Prrr.CallOpts, arg0, arg1)
}

// HashToAgent is a free data retrieval call binding the contract method 0x5b1b8159.
//
// Solidity: function hashToAgent(uint64 , bytes32 ) view returns(address)
func (_Prrr *PrrrCallerSession) HashToAgent(arg0 uint64, arg1 [32]byte) (common.Address, error) {
	return _Prrr.Contract.HashToAgent(&_Prrr.CallOpts, arg0, arg1)
}

// Initialised is a free data retrieval call binding the contract method 0x07003bb4.
//
// Solidity: function initialised() view returns(bool)
func (_Prrr *PrrrCaller) Initialised(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _Prrr.contract.Call(opts, &out, "initialised")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Initialised is a free data retrieval call binding the contract method 0x07003bb4.
//
// Solidity: function initialised() view returns(bool)
func (_Prrr *PrrrSession) Initialised() (bool, error) {
	return _Prrr.Contract.Initialised(&_Prrr.CallOpts)
}

// Initialised is a free data retrieval call binding the contract method 0x07003bb4.
//
// Solidity: function initialised() view returns(bool)
func (_Prrr *PrrrCallerSession) Initialised() (bool, error) {
	return _Prrr.Contract.Initialised(&_Prrr.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_Prrr *PrrrCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Prrr.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_Prrr *PrrrSession) Owner() (common.Address, error) {
	return _Prrr.Contract.Owner(&_Prrr.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_Prrr *PrrrCallerSession) Owner() (common.Address, error) {
	return _Prrr.Contract.Owner(&_Prrr.CallOpts)
}

// PendingRewards is a free data retrieval call binding the contract method 0xa568c5a7.
//
// Solidity: function pendingRewards(uint64 , address ) view returns(uint256)
func (_Prrr *PrrrCaller) PendingRewards(opts *bind.CallOpts, arg0 uint64, arg1 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _Prrr.contract.Call(opts, &out, "pendingRewards", arg0, arg1)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PendingRewards is a free data retrieval call binding the contract method 0xa568c5a7.
//
// Solidity: function pendingRewards(uint64 , address ) view returns(uint256)
func (_Prrr *PrrrSession) PendingRewards(arg0 uint64, arg1 common.Address) (*big.Int, error) {
	return _Prrr.Contract.PendingRewards(&_Prrr.CallOpts, arg0, arg1)
}

// PendingRewards is a free data retrieval call binding the contract method 0xa568c5a7.
//
// Solidity: function pendingRewards(uint64 , address ) view returns(uint256)
func (_Prrr *PrrrCallerSession) PendingRewards(arg0 uint64, arg1 common.Address) (*big.Int, error) {
	return _Prrr.Contract.PendingRewards(&_Prrr.CallOpts, arg0, arg1)
}

// PhaseOf is a free data retrieval call binding the contract method 0x6da830a2.
//
// Solidity: function phaseOf(uint64 epochId) view returns(uint8)
func (_Prrr *PrrrCaller) PhaseOf(opts *bind.CallOpts, epochId uint64) (uint8, error) {
	var out []interface{}
	err := _Prrr.contract.Call(opts, &out, "phaseOf", epochId)

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// PhaseOf is a free data retrieval call binding the contract method 0x6da830a2.
//
// Solidity: function phaseOf(uint64 epochId) view returns(uint8)
func (_Prrr *PrrrSession) PhaseOf(epochId uint64) (uint8, error) {
	return _Prrr.Contract.PhaseOf(&_Prrr.CallOpts, epochId)
}

// PhaseOf is a free data retrieval call binding the contract method 0x6da830a2.
//
// Solidity: function phaseOf(uint64 epochId) view returns(uint8)
func (_Prrr *PrrrCallerSession) PhaseOf(epochId uint64) (uint8, error) {
	return _Prrr.Contract.PhaseOf(&_Prrr.CallOpts, epochId)
}

// SkCommitments is a free data retrieval call binding the contract method 0xb5be23a1.
//
// Solidity: function skCommitments(uint64 ) view returns(bytes32)
func (_Prrr *PrrrCaller) SkCommitments(opts *bind.CallOpts, arg0 uint64) ([32]byte, error) {
	var out []interface{}
	err := _Prrr.contract.Call(opts, &out, "skCommitments", arg0)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// SkCommitments is a free data retrieval call binding the contract method 0xb5be23a1.
//
// Solidity: function skCommitments(uint64 ) view returns(bytes32)
func (_Prrr *PrrrSession) SkCommitments(arg0 uint64) ([32]byte, error) {
	return _Prrr.Contract.SkCommitments(&_Prrr.CallOpts, arg0)
}

// SkCommitments is a free data retrieval call binding the contract method 0xb5be23a1.
//
// Solidity: function skCommitments(uint64 ) view returns(bytes32)
func (_Prrr *PrrrCallerSession) SkCommitments(arg0 uint64) ([32]byte, error) {
	return _Prrr.Contract.SkCommitments(&_Prrr.CallOpts, arg0)
}

// StartBlock is a free data retrieval call binding the contract method 0x48cd4cb1.
//
// Solidity: function startBlock() view returns(uint64)
func (_Prrr *PrrrCaller) StartBlock(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _Prrr.contract.Call(opts, &out, "startBlock")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// StartBlock is a free data retrieval call binding the contract method 0x48cd4cb1.
//
// Solidity: function startBlock() view returns(uint64)
func (_Prrr *PrrrSession) StartBlock() (uint64, error) {
	return _Prrr.Contract.StartBlock(&_Prrr.CallOpts)
}

// StartBlock is a free data retrieval call binding the contract method 0x48cd4cb1.
//
// Solidity: function startBlock() view returns(uint64)
func (_Prrr *PrrrCallerSession) StartBlock() (uint64, error) {
	return _Prrr.Contract.StartBlock(&_Prrr.CallOpts)
}

// SubmittedBlocks is a free data retrieval call binding the contract method 0x6500edbc.
//
// Solidity: function submittedBlocks(uint64 ) view returns(address rank1, address rank2, uint256 rank1Score, uint256 rank2Score, uint256 timestamp)
func (_Prrr *PrrrCaller) SubmittedBlocks(opts *bind.CallOpts, arg0 uint64) (struct {
	Rank1      common.Address
	Rank2      common.Address
	Rank1Score *big.Int
	Rank2Score *big.Int
	Timestamp  *big.Int
}, error) {
	var out []interface{}
	err := _Prrr.contract.Call(opts, &out, "submittedBlocks", arg0)

	outstruct := new(struct {
		Rank1      common.Address
		Rank2      common.Address
		Rank1Score *big.Int
		Rank2Score *big.Int
		Timestamp  *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Rank1 = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.Rank2 = *abi.ConvertType(out[1], new(common.Address)).(*common.Address)
	outstruct.Rank1Score = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.Rank2Score = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.Timestamp = *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// SubmittedBlocks is a free data retrieval call binding the contract method 0x6500edbc.
//
// Solidity: function submittedBlocks(uint64 ) view returns(address rank1, address rank2, uint256 rank1Score, uint256 rank2Score, uint256 timestamp)
func (_Prrr *PrrrSession) SubmittedBlocks(arg0 uint64) (struct {
	Rank1      common.Address
	Rank2      common.Address
	Rank1Score *big.Int
	Rank2Score *big.Int
	Timestamp  *big.Int
}, error) {
	return _Prrr.Contract.SubmittedBlocks(&_Prrr.CallOpts, arg0)
}

// SubmittedBlocks is a free data retrieval call binding the contract method 0x6500edbc.
//
// Solidity: function submittedBlocks(uint64 ) view returns(address rank1, address rank2, uint256 rank1Score, uint256 rank2Score, uint256 timestamp)
func (_Prrr *PrrrCallerSession) SubmittedBlocks(arg0 uint64) (struct {
	Rank1      common.Address
	Rank2      common.Address
	Rank1Score *big.Int
	Rank2Score *big.Int
	Timestamp  *big.Int
}, error) {
	return _Prrr.Contract.SubmittedBlocks(&_Prrr.CallOpts, arg0)
}

// Validator is a free data retrieval call binding the contract method 0x3a5381b5.
//
// Solidity: function validator() view returns(address)
func (_Prrr *PrrrCaller) Validator(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Prrr.contract.Call(opts, &out, "validator")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Validator is a free data retrieval call binding the contract method 0x3a5381b5.
//
// Solidity: function validator() view returns(address)
func (_Prrr *PrrrSession) Validator() (common.Address, error) {
	return _Prrr.Contract.Validator(&_Prrr.CallOpts)
}

// Validator is a free data retrieval call binding the contract method 0x3a5381b5.
//
// Solidity: function validator() view returns(address)
func (_Prrr *PrrrCallerSession) Validator() (common.Address, error) {
	return _Prrr.Contract.Validator(&_Prrr.CallOpts)
}

// CommitSk is a paid mutator transaction binding the contract method 0x72d0e2dc.
//
// Solidity: function commitSk(uint64 epochId, bytes32 skCommitment) returns()
func (_Prrr *PrrrTransactor) CommitSk(opts *bind.TransactOpts, epochId uint64, skCommitment [32]byte) (*types.Transaction, error) {
	return _Prrr.contract.Transact(opts, "commitSk", epochId, skCommitment)
}

// CommitSk is a paid mutator transaction binding the contract method 0x72d0e2dc.
//
// Solidity: function commitSk(uint64 epochId, bytes32 skCommitment) returns()
func (_Prrr *PrrrSession) CommitSk(epochId uint64, skCommitment [32]byte) (*types.Transaction, error) {
	return _Prrr.Contract.CommitSk(&_Prrr.TransactOpts, epochId, skCommitment)
}

// CommitSk is a paid mutator transaction binding the contract method 0x72d0e2dc.
//
// Solidity: function commitSk(uint64 epochId, bytes32 skCommitment) returns()
func (_Prrr *PrrrTransactorSession) CommitSk(epochId uint64, skCommitment [32]byte) (*types.Transaction, error) {
	return _Prrr.Contract.CommitSk(&_Prrr.TransactOpts, epochId, skCommitment)
}

// Enter is a paid mutator transaction binding the contract method 0x568ab21e.
//
// Solidity: function enter(bytes32 reportHash) payable returns()
func (_Prrr *PrrrTransactor) Enter(opts *bind.TransactOpts, reportHash [32]byte) (*types.Transaction, error) {
	return _Prrr.contract.Transact(opts, "enter", reportHash)
}

// Enter is a paid mutator transaction binding the contract method 0x568ab21e.
//
// Solidity: function enter(bytes32 reportHash) payable returns()
func (_Prrr *PrrrSession) Enter(reportHash [32]byte) (*types.Transaction, error) {
	return _Prrr.Contract.Enter(&_Prrr.TransactOpts, reportHash)
}

// Enter is a paid mutator transaction binding the contract method 0x568ab21e.
//
// Solidity: function enter(bytes32 reportHash) payable returns()
func (_Prrr *PrrrTransactorSession) Enter(reportHash [32]byte) (*types.Transaction, error) {
	return _Prrr.Contract.Enter(&_Prrr.TransactOpts, reportHash)
}

// InitGame is a paid mutator transaction binding the contract method 0x7bdabead.
//
// Solidity: function initGame(address _validator, address _fraudProof, uint64 _startBlock, uint64 _epochLength) returns()
func (_Prrr *PrrrTransactor) InitGame(opts *bind.TransactOpts, _validator common.Address, _fraudProof common.Address, _startBlock uint64, _epochLength uint64) (*types.Transaction, error) {
	return _Prrr.contract.Transact(opts, "initGame", _validator, _fraudProof, _startBlock, _epochLength)
}

// InitGame is a paid mutator transaction binding the contract method 0x7bdabead.
//
// Solidity: function initGame(address _validator, address _fraudProof, uint64 _startBlock, uint64 _epochLength) returns()
func (_Prrr *PrrrSession) InitGame(_validator common.Address, _fraudProof common.Address, _startBlock uint64, _epochLength uint64) (*types.Transaction, error) {
	return _Prrr.Contract.InitGame(&_Prrr.TransactOpts, _validator, _fraudProof, _startBlock, _epochLength)
}

// InitGame is a paid mutator transaction binding the contract method 0x7bdabead.
//
// Solidity: function initGame(address _validator, address _fraudProof, uint64 _startBlock, uint64 _epochLength) returns()
func (_Prrr *PrrrTransactorSession) InitGame(_validator common.Address, _fraudProof common.Address, _startBlock uint64, _epochLength uint64) (*types.Transaction, error) {
	return _Prrr.Contract.InitGame(&_Prrr.TransactOpts, _validator, _fraudProof, _startBlock, _epochLength)
}

// MarkFraudProven is a paid mutator transaction binding the contract method 0x746e3452.
//
// Solidity: function markFraudProven(uint64 epochId, bytes32 excludedHash) returns()
func (_Prrr *PrrrTransactor) MarkFraudProven(opts *bind.TransactOpts, epochId uint64, excludedHash [32]byte) (*types.Transaction, error) {
	return _Prrr.contract.Transact(opts, "markFraudProven", epochId, excludedHash)
}

// MarkFraudProven is a paid mutator transaction binding the contract method 0x746e3452.
//
// Solidity: function markFraudProven(uint64 epochId, bytes32 excludedHash) returns()
func (_Prrr *PrrrSession) MarkFraudProven(epochId uint64, excludedHash [32]byte) (*types.Transaction, error) {
	return _Prrr.Contract.MarkFraudProven(&_Prrr.TransactOpts, epochId, excludedHash)
}

// MarkFraudProven is a paid mutator transaction binding the contract method 0x746e3452.
//
// Solidity: function markFraudProven(uint64 epochId, bytes32 excludedHash) returns()
func (_Prrr *PrrrTransactorSession) MarkFraudProven(epochId uint64, excludedHash [32]byte) (*types.Transaction, error) {
	return _Prrr.Contract.MarkFraudProven(&_Prrr.TransactOpts, epochId, excludedHash)
}

// ReclaimDeposit is a paid mutator transaction binding the contract method 0x92d7380f.
//
// Solidity: function reclaimDeposit(uint64 epochId) returns()
func (_Prrr *PrrrTransactor) ReclaimDeposit(opts *bind.TransactOpts, epochId uint64) (*types.Transaction, error) {
	return _Prrr.contract.Transact(opts, "reclaimDeposit", epochId)
}

// ReclaimDeposit is a paid mutator transaction binding the contract method 0x92d7380f.
//
// Solidity: function reclaimDeposit(uint64 epochId) returns()
func (_Prrr *PrrrSession) ReclaimDeposit(epochId uint64) (*types.Transaction, error) {
	return _Prrr.Contract.ReclaimDeposit(&_Prrr.TransactOpts, epochId)
}

// ReclaimDeposit is a paid mutator transaction binding the contract method 0x92d7380f.
//
// Solidity: function reclaimDeposit(uint64 epochId) returns()
func (_Prrr *PrrrTransactorSession) ReclaimDeposit(epochId uint64) (*types.Transaction, error) {
	return _Prrr.Contract.ReclaimDeposit(&_Prrr.TransactOpts, epochId)
}

// SetChallengeDuration is a paid mutator transaction binding the contract method 0x22c3c1b3.
//
// Solidity: function setChallengeDuration(uint256 _duration) returns()
func (_Prrr *PrrrTransactor) SetChallengeDuration(opts *bind.TransactOpts, _duration *big.Int) (*types.Transaction, error) {
	return _Prrr.contract.Transact(opts, "setChallengeDuration", _duration)
}

// SetChallengeDuration is a paid mutator transaction binding the contract method 0x22c3c1b3.
//
// Solidity: function setChallengeDuration(uint256 _duration) returns()
func (_Prrr *PrrrSession) SetChallengeDuration(_duration *big.Int) (*types.Transaction, error) {
	return _Prrr.Contract.SetChallengeDuration(&_Prrr.TransactOpts, _duration)
}

// SetChallengeDuration is a paid mutator transaction binding the contract method 0x22c3c1b3.
//
// Solidity: function setChallengeDuration(uint256 _duration) returns()
func (_Prrr *PrrrTransactorSession) SetChallengeDuration(_duration *big.Int) (*types.Transaction, error) {
	return _Prrr.Contract.SetChallengeDuration(&_Prrr.TransactOpts, _duration)
}

// SetMinCommitLead is a paid mutator transaction binding the contract method 0x2b7ccde6.
//
// Solidity: function setMinCommitLead(uint64 _lead) returns()
func (_Prrr *PrrrTransactor) SetMinCommitLead(opts *bind.TransactOpts, _lead uint64) (*types.Transaction, error) {
	return _Prrr.contract.Transact(opts, "setMinCommitLead", _lead)
}

// SetMinCommitLead is a paid mutator transaction binding the contract method 0x2b7ccde6.
//
// Solidity: function setMinCommitLead(uint64 _lead) returns()
func (_Prrr *PrrrSession) SetMinCommitLead(_lead uint64) (*types.Transaction, error) {
	return _Prrr.Contract.SetMinCommitLead(&_Prrr.TransactOpts, _lead)
}

// SetMinCommitLead is a paid mutator transaction binding the contract method 0x2b7ccde6.
//
// Solidity: function setMinCommitLead(uint64 _lead) returns()
func (_Prrr *PrrrTransactorSession) SetMinCommitLead(_lead uint64) (*types.Transaction, error) {
	return _Prrr.Contract.SetMinCommitLead(&_Prrr.TransactOpts, _lead)
}

// SetRandaoLookahead is a paid mutator transaction binding the contract method 0x73be9be2.
//
// Solidity: function setRandaoLookahead(uint64 _lookahead) returns()
func (_Prrr *PrrrTransactor) SetRandaoLookahead(opts *bind.TransactOpts, _lookahead uint64) (*types.Transaction, error) {
	return _Prrr.contract.Transact(opts, "setRandaoLookahead", _lookahead)
}

// SetRandaoLookahead is a paid mutator transaction binding the contract method 0x73be9be2.
//
// Solidity: function setRandaoLookahead(uint64 _lookahead) returns()
func (_Prrr *PrrrSession) SetRandaoLookahead(_lookahead uint64) (*types.Transaction, error) {
	return _Prrr.Contract.SetRandaoLookahead(&_Prrr.TransactOpts, _lookahead)
}

// SetRandaoLookahead is a paid mutator transaction binding the contract method 0x73be9be2.
//
// Solidity: function setRandaoLookahead(uint64 _lookahead) returns()
func (_Prrr *PrrrTransactorSession) SetRandaoLookahead(_lookahead uint64) (*types.Transaction, error) {
	return _Prrr.Contract.SetRandaoLookahead(&_Prrr.TransactOpts, _lookahead)
}

// SetSubmitWindow is a paid mutator transaction binding the contract method 0x032e01c1.
//
// Solidity: function setSubmitWindow(uint64 _window) returns()
func (_Prrr *PrrrTransactor) SetSubmitWindow(opts *bind.TransactOpts, _window uint64) (*types.Transaction, error) {
	return _Prrr.contract.Transact(opts, "setSubmitWindow", _window)
}

// SetSubmitWindow is a paid mutator transaction binding the contract method 0x032e01c1.
//
// Solidity: function setSubmitWindow(uint64 _window) returns()
func (_Prrr *PrrrSession) SetSubmitWindow(_window uint64) (*types.Transaction, error) {
	return _Prrr.Contract.SetSubmitWindow(&_Prrr.TransactOpts, _window)
}

// SetSubmitWindow is a paid mutator transaction binding the contract method 0x032e01c1.
//
// Solidity: function setSubmitWindow(uint64 _window) returns()
func (_Prrr *PrrrTransactorSession) SetSubmitWindow(_window uint64) (*types.Transaction, error) {
	return _Prrr.Contract.SetSubmitWindow(&_Prrr.TransactOpts, _window)
}

// SetTpub is a paid mutator transaction binding the contract method 0x8c57b9c1.
//
// Solidity: function setTpub(uint64 _tpub) returns()
func (_Prrr *PrrrTransactor) SetTpub(opts *bind.TransactOpts, _tpub uint64) (*types.Transaction, error) {
	return _Prrr.contract.Transact(opts, "setTpub", _tpub)
}

// SetTpub is a paid mutator transaction binding the contract method 0x8c57b9c1.
//
// Solidity: function setTpub(uint64 _tpub) returns()
func (_Prrr *PrrrSession) SetTpub(_tpub uint64) (*types.Transaction, error) {
	return _Prrr.Contract.SetTpub(&_Prrr.TransactOpts, _tpub)
}

// SetTpub is a paid mutator transaction binding the contract method 0x8c57b9c1.
//
// Solidity: function setTpub(uint64 _tpub) returns()
func (_Prrr *PrrrTransactorSession) SetTpub(_tpub uint64) (*types.Transaction, error) {
	return _Prrr.Contract.SetTpub(&_Prrr.TransactOpts, _tpub)
}

// SubmitBlock is a paid mutator transaction binding the contract method 0x35115cd7.
//
// Solidity: function submitBlock(uint64 epochId, bytes32 Sk, bytes sig, bytes rlpHeader, bytes32 rank1Hash, bytes32 rank2Hash) returns()
func (_Prrr *PrrrTransactor) SubmitBlock(opts *bind.TransactOpts, epochId uint64, Sk [32]byte, sig []byte, rlpHeader []byte, rank1Hash [32]byte, rank2Hash [32]byte) (*types.Transaction, error) {
	return _Prrr.contract.Transact(opts, "submitBlock", epochId, Sk, sig, rlpHeader, rank1Hash, rank2Hash)
}

// SubmitBlock is a paid mutator transaction binding the contract method 0x35115cd7.
//
// Solidity: function submitBlock(uint64 epochId, bytes32 Sk, bytes sig, bytes rlpHeader, bytes32 rank1Hash, bytes32 rank2Hash) returns()
func (_Prrr *PrrrSession) SubmitBlock(epochId uint64, Sk [32]byte, sig []byte, rlpHeader []byte, rank1Hash [32]byte, rank2Hash [32]byte) (*types.Transaction, error) {
	return _Prrr.Contract.SubmitBlock(&_Prrr.TransactOpts, epochId, Sk, sig, rlpHeader, rank1Hash, rank2Hash)
}

// SubmitBlock is a paid mutator transaction binding the contract method 0x35115cd7.
//
// Solidity: function submitBlock(uint64 epochId, bytes32 Sk, bytes sig, bytes rlpHeader, bytes32 rank1Hash, bytes32 rank2Hash) returns()
func (_Prrr *PrrrTransactorSession) SubmitBlock(epochId uint64, Sk [32]byte, sig []byte, rlpHeader []byte, rank1Hash [32]byte, rank2Hash [32]byte) (*types.Transaction, error) {
	return _Prrr.Contract.SubmitBlock(&_Prrr.TransactOpts, epochId, Sk, sig, rlpHeader, rank1Hash, rank2Hash)
}

// WithdrawReward is a paid mutator transaction binding the contract method 0xb2c35c25.
//
// Solidity: function withdrawReward(uint64 epochId) returns()
func (_Prrr *PrrrTransactor) WithdrawReward(opts *bind.TransactOpts, epochId uint64) (*types.Transaction, error) {
	return _Prrr.contract.Transact(opts, "withdrawReward", epochId)
}

// WithdrawReward is a paid mutator transaction binding the contract method 0xb2c35c25.
//
// Solidity: function withdrawReward(uint64 epochId) returns()
func (_Prrr *PrrrSession) WithdrawReward(epochId uint64) (*types.Transaction, error) {
	return _Prrr.Contract.WithdrawReward(&_Prrr.TransactOpts, epochId)
}

// WithdrawReward is a paid mutator transaction binding the contract method 0xb2c35c25.
//
// Solidity: function withdrawReward(uint64 epochId) returns()
func (_Prrr *PrrrTransactorSession) WithdrawReward(epochId uint64) (*types.Transaction, error) {
	return _Prrr.Contract.WithdrawReward(&_Prrr.TransactOpts, epochId)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_Prrr *PrrrTransactor) Receive(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Prrr.contract.RawTransact(opts, nil) // calldata is disallowed for receive function
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_Prrr *PrrrSession) Receive() (*types.Transaction, error) {
	return _Prrr.Contract.Receive(&_Prrr.TransactOpts)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_Prrr *PrrrTransactorSession) Receive() (*types.Transaction, error) {
	return _Prrr.Contract.Receive(&_Prrr.TransactOpts)
}

// PrrrAgentEnteredIterator is returned from FilterAgentEntered and is used to iterate over the raw logs and unpacked data for AgentEntered events raised by the Prrr contract.
type PrrrAgentEnteredIterator struct {
	Event *PrrrAgentEntered // Event containing the contract specifics and raw log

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
func (it *PrrrAgentEnteredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PrrrAgentEntered)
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
		it.Event = new(PrrrAgentEntered)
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
func (it *PrrrAgentEnteredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PrrrAgentEnteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PrrrAgentEntered represents a AgentEntered event raised by the Prrr contract.
type PrrrAgentEntered struct {
	Agent      common.Address
	ReportHash [32]byte
	EpochId    uint64
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterAgentEntered is a free log retrieval operation binding the contract event 0x78c1cd1bef7869ee90a668fb44e94a94538d7ff34de9bd02add91a2b451776e2.
//
// Solidity: event AgentEntered(address indexed agent, bytes32 reportHash, uint64 indexed epochId)
func (_Prrr *PrrrFilterer) FilterAgentEntered(opts *bind.FilterOpts, agent []common.Address, epochId []uint64) (*PrrrAgentEnteredIterator, error) {

	var agentRule []interface{}
	for _, agentItem := range agent {
		agentRule = append(agentRule, agentItem)
	}

	var epochIdRule []interface{}
	for _, epochIdItem := range epochId {
		epochIdRule = append(epochIdRule, epochIdItem)
	}

	logs, sub, err := _Prrr.contract.FilterLogs(opts, "AgentEntered", agentRule, epochIdRule)
	if err != nil {
		return nil, err
	}
	return &PrrrAgentEnteredIterator{contract: _Prrr.contract, event: "AgentEntered", logs: logs, sub: sub}, nil
}

// WatchAgentEntered is a free log subscription operation binding the contract event 0x78c1cd1bef7869ee90a668fb44e94a94538d7ff34de9bd02add91a2b451776e2.
//
// Solidity: event AgentEntered(address indexed agent, bytes32 reportHash, uint64 indexed epochId)
func (_Prrr *PrrrFilterer) WatchAgentEntered(opts *bind.WatchOpts, sink chan<- *PrrrAgentEntered, agent []common.Address, epochId []uint64) (event.Subscription, error) {

	var agentRule []interface{}
	for _, agentItem := range agent {
		agentRule = append(agentRule, agentItem)
	}

	var epochIdRule []interface{}
	for _, epochIdItem := range epochId {
		epochIdRule = append(epochIdRule, epochIdItem)
	}

	logs, sub, err := _Prrr.contract.WatchLogs(opts, "AgentEntered", agentRule, epochIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PrrrAgentEntered)
				if err := _Prrr.contract.UnpackLog(event, "AgentEntered", log); err != nil {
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

// ParseAgentEntered is a log parse operation binding the contract event 0x78c1cd1bef7869ee90a668fb44e94a94538d7ff34de9bd02add91a2b451776e2.
//
// Solidity: event AgentEntered(address indexed agent, bytes32 reportHash, uint64 indexed epochId)
func (_Prrr *PrrrFilterer) ParseAgentEntered(log types.Log) (*PrrrAgentEntered, error) {
	event := new(PrrrAgentEntered)
	if err := _Prrr.contract.UnpackLog(event, "AgentEntered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PrrrDepositReclaimedIterator is returned from FilterDepositReclaimed and is used to iterate over the raw logs and unpacked data for DepositReclaimed events raised by the Prrr contract.
type PrrrDepositReclaimedIterator struct {
	Event *PrrrDepositReclaimed // Event containing the contract specifics and raw log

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
func (it *PrrrDepositReclaimedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PrrrDepositReclaimed)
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
		it.Event = new(PrrrDepositReclaimed)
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
func (it *PrrrDepositReclaimedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PrrrDepositReclaimedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PrrrDepositReclaimed represents a DepositReclaimed event raised by the Prrr contract.
type PrrrDepositReclaimed struct {
	Agent   common.Address
	EpochId uint64
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterDepositReclaimed is a free log retrieval operation binding the contract event 0xcc8d405682030e73a323f38afd05c399ccf357fcd564b85335a93462a6f39414.
//
// Solidity: event DepositReclaimed(address indexed agent, uint64 indexed epochId)
func (_Prrr *PrrrFilterer) FilterDepositReclaimed(opts *bind.FilterOpts, agent []common.Address, epochId []uint64) (*PrrrDepositReclaimedIterator, error) {

	var agentRule []interface{}
	for _, agentItem := range agent {
		agentRule = append(agentRule, agentItem)
	}
	var epochIdRule []interface{}
	for _, epochIdItem := range epochId {
		epochIdRule = append(epochIdRule, epochIdItem)
	}

	logs, sub, err := _Prrr.contract.FilterLogs(opts, "DepositReclaimed", agentRule, epochIdRule)
	if err != nil {
		return nil, err
	}
	return &PrrrDepositReclaimedIterator{contract: _Prrr.contract, event: "DepositReclaimed", logs: logs, sub: sub}, nil
}

// WatchDepositReclaimed is a free log subscription operation binding the contract event 0xcc8d405682030e73a323f38afd05c399ccf357fcd564b85335a93462a6f39414.
//
// Solidity: event DepositReclaimed(address indexed agent, uint64 indexed epochId)
func (_Prrr *PrrrFilterer) WatchDepositReclaimed(opts *bind.WatchOpts, sink chan<- *PrrrDepositReclaimed, agent []common.Address, epochId []uint64) (event.Subscription, error) {

	var agentRule []interface{}
	for _, agentItem := range agent {
		agentRule = append(agentRule, agentItem)
	}
	var epochIdRule []interface{}
	for _, epochIdItem := range epochId {
		epochIdRule = append(epochIdRule, epochIdItem)
	}

	logs, sub, err := _Prrr.contract.WatchLogs(opts, "DepositReclaimed", agentRule, epochIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PrrrDepositReclaimed)
				if err := _Prrr.contract.UnpackLog(event, "DepositReclaimed", log); err != nil {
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

// ParseDepositReclaimed is a log parse operation binding the contract event 0xcc8d405682030e73a323f38afd05c399ccf357fcd564b85335a93462a6f39414.
//
// Solidity: event DepositReclaimed(address indexed agent, uint64 indexed epochId)
func (_Prrr *PrrrFilterer) ParseDepositReclaimed(log types.Log) (*PrrrDepositReclaimed, error) {
	event := new(PrrrDepositReclaimed)
	if err := _Prrr.contract.UnpackLog(event, "DepositReclaimed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PrrrEpochSettledIterator is returned from FilterEpochSettled and is used to iterate over the raw logs and unpacked data for EpochSettled events raised by the Prrr contract.
type PrrrEpochSettledIterator struct {
	Event *PrrrEpochSettled // Event containing the contract specifics and raw log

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
func (it *PrrrEpochSettledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PrrrEpochSettled)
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
		it.Event = new(PrrrEpochSettled)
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
func (it *PrrrEpochSettledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PrrrEpochSettledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PrrrEpochSettled represents a EpochSettled event raised by the Prrr contract.
type PrrrEpochSettled struct {
	EpochId    uint64
	Rank1      common.Address
	Rank2      common.Address
	Rank1Score *big.Int
	Rank2Score *big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterEpochSettled is a free log retrieval operation binding the contract event 0xaa1fb375a3f7b2ac66e18fb27df8ec600e45882f4e268d543d4456fb3f29bbf0.
//
// Solidity: event EpochSettled(uint64 indexed epochId, address indexed rank1, address indexed rank2, uint256 rank1Score, uint256 rank2Score)
func (_Prrr *PrrrFilterer) FilterEpochSettled(opts *bind.FilterOpts, epochId []uint64, rank1 []common.Address, rank2 []common.Address) (*PrrrEpochSettledIterator, error) {

	var epochIdRule []interface{}
	for _, epochIdItem := range epochId {
		epochIdRule = append(epochIdRule, epochIdItem)
	}
	var rank1Rule []interface{}
	for _, rank1Item := range rank1 {
		rank1Rule = append(rank1Rule, rank1Item)
	}
	var rank2Rule []interface{}
	for _, rank2Item := range rank2 {
		rank2Rule = append(rank2Rule, rank2Item)
	}

	logs, sub, err := _Prrr.contract.FilterLogs(opts, "EpochSettled", epochIdRule, rank1Rule, rank2Rule)
	if err != nil {
		return nil, err
	}
	return &PrrrEpochSettledIterator{contract: _Prrr.contract, event: "EpochSettled", logs: logs, sub: sub}, nil
}

// WatchEpochSettled is a free log subscription operation binding the contract event 0xaa1fb375a3f7b2ac66e18fb27df8ec600e45882f4e268d543d4456fb3f29bbf0.
//
// Solidity: event EpochSettled(uint64 indexed epochId, address indexed rank1, address indexed rank2, uint256 rank1Score, uint256 rank2Score)
func (_Prrr *PrrrFilterer) WatchEpochSettled(opts *bind.WatchOpts, sink chan<- *PrrrEpochSettled, epochId []uint64, rank1 []common.Address, rank2 []common.Address) (event.Subscription, error) {

	var epochIdRule []interface{}
	for _, epochIdItem := range epochId {
		epochIdRule = append(epochIdRule, epochIdItem)
	}
	var rank1Rule []interface{}
	for _, rank1Item := range rank1 {
		rank1Rule = append(rank1Rule, rank1Item)
	}
	var rank2Rule []interface{}
	for _, rank2Item := range rank2 {
		rank2Rule = append(rank2Rule, rank2Item)
	}

	logs, sub, err := _Prrr.contract.WatchLogs(opts, "EpochSettled", epochIdRule, rank1Rule, rank2Rule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PrrrEpochSettled)
				if err := _Prrr.contract.UnpackLog(event, "EpochSettled", log); err != nil {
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

// ParseEpochSettled is a log parse operation binding the contract event 0xaa1fb375a3f7b2ac66e18fb27df8ec600e45882f4e268d543d4456fb3f29bbf0.
//
// Solidity: event EpochSettled(uint64 indexed epochId, address indexed rank1, address indexed rank2, uint256 rank1Score, uint256 rank2Score)
func (_Prrr *PrrrFilterer) ParseEpochSettled(log types.Log) (*PrrrEpochSettled, error) {
	event := new(PrrrEpochSettled)
	if err := _Prrr.contract.UnpackLog(event, "EpochSettled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PrrrFraudConfirmedIterator is returned from FilterFraudConfirmed and is used to iterate over the raw logs and unpacked data for FraudConfirmed events raised by the Prrr contract.
type PrrrFraudConfirmedIterator struct {
	Event *PrrrFraudConfirmed // Event containing the contract specifics and raw log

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
func (it *PrrrFraudConfirmedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PrrrFraudConfirmed)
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
		it.Event = new(PrrrFraudConfirmed)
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
func (it *PrrrFraudConfirmedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PrrrFraudConfirmedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PrrrFraudConfirmed represents a FraudConfirmed event raised by the Prrr contract.
type PrrrFraudConfirmed struct {
	EpochId uint64
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterFraudConfirmed is a free log retrieval operation binding the contract event 0x89c65b942fe27537516d529c3a8876d83c938b50c1391c4333394621eb93e973.
//
// Solidity: event FraudConfirmed(uint64 indexed epochId)
func (_Prrr *PrrrFilterer) FilterFraudConfirmed(opts *bind.FilterOpts, epochId []uint64) (*PrrrFraudConfirmedIterator, error) {

	var epochIdRule []interface{}
	for _, epochIdItem := range epochId {
		epochIdRule = append(epochIdRule, epochIdItem)
	}

	logs, sub, err := _Prrr.contract.FilterLogs(opts, "FraudConfirmed", epochIdRule)
	if err != nil {
		return nil, err
	}
	return &PrrrFraudConfirmedIterator{contract: _Prrr.contract, event: "FraudConfirmed", logs: logs, sub: sub}, nil
}

// WatchFraudConfirmed is a free log subscription operation binding the contract event 0x89c65b942fe27537516d529c3a8876d83c938b50c1391c4333394621eb93e973.
//
// Solidity: event FraudConfirmed(uint64 indexed epochId)
func (_Prrr *PrrrFilterer) WatchFraudConfirmed(opts *bind.WatchOpts, sink chan<- *PrrrFraudConfirmed, epochId []uint64) (event.Subscription, error) {

	var epochIdRule []interface{}
	for _, epochIdItem := range epochId {
		epochIdRule = append(epochIdRule, epochIdItem)
	}

	logs, sub, err := _Prrr.contract.WatchLogs(opts, "FraudConfirmed", epochIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PrrrFraudConfirmed)
				if err := _Prrr.contract.UnpackLog(event, "FraudConfirmed", log); err != nil {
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

// ParseFraudConfirmed is a log parse operation binding the contract event 0x89c65b942fe27537516d529c3a8876d83c938b50c1391c4333394621eb93e973.
//
// Solidity: event FraudConfirmed(uint64 indexed epochId)
func (_Prrr *PrrrFilterer) ParseFraudConfirmed(log types.Log) (*PrrrFraudConfirmed, error) {
	event := new(PrrrFraudConfirmed)
	if err := _Prrr.contract.UnpackLog(event, "FraudConfirmed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PrrrFraudProofSetIterator is returned from FilterFraudProofSet and is used to iterate over the raw logs and unpacked data for FraudProofSet events raised by the Prrr contract.
type PrrrFraudProofSetIterator struct {
	Event *PrrrFraudProofSet // Event containing the contract specifics and raw log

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
func (it *PrrrFraudProofSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PrrrFraudProofSet)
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
		it.Event = new(PrrrFraudProofSet)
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
func (it *PrrrFraudProofSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PrrrFraudProofSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PrrrFraudProofSet represents a FraudProofSet event raised by the Prrr contract.
type PrrrFraudProofSet struct {
	FraudProof common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterFraudProofSet is a free log retrieval operation binding the contract event 0xbde91f6a3f55201f9f12d9ec2108e563a954b2ac8b40e344c61ccd9f161a0ea9.
//
// Solidity: event FraudProofSet(address indexed fraudProof)
func (_Prrr *PrrrFilterer) FilterFraudProofSet(opts *bind.FilterOpts, fraudProof []common.Address) (*PrrrFraudProofSetIterator, error) {

	var fraudProofRule []interface{}
	for _, fraudProofItem := range fraudProof {
		fraudProofRule = append(fraudProofRule, fraudProofItem)
	}

	logs, sub, err := _Prrr.contract.FilterLogs(opts, "FraudProofSet", fraudProofRule)
	if err != nil {
		return nil, err
	}
	return &PrrrFraudProofSetIterator{contract: _Prrr.contract, event: "FraudProofSet", logs: logs, sub: sub}, nil
}

// WatchFraudProofSet is a free log subscription operation binding the contract event 0xbde91f6a3f55201f9f12d9ec2108e563a954b2ac8b40e344c61ccd9f161a0ea9.
//
// Solidity: event FraudProofSet(address indexed fraudProof)
func (_Prrr *PrrrFilterer) WatchFraudProofSet(opts *bind.WatchOpts, sink chan<- *PrrrFraudProofSet, fraudProof []common.Address) (event.Subscription, error) {

	var fraudProofRule []interface{}
	for _, fraudProofItem := range fraudProof {
		fraudProofRule = append(fraudProofRule, fraudProofItem)
	}

	logs, sub, err := _Prrr.contract.WatchLogs(opts, "FraudProofSet", fraudProofRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PrrrFraudProofSet)
				if err := _Prrr.contract.UnpackLog(event, "FraudProofSet", log); err != nil {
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

// ParseFraudProofSet is a log parse operation binding the contract event 0xbde91f6a3f55201f9f12d9ec2108e563a954b2ac8b40e344c61ccd9f161a0ea9.
//
// Solidity: event FraudProofSet(address indexed fraudProof)
func (_Prrr *PrrrFilterer) ParseFraudProofSet(log types.Log) (*PrrrFraudProofSet, error) {
	event := new(PrrrFraudProofSet)
	if err := _Prrr.contract.UnpackLog(event, "FraudProofSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PrrrGameInitialisedIterator is returned from FilterGameInitialised and is used to iterate over the raw logs and unpacked data for GameInitialised events raised by the Prrr contract.
type PrrrGameInitialisedIterator struct {
	Event *PrrrGameInitialised // Event containing the contract specifics and raw log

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
func (it *PrrrGameInitialisedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PrrrGameInitialised)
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
		it.Event = new(PrrrGameInitialised)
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
func (it *PrrrGameInitialisedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PrrrGameInitialisedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PrrrGameInitialised represents a GameInitialised event raised by the Prrr contract.
type PrrrGameInitialised struct {
	StartBlock uint64
	Interval   uint64
	Deposit    *big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterGameInitialised is a free log retrieval operation binding the contract event 0xd88707f7d5c1cd9b9f8df5cae179069fbc733cdc4af3f78e502ada4f2664ca09.
//
// Solidity: event GameInitialised(uint64 startBlock, uint64 interval, uint256 deposit)
func (_Prrr *PrrrFilterer) FilterGameInitialised(opts *bind.FilterOpts) (*PrrrGameInitialisedIterator, error) {

	logs, sub, err := _Prrr.contract.FilterLogs(opts, "GameInitialised")
	if err != nil {
		return nil, err
	}
	return &PrrrGameInitialisedIterator{contract: _Prrr.contract, event: "GameInitialised", logs: logs, sub: sub}, nil
}

// WatchGameInitialised is a free log subscription operation binding the contract event 0xd88707f7d5c1cd9b9f8df5cae179069fbc733cdc4af3f78e502ada4f2664ca09.
//
// Solidity: event GameInitialised(uint64 startBlock, uint64 interval, uint256 deposit)
func (_Prrr *PrrrFilterer) WatchGameInitialised(opts *bind.WatchOpts, sink chan<- *PrrrGameInitialised) (event.Subscription, error) {

	logs, sub, err := _Prrr.contract.WatchLogs(opts, "GameInitialised")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PrrrGameInitialised)
				if err := _Prrr.contract.UnpackLog(event, "GameInitialised", log); err != nil {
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

// ParseGameInitialised is a log parse operation binding the contract event 0xd88707f7d5c1cd9b9f8df5cae179069fbc733cdc4af3f78e502ada4f2664ca09.
//
// Solidity: event GameInitialised(uint64 startBlock, uint64 interval, uint256 deposit)
func (_Prrr *PrrrFilterer) ParseGameInitialised(log types.Log) (*PrrrGameInitialised, error) {
	event := new(PrrrGameInitialised)
	if err := _Prrr.contract.UnpackLog(event, "GameInitialised", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PrrrRewardWithdrawnIterator is returned from FilterRewardWithdrawn and is used to iterate over the raw logs and unpacked data for RewardWithdrawn events raised by the Prrr contract.
type PrrrRewardWithdrawnIterator struct {
	Event *PrrrRewardWithdrawn // Event containing the contract specifics and raw log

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
func (it *PrrrRewardWithdrawnIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PrrrRewardWithdrawn)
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
		it.Event = new(PrrrRewardWithdrawn)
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
func (it *PrrrRewardWithdrawnIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PrrrRewardWithdrawnIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PrrrRewardWithdrawn represents a RewardWithdrawn event raised by the Prrr contract.
type PrrrRewardWithdrawn struct {
	Agent   common.Address
	Amount  *big.Int
	EpochId uint64
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRewardWithdrawn is a free log retrieval operation binding the contract event 0xf198aafc137c766d91a98cd791f833929c3f6ee2c40e9d8213b5298daea224a0.
//
// Solidity: event RewardWithdrawn(address indexed agent, uint256 amount, uint64 indexed epochId)
func (_Prrr *PrrrFilterer) FilterRewardWithdrawn(opts *bind.FilterOpts, agent []common.Address, epochId []uint64) (*PrrrRewardWithdrawnIterator, error) {

	var agentRule []interface{}
	for _, agentItem := range agent {
		agentRule = append(agentRule, agentItem)
	}

	var epochIdRule []interface{}
	for _, epochIdItem := range epochId {
		epochIdRule = append(epochIdRule, epochIdItem)
	}

	logs, sub, err := _Prrr.contract.FilterLogs(opts, "RewardWithdrawn", agentRule, epochIdRule)
	if err != nil {
		return nil, err
	}
	return &PrrrRewardWithdrawnIterator{contract: _Prrr.contract, event: "RewardWithdrawn", logs: logs, sub: sub}, nil
}

// WatchRewardWithdrawn is a free log subscription operation binding the contract event 0xf198aafc137c766d91a98cd791f833929c3f6ee2c40e9d8213b5298daea224a0.
//
// Solidity: event RewardWithdrawn(address indexed agent, uint256 amount, uint64 indexed epochId)
func (_Prrr *PrrrFilterer) WatchRewardWithdrawn(opts *bind.WatchOpts, sink chan<- *PrrrRewardWithdrawn, agent []common.Address, epochId []uint64) (event.Subscription, error) {

	var agentRule []interface{}
	for _, agentItem := range agent {
		agentRule = append(agentRule, agentItem)
	}

	var epochIdRule []interface{}
	for _, epochIdItem := range epochId {
		epochIdRule = append(epochIdRule, epochIdItem)
	}

	logs, sub, err := _Prrr.contract.WatchLogs(opts, "RewardWithdrawn", agentRule, epochIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PrrrRewardWithdrawn)
				if err := _Prrr.contract.UnpackLog(event, "RewardWithdrawn", log); err != nil {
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

// ParseRewardWithdrawn is a log parse operation binding the contract event 0xf198aafc137c766d91a98cd791f833929c3f6ee2c40e9d8213b5298daea224a0.
//
// Solidity: event RewardWithdrawn(address indexed agent, uint256 amount, uint64 indexed epochId)
func (_Prrr *PrrrFilterer) ParseRewardWithdrawn(log types.Log) (*PrrrRewardWithdrawn, error) {
	event := new(PrrrRewardWithdrawn)
	if err := _Prrr.contract.UnpackLog(event, "RewardWithdrawn", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PrrrRewardsLockedIterator is returned from FilterRewardsLocked and is used to iterate over the raw logs and unpacked data for RewardsLocked events raised by the Prrr contract.
type PrrrRewardsLockedIterator struct {
	Event *PrrrRewardsLocked // Event containing the contract specifics and raw log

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
func (it *PrrrRewardsLockedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PrrrRewardsLocked)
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
		it.Event = new(PrrrRewardsLocked)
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
func (it *PrrrRewardsLockedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PrrrRewardsLockedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PrrrRewardsLocked represents a RewardsLocked event raised by the Prrr contract.
type PrrrRewardsLocked struct {
	EpochId         uint64
	Rank1           common.Address
	Rank1Reward     *big.Int
	ValidatorAddr   common.Address
	ValidatorReward *big.Int
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterRewardsLocked is a free log retrieval operation binding the contract event 0xe4964c4c1ef3c625a192c139aa2a71ce032e8c7706e3cc227966efc97f2207af.
//
// Solidity: event RewardsLocked(uint64 indexed epochId, address rank1, uint256 rank1Reward, address validatorAddr, uint256 validatorReward)
func (_Prrr *PrrrFilterer) FilterRewardsLocked(opts *bind.FilterOpts, epochId []uint64) (*PrrrRewardsLockedIterator, error) {

	var epochIdRule []interface{}
	for _, epochIdItem := range epochId {
		epochIdRule = append(epochIdRule, epochIdItem)
	}

	logs, sub, err := _Prrr.contract.FilterLogs(opts, "RewardsLocked", epochIdRule)
	if err != nil {
		return nil, err
	}
	return &PrrrRewardsLockedIterator{contract: _Prrr.contract, event: "RewardsLocked", logs: logs, sub: sub}, nil
}

// WatchRewardsLocked is a free log subscription operation binding the contract event 0xe4964c4c1ef3c625a192c139aa2a71ce032e8c7706e3cc227966efc97f2207af.
//
// Solidity: event RewardsLocked(uint64 indexed epochId, address rank1, uint256 rank1Reward, address validatorAddr, uint256 validatorReward)
func (_Prrr *PrrrFilterer) WatchRewardsLocked(opts *bind.WatchOpts, sink chan<- *PrrrRewardsLocked, epochId []uint64) (event.Subscription, error) {

	var epochIdRule []interface{}
	for _, epochIdItem := range epochId {
		epochIdRule = append(epochIdRule, epochIdItem)
	}

	logs, sub, err := _Prrr.contract.WatchLogs(opts, "RewardsLocked", epochIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PrrrRewardsLocked)
				if err := _Prrr.contract.UnpackLog(event, "RewardsLocked", log); err != nil {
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

// ParseRewardsLocked is a log parse operation binding the contract event 0xe4964c4c1ef3c625a192c139aa2a71ce032e8c7706e3cc227966efc97f2207af.
//
// Solidity: event RewardsLocked(uint64 indexed epochId, address rank1, uint256 rank1Reward, address validatorAddr, uint256 validatorReward)
func (_Prrr *PrrrFilterer) ParseRewardsLocked(log types.Log) (*PrrrRewardsLocked, error) {
	event := new(PrrrRewardsLocked)
	if err := _Prrr.contract.UnpackLog(event, "RewardsLocked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PrrrSkCommittedIterator is returned from FilterSkCommitted and is used to iterate over the raw logs and unpacked data for SkCommitted events raised by the Prrr contract.
type PrrrSkCommittedIterator struct {
	Event *PrrrSkCommitted // Event containing the contract specifics and raw log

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
func (it *PrrrSkCommittedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PrrrSkCommitted)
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
		it.Event = new(PrrrSkCommitted)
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
func (it *PrrrSkCommittedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PrrrSkCommittedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PrrrSkCommitted represents a SkCommitted event raised by the Prrr contract.
type PrrrSkCommitted struct {
	EpochId      uint64
	SkCommitment [32]byte
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterSkCommitted is a free log retrieval operation binding the contract event 0x676a7e82c74a06f982219c3beacfc68a58391f0d243c0141a7f9a39b68f54d75.
//
// Solidity: event SkCommitted(uint64 indexed epochId, bytes32 skCommitment)
func (_Prrr *PrrrFilterer) FilterSkCommitted(opts *bind.FilterOpts, epochId []uint64) (*PrrrSkCommittedIterator, error) {

	var epochIdRule []interface{}
	for _, epochIdItem := range epochId {
		epochIdRule = append(epochIdRule, epochIdItem)
	}

	logs, sub, err := _Prrr.contract.FilterLogs(opts, "SkCommitted", epochIdRule)
	if err != nil {
		return nil, err
	}
	return &PrrrSkCommittedIterator{contract: _Prrr.contract, event: "SkCommitted", logs: logs, sub: sub}, nil
}

// WatchSkCommitted is a free log subscription operation binding the contract event 0x676a7e82c74a06f982219c3beacfc68a58391f0d243c0141a7f9a39b68f54d75.
//
// Solidity: event SkCommitted(uint64 indexed epochId, bytes32 skCommitment)
func (_Prrr *PrrrFilterer) WatchSkCommitted(opts *bind.WatchOpts, sink chan<- *PrrrSkCommitted, epochId []uint64) (event.Subscription, error) {

	var epochIdRule []interface{}
	for _, epochIdItem := range epochId {
		epochIdRule = append(epochIdRule, epochIdItem)
	}

	logs, sub, err := _Prrr.contract.WatchLogs(opts, "SkCommitted", epochIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PrrrSkCommitted)
				if err := _Prrr.contract.UnpackLog(event, "SkCommitted", log); err != nil {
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

// ParseSkCommitted is a log parse operation binding the contract event 0x676a7e82c74a06f982219c3beacfc68a58391f0d243c0141a7f9a39b68f54d75.
//
// Solidity: event SkCommitted(uint64 indexed epochId, bytes32 skCommitment)
func (_Prrr *PrrrFilterer) ParseSkCommitted(log types.Log) (*PrrrSkCommitted, error) {
	event := new(PrrrSkCommitted)
	if err := _Prrr.contract.UnpackLog(event, "SkCommitted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PrrrValidatorSetIterator is returned from FilterValidatorSet and is used to iterate over the raw logs and unpacked data for ValidatorSet events raised by the Prrr contract.
type PrrrValidatorSetIterator struct {
	Event *PrrrValidatorSet // Event containing the contract specifics and raw log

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
func (it *PrrrValidatorSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PrrrValidatorSet)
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
		it.Event = new(PrrrValidatorSet)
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
func (it *PrrrValidatorSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PrrrValidatorSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PrrrValidatorSet represents a ValidatorSet event raised by the Prrr contract.
type PrrrValidatorSet struct {
	Validator common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterValidatorSet is a free log retrieval operation binding the contract event 0x128d225533052ebf55fcccaa33435927c3530b794ac392f55bfda36e7d474543.
//
// Solidity: event ValidatorSet(address indexed validator)
func (_Prrr *PrrrFilterer) FilterValidatorSet(opts *bind.FilterOpts, validator []common.Address) (*PrrrValidatorSetIterator, error) {

	var validatorRule []interface{}
	for _, validatorItem := range validator {
		validatorRule = append(validatorRule, validatorItem)
	}

	logs, sub, err := _Prrr.contract.FilterLogs(opts, "ValidatorSet", validatorRule)
	if err != nil {
		return nil, err
	}
	return &PrrrValidatorSetIterator{contract: _Prrr.contract, event: "ValidatorSet", logs: logs, sub: sub}, nil
}

// WatchValidatorSet is a free log subscription operation binding the contract event 0x128d225533052ebf55fcccaa33435927c3530b794ac392f55bfda36e7d474543.
//
// Solidity: event ValidatorSet(address indexed validator)
func (_Prrr *PrrrFilterer) WatchValidatorSet(opts *bind.WatchOpts, sink chan<- *PrrrValidatorSet, validator []common.Address) (event.Subscription, error) {

	var validatorRule []interface{}
	for _, validatorItem := range validator {
		validatorRule = append(validatorRule, validatorItem)
	}

	logs, sub, err := _Prrr.contract.WatchLogs(opts, "ValidatorSet", validatorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PrrrValidatorSet)
				if err := _Prrr.contract.UnpackLog(event, "ValidatorSet", log); err != nil {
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

// ParseValidatorSet is a log parse operation binding the contract event 0x128d225533052ebf55fcccaa33435927c3530b794ac392f55bfda36e7d474543.
//
// Solidity: event ValidatorSet(address indexed validator)
func (_Prrr *PrrrFilterer) ParseValidatorSet(log types.Log) (*PrrrValidatorSet, error) {
	event := new(PrrrValidatorSet)
	if err := _Prrr.contract.UnpackLog(event, "ValidatorSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
