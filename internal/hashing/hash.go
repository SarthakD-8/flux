package hashing

import (
	"encoding/hex"

	"github.com/zeebo/blake3"
)

// Hash calculates the BLAKE3 digest of content.
func Hash(content []byte) string {
	sum := blake3.Sum256(content)
	return hex.EncodeToString(sum[:])
}

// Verify checks whether content matches its expected hash.
func Verify(content []byte, expected string) bool {
	return Hash(content) == expected
}
