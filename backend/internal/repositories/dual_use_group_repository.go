package repositories

import (
	"context"

	"example.com/pm-phong-chong-vkhdhl/backend/internal/db"
	"example.com/pm-phong-chong-vkhdhl/backend/internal/models"

	"github.com/jackc/pgx/v5/pgtype"
)

// 1. Khai báo Repository.
type DualUseGroupRepository struct {
	queries *db.Queries
}

// 2. Khởi tạo Repository.
func NewDualUseGroupRepository(q *db.Queries) *DualUseGroupRepository {
	return &DualUseGroupRepository{queries: q}
}

// 3. GET - Danh sách.
func (r *DualUseGroupRepository) List(
	ctx context.Context,
) ([]db.DualUseGroup, error) {
	return r.queries.ListDualUseGroups(ctx)
}

// 4. GET - Chi tiết.
func (r *DualUseGroupRepository) GetByID(
	ctx context.Context,
	id int64,
) (db.DualUseGroup, error) {
	return r.queries.GetDualUseGroup(ctx, id)
}

// 5. POST - Thêm mới.
func (r *DualUseGroupRepository) Create(
	ctx context.Context,
	input models.DualUseGroupRequest,
) (db.DualUseGroup, error) {
	return r.queries.CreateDualUseGroup(ctx, db.CreateDualUseGroupParams{
		Code:        input.Code,
		Name:        input.Name,
		Description: dualUseDescription(input.Description),
		IsActive:    input.IsActive,
	})
}

// 6. PUT - Cập nhật.
func (r *DualUseGroupRepository) Update(
	ctx context.Context,
	id int64,
	input models.DualUseGroupRequest,
) (db.DualUseGroup, error) {
	return r.queries.UpdateDualUseGroup(ctx, db.UpdateDualUseGroupParams{
		ID:          id,
		Code:        input.Code,
		Name:        input.Name,
		Description: dualUseDescription(input.Description),
		IsActive:    input.IsActive,
	})
}

// 7. Chuyển mô tả sang kiểu PostgreSQL.
func dualUseDescription(s string) pgtype.Text {
	return pgtype.Text{
		String: s,
		Valid:  s != "",
	}
}