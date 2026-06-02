package hashsvc

import (
	"math/rand"
	"strings"
)

// Alphabet used for encoding (0-9, a-z, A-Z)
const alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

const maxN = 10 << 32

// RandomBase62 generates a unique base62 slug string.
func RandomBase62() string {
	num := rand.Intn(maxN)

	var sb strings.Builder
	for num > 0 {
		rem := num % 62
		sb.WriteByte(alphabet[rem])
		num = num / 62
	}

	// Reverse the string because the remainders were extracted backwards
	s := sb.String()
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}

	return string(runes)
}
