package handlers

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
)

func generateRefreshToken() (string, string, error) {
	// 1. Tạo 32 byte ngẫu nhiên
	randomBytes := make([]byte, 32)

	_, err := rand.Read(randomBytes)
	if err != nil {
		return "", "", fmt.Errorf(
			"Không thể tạo refresh token: %w",
			err,
		)
	}

	// 2. Chuyển thành chuỗi token
	token := base64.RawURLEncoding.EncodeToString(
		randomBytes,
	)

	// 3. Hash token trước khi lưu database
	hash := sha256.Sum256([]byte(token))

	tokenHash := hex.EncodeToString(hash[:])

	return token, tokenHash, nil
}
