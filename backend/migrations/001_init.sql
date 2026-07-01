-- Таблица устройств: off-chain снимок ТЕКУЩЕГО состояния (быстрый поиск).
-- Полная история изменений хранится в блокчейне (см. DeviceRegistry.sol _history)
-- и читается напрямую через GetHistory(), без обращения к этой таблице.

CREATE TABLE IF NOT EXISTS devices (
    imei            VARCHAR(15) PRIMARY KEY,
    manufacturer    VARCHAR(100) NOT NULL,
    model           VARCHAR(100) NOT NULL,
    status          SMALLINT NOT NULL DEFAULT 0,  -- зеркало DeviceStatus enum
    owner_address   VARCHAR(42) NOT NULL,          -- Ethereum address (0x...)
    registered_by   VARCHAR(42) NOT NULL,          -- адрес оператора
    registered_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    data_hash       VARCHAR(66) NOT NULL,          -- keccak256 hex (0x + 64 символа)
    tx_hash         VARCHAR(66) NOT NULL,          -- хэш последней транзакции
    block_number    BIGINT NOT NULL DEFAULT 0,

    CONSTRAINT imei_format CHECK (imei ~ '^[0-9]{15}$')
);

CREATE INDEX IF NOT EXISTS idx_devices_owner ON devices(owner_address);
CREATE INDEX IF NOT EXISTS idx_devices_status ON devices(status);

-- Журнал событий блокчейна — задел под Event Listener (не подключен в MVP).
CREATE TABLE IF NOT EXISTS blockchain_events (
    id              BIGSERIAL PRIMARY KEY,
    imei            VARCHAR(15) NOT NULL,
    event_type      VARCHAR(50) NOT NULL,
    tx_hash         VARCHAR(66) NOT NULL,
    block_number    BIGINT NOT NULL,
    payload         JSONB NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_events_imei ON blockchain_events(imei);
CREATE INDEX IF NOT EXISTS idx_events_tx_hash ON blockchain_events(tx_hash);