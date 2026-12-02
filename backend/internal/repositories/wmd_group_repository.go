package repositories

import (
	"context"

	"example.com/pm-phong-chong-vkhdhl/backend/internal/db"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ==========================================
// 1. REPOSITORY - LÀM VIỆC VỚI DATABASE
// ==========================================

type WMDGroupRepository struct {
	queries *db.Queries
	pool    *pgxpool.Pool
}

// ==========================================
// 2. CONSTRUCTOR - KHỞI TẠO REPOSITORY
// ==========================================

func NewWMDGroupRepository(
	queries *db.Queries,
	pool *pgxpool.Pool,
) *WMDGroupRepository {
	return &WMDGroupRepository{
		queries: queries,
		pool:    pool,
	}
}

// ==========================================
// 3. GET - LẤY DANH SÁCH NHÓM VKHDHL
// ==========================================

func (repo *WMDGroupRepository) List(
	ctx context.Context,
	search string,
	pageSize int32,
	offset int32,
) ([]db.WmdGroup, error) {
	return repo.queries.ListWMDGroups(ctx, db.ListWMDGroupsParams{
		Search:   search,
		PageSize: pageSize, RowOffset: offset,
	})
}

func (repo *WMDGroupRepository) Count(ctx context.Context, search string) (int64, error) {
	return repo.queries.CountWMDGroups(ctx, search)
}

// ==========================================
// 4. POST - THÊM NHÓM PHÂN LOẠI VKHDHL
// ==========================================

func (repo *WMDGroupRepository) Create(
	ctx context.Context,
	input db.CreateWMDGroupParams,
) (db.WmdGroup, error) {

	// Gọi hàm INSERT do sqlc sinh tự động.
	group, err := repo.queries.CreateWMDGroup(ctx, input)

	// Nếu PostgreSQL trả lỗi.
	if err != nil {
		return db.WmdGroup{}, err
	}

	// Trả nhóm vừa tạo.
	return group, nil
}

// ==========================================
// 5. PUT - CẬP NHẬT NHÓM PHÂN LOẠI VKHDHL
// ==========================================

func (repo *WMDGroupRepository) Update(
	ctx context.Context,
	input db.UpdateWMDGroupParams,
) (db.WmdGroup, error) {
	tx, err := repo.pool.Begin(ctx)
	if err != nil {
		return db.WmdGroup{}, err
	}
	defer tx.Rollback(ctx)

	queries := repo.queries.WithTx(tx)
	current, err := queries.GetWMDGroupForUpdate(ctx, input.ID)
	if err != nil {
		return db.WmdGroup{}, err
	}
	if current.IsActive && !input.IsActive {
		activeTypes, err := queries.CountActiveWMDTypes(ctx, input.ID)
		if err != nil {
			return db.WmdGroup{}, err
		}
		if activeTypes > 0 {
			return db.WmdGroup{}, ErrWMDGroupHasActiveTypes
		}
	}

	group, err := queries.UpdateWMDGroup(ctx, input)
	if err != nil {
		return db.WmdGroup{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return db.WmdGroup{}, err
	}
	return group, nil
}

func (repo *WMDGroupRepository) Delete(
	ctx context.Context,
	id int64,
) (int64, error) {
	tx, err := repo.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	queries := repo.queries.WithTx(tx)
	if _, err := queries.GetWMDGroupForUpdate(ctx, id); err != nil {
		return 0, err
	}

	typeCount, err := queries.CountActiveWMDTypes(ctx, id)
	if err != nil {
		return 0, err
	}
	if typeCount > 0 {
		return 0, ErrWMDGroupHasTypes
	}

	rows, err := queries.DeleteWMDGroup(ctx, id)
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
