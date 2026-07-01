# IMEI Blockchain Verification System

MVP системы верификации IMEI-устройств с записью истории изменений в Ethereum Private Network.

## Стек

- **Blockchain**: Ethereum Private Network (Anvil) + Solidity 0.8.24 + Foundry
- **Backend**: Go 1.22 + Gin
- **Database**: PostgreSQL 16
- **Smart Contracts**: OpenZeppelin AccessControl

---

## Архитектура

Client (Postman / curl)
│
▼
Go Backend (Gin)          ← HTTP API, бизнес-логика
┌─────────────┐
│ API Handler │
│ Service     │──────────► PostgreSQL   (текущий снимок устройства)
│ Blockchain  │──────────► Anvil Node   (полная история изменений)
└─────────────┘                │
▼
DeviceRegistry.sol
RoleManager.sol

**PostgreSQL** — хранит последнее состояние устройства для быстрого поиска.  
**Блокчейн** — хранит полную историю всех изменений.  
**Источник истины** — всегда блокчейн. Postgres — read-cache.

### Компоненты

| Компонент | Описание |
|---|---|
| `DeviceRegistry.sol` | Регистрация устройств, история изменений, матрица переходов статусов |
| `RoleManager.sol` | Роли: OPERATOR, REGULATOR, AUDITOR (OpenZeppelin AccessControl) |
| `blockchain/client.go` | Обёртка над go-ethereum: подпись и отправка транзакций |
| `service/device_service.go` | Бизнес-логика: оркестрация между блокчейном и БД |
| `db/postgres.go` | Off-chain хранилище текущего состояния |
| `api/device_handler.go` | HTTP-хендлеры |

### Роли

| Роль | Что может |
|---|---|
| `OPERATOR` | Регистрировать устройства, менять статусы |
| `REGULATOR` | Читать историю, проверять целостность |
| `AUDITOR` | Только чтение |

Роли проверяются смарт-контрактом — транзакция от неавторизованного адреса ревертнётся.

### Жизненный цикл статусов

REGISTERED → ACTIVE → BLOCKED → ACTIVE
→ STOLEN
→ LOST    → ACTIVE

---

## Запуск

### Требования

- Docker + Docker Compose
- Порты 8080, 8545, 5432 должны быть свободны

### Одна команда

```bash
git clone <repo_url>
cd imei-blockchain
docker-compose up --build
```

Что происходит автоматически:
1. Поднимается Anvil (локальная Ethereum-нода)
2. Деплоятся смарт-контракты `RoleManager` + `DeviceRegistry`
3. Адрес контракта передаётся в backend через shared volume
4. Поднимается PostgreSQL, накатывается миграция
5. Стартует Go-backend на порту 8080

Проверить что всё готово:

```bash
curl http://localhost:8080/health
# {"status":"ok"}
```

### Остановка

```bash
docker-compose down -v   # -v сбрасывает volumes для чистого следующего запуска
```

---

## API

Base URL: `http://localhost:8080/api/v1`

### Регистрация устройства

```bash
curl -X POST http://localhost:8080/api/v1/devices \
  -H "Content-Type: application/json" \
  -d '{
    "imei": "490154203237518",
    "manufacturer": "Apple",
    "model": "iPhone 15",
    "owner_address": "0x70997970C51812dc3A010C7d01b50e0d17dc79C8"
  }'
```

Ответ:
```json
{
  "tx_hash": "0xabc123...",
  "block_number": 2,
  "status": "confirmed"
}
```

### Изменение статуса

```bash
curl -X PUT http://localhost:8080/api/v1/devices/490154203237518/status \
  -H "Content-Type: application/json" \
  -d '{
    "new_status": "ACTIVE",
    "reason": "первая активация"
  }'
```

Допустимые статусы: `REGISTERED` `ACTIVE` `BLOCKED` `STOLEN` `LOST`

### Текущее состояние устройства

```bash
curl http://localhost:8080/api/v1/devices/490154203237518
```

Данные читаются из PostgreSQL (быстрый путь).

### История изменений

```bash
curl http://localhost:8080/api/v1/devices/490154203237518/history
```

Данные читаются **напрямую из блокчейна** — полная цепочка снимков состояния.

### Проверка целостности

```bash
curl http://localhost:8080/api/v1/devices/490154203237518/verify
```

Сравнивает `dataHash` из Postgres с хэшем, записанным в блокчейне при регистрации. Обнаруживает несанкционированные изменения в БД.

```json
{
  "imei": "490154203237518",
  "integrity_ok": true
}
```

### Сводная таблица эндпоинтов

| Метод | Путь | Описание |
|---|---|---|
| `GET` | `/health` | Проверка работоспособности сервера |
| `POST` | `/api/v1/devices` | Регистрация устройства |
| `PUT` | `/api/v1/devices/:imei/status` | Изменение статуса |
| `GET` | `/api/v1/devices/:imei` | Текущее состояние (Postgres) |
| `GET` | `/api/v1/devices/:imei/history` | История изменений (блокчейн) |
| `GET` | `/api/v1/devices/:imei/verify` | Проверка целостности |


## Цифровая подпись транзакций

Каждая транзакция подписывается приватным ключом оператора через ECDSA (EIP-155) внутри `blockchain/client.go`:

```go
auth, err := bind.NewKeyedTransactorWithChainID(c.operatorKey, c.chainID)
```

Подпись верифицируется нодой Anvil перед включением транзакции в блок.
