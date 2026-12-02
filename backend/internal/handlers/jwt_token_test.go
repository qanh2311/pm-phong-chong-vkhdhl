package handlers

import (
	"strings"
	"testing"
	"time"

	"example.com/pm-phong-chong-vkhdhl/backend/internal/models"
	"github.com/golang-jwt/jwt/v5"
)

func TestAccessToken(t *testing.T) {
	// Khóa mẫu chỉ dùng trong test
	key := []byte("test-key-32-bytes-long-for-jwt-12345")

	// 1. Tạp JWT
	token, err := generateAccessToken(1, 10, key)
	if err != nil {
		t.Fatal("Không thể tạo JWT:", err)
	}

	// 2. JWT hợp lệ
	claims, err := verifyAccessToken(token, key)
	if err != nil {
		t.Fatal("JWT hợp lệ bị từ chối:", err)
	}

	if claims.Subject != "1" || claims.SessionID != 10 {
		t.Error("Thông tin JWT không chính xác")
	}

	// 3. khóa ký sai
	wrongKey := []byte("another-test-key-32-bytes-long-123")

	if _, err := verifyAccessToken(token, wrongKey); err == nil {
		t.Error("Chấp nhận JWT với khóa ký sai")
	}

	// 4. JWT bị chỉnh sửa
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		t.Fatal("JWT không đúng cấu trúc")
	}

	parts[2] = "invalid"
	temperedToken := strings.Join(parts, ".")

	if _, err := verifyAccessToken(temperedToken, key); err == nil {
		t.Error("Chấp nhận JWT bị chỉnh sửa")
	}

	// 5. JWT hết hạn
	now := time.Now().UTC()

	expiredClaims := models.AccessTokenClaims{
		SessionID: 10,
		TokenUse:  "access",
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "1",
			Issuer:    "pm-phong-chong-vkhdhl",
			Audience:  jwt.ClaimStrings{"pm-phong-chong-vkhdhl-api"},
			IssuedAt:  jwt.NewNumericDate(now.Add(-2 * time.Hour)),
			NotBefore: jwt.NewNumericDate(now.Add(-2 * time.Hour)),
			ExpiresAt: jwt.NewNumericDate(now.Add(-time.Minute)),
		},
	}

	expiredToken, err := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		expiredClaims,
	).SignedString(key)

	if err != nil {
		t.Fatal("Không thể tạo JWT hết hạn:", err)
	}

	if _, err := verifyAccessToken(expiredToken, key); err == nil {
		t.Error("Chấp nhận JWT đã hết hạn")
	}
}
