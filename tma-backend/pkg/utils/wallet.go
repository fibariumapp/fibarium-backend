package utils

import (
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/xssnick/tonutils-go/address"
)

func ConvertAddressToRaw(v string) (string, error) {
	v1, err := address.ParseAddr(v)
	if err != nil {
		return "", fmt.Errorf("failed to parse address: %w", err)
	}

	rawWallet := fmt.Sprintf("%d:%s", v1.Workchain(), hex.EncodeToString(v1.Data()))
	return strings.ToLower(rawWallet), nil
}
