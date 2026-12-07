package services

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"

	"app/models"
)

type GeneratedToken struct {
	Raw    string
	Prefix string
	Hash   string
}

func GenerateIntegrationToken() (GeneratedToken, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return GeneratedToken{}, fmt.Errorf("generate random token: %w", err)
	}
	raw := "ntk_" + hex.EncodeToString(buf)
	return GeneratedToken{
		Raw:    raw,
		Prefix: raw[:12],
		Hash:   models.HashToken(raw),
	}, nil
}
