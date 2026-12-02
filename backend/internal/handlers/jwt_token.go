package handlers

import (
	"errors"
	"strconv"
	"time"

	"example.com/pm-phong-chong-vkhdhl/backend/internal/models"
	"github.com/golang-jwt/jwt/v5"
)

func generateAccessToken(
	userID int64,
	sessionID int64,
	signingKey []byte,
) (string, error) {
	if userID <= 0 || sessionID <= 0 {
		return "", errors.New("thông tin tài khoản hoặc phiên không hợp lệ")
	}

	if len(signingKey) < 32 {
		return "", errors.New("khóa ký jwt phải có ít nhất 32 byte")
	}

	now := time.Now().UTC()

	claims := models.AccessTokenClaims{
		SessionID: sessionID,
		TokenUse:  "access",

		RegisteredClaims: jwt.RegisteredClaims{
			Subject: strconv.FormatInt(userID, 10),
			Issuer:  "pm-phong-chong-vkhdhl",
			Audience: jwt.ClaimStrings{
				"pm-phong-chong-vkhdhl-api",
			},

			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(
				now.Add(15 * time.Minute),
			),
		},
	}

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	)
	return token.SignedString(signingKey)
}

// Xác Minh JWT ACCESS TOKEN

func verifyAccessToken(
	tokenString string,
	signingKey []byte,
) (*models.AccessTokenClaims, error) {
	// 1. Kiểm tra khóa ký
	if len(signingKey) < 32 {
		return nil, errors.New("khóa ký JWT không hợp lệ")
	}

	// 2. Chuẩn bị claims
	claims := &models.AccessTokenClaims{}

	// 3. Xác minh JWT
	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (any, error) {
			return signingKey, nil
		},
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithIssuer("pm-phong-chong-vkhdhl"),
		jwt.WithAudience("pm-phong-chong-vkhdhl-api"),
		jwt.WithExpirationRequired(),
		jwt.WithNotBeforeRequired(),
		jwt.WithIssuedAt(),
	)

	if err != nil || token == nil || !token.Valid {
		return nil, errors.New("JWT không hợp lệ hoặc đã hết hạn")
	}

	// 4. Kiểm tra loại token và session
	if claims.TokenUse != "access" || claims.SessionID <= 0 {
		return nil, errors.New("JWT không hợp lệ")
	}

	// 5. Kiểm tra UserID
	userID, err := strconv.ParseInt(claims.Subject, 10, 64)

	if err != nil || userID <= 0 {
		return nil, errors.New("JWT không hợp lệ")
	}

	return claims, nil
}
