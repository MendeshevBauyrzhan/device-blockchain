package main

import (
	"context"
	"log"

	"github.com/MendeshevBauyrzhan/device-blockchain/backend/internal/api"
	"github.com/MendeshevBauyrzhan/device-blockchain/backend/internal/blockchain"
	"github.com/MendeshevBauyrzhan/device-blockchain/backend/internal/config"
	"github.com/MendeshevBauyrzhan/device-blockchain/backend/internal/db"
	"github.com/MendeshevBauyrzhan/device-blockchain/backend/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("ошибка загрузки конфигурации: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	store, err := db.NewStore(ctx, cfg.DBConnString())
	if err != nil {
		log.Fatalf("ошибка подключения к Postgres: %v", err)
	}
	defer store.Close()

	chainClient, err := blockchain.NewClient(cfg.RPCURL, cfg.ContractAddress, cfg.OperatorPrivateKey)
	if err != nil {
		log.Fatalf("ошибка подключения к блокчейну: %v", err)
	}
	log.Printf("Подключено к блокчейну. Адрес оператора: %s", chainClient.OperatorAddress().Hex())
	log.Printf("Адрес контракта DeviceRegistry: %s", cfg.ContractAddress)

	// Запускаем event listener в отдельной горутине
	listener, err := blockchain.NewListener(
		chainClient.EthClient(),
		chainClient.ContractAddress(),
	)
	if err != nil {
		log.Printf("Предупреждение: не удалось создать listener: %v", err)
	} else {
		listener.Start(ctx)
	}

	deviceService := service.NewDeviceService(chainClient, store)
	router := api.NewRouter(deviceService)

	log.Printf("Сервер запущен на порту %s", cfg.ServerPort)
	if err := router.Run(":" + cfg.ServerPort); err != nil {
		log.Fatalf("ошибка запуска сервера: %v", err)
	}
}
