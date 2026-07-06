#!/bin/sh
set -e

RPC_URL="http://anvil:8545"
PRIVATE_KEY="0xac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80"

echo "Жду готовности Anvil..."
until cast block-number --rpc-url "$RPC_URL" > /dev/null 2>&1; do
  echo "Anvil ещё не готов, жду..."
  sleep 2
done
echo "Anvil готов."

echo "Деплою DeviceRegistry..."
DEPLOY_OUTPUT=$(forge create contracts/DeviceRegistry.sol:DeviceRegistry \
  --rpc-url "$RPC_URL" \
  --private-key "$PRIVATE_KEY" \
  --via-ir \
  --broadcast 2>&1)

echo "$DEPLOY_OUTPUT"

CONTRACT_ADDRESS=$(echo "$DEPLOY_OUTPUT" | grep "Deployed to:" | awk '{print $3}')

if [ -z "$CONTRACT_ADDRESS" ]; then
  echo "ОШИБКА: не удалось извлечь адрес контракта"
  exit 1
fi

echo "Контракт задеплоен: $CONTRACT_ADDRESS"

mkdir -p /shared
chmod 777 /shared

cat > /shared/.env << ENVEOF
CONTRACT_ADDRESS=$CONTRACT_ADDRESS
OPERATOR_PRIVATE_KEY=$PRIVATE_KEY
ENVEOF

echo "Готово. Конфиг записан в /shared/.env"