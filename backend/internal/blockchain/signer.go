package blockchain

import (
	"crypto/ecdsa"
	"fmt"

	"github.com/ethereum/go-ethereum/crypto"
)

// SignMessage реализует цифровую подпись произвольного сообщения по схеме
// Ethereum personal_sign (EIP-191). Используется, когда нужно подписать
// не транзакцию, а, например, payload события перед отправкой в Kafka
// или off-chain хэш для верификации целостности данных.
//
// Подпись транзакций в блокчейн (registerDevice/updateStatus) происходит
// автоматически внутри bind.NewKeyedTransactorWithChainID — там подпись
// формируется по правилам EIP-155 (RLP-encoding + ECDSA над хэшем транзакции).
// Эта функция — дополнительный уровень подписи прикладных данных.
func SignMessage(privateKey *ecdsa.PrivateKey, message []byte) ([]byte, error) {
	hash := crypto.Keccak256Hash(
		[]byte(fmt.Sprintf("\x19Ethereum Signed Message:\n%d", len(message))),
		message,
	)

	signature, err := crypto.Sign(hash.Bytes(), privateKey)
	if err != nil {
		return nil, fmt.Errorf("ошибка подписи сообщения: %w", err)
	}
	return signature, nil
}

// VerifySignature проверяет, что подпись принадлежит указанному адресу.
// Используется при приёме событий от внешних систем — чтобы убедиться,
// что данные не подделаны.
func VerifySignature(message, signature []byte, expectedAddr string) (bool, error) {
	hash := crypto.Keccak256Hash(
		[]byte(fmt.Sprintf("\x19Ethereum Signed Message:\n%d", len(message))),
		message,
	)

	pubKey, err := crypto.SigToPub(hash.Bytes(), signature)
	if err != nil {
		return false, fmt.Errorf("ошибка восстановления публичного ключа: %w", err)
	}

	recoveredAddr := crypto.PubkeyToAddress(*pubKey)
	return recoveredAddr.Hex() == expectedAddr, nil
}

// ComputeDataHash вычисляет keccak256 от JSON-представления полных off-chain
// данных устройства. Этот хэш записывается в блокчейн (поле dataHash),
// что позволяет позже проверить, что данные в Postgres не были изменены
// без соответствующей транзакции в блокчейне.
func ComputeDataHash(data []byte) [32]byte {
	return crypto.Keccak256Hash(data)
}
