package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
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
	jwtKey		[]byte
}

// Constructor
func NewAuthHandler(
	userRepo 		*repositories.UserRepository,
	sessionRepo *repositories.UserSessionRepository,
	jwtKey	[]byte,
) *AuthHandler {
	return &AuthHandler{
		repo: 	  	 userRepo,
		sessionRepo: sessionRepo,
		jwtKey:		append([]byte(nil), jwtKey...),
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

// Login xử lý đăng nhập và trả access token cho frontend.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var input models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Dữ liệu đăng nhập không hợp lệ"})
		return
	}

	user, err := h.authenticate(r.Context(), input)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, ErrInvalidLogin) {
			status = http.StatusUnauthorized
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	expiresAt := time.Now().Add(7 * 24 * time.Hour)
	refreshToken, session, err := h.createSession(r.Context(), user.ID, expiresAt)
	if err != nil {
		http.Error(w, `{"error":"Không thể tạo phiên đăng nhập"}`, http.StatusInternalServerError)
		return
	}

	accessToken, err := generateAccessToken(user.ID, session.ID, h.jwtKey)
	if err != nil {
		http.Error(w, `{"error":"Không thể tạo token đăng nhập"}`, http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    refreshToken,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Expires:  expiresAt,
	})

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(models.LoginResponse{
		AccessToken: accessToken,
		TokenType:   "Bearer",
		ExpiresIn:   900,
		User: models.LoginProfile{
			ID:                 user.ID,
			Username:           user.Username,
			FullName:           user.Fullname,
			MustChangePassword: user.MustChangePassword,
		},
	})
}