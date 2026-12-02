package repositories

import (
	"context"

	"example.com/pm-phong-chong-vkhdhl/backend/internal/db"
	"example.com/pm-phong-chong-vkhdhl/backend/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// 1. Khai báo Repository.
type DualUseGroupRepository struct {
	queries *db.Queries
	pool    *pgxpool.Pool
}

// 2. Khởi tạo Repository.
func NewDualUseGroupRepository(q *db.Queries, pool *pgxpool.Pool) *DualUseGroupRepository {
	return &DualUseGroupRepository{queries: q, pool: pool}
}

// 3. GET - Danh sách.
func (r *DualUseGroupRepository) List(
	ctx context.Context,
	search string,
	status string,
	pageSize int32,
	offset int32,
) ([]db.DualUseGroup, error) {
	return r.queries.ListDualUseGroups(ctx, db.ListDualUseGroupsParams{
		Search: search, Status: status, PageSize: pageSize, RowOffset: offset,
	})
}

func (r *DualUseGroupRepository) Count(ctx context.Context, search, status string) (int64, error) {
	return r.queries.CountDualUseGroups(ctx, db.CountDualUseGroupsParams{
		Search: search, Status: status,
	})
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
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return db.DualUseGroup{}, err
	}
	defer tx.Rollback(ctx)

	queries := r.queries.WithTx(tx)
	current, err := queries.GetDualUseGroupForUpdate(ctx, id)
	if err != nil {
		return db.DualUseGroup{}, err
	}
	if current.IsActive && !input.IsActive {
		activeGoods, err := queries.CountActiveDualUseGoods(ctx, id)
		if err != nil {
			return db.DualUseGroup{}, err
		}
		if activeGoods > 0 {
			return db.DualUseGroup{}, ErrDualUseGroupHasActiveGoods
		}
	}

	updated, err := queries.UpdateDualUseGroup(ctx, db.UpdateDualUseGroupParams{
		ID:          id,
		Code:        input.Code,
		Name:        input.Name,
		Description: dualUseDescription(input.Description),
		IsActive:    input.IsActive,
	})
	if err != nil {
		return db.DualUseGroup{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return db.DualUseGroup{}, err
	}
	return updated, nil
}

// 7. Chuyển mô tả sang kiểu PostgreSQL.
func dualUseDescription(s string) pgtype.Text {
	return pgtype.Text{
		String: s,
		Valid:  s != "",
	}
}

func (r *DualUseGroupRepository) Delete(
	ctx context.Context,
	id int64,
) (int64, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	queries := r.queries.WithTx(tx)
	if _, err := queries.GetDualUseGroupForUpdate(ctx, id); err != nil {
		return 0, err
	}
	goods, err := queries.CountActiveDualUseGoods(ctx, id)
	if err != nil {
		return 0, err
	}
	if goods > 0 {
		return 0, ErrDualUseGroupHasGoods
	}

	rows, err := queries.DeleteDualUseGroup(ctx, id)
	if err != nil {
		return 0, err
	}
	if rows == 0 {
		return 0, pgx.ErrNoRows
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return rows, nil
}
