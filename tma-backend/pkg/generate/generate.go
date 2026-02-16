package generate

import (
	"crypto/rand"
	"encoding/hex"
)

const ReferralCodeLength = 6

func Code(length int) string {
	b := make([]byte, length)
	_, err := rand.Read(b)
	if err != nil {
		return ""
	}
	return hex.EncodeToString(b)
}
