package service

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// API keys are high-entropy random capabilities. This format is only for
// verification. The last four characters are a display hint, never a credential.
const storedKeyPrefixGeili = "~k1:"

func StoredAPIKeyGeili(key string) string {
	sum := sha256.Sum256([]byte(key))
	return storedKeyPrefixGeili + hex.EncodeToString(sum[:]) + ":" + keySuffixGeili(key)
}

func keySuffixGeili(key string) string {
	if len(key) < 12 {
		return "****"
	}
	return key[len(key)-4:]
}

func MaskAPIKeyGeili(key string) string {
	if key == "" {
		return ""
	}
	if len(key) <= 12 {
		return "***"
	}
	return "sk-********" + keySuffixGeili(key)
}

// The storage namespace must be rejected before both positive cache reads
// and the compatibility lookup for keys created by older binaries.
func ReservedAPIKeyGeili(key string) bool {
	return strings.HasPrefix(key, "~") || strings.HasPrefix(key, "__deleted__")
}
