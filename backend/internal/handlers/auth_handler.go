package handlers

import (
	"context"
	"errors"
	"strings"
	"time"

	"example.com/pm-phong-chong-vkhdhl/backend/internal/models"
	"example.com/pm-phong-chong-vkhdhl/backend/internal/repositories"
	"github.com/jackc/pgx/v5"
)

// Errors
var ErrInvalidLogin = errors.New(
	"tên đăng nhập hoặc mật khẩu không đúng",
)

// Handler
type AuthHandler struct {
	repo 		*repositories.UserRepository
	sessionRepo *repositories.UserSessionRepository
}

// Constructor
func NewAuthHandler(
	userRepo 		*repositories.UserRepository,
	sessionRepo *repositories.UserSessionRepository,
) *AuthHandler {
	return &AuthHandler{
		repo: 	  	 userRepo,
		sessionRepo: sessionRepo,
	}
}

// Xác minh thông tin đăng nhập
func(h *AuthHandler) authenticate(
	ctx context.Context,
	input models.LoginRequest,
) (models.LoginUser, error) {
	// 1. Chuẩn hóa tên đăng nhập
	username := strings.TrimSpace(input.Username)

	if username == "" || input.Password == "" {
		return  models.LoginUser{}, ErrInvalidLogin
	}

	// 2. tìm tài khoản
	user, err := h.repo.GetByUsername(ctx, username)

	if errors.Is(err, pgx.ErrNoRows) {
		return models.LoginUser{}, ErrInvalidLogin
	}

	if err != nil {
		return models.LoginUser{}, err
	}

	// 3. Kiểm tra mật khẩu
	if !CheckPassword(input.Password, user.PasswordHash) {
		return models.LoginUser{}, ErrInvalidLogin
	}

	// 4. Kiểm tra trạng thái tài khoản
	if user.Status != "active" {
		return models.LoginUser{}, ErrInvalidLogin
	}

	// 5. Xác minh thành công
	return user, nil
}


// Tạo phiên đăng nhập
func (h *AuthHandler) createSession(
	ctx context.Context,
	userID int64,
	expiresAt time.Time,
) (string, models.UserSession, error) {

	// 1. Kiểm tra thông tin phiên
	if userID <= 0 || !expiresAt.After(time.Now()) {
		return "", models.UserSession{},
			errors.New("thông tin phiên đăng nhập không hợp lệ")
	}

	// 2. Tạo refresh token
	token, tokenHash, err := generateRefreshToken()
	if err != nil {
		return "", models.UserSession{}, err
	}

	// 3. Lưu hash token vào database
	session, err := h.sessionRepo.Create(
		ctx,
		userID,
		tokenHash,
		expiresAt,
	)

	if err != nil {
		return "", models.UserSession{}, err
	}

	// 4. Trả token và thông tin phiên
	return token, session, nil
}