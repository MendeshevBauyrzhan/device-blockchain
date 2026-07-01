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

// DeviceRegistryDeviceRecord is an auto generated low-level Go binding around an user-defined struct.
type DeviceRegistryDeviceRecord struct {
	Imei         string
	Manufacturer string
	Model        string
	Status       uint8
	Owner        common.Address
	RegisteredBy common.Address
	RegisteredAt *big.Int
	UpdatedAt    *big.Int
	DataHash     [32]byte
}

// DeviceRegistryMetaData contains all meta data concerning the DeviceRegistry contract.
var DeviceRegistryMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"AUDITOR_ROLE\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"DEFAULT_ADMIN_ROLE\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"OPERATOR_ROLE\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"REGULATOR_ROLE\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"deviceRegistered\",\"inputs\":[{\"name\":\"imei\",\"type\":\"string\",\"internalType\":\"string\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getAllImei\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"string[]\",\"internalType\":\"string[]\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getDevice\",\"inputs\":[{\"name\":\"imei\",\"type\":\"string\",\"internalType\":\"string\"}],\"outputs\":[{\"name\":\"\",\"type\":\"tuple\",\"internalType\":\"structDeviceRegistry.DeviceRecord\",\"components\":[{\"name\":\"imei\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"manufacturer\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"model\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"status\",\"type\":\"uint8\",\"internalType\":\"enumDeviceRegistry.DeviceStatus\"},{\"name\":\"owner\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"registeredBy\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"registeredAt\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"updatedAt\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"dataHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getHistory\",\"inputs\":[{\"name\":\"imei\",\"type\":\"string\",\"internalType\":\"string\"}],\"outputs\":[{\"name\":\"\",\"type\":\"tuple[]\",\"internalType\":\"structDeviceRegistry.DeviceRecord[]\",\"components\":[{\"name\":\"imei\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"manufacturer\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"model\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"status\",\"type\":\"uint8\",\"internalType\":\"enumDeviceRegistry.DeviceStatus\"},{\"name\":\"owner\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"registeredBy\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"registeredAt\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"updatedAt\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"dataHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getHistoryLength\",\"inputs\":[{\"name\":\"imei\",\"type\":\"string\",\"internalType\":\"string\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getRoleAdmin\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"grantAuditor\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"grantOperator\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"grantRegulator\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"grantRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"hasRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"isAdmin\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"isAuditor\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"isOperator\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"isRegulator\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"registerDevice\",\"inputs\":[{\"name\":\"imei\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"manufacturer\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"model\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"owner\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"dataHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"renounceRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"callerConfirmation\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"revokeOperator\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"revokeRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"supportsInterface\",\"inputs\":[{\"name\":\"interfaceId\",\"type\":\"bytes4\",\"internalType\":\"bytes4\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"totalDevices\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"transferOwner\",\"inputs\":[{\"name\":\"imei\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"newOwner\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"updateStatus\",\"inputs\":[{\"name\":\"imei\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"newStatus\",\"type\":\"uint8\",\"internalType\":\"enumDeviceRegistry.DeviceStatus\"},{\"name\":\"reason\",\"type\":\"string\",\"internalType\":\"string\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"event\",\"name\":\"AuditorGranted\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"by\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"DeviceRegistered\",\"inputs\":[{\"name\":\"imei\",\"type\":\"string\",\"indexed\":true,\"internalType\":\"string\"},{\"name\":\"manufacturer\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"},{\"name\":\"model\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"},{\"name\":\"owner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"registeredBy\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"timestamp\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"dataHash\",\"type\":\"bytes32\",\"indexed\":false,\"internalType\":\"bytes32\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OperatorGranted\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"by\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OperatorRevoked\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"by\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OwnerChanged\",\"inputs\":[{\"name\":\"imei\",\"type\":\"string\",\"indexed\":true,\"internalType\":\"string\"},{\"name\":\"oldOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"newOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"changedBy\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"timestamp\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RegulatorGranted\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"by\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleAdminChanged\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"previousAdminRole\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"newAdminRole\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleGranted\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"sender\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleRevoked\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"sender\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"StatusChanged\",\"inputs\":[{\"name\":\"imei\",\"type\":\"string\",\"indexed\":true,\"internalType\":\"string\"},{\"name\":\"oldStatus\",\"type\":\"uint8\",\"indexed\":false,\"internalType\":\"enumDeviceRegistry.DeviceStatus\"},{\"name\":\"newStatus\",\"type\":\"uint8\",\"indexed\":false,\"internalType\":\"enumDeviceRegistry.DeviceStatus\"},{\"name\":\"changedBy\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"timestamp\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"reason\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"AccessControlBadConfirmation\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"AccessControlUnauthorizedAccount\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"neededRole\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]},{\"type\":\"error\",\"name\":\"DeviceAlreadyExists\",\"inputs\":[{\"name\":\"imei\",\"type\":\"string\",\"internalType\":\"string\"}]},{\"type\":\"error\",\"name\":\"DeviceNotFound\",\"inputs\":[{\"name\":\"imei\",\"type\":\"string\",\"internalType\":\"string\"}]},{\"type\":\"error\",\"name\":\"InvalidIMEI\",\"inputs\":[{\"name\":\"imei\",\"type\":\"string\",\"internalType\":\"string\"}]},{\"type\":\"error\",\"name\":\"InvalidOwnerAddress\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidTransition\",\"inputs\":[{\"name\":\"from\",\"type\":\"uint8\",\"internalType\":\"enumDeviceRegistry.DeviceStatus\"},{\"name\":\"to\",\"type\":\"uint8\",\"internalType\":\"enumDeviceRegistry.DeviceStatus\"}]}]",
}

// DeviceRegistryABI is the input ABI used to generate the binding from.
// Deprecated: Use DeviceRegistryMetaData.ABI instead.
var DeviceRegistryABI = DeviceRegistryMetaData.ABI

// DeviceRegistry is an auto generated Go binding around an Ethereum contract.
type DeviceRegistry struct {
	DeviceRegistryCaller     // Read-only binding to the contract
	DeviceRegistryTransactor // Write-only binding to the contract
	DeviceRegistryFilterer   // Log filterer for contract events
}

// DeviceRegistryCaller is an auto generated read-only Go binding around an Ethereum contract.
type DeviceRegistryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// DeviceRegistryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type DeviceRegistryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// DeviceRegistryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type DeviceRegistryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// DeviceRegistrySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type DeviceRegistrySession struct {
	Contract     *DeviceRegistry   // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// DeviceRegistryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type DeviceRegistryCallerSession struct {
	Contract *DeviceRegistryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts         // Call options to use throughout this session
}

// DeviceRegistryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type DeviceRegistryTransactorSession struct {
	Contract     *DeviceRegistryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts         // Transaction auth options to use throughout this session
}

// DeviceRegistryRaw is an auto generated low-level Go binding around an Ethereum contract.
type DeviceRegistryRaw struct {
	Contract *DeviceRegistry // Generic contract binding to access the raw methods on
}

// DeviceRegistryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type DeviceRegistryCallerRaw struct {
	Contract *DeviceRegistryCaller // Generic read-only contract binding to access the raw methods on
}

// DeviceRegistryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type DeviceRegistryTransactorRaw struct {
	Contract *DeviceRegistryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewDeviceRegistry creates a new instance of DeviceRegistry, bound to a specific deployed contract.
func NewDeviceRegistry(address common.Address, backend bind.ContractBackend) (*DeviceRegistry, error) {
	contract, err := bindDeviceRegistry(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &DeviceRegistry{DeviceRegistryCaller: DeviceRegistryCaller{contract: contract}, DeviceRegistryTransactor: DeviceRegistryTransactor{contract: contract}, DeviceRegistryFilterer: DeviceRegistryFilterer{contract: contract}}, nil
}

// NewDeviceRegistryCaller creates a new read-only instance of DeviceRegistry, bound to a specific deployed contract.
func NewDeviceRegistryCaller(address common.Address, caller bind.ContractCaller) (*DeviceRegistryCaller, error) {
	contract, err := bindDeviceRegistry(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &DeviceRegistryCaller{contract: contract}, nil
}

// NewDeviceRegistryTransactor creates a new write-only instance of DeviceRegistry, bound to a specific deployed contract.
func NewDeviceRegistryTransactor(address common.Address, transactor bind.ContractTransactor) (*DeviceRegistryTransactor, error) {
	contract, err := bindDeviceRegistry(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &DeviceRegistryTransactor{contract: contract}, nil
}

// NewDeviceRegistryFilterer creates a new log filterer instance of DeviceRegistry, bound to a specific deployed contract.
func NewDeviceRegistryFilterer(address common.Address, filterer bind.ContractFilterer) (*DeviceRegistryFilterer, error) {
	contract, err := bindDeviceRegistry(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &DeviceRegistryFilterer{contract: contract}, nil
}

// bindDeviceRegistry binds a generic wrapper to an already deployed contract.
func bindDeviceRegistry(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := DeviceRegistryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_DeviceRegistry *DeviceRegistryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _DeviceRegistry.Contract.DeviceRegistryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_DeviceRegistry *DeviceRegistryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DeviceRegistry.Contract.DeviceRegistryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_DeviceRegistry *DeviceRegistryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _DeviceRegistry.Contract.DeviceRegistryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_DeviceRegistry *DeviceRegistryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _DeviceRegistry.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_DeviceRegistry *DeviceRegistryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DeviceRegistry.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_DeviceRegistry *DeviceRegistryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _DeviceRegistry.Contract.contract.Transact(opts, method, params...)
}

// AUDITORROLE is a free data retrieval call binding the contract method 0x6e1d616e.
//
// Solidity: function AUDITOR_ROLE() view returns(bytes32)
func (_DeviceRegistry *DeviceRegistryCaller) AUDITORROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _DeviceRegistry.contract.Call(opts, &out, "AUDITOR_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// AUDITORROLE is a free data retrieval call binding the contract method 0x6e1d616e.
//
// Solidity: function AUDITOR_ROLE() view returns(bytes32)
func (_DeviceRegistry *DeviceRegistrySession) AUDITORROLE() ([32]byte, error) {
	return _DeviceRegistry.Contract.AUDITORROLE(&_DeviceRegistry.CallOpts)
}

// AUDITORROLE is a free data retrieval call binding the contract method 0x6e1d616e.
//
// Solidity: function AUDITOR_ROLE() view returns(bytes32)
func (_DeviceRegistry *DeviceRegistryCallerSession) AUDITORROLE() ([32]byte, error) {
	return _DeviceRegistry.Contract.AUDITORROLE(&_DeviceRegistry.CallOpts)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_DeviceRegistry *DeviceRegistryCaller) DEFAULTADMINROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _DeviceRegistry.contract.Call(opts, &out, "DEFAULT_ADMIN_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_DeviceRegistry *DeviceRegistrySession) DEFAULTADMINROLE() ([32]byte, error) {
	return _DeviceRegistry.Contract.DEFAULTADMINROLE(&_DeviceRegistry.CallOpts)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_DeviceRegistry *DeviceRegistryCallerSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _DeviceRegistry.Contract.DEFAULTADMINROLE(&_DeviceRegistry.CallOpts)
}

// OPERATORROLE is a free data retrieval call binding the contract method 0xf5b541a6.
//
// Solidity: function OPERATOR_ROLE() view returns(bytes32)
func (_DeviceRegistry *DeviceRegistryCaller) OPERATORROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _DeviceRegistry.contract.Call(opts, &out, "OPERATOR_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// OPERATORROLE is a free data retrieval call binding the contract method 0xf5b541a6.
//
// Solidity: function OPERATOR_ROLE() view returns(bytes32)
func (_DeviceRegistry *DeviceRegistrySession) OPERATORROLE() ([32]byte, error) {
	return _DeviceRegistry.Contract.OPERATORROLE(&_DeviceRegistry.CallOpts)
}

// OPERATORROLE is a free data retrieval call binding the contract method 0xf5b541a6.
//
// Solidity: function OPERATOR_ROLE() view returns(bytes32)
func (_DeviceRegistry *DeviceRegistryCallerSession) OPERATORROLE() ([32]byte, error) {
	return _DeviceRegistry.Contract.OPERATORROLE(&_DeviceRegistry.CallOpts)
}

// REGULATORROLE is a free data retrieval call binding the contract method 0x144bf589.
//
// Solidity: function REGULATOR_ROLE() view returns(bytes32)
func (_DeviceRegistry *DeviceRegistryCaller) REGULATORROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _DeviceRegistry.contract.Call(opts, &out, "REGULATOR_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// REGULATORROLE is a free data retrieval call binding the contract method 0x144bf589.
//
// Solidity: function REGULATOR_ROLE() view returns(bytes32)
func (_DeviceRegistry *DeviceRegistrySession) REGULATORROLE() ([32]byte, error) {
	return _DeviceRegistry.Contract.REGULATORROLE(&_DeviceRegistry.CallOpts)
}

// REGULATORROLE is a free data retrieval call binding the contract method 0x144bf589.
//
// Solidity: function REGULATOR_ROLE() view returns(bytes32)
func (_DeviceRegistry *DeviceRegistryCallerSession) REGULATORROLE() ([32]byte, error) {
	return _DeviceRegistry.Contract.REGULATORROLE(&_DeviceRegistry.CallOpts)
}

// DeviceRegistered is a free data retrieval call binding the contract method 0x1c2fba66.
//
// Solidity: function deviceRegistered(string imei) view returns(bool)
func (_DeviceRegistry *DeviceRegistryCaller) DeviceRegistered(opts *bind.CallOpts, imei string) (bool, error) {
	var out []interface{}
	err := _DeviceRegistry.contract.Call(opts, &out, "deviceRegistered", imei)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// DeviceRegistered is a free data retrieval call binding the contract method 0x1c2fba66.
//
// Solidity: function deviceRegistered(string imei) view returns(bool)
func (_DeviceRegistry *DeviceRegistrySession) DeviceRegistered(imei string) (bool, error) {
	return _DeviceRegistry.Contract.DeviceRegistered(&_DeviceRegistry.CallOpts, imei)
}

// DeviceRegistered is a free data retrieval call binding the contract method 0x1c2fba66.
//
// Solidity: function deviceRegistered(string imei) view returns(bool)
func (_DeviceRegistry *DeviceRegistryCallerSession) DeviceRegistered(imei string) (bool, error) {
	return _DeviceRegistry.Contract.DeviceRegistered(&_DeviceRegistry.CallOpts, imei)
}

// GetAllImei is a free data retrieval call binding the contract method 0x753716ba.
//
// Solidity: function getAllImei() view returns(string[])
func (_DeviceRegistry *DeviceRegistryCaller) GetAllImei(opts *bind.CallOpts) ([]string, error) {
	var out []interface{}
	err := _DeviceRegistry.contract.Call(opts, &out, "getAllImei")

	if err != nil {
		return *new([]string), err
	}

	out0 := *abi.ConvertType(out[0], new([]string)).(*[]string)

	return out0, err

}

// GetAllImei is a free data retrieval call binding the contract method 0x753716ba.
//
// Solidity: function getAllImei() view returns(string[])
func (_DeviceRegistry *DeviceRegistrySession) GetAllImei() ([]string, error) {
	return _DeviceRegistry.Contract.GetAllImei(&_DeviceRegistry.CallOpts)
}

// GetAllImei is a free data retrieval call binding the contract method 0x753716ba.
//
// Solidity: function getAllImei() view returns(string[])
func (_DeviceRegistry *DeviceRegistryCallerSession) GetAllImei() ([]string, error) {
	return _DeviceRegistry.Contract.GetAllImei(&_DeviceRegistry.CallOpts)
}

// GetDevice is a free data retrieval call binding the contract method 0xb71a0346.
//
// Solidity: function getDevice(string imei) view returns((string,string,string,uint8,address,address,uint256,uint256,bytes32))
func (_DeviceRegistry *DeviceRegistryCaller) GetDevice(opts *bind.CallOpts, imei string) (DeviceRegistryDeviceRecord, error) {
	var out []interface{}
	err := _DeviceRegistry.contract.Call(opts, &out, "getDevice", imei)

	if err != nil {
		return *new(DeviceRegistryDeviceRecord), err
	}

	out0 := *abi.ConvertType(out[0], new(DeviceRegistryDeviceRecord)).(*DeviceRegistryDeviceRecord)

	return out0, err

}

// GetDevice is a free data retrieval call binding the contract method 0xb71a0346.
//
// Solidity: function getDevice(string imei) view returns((string,string,string,uint8,address,address,uint256,uint256,bytes32))
func (_DeviceRegistry *DeviceRegistrySession) GetDevice(imei string) (DeviceRegistryDeviceRecord, error) {
	return _DeviceRegistry.Contract.GetDevice(&_DeviceRegistry.CallOpts, imei)
}

// GetDevice is a free data retrieval call binding the contract method 0xb71a0346.
//
// Solidity: function getDevice(string imei) view returns((string,string,string,uint8,address,address,uint256,uint256,bytes32))
func (_DeviceRegistry *DeviceRegistryCallerSession) GetDevice(imei string) (DeviceRegistryDeviceRecord, error) {
	return _DeviceRegistry.Contract.GetDevice(&_DeviceRegistry.CallOpts, imei)
}

// GetHistory is a free data retrieval call binding the contract method 0xe360736e.
//
// Solidity: function getHistory(string imei) view returns((string,string,string,uint8,address,address,uint256,uint256,bytes32)[])
func (_DeviceRegistry *DeviceRegistryCaller) GetHistory(opts *bind.CallOpts, imei string) ([]DeviceRegistryDeviceRecord, error) {
	var out []interface{}
	err := _DeviceRegistry.contract.Call(opts, &out, "getHistory", imei)

	if err != nil {
		return *new([]DeviceRegistryDeviceRecord), err
	}

	out0 := *abi.ConvertType(out[0], new([]DeviceRegistryDeviceRecord)).(*[]DeviceRegistryDeviceRecord)

	return out0, err

}

// GetHistory is a free data retrieval call binding the contract method 0xe360736e.
//
// Solidity: function getHistory(string imei) view returns((string,string,string,uint8,address,address,uint256,uint256,bytes32)[])
func (_DeviceRegistry *DeviceRegistrySession) GetHistory(imei string) ([]DeviceRegistryDeviceRecord, error) {
	return _DeviceRegistry.Contract.GetHistory(&_DeviceRegistry.CallOpts, imei)
}

// GetHistory is a free data retrieval call binding the contract method 0xe360736e.
//
// Solidity: function getHistory(string imei) view returns((string,string,string,uint8,address,address,uint256,uint256,bytes32)[])
func (_DeviceRegistry *DeviceRegistryCallerSession) GetHistory(imei string) ([]DeviceRegistryDeviceRecord, error) {
	return _DeviceRegistry.Contract.GetHistory(&_DeviceRegistry.CallOpts, imei)
}

// GetHistoryLength is a free data retrieval call binding the contract method 0xe662efeb.
//
// Solidity: function getHistoryLength(string imei) view returns(uint256)
func (_DeviceRegistry *DeviceRegistryCaller) GetHistoryLength(opts *bind.CallOpts, imei string) (*big.Int, error) {
	var out []interface{}
	err := _DeviceRegistry.contract.Call(opts, &out, "getHistoryLength", imei)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetHistoryLength is a free data retrieval call binding the contract method 0xe662efeb.
//
// Solidity: function getHistoryLength(string imei) view returns(uint256)
func (_DeviceRegistry *DeviceRegistrySession) GetHistoryLength(imei string) (*big.Int, error) {
	return _DeviceRegistry.Contract.GetHistoryLength(&_DeviceRegistry.CallOpts, imei)
}

// GetHistoryLength is a free data retrieval call binding the contract method 0xe662efeb.
//
// Solidity: function getHistoryLength(string imei) view returns(uint256)
func (_DeviceRegistry *DeviceRegistryCallerSession) GetHistoryLength(imei string) (*big.Int, error) {
	return _DeviceRegistry.Contract.GetHistoryLength(&_DeviceRegistry.CallOpts, imei)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_DeviceRegistry *DeviceRegistryCaller) GetRoleAdmin(opts *bind.CallOpts, role [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _DeviceRegistry.contract.Call(opts, &out, "getRoleAdmin", role)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_DeviceRegistry *DeviceRegistrySession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _DeviceRegistry.Contract.GetRoleAdmin(&_DeviceRegistry.CallOpts, role)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_DeviceRegistry *DeviceRegistryCallerSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _DeviceRegistry.Contract.GetRoleAdmin(&_DeviceRegistry.CallOpts, role)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_DeviceRegistry *DeviceRegistryCaller) HasRole(opts *bind.CallOpts, role [32]byte, account common.Address) (bool, error) {
	var out []interface{}
	err := _DeviceRegistry.contract.Call(opts, &out, "hasRole", role, account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_DeviceRegistry *DeviceRegistrySession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _DeviceRegistry.Contract.HasRole(&_DeviceRegistry.CallOpts, role, account)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_DeviceRegistry *DeviceRegistryCallerSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _DeviceRegistry.Contract.HasRole(&_DeviceRegistry.CallOpts, role, account)
}

// IsAdmin is a free data retrieval call binding the contract method 0x24d7806c.
//
// Solidity: function isAdmin(address account) view returns(bool)
func (_DeviceRegistry *DeviceRegistryCaller) IsAdmin(opts *bind.CallOpts, account common.Address) (bool, error) {
	var out []interface{}
	err := _DeviceRegistry.contract.Call(opts, &out, "isAdmin", account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsAdmin is a free data retrieval call binding the contract method 0x24d7806c.
//
// Solidity: function isAdmin(address account) view returns(bool)
func (_DeviceRegistry *DeviceRegistrySession) IsAdmin(account common.Address) (bool, error) {
	return _DeviceRegistry.Contract.IsAdmin(&_DeviceRegistry.CallOpts, account)
}

// IsAdmin is a free data retrieval call binding the contract method 0x24d7806c.
//
// Solidity: function isAdmin(address account) view returns(bool)
func (_DeviceRegistry *DeviceRegistryCallerSession) IsAdmin(account common.Address) (bool, error) {
	return _DeviceRegistry.Contract.IsAdmin(&_DeviceRegistry.CallOpts, account)
}

// IsAuditor is a free data retrieval call binding the contract method 0x49b90557.
//
// Solidity: function isAuditor(address account) view returns(bool)
func (_DeviceRegistry *DeviceRegistryCaller) IsAuditor(opts *bind.CallOpts, account common.Address) (bool, error) {
	var out []interface{}
	err := _DeviceRegistry.contract.Call(opts, &out, "isAuditor", account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsAuditor is a free data retrieval call binding the contract method 0x49b90557.
//
// Solidity: function isAuditor(address account) view returns(bool)
func (_DeviceRegistry *DeviceRegistrySession) IsAuditor(account common.Address) (bool, error) {
	return _DeviceRegistry.Contract.IsAuditor(&_DeviceRegistry.CallOpts, account)
}

// IsAuditor is a free data retrieval call binding the contract method 0x49b90557.
//
// Solidity: function isAuditor(address account) view returns(bool)
func (_DeviceRegistry *DeviceRegistryCallerSession) IsAuditor(account common.Address) (bool, error) {
	return _DeviceRegistry.Contract.IsAuditor(&_DeviceRegistry.CallOpts, account)
}

// IsOperator is a free data retrieval call binding the contract method 0x6d70f7ae.
//
// Solidity: function isOperator(address account) view returns(bool)
func (_DeviceRegistry *DeviceRegistryCaller) IsOperator(opts *bind.CallOpts, account common.Address) (bool, error) {
	var out []interface{}
	err := _DeviceRegistry.contract.Call(opts, &out, "isOperator", account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsOperator is a free data retrieval call binding the contract method 0x6d70f7ae.
//
// Solidity: function isOperator(address account) view returns(bool)
func (_DeviceRegistry *DeviceRegistrySession) IsOperator(account common.Address) (bool, error) {
	return _DeviceRegistry.Contract.IsOperator(&_DeviceRegistry.CallOpts, account)
}

// IsOperator is a free data retrieval call binding the contract method 0x6d70f7ae.
//
// Solidity: function isOperator(address account) view returns(bool)
func (_DeviceRegistry *DeviceRegistryCallerSession) IsOperator(account common.Address) (bool, error) {
	return _DeviceRegistry.Contract.IsOperator(&_DeviceRegistry.CallOpts, account)
}

// IsRegulator is a free data retrieval call binding the contract method 0x54fc9169.
//
// Solidity: function isRegulator(address account) view returns(bool)
func (_DeviceRegistry *DeviceRegistryCaller) IsRegulator(opts *bind.CallOpts, account common.Address) (bool, error) {
	var out []interface{}
	err := _DeviceRegistry.contract.Call(opts, &out, "isRegulator", account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsRegulator is a free data retrieval call binding the contract method 0x54fc9169.
//
// Solidity: function isRegulator(address account) view returns(bool)
func (_DeviceRegistry *DeviceRegistrySession) IsRegulator(account common.Address) (bool, error) {
	return _DeviceRegistry.Contract.IsRegulator(&_DeviceRegistry.CallOpts, account)
}

// IsRegulator is a free data retrieval call binding the contract method 0x54fc9169.
//
// Solidity: function isRegulator(address account) view returns(bool)
func (_DeviceRegistry *DeviceRegistryCallerSession) IsRegulator(account common.Address) (bool, error) {
	return _DeviceRegistry.Contract.IsRegulator(&_DeviceRegistry.CallOpts, account)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_DeviceRegistry *DeviceRegistryCaller) SupportsInterface(opts *bind.CallOpts, interfaceId [4]byte) (bool, error) {
	var out []interface{}
	err := _DeviceRegistry.contract.Call(opts, &out, "supportsInterface", interfaceId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_DeviceRegistry *DeviceRegistrySession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _DeviceRegistry.Contract.SupportsInterface(&_DeviceRegistry.CallOpts, interfaceId)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_DeviceRegistry *DeviceRegistryCallerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _DeviceRegistry.Contract.SupportsInterface(&_DeviceRegistry.CallOpts, interfaceId)
}

// TotalDevices is a free data retrieval call binding the contract method 0x6121898e.
//
// Solidity: function totalDevices() view returns(uint256)
func (_DeviceRegistry *DeviceRegistryCaller) TotalDevices(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _DeviceRegistry.contract.Call(opts, &out, "totalDevices")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalDevices is a free data retrieval call binding the contract method 0x6121898e.
//
// Solidity: function totalDevices() view returns(uint256)
func (_DeviceRegistry *DeviceRegistrySession) TotalDevices() (*big.Int, error) {
	return _DeviceRegistry.Contract.TotalDevices(&_DeviceRegistry.CallOpts)
}

// TotalDevices is a free data retrieval call binding the contract method 0x6121898e.
//
// Solidity: function totalDevices() view returns(uint256)
func (_DeviceRegistry *DeviceRegistryCallerSession) TotalDevices() (*big.Int, error) {
	return _DeviceRegistry.Contract.TotalDevices(&_DeviceRegistry.CallOpts)
}

// GrantAuditor is a paid mutator transaction binding the contract method 0xe55b4f93.
//
// Solidity: function grantAuditor(address account) returns()
func (_DeviceRegistry *DeviceRegistryTransactor) GrantAuditor(opts *bind.TransactOpts, account common.Address) (*types.Transaction, error) {
	return _DeviceRegistry.contract.Transact(opts, "grantAuditor", account)
}

// GrantAuditor is a paid mutator transaction binding the contract method 0xe55b4f93.
//
// Solidity: function grantAuditor(address account) returns()
func (_DeviceRegistry *DeviceRegistrySession) GrantAuditor(account common.Address) (*types.Transaction, error) {
	return _DeviceRegistry.Contract.GrantAuditor(&_DeviceRegistry.TransactOpts, account)
}

// GrantAuditor is a paid mutator transaction binding the contract method 0xe55b4f93.
//
// Solidity: function grantAuditor(address account) returns()
func (_DeviceRegistry *DeviceRegistryTransactorSession) GrantAuditor(account common.Address) (*types.Transaction, error) {
	return _DeviceRegistry.Contract.GrantAuditor(&_DeviceRegistry.TransactOpts, account)
}

// GrantOperator is a paid mutator transaction binding the contract method 0xe348da13.
//
// Solidity: function grantOperator(address account) returns()
func (_DeviceRegistry *DeviceRegistryTransactor) GrantOperator(opts *bind.TransactOpts, account common.Address) (*types.Transaction, error) {
	return _DeviceRegistry.contract.Transact(opts, "grantOperator", account)
}

// GrantOperator is a paid mutator transaction binding the contract method 0xe348da13.
//
// Solidity: function grantOperator(address account) returns()
func (_DeviceRegistry *DeviceRegistrySession) GrantOperator(account common.Address) (*types.Transaction, error) {
	return _DeviceRegistry.Contract.GrantOperator(&_DeviceRegistry.TransactOpts, account)
}

// GrantOperator is a paid mutator transaction binding the contract method 0xe348da13.
//
// Solidity: function grantOperator(address account) returns()
func (_DeviceRegistry *DeviceRegistryTransactorSession) GrantOperator(account common.Address) (*types.Transaction, error) {
	return _DeviceRegistry.Contract.GrantOperator(&_DeviceRegistry.TransactOpts, account)
}

// GrantRegulator is a paid mutator transaction binding the contract method 0x2c2f739a.
//
// Solidity: function grantRegulator(address account) returns()
func (_DeviceRegistry *DeviceRegistryTransactor) GrantRegulator(opts *bind.TransactOpts, account common.Address) (*types.Transaction, error) {
	return _DeviceRegistry.contract.Transact(opts, "grantRegulator", account)
}

// GrantRegulator is a paid mutator transaction binding the contract method 0x2c2f739a.
//
// Solidity: function grantRegulator(address account) returns()
func (_DeviceRegistry *DeviceRegistrySession) GrantRegulator(account common.Address) (*types.Transaction, error) {
	return _DeviceRegistry.Contract.GrantRegulator(&_DeviceRegistry.TransactOpts, account)
}

// GrantRegulator is a paid mutator transaction binding the contract method 0x2c2f739a.
//
// Solidity: function grantRegulator(address account) returns()
func (_DeviceRegistry *DeviceRegistryTransactorSession) GrantRegulator(account common.Address) (*types.Transaction, error) {
	return _DeviceRegistry.Contract.GrantRegulator(&_DeviceRegistry.TransactOpts, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_DeviceRegistry *DeviceRegistryTransactor) GrantRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _DeviceRegistry.contract.Transact(opts, "grantRole", role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_DeviceRegistry *DeviceRegistrySession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _DeviceRegistry.Contract.GrantRole(&_DeviceRegistry.TransactOpts, role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_DeviceRegistry *DeviceRegistryTransactorSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _DeviceRegistry.Contract.GrantRole(&_DeviceRegistry.TransactOpts, role, account)
}

// RegisterDevice is a paid mutator transaction binding the contract method 0xae7ce8f9.
//
// Solidity: function registerDevice(string imei, string manufacturer, string model, address owner, bytes32 dataHash) returns()
func (_DeviceRegistry *DeviceRegistryTransactor) RegisterDevice(opts *bind.TransactOpts, imei string, manufacturer string, model string, owner common.Address, dataHash [32]byte) (*types.Transaction, error) {
	return _DeviceRegistry.contract.Transact(opts, "registerDevice", imei, manufacturer, model, owner, dataHash)
}

// RegisterDevice is a paid mutator transaction binding the contract method 0xae7ce8f9.
//
// Solidity: function registerDevice(string imei, string manufacturer, string model, address owner, bytes32 dataHash) returns()
func (_DeviceRegistry *DeviceRegistrySession) RegisterDevice(imei string, manufacturer string, model string, owner common.Address, dataHash [32]byte) (*types.Transaction, error) {
	return _DeviceRegistry.Contract.RegisterDevice(&_DeviceRegistry.TransactOpts, imei, manufacturer, model, owner, dataHash)
}

// RegisterDevice is a paid mutator transaction binding the contract method 0xae7ce8f9.
//
// Solidity: function registerDevice(string imei, string manufacturer, string model, address owner, bytes32 dataHash) returns()
func (_DeviceRegistry *DeviceRegistryTransactorSession) RegisterDevice(imei string, manufacturer string, model string, owner common.Address, dataHash [32]byte) (*types.Transaction, error) {
	return _DeviceRegistry.Contract.RegisterDevice(&_DeviceRegistry.TransactOpts, imei, manufacturer, model, owner, dataHash)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_DeviceRegistry *DeviceRegistryTransactor) RenounceRole(opts *bind.TransactOpts, role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _DeviceRegistry.contract.Transact(opts, "renounceRole", role, callerConfirmation)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_DeviceRegistry *DeviceRegistrySession) RenounceRole(role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _DeviceRegistry.Contract.RenounceRole(&_DeviceRegistry.TransactOpts, role, callerConfirmation)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_DeviceRegistry *DeviceRegistryTransactorSession) RenounceRole(role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _DeviceRegistry.Contract.RenounceRole(&_DeviceRegistry.TransactOpts, role, callerConfirmation)
}

// RevokeOperator is a paid mutator transaction binding the contract method 0xfad8b32a.
//
// Solidity: function revokeOperator(address account) returns()
func (_DeviceRegistry *DeviceRegistryTransactor) RevokeOperator(opts *bind.TransactOpts, account common.Address) (*types.Transaction, error) {
	return _DeviceRegistry.contract.Transact(opts, "revokeOperator", account)
}

// RevokeOperator is a paid mutator transaction binding the contract method 0xfad8b32a.
//
// Solidity: function revokeOperator(address account) returns()
func (_DeviceRegistry *DeviceRegistrySession) RevokeOperator(account common.Address) (*types.Transaction, error) {
	return _DeviceRegistry.Contract.RevokeOperator(&_DeviceRegistry.TransactOpts, account)
}

// RevokeOperator is a paid mutator transaction binding the contract method 0xfad8b32a.
//
// Solidity: function revokeOperator(address account) returns()
func (_DeviceRegistry *DeviceRegistryTransactorSession) RevokeOperator(account common.Address) (*types.Transaction, error) {
	return _DeviceRegistry.Contract.RevokeOperator(&_DeviceRegistry.TransactOpts, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_DeviceRegistry *DeviceRegistryTransactor) RevokeRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _DeviceRegistry.contract.Transact(opts, "revokeRole", role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_DeviceRegistry *DeviceRegistrySession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _DeviceRegistry.Contract.RevokeRole(&_DeviceRegistry.TransactOpts, role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_DeviceRegistry *DeviceRegistryTransactorSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _DeviceRegistry.Contract.RevokeRole(&_DeviceRegistry.TransactOpts, role, account)
}

// TransferOwner is a paid mutator transaction binding the contract method 0x05b2d258.
//
// Solidity: function transferOwner(string imei, address newOwner) returns()
func (_DeviceRegistry *DeviceRegistryTransactor) TransferOwner(opts *bind.TransactOpts, imei string, newOwner common.Address) (*types.Transaction, error) {
	return _DeviceRegistry.contract.Transact(opts, "transferOwner", imei, newOwner)
}

// TransferOwner is a paid mutator transaction binding the contract method 0x05b2d258.
//
// Solidity: function transferOwner(string imei, address newOwner) returns()
func (_DeviceRegistry *DeviceRegistrySession) TransferOwner(imei string, newOwner common.Address) (*types.Transaction, error) {
	return _DeviceRegistry.Contract.TransferOwner(&_DeviceRegistry.TransactOpts, imei, newOwner)
}

// TransferOwner is a paid mutator transaction binding the contract method 0x05b2d258.
//
// Solidity: function transferOwner(string imei, address newOwner) returns()
func (_DeviceRegistry *DeviceRegistryTransactorSession) TransferOwner(imei string, newOwner common.Address) (*types.Transaction, error) {
	return _DeviceRegistry.Contract.TransferOwner(&_DeviceRegistry.TransactOpts, imei, newOwner)
}

// UpdateStatus is a paid mutator transaction binding the contract method 0xd10e516a.
//
// Solidity: function updateStatus(string imei, uint8 newStatus, string reason) returns()
func (_DeviceRegistry *DeviceRegistryTransactor) UpdateStatus(opts *bind.TransactOpts, imei string, newStatus uint8, reason string) (*types.Transaction, error) {
	return _DeviceRegistry.contract.Transact(opts, "updateStatus", imei, newStatus, reason)
}

// UpdateStatus is a paid mutator transaction binding the contract method 0xd10e516a.
//
// Solidity: function updateStatus(string imei, uint8 newStatus, string reason) returns()
func (_DeviceRegistry *DeviceRegistrySession) UpdateStatus(imei string, newStatus uint8, reason string) (*types.Transaction, error) {
	return _DeviceRegistry.Contract.UpdateStatus(&_DeviceRegistry.TransactOpts, imei, newStatus, reason)
}

// UpdateStatus is a paid mutator transaction binding the contract method 0xd10e516a.
//
// Solidity: function updateStatus(string imei, uint8 newStatus, string reason) returns()
func (_DeviceRegistry *DeviceRegistryTransactorSession) UpdateStatus(imei string, newStatus uint8, reason string) (*types.Transaction, error) {
	return _DeviceRegistry.Contract.UpdateStatus(&_DeviceRegistry.TransactOpts, imei, newStatus, reason)
}

// DeviceRegistryAuditorGrantedIterator is returned from FilterAuditorGranted and is used to iterate over the raw logs and unpacked data for AuditorGranted events raised by the DeviceRegistry contract.
type DeviceRegistryAuditorGrantedIterator struct {
	Event *DeviceRegistryAuditorGranted // Event containing the contract specifics and raw log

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
func (it *DeviceRegistryAuditorGrantedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DeviceRegistryAuditorGranted)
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
		it.Event = new(DeviceRegistryAuditorGranted)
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
func (it *DeviceRegistryAuditorGrantedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DeviceRegistryAuditorGrantedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DeviceRegistryAuditorGranted represents a AuditorGranted event raised by the DeviceRegistry contract.
type DeviceRegistryAuditorGranted struct {
	Account common.Address
	By      common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterAuditorGranted is a free log retrieval operation binding the contract event 0xb696eb379b9e9cfcdbc43fdc45efc677cc3b96edbcdfe6a9889756172cf16c54.
//
// Solidity: event AuditorGranted(address indexed account, address indexed by)
func (_DeviceRegistry *DeviceRegistryFilterer) FilterAuditorGranted(opts *bind.FilterOpts, account []common.Address, by []common.Address) (*DeviceRegistryAuditorGrantedIterator, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var byRule []interface{}
	for _, byItem := range by {
		byRule = append(byRule, byItem)
	}

	logs, sub, err := _DeviceRegistry.contract.FilterLogs(opts, "AuditorGranted", accountRule, byRule)
	if err != nil {
		return nil, err
	}
	return &DeviceRegistryAuditorGrantedIterator{contract: _DeviceRegistry.contract, event: "AuditorGranted", logs: logs, sub: sub}, nil
}

// WatchAuditorGranted is a free log subscription operation binding the contract event 0xb696eb379b9e9cfcdbc43fdc45efc677cc3b96edbcdfe6a9889756172cf16c54.
//
// Solidity: event AuditorGranted(address indexed account, address indexed by)
func (_DeviceRegistry *DeviceRegistryFilterer) WatchAuditorGranted(opts *bind.WatchOpts, sink chan<- *DeviceRegistryAuditorGranted, account []common.Address, by []common.Address) (event.Subscription, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var byRule []interface{}
	for _, byItem := range by {
		byRule = append(byRule, byItem)
	}

	logs, sub, err := _DeviceRegistry.contract.WatchLogs(opts, "AuditorGranted", accountRule, byRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DeviceRegistryAuditorGranted)
				if err := _DeviceRegistry.contract.UnpackLog(event, "AuditorGranted", log); err != nil {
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

// ParseAuditorGranted is a log parse operation binding the contract event 0xb696eb379b9e9cfcdbc43fdc45efc677cc3b96edbcdfe6a9889756172cf16c54.
//
// Solidity: event AuditorGranted(address indexed account, address indexed by)
func (_DeviceRegistry *DeviceRegistryFilterer) ParseAuditorGranted(log types.Log) (*DeviceRegistryAuditorGranted, error) {
	event := new(DeviceRegistryAuditorGranted)
	if err := _DeviceRegistry.contract.UnpackLog(event, "AuditorGranted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DeviceRegistryDeviceRegisteredIterator is returned from FilterDeviceRegistered and is used to iterate over the raw logs and unpacked data for DeviceRegistered events raised by the DeviceRegistry contract.
type DeviceRegistryDeviceRegisteredIterator struct {
	Event *DeviceRegistryDeviceRegistered // Event containing the contract specifics and raw log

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
func (it *DeviceRegistryDeviceRegisteredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DeviceRegistryDeviceRegistered)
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
		it.Event = new(DeviceRegistryDeviceRegistered)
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
func (it *DeviceRegistryDeviceRegisteredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DeviceRegistryDeviceRegisteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DeviceRegistryDeviceRegistered represents a DeviceRegistered event raised by the DeviceRegistry contract.
type DeviceRegistryDeviceRegistered struct {
	Imei         common.Hash
	Manufacturer string
	Model        string
	Owner        common.Address
	RegisteredBy common.Address
	Timestamp    *big.Int
	DataHash     [32]byte
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterDeviceRegistered is a free log retrieval operation binding the contract event 0x69a6954f4331fefd99daab8b4215aa310568616f3ebf35dd7a2d9b1df910d7c7.
//
// Solidity: event DeviceRegistered(string indexed imei, string manufacturer, string model, address indexed owner, address indexed registeredBy, uint256 timestamp, bytes32 dataHash)
func (_DeviceRegistry *DeviceRegistryFilterer) FilterDeviceRegistered(opts *bind.FilterOpts, imei []string, owner []common.Address, registeredBy []common.Address) (*DeviceRegistryDeviceRegisteredIterator, error) {

	var imeiRule []interface{}
	for _, imeiItem := range imei {
		imeiRule = append(imeiRule, imeiItem)
	}

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var registeredByRule []interface{}
	for _, registeredByItem := range registeredBy {
		registeredByRule = append(registeredByRule, registeredByItem)
	}

	logs, sub, err := _DeviceRegistry.contract.FilterLogs(opts, "DeviceRegistered", imeiRule, ownerRule, registeredByRule)
	if err != nil {
		return nil, err
	}
	return &DeviceRegistryDeviceRegisteredIterator{contract: _DeviceRegistry.contract, event: "DeviceRegistered", logs: logs, sub: sub}, nil
}

// WatchDeviceRegistered is a free log subscription operation binding the contract event 0x69a6954f4331fefd99daab8b4215aa310568616f3ebf35dd7a2d9b1df910d7c7.
//
// Solidity: event DeviceRegistered(string indexed imei, string manufacturer, string model, address indexed owner, address indexed registeredBy, uint256 timestamp, bytes32 dataHash)
func (_DeviceRegistry *DeviceRegistryFilterer) WatchDeviceRegistered(opts *bind.WatchOpts, sink chan<- *DeviceRegistryDeviceRegistered, imei []string, owner []common.Address, registeredBy []common.Address) (event.Subscription, error) {

	var imeiRule []interface{}
	for _, imeiItem := range imei {
		imeiRule = append(imeiRule, imeiItem)
	}

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var registeredByRule []interface{}
	for _, registeredByItem := range registeredBy {
		registeredByRule = append(registeredByRule, registeredByItem)
	}

	logs, sub, err := _DeviceRegistry.contract.WatchLogs(opts, "DeviceRegistered", imeiRule, ownerRule, registeredByRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DeviceRegistryDeviceRegistered)
				if err := _DeviceRegistry.contract.UnpackLog(event, "DeviceRegistered", log); err != nil {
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

// ParseDeviceRegistered is a log parse operation binding the contract event 0x69a6954f4331fefd99daab8b4215aa310568616f3ebf35dd7a2d9b1df910d7c7.
//
// Solidity: event DeviceRegistered(string indexed imei, string manufacturer, string model, address indexed owner, address indexed registeredBy, uint256 timestamp, bytes32 dataHash)
func (_DeviceRegistry *DeviceRegistryFilterer) ParseDeviceRegistered(log types.Log) (*DeviceRegistryDeviceRegistered, error) {
	event := new(DeviceRegistryDeviceRegistered)
	if err := _DeviceRegistry.contract.UnpackLog(event, "DeviceRegistered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DeviceRegistryOperatorGrantedIterator is returned from FilterOperatorGranted and is used to iterate over the raw logs and unpacked data for OperatorGranted events raised by the DeviceRegistry contract.
type DeviceRegistryOperatorGrantedIterator struct {
	Event *DeviceRegistryOperatorGranted // Event containing the contract specifics and raw log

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
func (it *DeviceRegistryOperatorGrantedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DeviceRegistryOperatorGranted)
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
		it.Event = new(DeviceRegistryOperatorGranted)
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
func (it *DeviceRegistryOperatorGrantedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DeviceRegistryOperatorGrantedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DeviceRegistryOperatorGranted represents a OperatorGranted event raised by the DeviceRegistry contract.
type DeviceRegistryOperatorGranted struct {
	Account common.Address
	By      common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterOperatorGranted is a free log retrieval operation binding the contract event 0x345aa0d74ff63460cd01116dcde0a675c664e192be75942464c09a9e74dcce3d.
//
// Solidity: event OperatorGranted(address indexed account, address indexed by)
func (_DeviceRegistry *DeviceRegistryFilterer) FilterOperatorGranted(opts *bind.FilterOpts, account []common.Address, by []common.Address) (*DeviceRegistryOperatorGrantedIterator, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var byRule []interface{}
	for _, byItem := range by {
		byRule = append(byRule, byItem)
	}

	logs, sub, err := _DeviceRegistry.contract.FilterLogs(opts, "OperatorGranted", accountRule, byRule)
	if err != nil {
		return nil, err
	}
	return &DeviceRegistryOperatorGrantedIterator{contract: _DeviceRegistry.contract, event: "OperatorGranted", logs: logs, sub: sub}, nil
}

// WatchOperatorGranted is a free log subscription operation binding the contract event 0x345aa0d74ff63460cd01116dcde0a675c664e192be75942464c09a9e74dcce3d.
//
// Solidity: event OperatorGranted(address indexed account, address indexed by)
func (_DeviceRegistry *DeviceRegistryFilterer) WatchOperatorGranted(opts *bind.WatchOpts, sink chan<- *DeviceRegistryOperatorGranted, account []common.Address, by []common.Address) (event.Subscription, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var byRule []interface{}
	for _, byItem := range by {
		byRule = append(byRule, byItem)
	}

	logs, sub, err := _DeviceRegistry.contract.WatchLogs(opts, "OperatorGranted", accountRule, byRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DeviceRegistryOperatorGranted)
				if err := _DeviceRegistry.contract.UnpackLog(event, "OperatorGranted", log); err != nil {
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

// ParseOperatorGranted is a log parse operation binding the contract event 0x345aa0d74ff63460cd01116dcde0a675c664e192be75942464c09a9e74dcce3d.
//
// Solidity: event OperatorGranted(address indexed account, address indexed by)
func (_DeviceRegistry *DeviceRegistryFilterer) ParseOperatorGranted(log types.Log) (*DeviceRegistryOperatorGranted, error) {
	event := new(DeviceRegistryOperatorGranted)
	if err := _DeviceRegistry.contract.UnpackLog(event, "OperatorGranted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DeviceRegistryOperatorRevokedIterator is returned from FilterOperatorRevoked and is used to iterate over the raw logs and unpacked data for OperatorRevoked events raised by the DeviceRegistry contract.
type DeviceRegistryOperatorRevokedIterator struct {
	Event *DeviceRegistryOperatorRevoked // Event containing the contract specifics and raw log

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
func (it *DeviceRegistryOperatorRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DeviceRegistryOperatorRevoked)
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
		it.Event = new(DeviceRegistryOperatorRevoked)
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
func (it *DeviceRegistryOperatorRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DeviceRegistryOperatorRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DeviceRegistryOperatorRevoked represents a OperatorRevoked event raised by the DeviceRegistry contract.
type DeviceRegistryOperatorRevoked struct {
	Account common.Address
	By      common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterOperatorRevoked is a free log retrieval operation binding the contract event 0xa8082fae8d1bd57faeb4dde45721b46afb72c45e72e5deb2a355bd997f6251a9.
//
// Solidity: event OperatorRevoked(address indexed account, address indexed by)
func (_DeviceRegistry *DeviceRegistryFilterer) FilterOperatorRevoked(opts *bind.FilterOpts, account []common.Address, by []common.Address) (*DeviceRegistryOperatorRevokedIterator, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var byRule []interface{}
	for _, byItem := range by {
		byRule = append(byRule, byItem)
	}

	logs, sub, err := _DeviceRegistry.contract.FilterLogs(opts, "OperatorRevoked", accountRule, byRule)
	if err != nil {
		return nil, err
	}
	return &DeviceRegistryOperatorRevokedIterator{contract: _DeviceRegistry.contract, event: "OperatorRevoked", logs: logs, sub: sub}, nil
}

// WatchOperatorRevoked is a free log subscription operation binding the contract event 0xa8082fae8d1bd57faeb4dde45721b46afb72c45e72e5deb2a355bd997f6251a9.
//
// Solidity: event OperatorRevoked(address indexed account, address indexed by)
func (_DeviceRegistry *DeviceRegistryFilterer) WatchOperatorRevoked(opts *bind.WatchOpts, sink chan<- *DeviceRegistryOperatorRevoked, account []common.Address, by []common.Address) (event.Subscription, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var byRule []interface{}
	for _, byItem := range by {
		byRule = append(byRule, byItem)
	}

	logs, sub, err := _DeviceRegistry.contract.WatchLogs(opts, "OperatorRevoked", accountRule, byRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DeviceRegistryOperatorRevoked)
				if err := _DeviceRegistry.contract.UnpackLog(event, "OperatorRevoked", log); err != nil {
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

// ParseOperatorRevoked is a log parse operation binding the contract event 0xa8082fae8d1bd57faeb4dde45721b46afb72c45e72e5deb2a355bd997f6251a9.
//
// Solidity: event OperatorRevoked(address indexed account, address indexed by)
func (_DeviceRegistry *DeviceRegistryFilterer) ParseOperatorRevoked(log types.Log) (*DeviceRegistryOperatorRevoked, error) {
	event := new(DeviceRegistryOperatorRevoked)
	if err := _DeviceRegistry.contract.UnpackLog(event, "OperatorRevoked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DeviceRegistryOwnerChangedIterator is returned from FilterOwnerChanged and is used to iterate over the raw logs and unpacked data for OwnerChanged events raised by the DeviceRegistry contract.
type DeviceRegistryOwnerChangedIterator struct {
	Event *DeviceRegistryOwnerChanged // Event containing the contract specifics and raw log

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
func (it *DeviceRegistryOwnerChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DeviceRegistryOwnerChanged)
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
		it.Event = new(DeviceRegistryOwnerChanged)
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
func (it *DeviceRegistryOwnerChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DeviceRegistryOwnerChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DeviceRegistryOwnerChanged represents a OwnerChanged event raised by the DeviceRegistry contract.
type DeviceRegistryOwnerChanged struct {
	Imei      common.Hash
	OldOwner  common.Address
	NewOwner  common.Address
	ChangedBy common.Address
	Timestamp *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterOwnerChanged is a free log retrieval operation binding the contract event 0x9826ff4eb9776eda63b718827be32774b5f36ded3a38a49636e6a8742c679ba4.
//
// Solidity: event OwnerChanged(string indexed imei, address indexed oldOwner, address indexed newOwner, address changedBy, uint256 timestamp)
func (_DeviceRegistry *DeviceRegistryFilterer) FilterOwnerChanged(opts *bind.FilterOpts, imei []string, oldOwner []common.Address, newOwner []common.Address) (*DeviceRegistryOwnerChangedIterator, error) {

	var imeiRule []interface{}
	for _, imeiItem := range imei {
		imeiRule = append(imeiRule, imeiItem)
	}
	var oldOwnerRule []interface{}
	for _, oldOwnerItem := range oldOwner {
		oldOwnerRule = append(oldOwnerRule, oldOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _DeviceRegistry.contract.FilterLogs(opts, "OwnerChanged", imeiRule, oldOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &DeviceRegistryOwnerChangedIterator{contract: _DeviceRegistry.contract, event: "OwnerChanged", logs: logs, sub: sub}, nil
}

// WatchOwnerChanged is a free log subscription operation binding the contract event 0x9826ff4eb9776eda63b718827be32774b5f36ded3a38a49636e6a8742c679ba4.
//
// Solidity: event OwnerChanged(string indexed imei, address indexed oldOwner, address indexed newOwner, address changedBy, uint256 timestamp)
func (_DeviceRegistry *DeviceRegistryFilterer) WatchOwnerChanged(opts *bind.WatchOpts, sink chan<- *DeviceRegistryOwnerChanged, imei []string, oldOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var imeiRule []interface{}
	for _, imeiItem := range imei {
		imeiRule = append(imeiRule, imeiItem)
	}
	var oldOwnerRule []interface{}
	for _, oldOwnerItem := range oldOwner {
		oldOwnerRule = append(oldOwnerRule, oldOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _DeviceRegistry.contract.WatchLogs(opts, "OwnerChanged", imeiRule, oldOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DeviceRegistryOwnerChanged)
				if err := _DeviceRegistry.contract.UnpackLog(event, "OwnerChanged", log); err != nil {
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

// ParseOwnerChanged is a log parse operation binding the contract event 0x9826ff4eb9776eda63b718827be32774b5f36ded3a38a49636e6a8742c679ba4.
//
// Solidity: event OwnerChanged(string indexed imei, address indexed oldOwner, address indexed newOwner, address changedBy, uint256 timestamp)
func (_DeviceRegistry *DeviceRegistryFilterer) ParseOwnerChanged(log types.Log) (*DeviceRegistryOwnerChanged, error) {
	event := new(DeviceRegistryOwnerChanged)
	if err := _DeviceRegistry.contract.UnpackLog(event, "OwnerChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DeviceRegistryRegulatorGrantedIterator is returned from FilterRegulatorGranted and is used to iterate over the raw logs and unpacked data for RegulatorGranted events raised by the DeviceRegistry contract.
type DeviceRegistryRegulatorGrantedIterator struct {
	Event *DeviceRegistryRegulatorGranted // Event containing the contract specifics and raw log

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
func (it *DeviceRegistryRegulatorGrantedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DeviceRegistryRegulatorGranted)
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
		it.Event = new(DeviceRegistryRegulatorGranted)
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
func (it *DeviceRegistryRegulatorGrantedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DeviceRegistryRegulatorGrantedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DeviceRegistryRegulatorGranted represents a RegulatorGranted event raised by the DeviceRegistry contract.
type DeviceRegistryRegulatorGranted struct {
	Account common.Address
	By      common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRegulatorGranted is a free log retrieval operation binding the contract event 0x1e82de4713fbfd9658887c69ed42a09ecf04b21477500b2b251f9a1ae8144ffc.
//
// Solidity: event RegulatorGranted(address indexed account, address indexed by)
func (_DeviceRegistry *DeviceRegistryFilterer) FilterRegulatorGranted(opts *bind.FilterOpts, account []common.Address, by []common.Address) (*DeviceRegistryRegulatorGrantedIterator, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var byRule []interface{}
	for _, byItem := range by {
		byRule = append(byRule, byItem)
	}

	logs, sub, err := _DeviceRegistry.contract.FilterLogs(opts, "RegulatorGranted", accountRule, byRule)
	if err != nil {
		return nil, err
	}
	return &DeviceRegistryRegulatorGrantedIterator{contract: _DeviceRegistry.contract, event: "RegulatorGranted", logs: logs, sub: sub}, nil
}

// WatchRegulatorGranted is a free log subscription operation binding the contract event 0x1e82de4713fbfd9658887c69ed42a09ecf04b21477500b2b251f9a1ae8144ffc.
//
// Solidity: event RegulatorGranted(address indexed account, address indexed by)
func (_DeviceRegistry *DeviceRegistryFilterer) WatchRegulatorGranted(opts *bind.WatchOpts, sink chan<- *DeviceRegistryRegulatorGranted, account []common.Address, by []common.Address) (event.Subscription, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var byRule []interface{}
	for _, byItem := range by {
		byRule = append(byRule, byItem)
	}

	logs, sub, err := _DeviceRegistry.contract.WatchLogs(opts, "RegulatorGranted", accountRule, byRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DeviceRegistryRegulatorGranted)
				if err := _DeviceRegistry.contract.UnpackLog(event, "RegulatorGranted", log); err != nil {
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

// ParseRegulatorGranted is a log parse operation binding the contract event 0x1e82de4713fbfd9658887c69ed42a09ecf04b21477500b2b251f9a1ae8144ffc.
//
// Solidity: event RegulatorGranted(address indexed account, address indexed by)
func (_DeviceRegistry *DeviceRegistryFilterer) ParseRegulatorGranted(log types.Log) (*DeviceRegistryRegulatorGranted, error) {
	event := new(DeviceRegistryRegulatorGranted)
	if err := _DeviceRegistry.contract.UnpackLog(event, "RegulatorGranted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DeviceRegistryRoleAdminChangedIterator is returned from FilterRoleAdminChanged and is used to iterate over the raw logs and unpacked data for RoleAdminChanged events raised by the DeviceRegistry contract.
type DeviceRegistryRoleAdminChangedIterator struct {
	Event *DeviceRegistryRoleAdminChanged // Event containing the contract specifics and raw log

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
func (it *DeviceRegistryRoleAdminChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DeviceRegistryRoleAdminChanged)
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
		it.Event = new(DeviceRegistryRoleAdminChanged)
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
func (it *DeviceRegistryRoleAdminChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DeviceRegistryRoleAdminChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DeviceRegistryRoleAdminChanged represents a RoleAdminChanged event raised by the DeviceRegistry contract.
type DeviceRegistryRoleAdminChanged struct {
	Role              [32]byte
	PreviousAdminRole [32]byte
	NewAdminRole      [32]byte
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterRoleAdminChanged is a free log retrieval operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_DeviceRegistry *DeviceRegistryFilterer) FilterRoleAdminChanged(opts *bind.FilterOpts, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (*DeviceRegistryRoleAdminChangedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var previousAdminRoleRule []interface{}
	for _, previousAdminRoleItem := range previousAdminRole {
		previousAdminRoleRule = append(previousAdminRoleRule, previousAdminRoleItem)
	}
	var newAdminRoleRule []interface{}
	for _, newAdminRoleItem := range newAdminRole {
		newAdminRoleRule = append(newAdminRoleRule, newAdminRoleItem)
	}

	logs, sub, err := _DeviceRegistry.contract.FilterLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return &DeviceRegistryRoleAdminChangedIterator{contract: _DeviceRegistry.contract, event: "RoleAdminChanged", logs: logs, sub: sub}, nil
}

// WatchRoleAdminChanged is a free log subscription operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_DeviceRegistry *DeviceRegistryFilterer) WatchRoleAdminChanged(opts *bind.WatchOpts, sink chan<- *DeviceRegistryRoleAdminChanged, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var previousAdminRoleRule []interface{}
	for _, previousAdminRoleItem := range previousAdminRole {
		previousAdminRoleRule = append(previousAdminRoleRule, previousAdminRoleItem)
	}
	var newAdminRoleRule []interface{}
	for _, newAdminRoleItem := range newAdminRole {
		newAdminRoleRule = append(newAdminRoleRule, newAdminRoleItem)
	}

	logs, sub, err := _DeviceRegistry.contract.WatchLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DeviceRegistryRoleAdminChanged)
				if err := _DeviceRegistry.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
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

// ParseRoleAdminChanged is a log parse operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_DeviceRegistry *DeviceRegistryFilterer) ParseRoleAdminChanged(log types.Log) (*DeviceRegistryRoleAdminChanged, error) {
	event := new(DeviceRegistryRoleAdminChanged)
	if err := _DeviceRegistry.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DeviceRegistryRoleGrantedIterator is returned from FilterRoleGranted and is used to iterate over the raw logs and unpacked data for RoleGranted events raised by the DeviceRegistry contract.
type DeviceRegistryRoleGrantedIterator struct {
	Event *DeviceRegistryRoleGranted // Event containing the contract specifics and raw log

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
func (it *DeviceRegistryRoleGrantedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DeviceRegistryRoleGranted)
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
		it.Event = new(DeviceRegistryRoleGranted)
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
func (it *DeviceRegistryRoleGrantedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DeviceRegistryRoleGrantedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DeviceRegistryRoleGranted represents a RoleGranted event raised by the DeviceRegistry contract.
type DeviceRegistryRoleGranted struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleGranted is a free log retrieval operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_DeviceRegistry *DeviceRegistryFilterer) FilterRoleGranted(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*DeviceRegistryRoleGrantedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _DeviceRegistry.contract.FilterLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &DeviceRegistryRoleGrantedIterator{contract: _DeviceRegistry.contract, event: "RoleGranted", logs: logs, sub: sub}, nil
}

// WatchRoleGranted is a free log subscription operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_DeviceRegistry *DeviceRegistryFilterer) WatchRoleGranted(opts *bind.WatchOpts, sink chan<- *DeviceRegistryRoleGranted, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _DeviceRegistry.contract.WatchLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DeviceRegistryRoleGranted)
				if err := _DeviceRegistry.contract.UnpackLog(event, "RoleGranted", log); err != nil {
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

// ParseRoleGranted is a log parse operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_DeviceRegistry *DeviceRegistryFilterer) ParseRoleGranted(log types.Log) (*DeviceRegistryRoleGranted, error) {
	event := new(DeviceRegistryRoleGranted)
	if err := _DeviceRegistry.contract.UnpackLog(event, "RoleGranted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DeviceRegistryRoleRevokedIterator is returned from FilterRoleRevoked and is used to iterate over the raw logs and unpacked data for RoleRevoked events raised by the DeviceRegistry contract.
type DeviceRegistryRoleRevokedIterator struct {
	Event *DeviceRegistryRoleRevoked // Event containing the contract specifics and raw log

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
func (it *DeviceRegistryRoleRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DeviceRegistryRoleRevoked)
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
		it.Event = new(DeviceRegistryRoleRevoked)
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
func (it *DeviceRegistryRoleRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DeviceRegistryRoleRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DeviceRegistryRoleRevoked represents a RoleRevoked event raised by the DeviceRegistry contract.
type DeviceRegistryRoleRevoked struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleRevoked is a free log retrieval operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_DeviceRegistry *DeviceRegistryFilterer) FilterRoleRevoked(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*DeviceRegistryRoleRevokedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _DeviceRegistry.contract.FilterLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &DeviceRegistryRoleRevokedIterator{contract: _DeviceRegistry.contract, event: "RoleRevoked", logs: logs, sub: sub}, nil
}

// WatchRoleRevoked is a free log subscription operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_DeviceRegistry *DeviceRegistryFilterer) WatchRoleRevoked(opts *bind.WatchOpts, sink chan<- *DeviceRegistryRoleRevoked, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _DeviceRegistry.contract.WatchLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DeviceRegistryRoleRevoked)
				if err := _DeviceRegistry.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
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

// ParseRoleRevoked is a log parse operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_DeviceRegistry *DeviceRegistryFilterer) ParseRoleRevoked(log types.Log) (*DeviceRegistryRoleRevoked, error) {
	event := new(DeviceRegistryRoleRevoked)
	if err := _DeviceRegistry.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DeviceRegistryStatusChangedIterator is returned from FilterStatusChanged and is used to iterate over the raw logs and unpacked data for StatusChanged events raised by the DeviceRegistry contract.
type DeviceRegistryStatusChangedIterator struct {
	Event *DeviceRegistryStatusChanged // Event containing the contract specifics and raw log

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
func (it *DeviceRegistryStatusChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DeviceRegistryStatusChanged)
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
		it.Event = new(DeviceRegistryStatusChanged)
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
func (it *DeviceRegistryStatusChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DeviceRegistryStatusChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DeviceRegistryStatusChanged represents a StatusChanged event raised by the DeviceRegistry contract.
type DeviceRegistryStatusChanged struct {
	Imei      common.Hash
	OldStatus uint8
	NewStatus uint8
	ChangedBy common.Address
	Timestamp *big.Int
	Reason    string
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterStatusChanged is a free log retrieval operation binding the contract event 0xa9c0a8743b0dc8fddb068fed6c3804f464dbd61c9c49a128b2dba9d007dda2f3.
//
// Solidity: event StatusChanged(string indexed imei, uint8 oldStatus, uint8 newStatus, address indexed changedBy, uint256 timestamp, string reason)
func (_DeviceRegistry *DeviceRegistryFilterer) FilterStatusChanged(opts *bind.FilterOpts, imei []string, changedBy []common.Address) (*DeviceRegistryStatusChangedIterator, error) {

	var imeiRule []interface{}
	for _, imeiItem := range imei {
		imeiRule = append(imeiRule, imeiItem)
	}

	var changedByRule []interface{}
	for _, changedByItem := range changedBy {
		changedByRule = append(changedByRule, changedByItem)
	}

	logs, sub, err := _DeviceRegistry.contract.FilterLogs(opts, "StatusChanged", imeiRule, changedByRule)
	if err != nil {
		return nil, err
	}
	return &DeviceRegistryStatusChangedIterator{contract: _DeviceRegistry.contract, event: "StatusChanged", logs: logs, sub: sub}, nil
}

// WatchStatusChanged is a free log subscription operation binding the contract event 0xa9c0a8743b0dc8fddb068fed6c3804f464dbd61c9c49a128b2dba9d007dda2f3.
//
// Solidity: event StatusChanged(string indexed imei, uint8 oldStatus, uint8 newStatus, address indexed changedBy, uint256 timestamp, string reason)
func (_DeviceRegistry *DeviceRegistryFilterer) WatchStatusChanged(opts *bind.WatchOpts, sink chan<- *DeviceRegistryStatusChanged, imei []string, changedBy []common.Address) (event.Subscription, error) {

	var imeiRule []interface{}
	for _, imeiItem := range imei {
		imeiRule = append(imeiRule, imeiItem)
	}

	var changedByRule []interface{}
	for _, changedByItem := range changedBy {
		changedByRule = append(changedByRule, changedByItem)
	}

	logs, sub, err := _DeviceRegistry.contract.WatchLogs(opts, "StatusChanged", imeiRule, changedByRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DeviceRegistryStatusChanged)
				if err := _DeviceRegistry.contract.UnpackLog(event, "StatusChanged", log); err != nil {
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

// ParseStatusChanged is a log parse operation binding the contract event 0xa9c0a8743b0dc8fddb068fed6c3804f464dbd61c9c49a128b2dba9d007dda2f3.
//
// Solidity: event StatusChanged(string indexed imei, uint8 oldStatus, uint8 newStatus, address indexed changedBy, uint256 timestamp, string reason)
func (_DeviceRegistry *DeviceRegistryFilterer) ParseStatusChanged(log types.Log) (*DeviceRegistryStatusChanged, error) {
	event := new(DeviceRegistryStatusChanged)
	if err := _DeviceRegistry.contract.UnpackLog(event, "StatusChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
