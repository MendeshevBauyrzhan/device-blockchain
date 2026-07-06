package blockchain

import (
	"context"
	"log"
	"math/big"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"

	"github.com/MendeshevBauyrzhan/device-blockchain/backend/internal/contracts"
)

// Listener подписывается на события контракта DeviceRegistry
// и логирует их в stdout.
type Listener struct {
	eth          *ethclient.Client
	contractAddr common.Address
	abi          abi.ABI
}

func NewListener(eth *ethclient.Client, contractAddr common.Address) (*Listener, error) {
	parsedABI, err := abi.JSON(strings.NewReader(contracts.DeviceRegistryMetaData.ABI))
	if err != nil {
		return nil, err
	}
	return &Listener{
		eth:          eth,
		contractAddr: contractAddr,
		abi:          parsedABI,
	}, nil
}

// Start запускается в отдельной горутине и слушает события блокчейна.
// Останавливается когда ctx отменяется.
func (l *Listener) Start(ctx context.Context) {
	log.Println("[Listener] Запуск event listener...")

	query := ethereum.FilterQuery{
		Addresses: []common.Address{l.contractAddr},
	}

	logs := make(chan types.Log, 100)

	sub, err := l.eth.SubscribeFilterLogs(ctx, query, logs)
	if err != nil {
		// Anvil поддерживает WebSocket подписки только через ws://
		// если подключение через http:// — используем polling
		log.Printf("[Listener] WebSocket недоступен (%v), переключаюсь на polling...", err)
		go l.pollLogs(ctx, query)
		return
	}

	log.Println("[Listener] Подписка на события установлена (WebSocket)")

	go func() {
		for {
			select {
			case err := <-sub.Err():
				log.Printf("[Listener] Ошибка подписки: %v", err)
				return
			case vLog := <-logs:
				l.handleLog(vLog)
			case <-ctx.Done():
				log.Println("[Listener] Остановка event listener")
				return
			}
		}
	}()
}

// pollLogs — fallback для HTTP RPC (Anvil через http не поддерживает Subscribe).
// Каждые 2 секунды запрашивает новые логи начиная с последнего обработанного блока.
func (l *Listener) pollLogs(ctx context.Context, query ethereum.FilterQuery) {
	log.Println("[Listener] Polling режим активен (каждые 2 сек)")

	var lastBlock uint64 = 0

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("[Listener] Остановка polling")
			return
		case <-ticker.C:
			currentBlock, err := l.eth.BlockNumber(ctx)
			if err != nil {
				log.Printf("[Listener] Ошибка получения номера блока: %v", err)
				continue
			}

			if currentBlock <= lastBlock {
				continue
			}

			fromBlock := lastBlock + 1
			query.FromBlock = new(big.Int).SetUint64(fromBlock)
			query.ToBlock = new(big.Int).SetUint64(currentBlock)

			logs, err := l.eth.FilterLogs(ctx, query)
			if err != nil {
				log.Printf("[Listener] Ошибка получения логов: %v", err)
				continue
			}

			for _, vLog := range logs {
				l.handleLog(vLog)
			}

			lastBlock = currentBlock
		}
	}
}

// handleLog парсит лог и логирует событие в читаемом виде.
func (l *Listener) handleLog(vLog types.Log) {
	if len(vLog.Topics) == 0 {
		return
	}

	eventID := vLog.Topics[0]

	switch eventID {
	case l.abi.Events["DeviceRegistered"].ID:
		event := struct {
			Manufacturer string
			Model        string
			Timestamp    *big.Int
			DataHash     [32]byte
		}{}
		if err := l.abi.UnpackIntoInterface(&event, "DeviceRegistered", vLog.Data); err != nil {
			log.Printf("[Listener] Ошибка парсинга DeviceRegistered: %v", err)
			return
		}
		// indexed поля читаем из Topics
		imei := vLog.Topics[1].Hex()
		owner := common.HexToAddress(vLog.Topics[2].Hex()).Hex()
		log.Printf("[Event] DeviceRegistered | IMEI: %s | Manufacturer: %s | Model: %s | Owner: %s | Block: %d | Tx: %s",
			imei, event.Manufacturer, event.Model, owner, vLog.BlockNumber, vLog.TxHash.Hex())

	case l.abi.Events["StatusChanged"].ID:
		event := struct {
			OldStatus uint8
			NewStatus uint8
			Timestamp *big.Int
			Reason    string
		}{}
		if err := l.abi.UnpackIntoInterface(&event, "StatusChanged", vLog.Data); err != nil {
			log.Printf("[Listener] Ошибка парсинга StatusChanged: %v", err)
			return
		}
		imei := vLog.Topics[1].Hex()
		changedBy := common.HexToAddress(vLog.Topics[2].Hex()).Hex()
		log.Printf("[Event] StatusChanged | IMEI: %s | %d → %d | By: %s | Reason: %s | Block: %d | Tx: %s",
			imei, event.OldStatus, event.NewStatus, changedBy, event.Reason, vLog.BlockNumber, vLog.TxHash.Hex())

	default:
		log.Printf("[Event] Неизвестное событие | Topic: %s | Block: %d", eventID.Hex(), vLog.BlockNumber)
	}
}
