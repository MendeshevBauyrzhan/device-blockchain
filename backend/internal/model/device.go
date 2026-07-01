package model

import (
	"time"
)

type DeviceStatus uint8

const (
	StatusRegistered DeviceStatus = 0
	StatusActive     DeviceStatus = 1
	StatusBlocked    DeviceStatus = 2
	StatusStolen     DeviceStatus = 3
	StatusLost       DeviceStatus = 4
)

func (s DeviceStatus) String() string {
	switch s {
	case StatusRegistered:
		return "REGISTERED"
	case StatusActive:
		return "ACTIVE"
	case StatusBlocked:
		return "BLOCKED"
	case StatusStolen:
		return "STOLEN"
	case StatusLost:
		return "LOST"
	default:
		return "UNKNOWN"
	}
}

func ParseStatus(s string) (DeviceStatus, bool) {
	switch s {
	case "REGISTERED":
		return StatusRegistered, true
	case "ACTIVE":
		return StatusActive, true
	case "BLOCKED":
		return StatusBlocked, true
	case "STOLEN":
		return StatusStolen, true
	case "LOST":
		return StatusLost, true
	default:
		return 0, false
	}
}

type Device struct {
	IMEI         string       `json:"imei" db:"imei"`
	Manufacturer string       `json:"manufacturer" db:"manufacturer"`
	Model        string       `json:"model" db:"model"`
	Status       DeviceStatus `json:"status" db:"status"`
	OwnerAddress string       `json:"owner_address" db:"owner_address"`
	RegisteredBy string       `json:"registered_by" db:"registered_by"`
	RegisteredAt time.Time    `json:"registered_at" db:"registered_at"`
	UpdatedAt    time.Time    `json:"updated_at" db:"updated_at"`
	DataHash     string       `json:"data_hash" db:"data_hash"`
	TxHash       string       `json:"tx_hash" db:"tx_hash"`
	BlockNumber  uint64       `json:"block_number" db:"block_number"`
}

// RegisterDeviceRequest - тело запроса на регистацию устройства
type RegisterDeviceRequest struct {
	IMEI         string `json:"imei" binding:"required,len=15,numeric"`
	Manufacturer string `json:"manufacturer" binding:"required"`
	Model        string `json:"model" binding:"required"`
	OwnerAddress string `json:"owner_address" binding:"required"`
}

// UpdateStatusRequest - тело запроса на обновление статуса устройства
type UpdateStatusRequest struct {
	NewStatus string `json:"new_status" binding:"required"`
	Reason    string `json:"reason"`
}

// TransactionResult - результат транзакции в блокчейн
type TransactionResult struct {
	TxHash      string `json:"txhash"`
	BlockNumber uint64 `json:"block_number,omitempty"`
	Status      string `json:"status"`
}

// HistoryEntry - один снимок состояния устройства из блокчейна.
type HistoryEntry struct {
	IMEI         string       `json:"imei"`
	Manufacturer string       `json:"manufacturer"`
	Model        string       `json:"model"`
	Status       DeviceStatus `json:"status"`
	StatusLabel  string       `json:"status_label"`
	Owner        string       `json:"owner"`
	RegisteredBy string       `json:"registered_by"`
	RegisteredAt int64        `json:"registered_at"`
	UpdatedAt    int64        `json:"updated_at"`
	DataHash     string       `json:"data_hash"`
}
