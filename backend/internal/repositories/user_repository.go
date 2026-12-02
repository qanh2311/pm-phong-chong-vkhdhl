package repositories

import (
	"context"

	"example.com/pm-phong-chong-vkhdhl/backend/internal/db"
	"example.com/pm-phong-chong-vkhdhl/backend/internal/models"
)

type UserRepository struct {
	queries *db.Queries
}

// Constructor
func NewUserRepository(
	q *db.Queries,
) *UserRepository {
	return &UserRepository{
		queries: q,
	}
}

// Get - tìm tài khoản

func (r *UserRepository) GetByUsername(
	ctx context.Context,
	username string,
) (models.LoginUser, error) {
	user, err := r.queries.GetUserByUsername(ctx, username)
	if err != nil {
		return models.LoginUser{}, err
	}

	return models.LoginUser{
		ID:                 user.ID,
		Username:           user.Username,
		PasswordHash:       user.PasswordHash,
		Fullname:           user.FullName,
		Status:             user.Status,
		FailedLoginCount:   user.FailedLoginCount,
		MustChangePassword: user.MustChangePassword,
	}, nil
}
