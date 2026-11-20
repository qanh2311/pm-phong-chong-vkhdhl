package repositories

import (
	"context"
	"errors"

	"example.com/pm-phong-chong-vkhdhl/backend/internal/db"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository quản lý truy vấn hàng hóa lưỡng dụng.
type DualUseGoodRepository struct {
	queries *db.Queries
	pool    *pgxpool.Pool
}

// Constructor.
func NewDualUseGoodRepository(
	q *db.Queries,
	pool *pgxpool.Pool,
) *DualUseGoodRepository {
	return &DualUseGoodRepository{
		queries: q,
		pool:    pool,
	}
}

// GET - Lấy danh sách hàng hóa.
func (r *DualUseGoodRepository) List(
	ctx context.Context,
) ([]db.ListDualUseGoodsRow, error) {
	return r.queries.ListDualUseGoods(ctx)
}

// POST - Thêm hàng hóa.
func (r *DualUseGoodRepository) Create(
	ctx context.Context,
	input db.CreateDualUseGoodParams,
) (db.DualUseGood, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return db.DualUseGood{}, err
	}
	defer tx.Rollback(ctx)

	queries := r.queries.WithTx(tx)
	group, err := queries.GetDualUseGroupForUpdate(ctx, input.GroupID)
	if errors.Is(err, pgx.ErrNoRows) {
		return db.DualUseGood{}, ErrDualUseGroupNotFound
	}
	if err != nil {
		return db.DualUseGood{}, err
	}
	if !group.IsActive {
		return db.DualUseGood{}, ErrDualUseGroupInactive
	}

	good, err := queries.CreateDualUseGood(ctx, input)
	if err != nil {
		return db.DualUseGood{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return db.DualUseGood{}, err
	}
	return good, nil
}

// PUT - Cập nhật hàng hóa.
func (r *DualUseGoodRepository) Update(
	ctx context.Context,
	input db.UpdateDualUseGoodParams,
) (db.DualUseGood, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return db.DualUseGood{}, err
	}
	defer tx.Rollback(ctx)

	queries := r.queries.WithTx(tx)
	current, err := queries.GetDualUseGoodForUpdate(ctx, input.ID)
	if err != nil {
		return db.DualUseGood{}, err
	}

	if current.GroupID != input.GroupID || (!current.IsActive && input.IsActive) {
		group, err := queries.GetDualUseGroupForUpdate(ctx, input.GroupID)
		if errors.Is(err, pgx.ErrNoRows) {
			return db.DualUseGood{}, ErrDualUseGroupNotFound
		}
		if err != nil {
			return db.DualUseGood{}, err
		}
		if !group.IsActive {
			return db.DualUseGood{}, ErrDualUseGroupInactive
		}
	}

	good, err := queries.UpdateDualUseGood(ctx, input)
	if err != nil {
		return db.DualUseGood{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return db.DualUseGood{}, err
	}
	return good, nil
}

// DELETE - Xóa hàng hóa.
func (r *DualUseGoodRepository) Delete(
	ctx context.Context,
	id int64,
) (int64, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	queries := r.queries.WithTx(tx)
	if _, err := queries.GetDualUseGoodForUpdate(ctx, id); err != nil {
		return 0, err
	}

	links, err := queries.CountDualUseGoodWMDTypes(ctx, id)
	if err != nil {
		return 0, err
	}
	if links > 0 {
		return 0, ErrDualUseGoodHasWMDTypes
	}

	rows, err := queries.DeleteDualUseGood(ctx, id)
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
