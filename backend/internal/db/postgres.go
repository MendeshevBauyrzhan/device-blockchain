package db

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/MendeshevBauyrzhan/device-blockchain/backend/internal/model"
)

type Store struct {
	pool *pgxpool.Pool
}

func NewStore(ctx context.Context, connString string) (*Store, error) {
	pool, err := pgxpool.New(ctx, connString)
	if err != nil {
		return nil, fmt.Errorf("ошибка создания пула соединений: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		return nil, fmt.Errorf("не удалось подключиться к Postgres: %w", err)
	}

	return &Store{pool: pool}, nil
}

func (s *Store) Close() {
	s.pool.Close()
}

func (s *Store) InsertDevice(ctx context.Context, d *model.Device) error {
	query := `
		INSERT INTO devices (imei, manufacturer, model, status, owner_address,
		                      registered_by, registered_at, updated_at, data_hash,
		                      tx_hash, block_number)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`
	_, err := s.pool.Exec(ctx, query,
		d.IMEI, d.Manufacturer, d.Model, d.Status, d.OwnerAddress,
		d.RegisteredBy, d.RegisteredAt, d.UpdatedAt, d.DataHash,
		d.TxHash, d.BlockNumber,
	)
	if err != nil {
		return fmt.Errorf("ошибка вставки устройства: %w", err)
	}
	return nil
}

func (s *Store) GetDevice(ctx context.Context, imei string) (*model.Device, error) {
	query := `
		SELECT imei, manufacturer, model, status, owner_address,
		       registered_by, registered_at, updated_at, data_hash,
		       tx_hash, block_number
		FROM devices WHERE imei = $1
	`
	row := s.pool.QueryRow(ctx, query, imei)

	var d model.Device
	err := row.Scan(
		&d.IMEI, &d.Manufacturer, &d.Model, &d.Status, &d.OwnerAddress,
		&d.RegisteredBy, &d.RegisteredAt, &d.UpdatedAt, &d.DataHash,
		&d.TxHash, &d.BlockNumber,
	)
	if err != nil {
		return nil, fmt.Errorf("устройство %s не найдено: %w", imei, err)
	}
	return &d, nil
}

func (s *Store) UpdateDeviceStatus(ctx context.Context, imei string, status model.DeviceStatus, txHash string, blockNumber uint64) error {
	query := `
		UPDATE devices
		SET status = $1, updated_at = now(), tx_hash = $2, block_number = $3
		WHERE imei = $4
	`
	_, err := s.pool.Exec(ctx, query, status, txHash, blockNumber, imei)
	if err != nil {
		return fmt.Errorf("ошибка обновления статуса: %w", err)
	}
	return nil
}

func (s *Store) DeviceExists(ctx context.Context, imei string) (bool, error) {
	var exists bool
	err := s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM devices WHERE imei = $1)`, imei).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("ошибка проверки существования: %w", err)
	}
	return exists, nil
}

func (s *Store) InsertBlockchainEvent(ctx context.Context, imei, eventType, txHash string, blockNumber uint64, payload []byte) error {
	query := `
		INSERT INTO blockchain_events (imei, event_type, tx_hash, block_number, payload)
		VALUES ($1, $2, $3, $4, $5)
	`
	_, err := s.pool.Exec(ctx, query, imei, eventType, txHash, blockNumber, payload)
	if err != nil {
		return fmt.Errorf("ошибка сохранения события: %w", err)
	}
	return nil
}
