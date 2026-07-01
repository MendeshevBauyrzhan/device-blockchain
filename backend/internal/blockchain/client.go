package blockchain

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"

	"github.com/MendeshevBauyrzhan/device-blockchain/backend/internal/contracts"
)

// Client — обёртка над ethclient + сгенерированным abigen-биндингом DeviceRegistry.
type Client struct {
	eth          *ethclient.Client
	registry     *contracts.DeviceRegistry
	contractAddr common.Address
	chainID      *big.Int

	operatorKey  *ecdsa.PrivateKey
	operatorAddr common.Address
}

// NewClient подключается к RPC-ноде и инициализирует abigen-биндинг контракта.
func NewClient(rpcURL, contractAddrHex, privateKeyHex string) (*Client, error) {
	ethC, err := ethclient.Dial(rpcURL)
	if err != nil {
		return nil, fmt.Errorf("не удалось подключиться к ноде %s: %w", rpcURL, err)
	}

	chainID, err := ethC.ChainID(context.Background())
	if err != nil {
		return nil, fmt.Errorf("не удалось получить chainID: %w", err)
	}

	contractAddr := common.HexToAddress(contractAddrHex)

	// NewDeviceRegistry — это сгенерированный abigen конструктор,
	// он сам собирает Caller + Transactor + Filterer внутри.
	registry, err := contracts.NewDeviceRegistry(contractAddr, ethC)
	if err != nil {
		return nil, fmt.Errorf("ошибка инициализации биндинга контракта: %w", err)
	}

	privKeyHex := strings.TrimPrefix(privateKeyHex, "0x")
	privKey, err := crypto.HexToECDSA(privKeyHex)
	if err != nil {
		return nil, fmt.Errorf("невалидный приватный ключ: %w", err)
	}
	operatorAddr := crypto.PubkeyToAddress(privKey.PublicKey)

	return &Client{
		eth:          ethC,
		registry:     registry,
		contractAddr: contractAddr,
		chainID:      chainID,
		operatorKey:  privKey,
		operatorAddr: operatorAddr,
	}, nil
}

func (c *Client) OperatorAddress() common.Address {
	return c.operatorAddr
}

// transactOpts формирует подписывающие опции — здесь происходит цифровая
// подпись транзакции через bind.NewKeyedTransactorWithChainID (ECDSA + EIP-155).
func (c *Client) transactOpts(ctx context.Context) (*bind.TransactOpts, error) {
	auth, err := bind.NewKeyedTransactorWithChainID(c.operatorKey, c.chainID)
	if err != nil {
		return nil, err
	}
	auth.Context = ctx

	nonce, err := c.eth.PendingNonceAt(ctx, c.operatorAddr)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить nonce: %w", err)
	}
	auth.Nonce = big.NewInt(int64(nonce))

	gasPrice, err := c.eth.SuggestGasPrice(ctx)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить gas price: %w", err)
	}
	auth.GasPrice = gasPrice
	auth.GasLimit = uint64(3_000_000)

	return auth, nil
}

// RegisterDevice вызывает сгенерированный метод RegisterDevice через Transactor.
func (c *Client) RegisterDevice(
	ctx context.Context,
	imei, manufacturer, model string,
	owner common.Address,
	dataHash [32]byte,
) (*types.Transaction, error) {
	auth, err := c.transactOpts(ctx)
	if err != nil {
		return nil, err
	}

	tx, err := c.registry.RegisterDevice(auth, imei, manufacturer, model, owner, dataHash)
	if err != nil {
		return nil, fmt.Errorf("ошибка отправки registerDevice: %w", err)
	}
	return tx, nil
}

// UpdateStatus вызывает сгенерированный метод UpdateStatus.
func (c *Client) UpdateStatus(
	ctx context.Context,
	imei string,
	newStatus uint8,
	reason string,
) (*types.Transaction, error) {
	auth, err := c.transactOpts(ctx)
	if err != nil {
		return nil, err
	}

	tx, err := c.registry.UpdateStatus(auth, imei, newStatus, reason)
	if err != nil {
		return nil, fmt.Errorf("ошибка отправки updateStatus: %w", err)
	}
	return tx, nil
}

// TransferOwner вызывает сгенерированный метод TransferOwner.
func (c *Client) TransferOwner(
	ctx context.Context,
	imei string,
	newOwner common.Address,
) (*types.Transaction, error) {
	auth, err := c.transactOpts(ctx)
	if err != nil {
		return nil, err
	}

	tx, err := c.registry.TransferOwner(auth, imei, newOwner)
	if err != nil {
		return nil, fmt.Errorf("ошибка отправки transferOwner: %w", err)
	}
	return tx, nil
}

// WaitMined блокируется до подтверждения транзакции в блоке.
func (c *Client) WaitMined(ctx context.Context, tx *types.Transaction) (*types.Receipt, error) {
	return bind.WaitMined(ctx, c.eth, tx)
}

// GetDevice вызывает сгенерированный Caller-метод GetDevice (view, без газа).
// Возвращает abigen-тип DeviceRegistryDeviceRecord.
func (c *Client) GetDevice(ctx context.Context, imei string) (*contracts.DeviceRegistryDeviceRecord, error) {
	opts := &bind.CallOpts{Context: ctx}
	record, err := c.registry.GetDevice(opts, imei)
	if err != nil {
		return nil, fmt.Errorf("ошибка чтения getDevice: %w", err)
	}
	return &record, nil
}

// GetHistory вызывает сгенерированный Caller-метод GetHistory.
func (c *Client) GetHistory(ctx context.Context, imei string) ([]contracts.DeviceRegistryDeviceRecord, error) {
	opts := &bind.CallOpts{Context: ctx}
	records, err := c.registry.GetHistory(opts, imei)
	if err != nil {
		return nil, fmt.Errorf("ошибка чтения getHistory: %w", err)
	}
	return records, nil
}

// DeviceExists вызывает сгенерированный метод DeviceRegistered.
func (c *Client) DeviceExists(ctx context.Context, imei string) (bool, error) {
	opts := &bind.CallOpts{Context: ctx}
	exists, err := c.registry.DeviceRegistered(opts, imei)
	if err != nil {
		return false, fmt.Errorf("ошибка чтения deviceRegistered: %w", err)
	}
	return exists, nil
}

func (c *Client) EthClient() *ethclient.Client {
	return c.eth
}

func (c *Client) ContractAddress() common.Address {
	return c.contractAddr
}

func (c *Client) Registry() *contracts.DeviceRegistry {
	return c.registry
}
