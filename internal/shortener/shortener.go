package shortener

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
)

const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_"
const linkLength = 10

func Generate(originalURL string) string {
	hash := sha256.Sum256([]byte(originalURL))
	num := binary.BigEndian.Uint64(hash[:8])

	result := make([]byte, linkLength)
	for i := 0; i < linkLength; i++ {
		result[i] = alphabet[num%uint64(len(alphabet))]
		num = num / uint64(len(alphabet))
	}
	return string(result)
}

func GenerateWithSalt(originalURL string, salt int) string {
	salted := fmt.Sprintf("%s#%d", originalURL, salt)
	return Generate(salted)
}
