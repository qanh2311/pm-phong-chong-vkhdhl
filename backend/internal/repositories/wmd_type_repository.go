package repositories

import (
	"context"
	"errors"

	"example.com/pm-phong-chong-vkhdhl/backend/internal/db"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// 1. Repository quản lý truy vấn loại VKHDHL.
type WMDTypeRepository struct {
	queries *db.Queries
	pool    *pgxpool.Pool
}

// 2. Constructor khởi tạo Repository.
func NewWMDTypeRepository(
	queries *db.Queries,
	pool *pgxpool.Pool,
) *WMDTypeRepository {
	return &WMDTypeRepository{
		queries: queries,
		pool:    pool,
	}
}

// 3. Lấy danh sách loại VKHDHL từ database.
func (repo *WMDTypeRepository) List(
	ctx context.Context,
) ([]db.ListWMDTypesRow, error) {
	return repo.queries.ListWMDTypes(ctx)
}

// ==========================================
// 4. POST - THÊM LOẠI VKHDHL
// ==========================================

func (repo *WMDTypeRepository) Create(
	ctx context.Context,
	input db.CreateWMDTypeParams,
) (db.WmdType, error) {
	tx, err := repo.pool.Begin(ctx)
	if err != nil {
		return db.WmdType{}, err
	}
	defer tx.Rollback(ctx)

	queries := repo.queries.WithTx(tx)
	group, err := queries.GetWMDGroupForUpdate(ctx, input.GroupID)
	if errors.Is(err, pgx.ErrNoRows) {
		return db.WmdType{}, ErrWMDGroupNotFound
	}
	if err != nil {
		return db.WmdType{}, err
	}
	if !group.IsActive {
		return db.WmdType{}, ErrWMDGroupInactive
	}

	created, err := queries.CreateWMDType(ctx, input)
	if err != nil {
		return db.WmdType{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return db.WmdType{}, err
	}
	return created, nil
}

// ==========================================
// 5. PUT - CẬP NHẬT LOẠI VKHDHL
// ==========================================

func (repo *WMDTypeRepository) Update(
	ctx context.Context,
	input db.UpdateWMDTypeParams,
) (db.WmdType, error) {
	tx, err := repo.pool.Begin(ctx)
	if err != nil {
		return db.WmdType{}, err
	}
	defer tx.Rollback(ctx)

	queries := repo.queries.WithTx(tx)
	current, err := queries.GetWMDTypeForUpdate(ctx, input.ID)
	if err != nil {
		return db.WmdType{}, err
	}
	if current.GroupID != input.GroupID || (!current.IsActive && input.IsActive) {
		group, err := queries.GetWMDGroupForUpdate(ctx, input.GroupID)
		if errors.Is(err, pgx.ErrNoRows) {
			return db.WmdType{}, ErrWMDGroupNotFound
		}
		if err != nil {
			return db.WmdType{}, err
		}
		if !group.IsActive {
			return db.WmdType{}, ErrWMDGroupInactive
		}
	}

	updated, err := queries.UpdateWMDType(ctx, input)
	if err != nil {
		return db.WmdType{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return db.WmdType{}, err
	}
	return updated, nil
}

func (repo *WMDTypeRepository) Delete(
	ctx context.Context,
	id int64,
) (int64, error) {
	tx, err := repo.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	queries := repo.queries.WithTx(tx)
	if _, err := queries.GetWMDTypeForUpdate(ctx, id); err != nil {
		return 0, err
	}

	references, err := queries.CountWMDTypeReferences(ctx, id)
	if err != nil {
		return 0, err
	}
	if references > 0 {
		return 0, ErrWMDTypeHasReferences
	}

	rows, err := queries.DeleteWMDType(ctx, id)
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
