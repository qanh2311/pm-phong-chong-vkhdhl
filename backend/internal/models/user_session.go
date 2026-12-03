package models

import "time"

// ========================================
// MODEL - PHIÊN ĐĂNG NHẬP
// ========================================

type UserSession struct {
	ID        int64
	UserID    int64
	CreatedAt time.Time
	ExpiresAt time.Time
}

type ActiveUserSession struct {
	SessionID			int64
	UserID				int64
	MustChangePassword	bool
}
