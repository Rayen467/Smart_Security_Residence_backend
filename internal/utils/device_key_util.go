package utils

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"strings"
)

func GenerateDeviceKey() (string, error) {
	randomBytes := make([]byte, 32)

	if _, err := rand.Read(randomBytes); err != nil {
		return "", err
	}

	return "ssr_cam_" + base64.RawURLEncoding.EncodeToString(randomBytes), nil
}

func HashDeviceKey(deviceKey string) string {
	normalizedKey := strings.TrimSpace(deviceKey)
	hash := sha256.Sum256([]byte(normalizedKey))

	return hex.EncodeToString(hash[:])
}
