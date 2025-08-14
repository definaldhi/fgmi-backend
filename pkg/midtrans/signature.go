package midtrans

import (
	"crypto/sha512"
	"encoding/hex"
	"os"
)

func VerifySignature(orderID, statusCode, grossAmount, signatureKey string) bool {
	serverKey := os.Getenv("MIDTRANS_SERVER_KEY")
	payload := orderID + statusCode + grossAmount + serverKey

	hash := sha512.Sum512([]byte(payload))
	expected := hex.EncodeToString(hash[:])

	return expected == signatureKey
}
