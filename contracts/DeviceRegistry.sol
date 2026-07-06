// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import "./RoleManager.sol";

/**
 * @title DeviceRegistry
 * @notice Реестр IMEI-устройств с полной историей изменений в блокчейне.
 *
 * Жизненный цикл статусов:
 *   REGISTERED → ACTIVE → BLOCKED | STOLEN | LOST
 *   BLOCKED    → ACTIVE
 *   LOST       → ACTIVE
 */
contract DeviceRegistry is RoleManager {

    // ── Типы ──────────────────────────────────────

    enum DeviceStatus {
        REGISTERED, // 0
        ACTIVE,     // 1
        BLOCKED,    // 2
        STOLEN,     // 3
        LOST        // 4
    }

    struct DeviceRecord {
        string       imei;
        string       manufacturer;
        string       model;
        DeviceStatus status;
        address      owner;         // кошелёк владельца
        address      registeredBy;  // оператор
        uint256      registeredAt;
        uint256      updatedAt;
        bytes32      dataHash;      // keccak256 от off-chain JSON
    }

    // ── Хранилище ─────────────────────────────────

    mapping(string => DeviceRecord)   private _devices;
    mapping(string => DeviceRecord[]) private _history;
    mapping(string => bool)           private _exists;
    string[]                          private _allImei;

    // ── События ───────────────────────────────────

    event DeviceRegistered(
        string   indexed imei,
        string           manufacturer,
        string           model,
        address  indexed owner,
        address  indexed registeredBy,
        uint256          timestamp,
        bytes32          dataHash
    );

    event StatusChanged(
        string       indexed imei,
        DeviceStatus         oldStatus,
        DeviceStatus         newStatus,
        address      indexed changedBy,
        uint256              timestamp,
        string               reason
    );

    event OwnerChanged(
        string  indexed imei,
        address indexed oldOwner,
        address indexed newOwner,
        address         changedBy,
        uint256         timestamp
    );

    // ── Ошибки ────────────────────────────────────

    error DeviceAlreadyExists(string imei);
    error DeviceNotFound(string imei);
    error InvalidIMEI(string imei);
    error InvalidTransition(DeviceStatus from, DeviceStatus to);
    error InvalidOwnerAddress();

    // ── Модификаторы ──────────────────────────────

    modifier deviceExists(string calldata imei) {
        if (!_exists[imei]) revert DeviceNotFound(imei);
        _;
    }

    modifier deviceNotExists(string calldata imei) {
        if (_exists[imei]) revert DeviceAlreadyExists(imei);
        _;
    }

    modifier validIMEI(string calldata imei) {
        bytes memory b = bytes(imei);
        if (b.length != 15) revert InvalidIMEI(imei);
        for (uint256 i = 0; i < 15; i++) {
            if (b[i] < 0x30 || b[i] > 0x39) revert InvalidIMEI(imei);
        }
        _;
    }

    // ── Конструктор ───────────────────────────────

    constructor() RoleManager() {}

    // ── Write (только OPERATOR) ───────────────────

    function registerDevice(
        string   calldata imei,
        string   calldata manufacturer,
        string   calldata model,
        address           owner,
        bytes32           dataHash
    )
        external
        onlyRole(OPERATOR_ROLE)
        validIMEI(imei)
        deviceNotExists(imei)
    {
        if (owner == address(0)) revert InvalidOwnerAddress();

        DeviceRecord storage rec = _devices[imei];
        rec.imei         = imei;
        rec.manufacturer = manufacturer;
        rec.model        = model;
        rec.status       = DeviceStatus.REGISTERED;
        rec.owner        = owner;
        rec.registeredBy = msg.sender;
        rec.registeredAt = block.timestamp;
        rec.updatedAt    = block.timestamp;
        rec.dataHash     = dataHash;

        _history[imei].push(rec);
        _allImei.push(imei);
        _exists[imei] = true;

        emit DeviceRegistered(imei, manufacturer, model, owner, msg.sender, block.timestamp, dataHash);
    }

    function updateStatus(
        string       calldata imei,
        DeviceStatus          newStatus,
        string       calldata reason
    )
        external
        onlyRole(OPERATOR_ROLE)
        deviceExists(imei)
    {
        DeviceRecord storage current = _devices[imei];
        DeviceStatus oldStatus = current.status;

        if (!_isValidTransition(oldStatus, newStatus))
            revert InvalidTransition(oldStatus, newStatus);

        current.status    = newStatus;
        current.updatedAt = block.timestamp;

        _history[imei].push(_devices[imei]);

        emit StatusChanged(imei, oldStatus, newStatus, msg.sender, block.timestamp, reason);
    }

    function transferOwner(
        string  calldata imei,
        address          newOwner
    )
        external
        onlyRole(OPERATOR_ROLE)
        deviceExists(imei)
    {
        if (newOwner == address(0)) revert InvalidOwnerAddress();

        DeviceRecord storage rec = _devices[imei];
        address oldOwner = rec.owner;

        rec.owner     = newOwner;
        rec.updatedAt = block.timestamp;

        _history[imei].push(_devices[imei]);

        emit OwnerChanged(imei, oldOwner, newOwner, msg.sender, block.timestamp);
    }

    // ── Read ──────────────────────────────────────

    function getDevice(string calldata imei)
        external view deviceExists(imei)
        returns (DeviceRecord memory)
    {
        return _devices[imei];
    }

    function getHistory(string calldata imei)
        external view deviceExists(imei)
        returns (DeviceRecord[] memory)
    {
        return _history[imei];
    }

    function getHistoryLength(string calldata imei)
        external view deviceExists(imei)
        returns (uint256)
    {
        return _history[imei].length;
    }

    function deviceRegistered(string calldata imei) external view returns (bool) {
        return _exists[imei];
    }

    function getAllImei() external view returns (string[] memory) {
        return _allImei;
    }

    function totalDevices() external view returns (uint256) {
        return _allImei.length;
    }

    // ── Internal ──────────────────────────────────

    function _isValidTransition(DeviceStatus from, DeviceStatus to)
        internal pure returns (bool)
    {
        if (from == DeviceStatus.REGISTERED && to == DeviceStatus.ACTIVE)  return true;
        if (from == DeviceStatus.ACTIVE     && to == DeviceStatus.BLOCKED) return true;
        if (from == DeviceStatus.ACTIVE     && to == DeviceStatus.STOLEN)  return true;
        if (from == DeviceStatus.ACTIVE     && to == DeviceStatus.LOST)    return true;
        if (from == DeviceStatus.BLOCKED    && to == DeviceStatus.ACTIVE)  return true;
        if (from == DeviceStatus.LOST       && to == DeviceStatus.ACTIVE)  return true;
        return false;
    }
}