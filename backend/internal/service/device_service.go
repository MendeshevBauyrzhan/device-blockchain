package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/ethereum/go-ethereum/common"

	"github.com/MendeshevBauyrzhan/device-blockchain/backend/internal/blockchain"
	"github.com/MendeshevBauyrzhan/device-blockchain/backend/internal/db"
	"github.com/MendeshevBauyrzhan/device-blockchain/backend/internal/model"
)

type DeviceService struct {
	chain *blockchain.Client
	store *db.Store
}

func NewDeviceService(chain *blockchain.Client, store *db.Store) *DeviceService {
	return &DeviceService{chain: chain, store: store}
}

type fullDeviceData struct {
	IMEI         string `json:"imei"`
	Manufacturer string `json:"manufacturer"`
	Model        string `json:"model"`
	OwnerAddress string `json:"owner_address"`
}

func (s *DeviceService) RegisterDevice(ctx context.Context, req model.RegisterDeviceRequest) (*model.TransactionResult, error) {
	exists, err := s.store.DeviceExists(ctx, req.IMEI)
	if err != nil {
		return nil, fmt.Errorf("ошибка проверки существования устройства: %w", err)
	}
	if exists {
		return nil, fmt.Errorf("устройство с IMEI %s уже зарегистрировано", req.IMEI)
	}

	if !common.IsHexAddress(req.OwnerAddress) {
		return nil, fmt.Errorf("невалидный адрес владельца: %s", req.OwnerAddress)
	}
	ownerAddr := common.HexToAddress(req.OwnerAddress)

	fullData := fullDeviceData{
		IMEI:         req.IMEI,
		Manufacturer: req.Manufacturer,
		Model:        req.Model,
		OwnerAddress: req.OwnerAddress,
	}
	dataBytes, err := json.Marshal(fullData)
	if err != nil {
		return nil, fmt.Errorf("ошибка сериализации данных: %w", err)
	}
	dataHash := blockchain.ComputeDataHash(dataBytes)

	tx, err := s.chain.RegisterDevice(ctx, req.IMEI, req.Manufacturer, req.Model, ownerAddr, dataHash)
	if err != nil {
		return nil, fmt.Errorf("ошибка отправки транзакции в блокчейн: %w", err)
	}

	receipt, err := s.chain.WaitMined(ctx, tx)
	if err != nil {
		return nil, fmt.Errorf("транзакция не подтвердилась: %w", err)
	}

	device := &model.Device{
		IMEI:         req.IMEI,
		Manufacturer: req.Manufacturer,
		Model:        req.Model,
		Status:       model.StatusRegistered,
		OwnerAddress: req.OwnerAddress,
		RegisteredBy: s.chain.OperatorAddress().Hex(),
		DataHash:     fmt.Sprintf("0x%x", dataHash),
		TxHash:       tx.Hash().Hex(),
		BlockNumber:  receipt.BlockNumber.Uint64(),
	}

	if err := s.store.InsertDevice(ctx, device); err != nil {
		return nil, fmt.Errorf("транзакция подтверждена (%s), но ошибка сохранения off-chain копии: %w", tx.Hash().Hex(), err)
	}

	return &model.TransactionResult{
		TxHash:      tx.Hash().Hex(),
		BlockNumber: receipt.BlockNumber.Uint64(),
		Status:      "confirmed",
	}, nil
}

func (s *DeviceService) UpdateDeviceStatus(ctx context.Context, imei string, req model.UpdateStatusRequest) (*model.TransactionResult, error) {
	newStatus, ok := model.ParseStatus(req.NewStatus)
	if !ok {
		return nil, fmt.Errorf("неизвестный статус: %s (допустимые: REGISTERED, ACTIVE, BLOCKED, STOLEN, LOST)", req.NewStatus)
	}

	exists, err := s.store.DeviceExists(ctx, imei)
	if err != nil {
		return nil, fmt.Errorf("ошибка проверки устройства: %w", err)
	}
	if !exists {
		return nil, fmt.Errorf("устройство %s не найдено", imei)
	}

	tx, err := s.chain.UpdateStatus(ctx, imei, uint8(newStatus), req.Reason)
	if err != nil {
		return nil, fmt.Errorf("ошибка отправки транзакции: %w", err)
	}

	receipt, err := s.chain.WaitMined(ctx, tx)
	if err != nil {
		return nil, fmt.Errorf("транзакция не подтвердилась: %w", err)
	}

	if err := s.store.UpdateDeviceStatus(ctx, imei, newStatus, tx.Hash().Hex(), receipt.BlockNumber.Uint64()); err != nil {
		return nil, fmt.Errorf("транзакция подтверждена (%s), но ошибка обновления off-chain копии: %w", tx.Hash().Hex(), err)
	}

	return &model.TransactionResult{
		TxHash:      tx.Hash().Hex(),
		BlockNumber: receipt.BlockNumber.Uint64(),
		Status:      "confirmed",
	}, nil
}

func (s *DeviceService) GetDevice(ctx context.Context, imei string) (*model.Device, error) {
	return s.store.GetDevice(ctx, imei)
}

func (s *DeviceService) GetHistory(ctx context.Context, imei string) ([]model.HistoryEntry, error) {
	records, err := s.chain.GetHistory(ctx, imei)
	if err != nil {
		return nil, fmt.Errorf("ошибка получения истории из блокчейна: %w", err)
	}

	history := make([]model.HistoryEntry, 0, len(records))
	for _, r := range records {
		status := model.DeviceStatus(r.Status)
		history = append(history, model.HistoryEntry{
			IMEI:         r.Imei,
			Manufacturer: r.Manufacturer,
			Model:        r.Model,
			Status:       status,
			StatusLabel:  status.String(),
			Owner:        r.Owner.Hex(),
			RegisteredBy: r.RegisteredBy.Hex(),
			RegisteredAt: r.RegisteredAt.Int64(),
			UpdatedAt:    r.UpdatedAt.Int64(),
			DataHash:     fmt.Sprintf("0x%x", r.DataHash),
		})
	}
	return history, nil
}

func (s *DeviceService) VerifyIntegrity(ctx context.Context, imei string) (bool, error) {
	offChain, err := s.store.GetDevice(ctx, imei)
	if err != nil {
		return false, err
	}

	onChain, err := s.chain.GetDevice(ctx, imei)
	if err != nil {
		return false, fmt.Errorf("ошибка чтения из блокчейна: %w", err)
	}

	fullData := fullDeviceData{
		IMEI:         offChain.IMEI,
		Manufacturer: offChain.Manufacturer,
		Model:        offChain.Model,
		OwnerAddress: offChain.OwnerAddress,
	}
	dataBytes, _ := json.Marshal(fullData)
	computedHash := blockchain.ComputeDataHash(dataBytes)

	expectedHash := fmt.Sprintf("0x%x", onChain.DataHash)
	actualHash := fmt.Sprintf("0x%x", computedHash)

	return expectedHash == actualHash, nil
}
