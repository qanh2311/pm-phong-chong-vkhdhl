package repositories

import (
	"context"

	"example.com/pm-phong-chong-vkhdhl/backend/internal/db"
)

// 1. Repository quản lý truy vấn loại VKHDHL.
type WMDTypeRepository struct {
	queries *db.Queries
}

// 2. Constructor khởi tạo Repository.
func NewWMDTypeRepository(
	queries *db.Queries,
) *WMDTypeRepository {
	return &WMDTypeRepository{
		queries: queries,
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

	// 1. Gọi hàm INSERT do sqlc sinh ra.
	created, err := repo.queries.CreateWMDType(ctx, input)

	// 2. Kiểm tra lỗi khi lưu database.
	if err != nil {
		return db.WmdType{}, err
	}

	// 3. Trả về loại VKHDHL vừa tạo.
	return created, nil
}


// ==========================================
// 5. PUT - CẬP NHẬT LOẠI VKHDHL
// ==========================================

func (repo *WMDTypeRepository) Update(
	ctx context.Context,
	input db.UpdateWMDTypeParams,
) (db.WmdType, error) {

	// 1. Gọi hàm UPDATE do sqlc sinh ra.
	updated, err := repo.queries.UpdateWMDType(ctx, input)

	// 2. Nếu PostgreSQL trả về lỗi.
	if err != nil {
		return db.WmdType{}, err
	}

	// 3. Trả bản ghi sau khi cập nhật.
	return updated, nil
}