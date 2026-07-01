version: "3.9"

services:

  anvil:
    image: ghcr.io/foundry-rs/foundry:latest
    container_name: imei_anvil
    entrypoint: ["anvil", "--host", "0.0.0.0"]
    ports:
      - "8545:8545"
    networks:
      - imei_net

  deploy-contracts:
    build:
      context: .
      dockerfile: deploy/Dockerfile
    container_name: imei_deploy
    depends_on:
      - anvil
    volumes:
      - shared_config:/shared
    networks:
      - imei_net
    # one-shot: контейнер завершается после успешного деплоя

  postgres:
    image: postgres:16-alpine
    container_name: imei_postgres
    environment:
      POSTGRES_USER: imei_user
      POSTGRES_PASSWORD: imei_password
      POSTGRES_DB: imei_blockchain
    ports:
      - "5432:5432"
    volumes:
      - pgdata:/var/lib/postgresql/data
      - ./backend/migrations:/docker-entrypoint-initdb.d
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U imei_user"]
      interval: 5s
      timeout: 5s
      retries: 5
    networks:
      - imei_net

  backend:
    build:
      context: ./backend
    container_name: imei_backend
    depends_on:
      postgres:
        condition: service_healthy
      deploy-contracts:
        condition: service_completed_successfully
    volumes:
      - shared_config:/shared:ro
    # entrypoint подгружает .env из общего volume перед запуском сервера
    entrypoint: ["sh", "-c", "export $(grep -v '^#' /shared/.env | xargs) && ./server"]
    environment:
      SERVER_PORT: "8080"
      DB_HOST: postgres
      DB_PORT: "5432"
      DB_USER: imei_user
      DB_PASSWORD: imei_password
      DB_NAME: imei_blockchain
      RPC_URL: http://anvil:8545
    ports:
      - "8080:8080"
    networks:
      - imei_net

volumes:
  pgdata:
  shared_config:

networks:
  imei_net:
    driver: bridge