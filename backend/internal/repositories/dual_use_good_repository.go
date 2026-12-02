package repositories

import (
	"context"
	"errors"
	"sort"

	"example.com/pm-phong-chong-vkhdhl/backend/internal/db"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ========================================
// ERRORS
// ========================================

var (
	ErrDualUseGoodWMDTypeNotFound = errors.New(
		"loại VKHDHL không tồn tại",
	)

	ErrDualUseGoodWMDTypeInactive = errors.New(
		"loại VKHDHL đã ngừng sử dụng",
	)

	ErrDualUseGoodWMDTypeIDsInvalid = errors.New(
		"danh sách loại VKHDHL không hợp lệ",
	)
)

// ========================================
// RESPONSE MODEL
// ========================================

// Dữ liệu hàng hóa kèm danh sách loại VKHDHL liên kết.
type DualUseGoodWithWMDTypes struct {
	db.ListDualUseGoodsRow

	WMDTypeIDs []int64 `json:"wmd_type_ids"`
}

// ========================================
// REPOSITORY
// ========================================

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

// ========================================
// GET - DANH SÁCH HÀNG HÓA
// ========================================

func (r *DualUseGoodRepository) List(
	ctx context.Context,
	search string,
	groupID int64,
	status string,
	pageSize int32,
	offset int32,
) ([]db.ListDualUseGoodsRow, error) {
	return r.queries.ListDualUseGoods(ctx, db.ListDualUseGoodsParams{
		Search: search, GroupID: groupID, Status: status,
		PageSize: pageSize, RowOffset: offset,
	})
}

func (r *DualUseGoodRepository) Count(ctx context.Context, search string, groupID int64, status string) (int64, error) {
	return r.queries.CountDualUseGoods(ctx, db.CountDualUseGoodsParams{
		Search: search, GroupID: groupID, Status: status,
	})
}

func (r *DualUseGoodRepository) CountStatuses(ctx context.Context) (db.CountDualUseGoodStatusesRow, error) {
	return r.queries.CountDualUseGoodStatuses(ctx)
}

// ========================================
// GET - DANH SÁCH KÈM LIÊN KẾT VKHDHL
// ========================================

func (r *DualUseGoodRepository) ListWithWMDTypes(
	ctx context.Context,
	search string,
	groupID int64,
	status string,
	pageSize int32,
	offset int32,
) ([]DualUseGoodWithWMDTypes, error) {

	goods, err := r.List(ctx, search, groupID, status, pageSize, offset)
	if err != nil {
		return nil, err
	}

	result := make([]DualUseGoodWithWMDTypes, len(goods))
	byID := make(map[int64]int, len(goods))
	ids := make([]int64, 0, len(goods))

	// Khởi tạo danh sách hàng hóa
	for i, good := range goods {
		result[i] = DualUseGoodWithWMDTypes{
			ListDualUseGoodsRow: good,
			WMDTypeIDs:          []int64{},
		}

		byID[good.ID] = i
		ids = append(ids, good.ID)
	}
	if len(ids) == 0 {
		return result, nil
	}

	// Lấy danh sách liên kết
	rows, err := r.pool.Query(ctx, `
		SELECT
			dual_use_good_id,
			wmd_type_id
		FROM dual_use_good_wmd_type
		WHERE dual_use_good_id = ANY($1::BIGINT[])
		ORDER BY dual_use_good_id, wmd_type_id
	`, ids)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Gắn danh sách loại VKHDHL vào từng hàng hóa
	for rows.Next() {
		var goodID, typeID int64

		if err := rows.Scan(&goodID, &typeID); err != nil {
			return nil, err
		}

		if index, ok := byID[goodID]; ok {
			result[index].WMDTypeIDs = append(
				result[index].WMDTypeIDs,
				typeID,
			)
		}
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

// ========================================
// POST - THÊM HÀNG HÓA
// ========================================

// Giữ tương thích với các lời gọi Create hiện tại.
func (r *DualUseGoodRepository) Create(
	ctx context.Context,
	input db.CreateDualUseGoodParams,
) (db.DualUseGood, error) {

	return r.CreateWithWMDTypes(ctx, input, nil)
}

// Tạo hàng hóa kèm danh sách loại VKHDHL liên quan.
func (r *DualUseGoodRepository) CreateWithWMDTypes(
	ctx context.Context,
	input db.CreateDualUseGoodParams,
	wmdTypeIDs []int64,
) (db.DualUseGood, error) {

	// Bắt đầu transaction
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return db.DualUseGood{}, err
	}
	defer tx.Rollback(ctx)

	queries := r.queries.WithTx(tx)

	// 1. Kiểm tra nhóm hàng hóa
	group, err := queries.GetDualUseGroupForUpdate(
		ctx,
		input.GroupID,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return db.DualUseGood{}, ErrDualUseGroupNotFound
	}

	if err != nil {
		return db.DualUseGood{}, err
	}

	// Nhóm ngừng sử dụng không được thêm hàng hóa
	if !group.IsActive {
		return db.DualUseGood{}, ErrDualUseGroupInactive
	}

	// 2. Tạo hàng hóa
	good, err := queries.CreateDualUseGood(ctx, input)
	if err != nil {
		return db.DualUseGood{}, err
	}

	// 3. Tạo liên kết với các loại VKHDHL
	if wmdTypeIDs != nil {
		err = replaceDualUseGoodWMDTypes(
			ctx,
			tx,
			good.ID,
			wmdTypeIDs,
		)

		if err != nil {
			return db.DualUseGood{}, err
		}
	}

	// 4. Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return db.DualUseGood{}, err
	}

	return good, nil
}

// ========================================
// PUT - CẬP NHẬT HÀNG HÓA
// ========================================

// Giữ tương thích với các lời gọi Update hiện tại.
func (r *DualUseGoodRepository) Update(
	ctx context.Context,
	input db.UpdateDualUseGoodParams,
) (db.DualUseGood, error) {

	return r.UpdateWithWMDTypes(ctx, input, nil)
}

// Cập nhật hàng hóa và danh sách loại VKHDHL liên quan.
func (r *DualUseGoodRepository) UpdateWithWMDTypes(
	ctx context.Context,
	input db.UpdateDualUseGoodParams,
	wmdTypeIDs []int64,
) (db.DualUseGood, error) {

	// Bắt đầu transaction
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return db.DualUseGood{}, err
	}
	defer tx.Rollback(ctx)

	queries := r.queries.WithTx(tx)

	// 1. Khóa và lấy thông tin hàng hóa hiện tại
	current, err := queries.GetDualUseGoodForUpdate(
		ctx,
		input.ID,
	)

	if err != nil {
		return db.DualUseGood{}, err
	}

	// 2. Kiểm tra nhóm khi đổi nhóm hoặc kích hoạt lại
	if current.GroupID != input.GroupID ||
		(!current.IsActive && input.IsActive) {

		group, err := queries.GetDualUseGroupForUpdate(
			ctx,
			input.GroupID,
		)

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

	// 3. Cập nhật thông tin hàng hóa
	good, err := queries.UpdateDualUseGood(ctx, input)
	if err != nil {
		return db.DualUseGood{}, err
	}

	// 4. Cập nhật các liên kết VKHDHL
	if wmdTypeIDs != nil {
		err = replaceDualUseGoodWMDTypes(
			ctx,
			tx,
			good.ID,
			wmdTypeIDs,
		)

		if err != nil {
			return db.DualUseGood{}, err
		}
	}

	// 5. Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return db.DualUseGood{}, err
	}

	return good, nil
}

// ========================================
// HELPER - QUẢN LÝ LIÊN KẾT VKHDHL
// ========================================

// Thay thế danh sách liên kết hàng hóa - loại VKHDHL.
// Chỉ cho phép tạo liên kết mới với loại đang sử dụng.
// Liên kết cũ có thể được giữ lại hoặc gỡ bỏ.
func replaceDualUseGoodWMDTypes(
	ctx context.Context,
	tx pgx.Tx,
	goodID int64,
	ids []int64,
) error {

	if err := validateDualUseGoodWMDTypeIDs(ids); err != nil {
		return err
	}

	// Sắp xếp để kiểm tra và khóa theo thứ tự ổn định
	sort.Slice(ids, func(i, j int) bool {
		return ids[i] < ids[j]
	})

	// 1. Lấy danh sách liên kết hiện tại
	existing := make(map[int64]struct{})

	rows, err := tx.Query(ctx, `
		SELECT wmd_type_id
		FROM dual_use_good_wmd_type
		WHERE dual_use_good_id = $1
	`, goodID)

	if err != nil {
		return err
	}

	for rows.Next() {
		var id int64

		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}

		existing[id] = struct{}{}
	}

	err = rows.Err()
	rows.Close()

	if err != nil {
		return err
	}

	// 2. Kiểm tra trạng thái các liên kết mới
	for _, id := range ids {
		var active bool

		err := tx.QueryRow(ctx, `
			SELECT is_active
			FROM wmd_type
			WHERE id = $1
			  AND deleted_at IS NULL
			FOR SHARE
		`, id).Scan(&active)

		// Loại VKHDHL không tồn tại hoặc đã xóa mềm
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrDualUseGoodWMDTypeNotFound
		}

		if err != nil {
			return err
		}

		// Existing links may be kept even if the type is inactive, but not deleted.
		if _, alreadyLinked := existing[id]; alreadyLinked {
			continue
		}

		// Loại VKHDHL ngừng sử dụng
		if !active {
			return ErrDualUseGoodWMDTypeInactive
		}
	}

	// 3. Xóa các liên kết cũ
	_, err = tx.Exec(ctx, `
		DELETE FROM dual_use_good_wmd_type
		WHERE dual_use_good_id = $1
	`, goodID)

	if err != nil {
		return err
	}

	// 4. Thêm các liên kết được chọn
	for _, id := range ids {
		_, err := tx.Exec(ctx, `
			INSERT INTO dual_use_good_wmd_type (
				dual_use_good_id,
				wmd_type_id
			)
			VALUES ($1, $2)
		`, goodID, id)

		if err != nil {
			return err
		}
	}

	return nil
}

func validateDualUseGoodWMDTypeIDs(ids []int64) error {
	if len(ids) > 500 {
		return ErrDualUseGoodWMDTypeIDsInvalid
	}

	unique := make(map[int64]struct{}, len(ids))
	for _, id := range ids {
		if id <= 0 {
			return ErrDualUseGoodWMDTypeIDsInvalid
		}

		if _, exists := unique[id]; exists {
			return ErrDualUseGoodWMDTypeIDsInvalid
		}

		unique[id] = struct{}{}
	}
	return nil
}

// ========================================
// DELETE - XÓA HÀNG HÓA
// ========================================

func (r *DualUseGoodRepository) Delete(
	ctx context.Context,
	id int64,
) (int64, error) {

	// Bắt đầu transaction
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	queries := r.queries.WithTx(tx)

	// 1. Kiểm tra hàng hóa tồn tại
	if _, err := queries.GetDualUseGoodForUpdate(ctx, id); err != nil {
		return 0, err
	}

	// 2. Soft-delete hàng hóa; giữ nguyên các liên kết VKHDHL.
	rows, err := queries.DeleteDualUseGood(ctx, id)
	if err != nil {
		return 0, err
	}

	if rows == 0 {
		return 0, pgx.ErrNoRows
	}

	// 3. Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}

	return rows, nil
}
