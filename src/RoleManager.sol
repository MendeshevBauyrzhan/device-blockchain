// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import "@openzeppelin/contracts/access/AccessControl.sol";

/**
 * @title RoleManager
 * @notice Управление ролями для системы верификации IMEI.
 *
 * Иерархия:
 *   DEFAULT_ADMIN_ROLE (deployer)
 *     └── OPERATOR_ROLE   — регистрация и изменение статусов
 *     └── REGULATOR_ROLE  — просмотр + экспорт истории
 *     └── AUDITOR_ROLE    — только чтение (read-only)
 *
 * Только DEFAULT_ADMIN может выдавать/отзывать роли.
 * OPERATOR не может назначать роли другим.
 */
contract RoleManager is AccessControl {

    bytes32 public constant OPERATOR_ROLE   = keccak256("OPERATOR_ROLE");
    bytes32 public constant REGULATOR_ROLE  = keccak256("REGULATOR_ROLE");
    bytes32 public constant AUDITOR_ROLE    = keccak256("AUDITOR_ROLE");

    event OperatorGranted(address indexed account, address indexed by);
    event OperatorRevoked(address indexed account, address indexed by);
    event RegulatorGranted(address indexed account, address indexed by);
    event AuditorGranted(address indexed account, address indexed by);

    constructor() {
        _grantRole(DEFAULT_ADMIN_ROLE, msg.sender);
        _grantRole(OPERATOR_ROLE, msg.sender);
    }

    function grantOperator(address account) external onlyRole(DEFAULT_ADMIN_ROLE) {
        _grantRole(OPERATOR_ROLE, account);
        emit OperatorGranted(account, msg.sender);
    }

    function revokeOperator(address account) external onlyRole(DEFAULT_ADMIN_ROLE) {
        _revokeRole(OPERATOR_ROLE, account);
        emit OperatorRevoked(account, msg.sender);
    }

    function grantRegulator(address account) external onlyRole(DEFAULT_ADMIN_ROLE) {
        _grantRole(REGULATOR_ROLE, account);
        emit RegulatorGranted(account, msg.sender);
    }

    function grantAuditor(address account) external onlyRole(DEFAULT_ADMIN_ROLE) {
        _grantRole(AUDITOR_ROLE, account);
        emit AuditorGranted(account, msg.sender);
    }

    function isOperator(address account)  external view returns (bool) { return hasRole(OPERATOR_ROLE,  account); }
    function isRegulator(address account) external view returns (bool) { return hasRole(REGULATOR_ROLE, account); }
    function isAuditor(address account)   external view returns (bool) { return hasRole(AUDITOR_ROLE,   account); }
    function isAdmin(address account)     external view returns (bool) { return hasRole(DEFAULT_ADMIN_ROLE, account); }
}