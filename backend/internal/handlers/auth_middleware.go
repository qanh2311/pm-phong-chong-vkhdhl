package handlers

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"example.com/pm-phong-chong-vkhdhl/backend/internal/models"
	"github.com/jackc/pgx/v5"
)

// Key riêng để lưu thông tin phiên vào request context
type authSessionContextKey struct{}

// RequireAuth kiểm tra JWT và phiên đăng nhập
func (h *AuthHandler) RequireAuth(
	next http.Handler,
) http.Handler {

	return http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
		) {
			// 1. Đọc Authorization header.
			parts := strings.Fields(
				r.Header.Get("Authorization"),
			)

			if len(parts) != 2 ||
			!strings.EqualFold(parts[0], "Bearer") {

				http.Error(
					w,
					"Yêu cầu đăng nhập",
					http.StatusUnauthorized,
				)
				return 
			}

			// 2. Xác minh JWT
			claims, err := verifyAccessToken(
				parts[1],
				h.jwtKey,
			)

			if err != nil {
				http.Error(
					w,
					"Token không hợp lệ hoặc đã hết hạn",
					http.StatusUnauthorized,
				)
				return 
			}

			// 3. Lấy UserID từ JWT
			userID, err := strconv.ParseInt(
				claims.Subject,
				10,
				64,
			)

			if err != nil || userID <= 0 {
				http.Error(
					w,
					"Token không hợp lệ",
					http.StatusUnauthorized,
				)
				return 
			}
			// 4. Kiểm tra phiên bản trong PostgreSQL
			session, err := h.sessionRepo.GetActive(
				r.Context(),
				claims.SessionID,
				userID,
			)

			if errors.Is(err, pgx.ErrNoRows) {
				http.Error(
					w,
					"Phiên đăng nhập không còn hiệu lực",
					http.StatusUnauthorized,
				)
				return 
			}

			if err != nil {
				log.Printf("ValidateSession: %v", err)

				http.Error(
					w,
					"Có lỗi hệ thống, vui lòng thử lại",
					http.StatusInternalServerError,
				)
				return 
			}

			// 5. Lưu thông tin phiên vào Context
			ctx := context.WithValue(
				r.Context(),
				authSessionContextKey{},
				session,
			)

			// 6. Cho phép request tiếp tục
			next.ServeHTTP(
				w,
				r.WithContext(ctx),
			)
	})
}

// Lấy thông tin phiên đã xác thực từ Context
func AuthSessionFromContext(
	ctx context.Context,
) ( models.ActiveUserSession, bool) {

	session, ok := ctx.Value(
		authSessionContextKey{},
	).(models.ActiveUserSession)

	return session, ok
}