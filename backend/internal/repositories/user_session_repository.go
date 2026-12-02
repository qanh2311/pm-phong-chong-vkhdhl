package repositories

import (
	"context"
	"errors"
	"example.com/pm-phong-chong-vkhdhl/backend/internal/db"
	"example.com/pm-phong-chong-vkhdhl/backend/internal/models"
	"github.com/jackc/pgx/v5/pgtype"
	"time"
)

// reposirory
type UserSessionRepository struct {
	queries *db.Queries
}

// Constructor
func NewUserSessionRepository(
	q *db.Queries,
) *UserSessionRepository {
	return &UserSessionRepository{
		queries: q,
	}
}

// Create - Tạo phiên đăng nhập
func (r *UserSessionRepository) Create(
	ctx context.Context,
	userID int64,
	tokenHash string,
	expiresAt time.Time,
) (models.UserSession, error) {
	// 1. Chuẩn bị dữ liệu cho sqlc
	input := db.CreateUserSessionParams{
		UserID:           userID,
		RefreshTokenHash: tokenHash,
		ExpiresAt: pgtype.Timestamptz{
			Time:  expiresAt.UTC(),
			Valid: true,
		},
	}

	// 2. Lưu phiên vào PostgreSQL
	session, err := r.queries.CreateUserSession(
		ctx,
		input,
	)
	if err != nil {
		return models.UserSession{}, err
	}

	// 3. Trả kết quả
	return models.UserSession{
		ID:        session.ID,
		UserID:    session.UserID,
		CreatedAt: session.CreatedAt.Time,
		ExpiresAt: session.ExpiresAt.Time,
	}, nil
}

type RotatedSession struct {
	ID        int64
	UserID    int64
	ExpiresAt time.Time
}

// RotateRefreshToken thay hash refresh token cũ bằng hash mới.
func (r *UserSessionRepository) RotateRefreshToken(
	ctx context.Context,
	oldTokenHash string,
	newTokenHash string,
) (RotatedSession, error) {

	// 1. Kiểm tra đầu vào.
	if oldTokenHash == "" ||
		newTokenHash == "" ||
		oldTokenHash == newTokenHash {
		return RotatedSession{},
			errors.New("hash refresh token không hợp lệ")
	}

	// 2. Gọi truy vấn SQL đã được sqlc sinh ra.
	row, err := r.queries.RotateUserSessionRefreshToken(
		ctx,
		db.RotateUserSessionRefreshTokenParams{
			NewTokenHash: newTokenHash,
			OldTokenHash: oldTokenHash,
		},
	)

	if err != nil {
		return RotatedSession{}, err
	}

	// 3. Trả thông tin phiên đăng nhập.
	return RotatedSession{
		ID:        row.ID,
		UserID:    row.UserID,
		ExpiresAt: row.ExpiresAt.Time,
	}, nil
}

// RevokeSession thu hồi phiên đăng nhập.
func (r *UserSessionRepository) RevokeSession(
	ctx context.Context,
	tokenHash string,
) (bool, error) {

	// 1. Kiểm tra đầu vào.
	if tokenHash == "" {
		return false, errors.New("hash refresh token không hợp lệ")
	}

	// 2. Thu hồi phiên trong PostgreSQL.
	rowsAffected, err := r.queries.RevokeUserSessionByRefreshHash(
		ctx,
		tokenHash,
	)

	if err != nil {
		return false, err
	}

	// 3. Trả true nếu có phiên được thu hồi.
	return rowsAffected > 0, nil
}

// GetActive - Kiểm tra phiên bản đăng nhập còn hiệu lực
func (r *UserSessionRepository) GetActive(
	ctx context.Context,
	sessionID int64,
	userID int64,
) (models.ActiveUserSession, error) {
	// 1. truy vấn phiên đăng nhập
	session, err := r.queries.GetActiveUserSession(
		ctx,
		db.GetActiveUserSessionParams{
			SessionID: sessionID,
			UserID:    userID,
		},
	)

	if err != nil {
		return models.ActiveUserSession{}, err
	}

	// 2. Chuyển dữ liệu sang Model
	return models.ActiveUserSession{
		SessionID:          session.SessionID,
		UserID:             session.UserID,
		MustChangePassword: session.MustChangePassword,
	}, nil
}
