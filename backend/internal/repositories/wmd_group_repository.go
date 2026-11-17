package repositories

import (
	"context"

	"example.com/pm-phong-chong-vkhdhl/backend/internal/db"
)

// ==========================================
// 1. REPOSITORY - LÀM VIỆC VỚI DATABASE
// ==========================================

type WMDGroupRepository struct {
	queries *db.Queries
}

// ==========================================
// 2. CONSTRUCTOR - KHỞI TẠO REPOSITORY
// ==========================================

func NewWMDGroupRepository(
	queries *db.Queries,
) *WMDGroupRepository {
	return &WMDGroupRepository{
		queries: queries,
	}
}

// ==========================================
// 3. GET - LẤY DANH SÁCH NHÓM VKHDHL
// ==========================================

func (repo *WMDGroupRepository) List(
	ctx context.Context,
) ([]db.WmdGroup, error) {

	return repo.queries.ListWMDGroups(ctx)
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

	// 1. Gọi câu SQL UPDATE do sqlc sinh ra.
	group, err := repo.queries.UpdateWMDGroup(ctx, input)

	// 2. Nếu cập nhật thất bại, trả lỗi.
	if err != nil {
		return db.WmdGroup{}, err
	}

	// 3. Trả về nhóm sau khi cập nhật.
	return group, nil
}
