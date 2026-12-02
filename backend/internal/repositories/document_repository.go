package repositories

import (
	"context"
	"errors"
	"sort"

	"example.com/pm-phong-chong-vkhdhl/backend/internal/db"
	"example.com/pm-phong-chong-vkhdhl/backend/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Các lỗi nghiệp vụ liên quan đến loại VKHDHL.
var (
	ErrDocumentWMDTypeNotFound = errors.New(
		"Loại VKHDHL không tồn tại",
	)

	ErrDocumentWMDTypeInactive = errors.New(
		"Loại VKHDHL đã ngừng sử dụng, không thể tạo liên kết mới",
	)

	ErrDocumentWMDTypeIDsInvalid = errors.New(
		"Danh sách loại VKHDHL không hợp lệ",
	)
)

// Repository quản lý dữ liệu tài liệu kỹ thuật.
type DocumentRepository struct {
	queries *db.Queries
	pool    *pgxpool.Pool
}

// Constructor.
func NewDocumentRepository(
	queries *db.Queries,
	pool *pgxpool.Pool,
) *DocumentRepository {
	return &DocumentRepository{
		queries: queries,
		pool:    pool,
	}
}

// Chuyển dữ liệu database thành response API.
func toDocumentResponse(
	id int64,
	documentTypeID int64,
	title string,
	description pgtype.Text,
) models.DocumentResponse {
	var desc *string

	if description.Valid {
		value := description.String
		desc = &value
	}

	return models.DocumentResponse{
		ID:             id,
		DocumentTypeID: documentTypeID,
		Title:          title,
		Description:    desc,
		WMDTypeIDs:     []int64{},
	}
}

// Chuẩn hóa danh sách ID:
// - Không chấp nhận ID <= 0.
// - Loại bỏ ID trùng nhau.
// - Sắp xếp tăng dần.
func normalizeDocumentWMDTypeIDs(
	ids []int64,
) ([]int64, error) {
	result := make([]int64, 0, len(ids))

	seen := make(map[int64]bool)

	for _, id := range ids {
		if id <= 0 {
			return nil, ErrDocumentWMDTypeIDsInvalid
		}

		if seen[id] {
			continue
		}

		seen[id] = true
		result = append(result, id)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i] < result[j]
	})

	return result, nil
}

// Kiểm tra các loại VKHDHL mới được chọn.
//
// FOR SHARE khóa dòng trong transaction để tránh
// trạng thái bị thay đổi trong lúc đang tạo liên kết.
func (repo *DocumentRepository) validateWMDTypes(
	ctx context.Context,
	tx pgx.Tx,
	ids []int64,
) error {
	for _, id := range ids {
		var isActive bool

		err := tx.QueryRow(ctx, `
			SELECT is_active
			FROM wmd_type
			WHERE id = $1
			  AND deleted_at IS NULL
			FOR SHARE
		`, id).Scan(&isActive)

		if errors.Is(err, pgx.ErrNoRows) {
			return ErrDocumentWMDTypeNotFound
		}

		if err != nil {
			return err
		}

		if !isActive {
			return ErrDocumentWMDTypeInactive
		}
	}

	return nil
}

// Lấy danh sách ID loại VKHDHL đã liên kết với tài liệu.
func (repo *DocumentRepository) getWMDTypeIDs(
	ctx context.Context,
	tx pgx.Tx,
	documentID int64,
) ([]int64, error) {
	rows, err := tx.Query(ctx, `
		SELECT wmd_type_id
		FROM document_wmd_type
		WHERE document_id = $1
		ORDER BY wmd_type_id
	`, documentID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]int64, 0)

	for rows.Next() {
		var typeID int64

		if err := rows.Scan(&typeID); err != nil {
			return nil, err
		}

		result = append(result, typeID)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

// ==========================================
// GET - LẤY DANH SÁCH TÀI LIỆU
// ==========================================

func (repo *DocumentRepository) List(
	ctx context.Context,
	search string,
	documentTypeID int64,
	pageSize int32,
	offset int32,
) ([]models.DocumentResponse, error) {
	rows, err := repo.queries.ListDocuments(
		ctx,
		db.ListDocumentsParams{
			Search:         search,
			DocumentTypeID: documentTypeID,
			PageSize:       pageSize,
			RowOffset:      offset,
		},
	)

	if err != nil {
		return nil, err
	}

	result := make(
		[]models.DocumentResponse,
		0,
		len(rows),
	)

	documentIDs := make([]int64, 0, len(rows))
	indexByID := make(map[int64]int, len(rows))

	for _, row := range rows {
		indexByID[row.ID] = len(result)

		documentIDs = append(documentIDs, row.ID)

		result = append(
			result,
			toDocumentResponse(
				row.ID,
				row.DocumentTypeID,
				row.Title,
				row.Description,
			),
		)
	}

	if len(documentIDs) == 0 {
		return result, nil
	}

	// Lấy liên kết của những tài liệu đang hiển thị.
	linkRows, err := repo.pool.Query(ctx, `
		SELECT document_id, wmd_type_id
		FROM document_wmd_type
		WHERE document_id = ANY($1::BIGINT[])
		ORDER BY document_id, wmd_type_id
	`, documentIDs)

	if err != nil {
		return nil, err
	}
	defer linkRows.Close()

	for linkRows.Next() {
		var documentID int64
		var typeID int64

		if err := linkRows.Scan(
			&documentID,
			&typeID,
		); err != nil {
			return nil, err
		}

		index, ok := indexByID[documentID]

		if ok {
			result[index].WMDTypeIDs = append(
				result[index].WMDTypeIDs,
				typeID,
			)
		}
	}

	if err := linkRows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

func (repo *DocumentRepository) Count(ctx context.Context, search string, documentTypeID int64) (int64, error) {
	return repo.queries.CountDocuments(ctx, db.CountDocumentsParams{
		Search: search, DocumentTypeID: documentTypeID,
	})
}

// ==========================================
// POST - THÊM TÀI LIỆU
// ==========================================

func (repo *DocumentRepository) Create(
	ctx context.Context,
	input models.CreateDocumentRequest,
) (models.DocumentResponse, error) {
	typeIDs, err := normalizeDocumentWMDTypeIDs(
		input.WMDTypeIDs,
	)

	if err != nil {
		return models.DocumentResponse{}, err
	}

	// Bắt đầu transaction.
	tx, err := repo.pool.Begin(ctx)

	if err != nil {
		return models.DocumentResponse{}, err
	}
	defer tx.Rollback(ctx)

	var documentTypeID int64
	err = tx.QueryRow(ctx, `
		SELECT id
		FROM document_types
		WHERE id = $1
		  AND deleted_at IS NULL
		FOR SHARE
	`, input.DocumentTypeID).Scan(&documentTypeID)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.DocumentResponse{}, ErrDocumentTypeNotFound
	}
	if err != nil {
		return models.DocumentResponse{}, err
	}

	// Kiểm tra trạng thái loại VKHDHL trước khi tạo.
	if err := repo.validateWMDTypes(
		ctx,
		tx,
		typeIDs,
	); err != nil {
		return models.DocumentResponse{}, err
	}

	queries := repo.queries.WithTx(tx)

	// 1. Tạo tài liệu.
	row, err := queries.CreateDocument(
		ctx,
		db.CreateDocumentParams{
			DocumentTypeID: input.DocumentTypeID,
			Title:          input.Title,
			Description: pgtype.Text{
				String: input.Description,
				Valid:  input.Description != "",
			},
		},
	)

	if err != nil {
		return models.DocumentResponse{}, err
	}

	// 2. Tạo các liên kết với loại VKHDHL.
	for _, typeID := range typeIDs {
		_, err := tx.Exec(ctx, `
			INSERT INTO document_wmd_type (
				document_id,
				wmd_type_id
			)
			VALUES ($1, $2)
		`, row.ID, typeID)

		if err != nil {
			return models.DocumentResponse{}, err
		}
	}

	// 3. Lưu tất cả thay đổi.
	if err := tx.Commit(ctx); err != nil {
		return models.DocumentResponse{}, err
	}

	result := toDocumentResponse(
		row.ID,
		row.DocumentTypeID,
		row.Title,
		row.Description,
	)

	result.WMDTypeIDs = typeIDs

	return result, nil
}

// ==========================================
// PUT - CẬP NHẬT TÀI LIỆU
// ==========================================

func (repo *DocumentRepository) Update(
	ctx context.Context,
	id int64,
	input models.CreateDocumentRequest,
) (models.DocumentResponse, error) {
	tx, err := repo.pool.Begin(ctx)

	if err != nil {
		return models.DocumentResponse{}, err
	}
	defer tx.Rollback(ctx)

	// Khóa tài liệu trong quá trình cập nhật.
	var currentID int64

	err = tx.QueryRow(ctx, `
		SELECT id
		FROM documents
		WHERE id = $1
		  AND deleted_at IS NULL
		FOR UPDATE
	`, id).Scan(&currentID)

	if err != nil {
		return models.DocumentResponse{}, err
	}

	var documentTypeID int64
	err = tx.QueryRow(ctx, `
		SELECT id
		FROM document_types
		WHERE id = $1
		  AND deleted_at IS NULL
		FOR SHARE
	`, input.DocumentTypeID).Scan(&documentTypeID)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.DocumentResponse{}, ErrDocumentTypeNotFound
	}
	if err != nil {
		return models.DocumentResponse{}, err
	}

	// Lấy các liên kết hiện tại.
	existingIDs, err := repo.getWMDTypeIDs(
		ctx,
		tx,
		id,
	)

	if err != nil {
		return models.DocumentResponse{}, err
	}

	desiredIDs := existingIDs

	// nil: Frontend không gửi wmd_type_ids
	//      => giữ nguyên các liên kết đang có.
	//
	// []:  Frontend gửi danh sách rỗng
	//      => xóa toàn bộ liên kết.
	//
	// [1,2]: Đồng bộ theo danh sách được gửi.
	updateLinks := input.WMDTypeIDs != nil

	newIDs := make([]int64, 0)

	if updateLinks {
		desiredIDs, err = normalizeDocumentWMDTypeIDs(
			input.WMDTypeIDs,
		)

		if err != nil {
			return models.DocumentResponse{}, err
		}

		existingSet := make(map[int64]bool)

		for _, typeID := range existingIDs {
			existingSet[typeID] = true
		}

		// Chỉ kiểm tra trạng thái với các liên kết MỚI.
		// Liên kết lịch sử đã có vẫn được giữ nguyên.
		for _, typeID := range desiredIDs {
			if !existingSet[typeID] {
				newIDs = append(newIDs, typeID)
			}
		}

		if err := repo.validateWMDTypes(
			ctx,
			tx,
			newIDs,
		); err != nil {
			return models.DocumentResponse{}, err
		}
	}

	// 1. Cập nhật thông tin tài liệu.
	var documentID int64
	var updatedTypeID int64
	var updatedTitle string
	var updatedDescription pgtype.Text

	err = tx.QueryRow(ctx, `
		UPDATE documents
		SET
			document_type_id = $1,
			title = $2,
			description = $3,
			updated_at = NOW()
		WHERE id = $4
		  AND deleted_at IS NULL
		RETURNING
			id,
			document_type_id,
			title,
			description
	`,
		input.DocumentTypeID,
		input.Title,
		pgtype.Text{
			String: input.Description,
			Valid:  input.Description != "",
		},
		id,
	).Scan(
		&documentID,
		&updatedTypeID,
		&updatedTitle,
		&updatedDescription,
	)

	if err != nil {
		return models.DocumentResponse{}, err
	}

	if updateLinks {
		// 2. Xóa những liên kết không còn được chọn.
		_, err = tx.Exec(ctx, `
			DELETE FROM document_wmd_type
			WHERE document_id = $1
			  AND NOT (
				  wmd_type_id = ANY($2::BIGINT[])
			  )
		`, id, desiredIDs)

		if err != nil {
			return models.DocumentResponse{}, err
		}

		// 3. Chỉ thêm các liên kết mới.
		for _, typeID := range newIDs {
			_, err := tx.Exec(ctx, `
				INSERT INTO document_wmd_type (
					document_id,
					wmd_type_id
				)
				VALUES ($1, $2)
			`, id, typeID)

			if err != nil {
				return models.DocumentResponse{}, err
			}
		}
	}

	// 4. Commit.
	if err := tx.Commit(ctx); err != nil {
		return models.DocumentResponse{}, err
	}

	result := toDocumentResponse(
		documentID,
		updatedTypeID,
		updatedTitle,
		updatedDescription,
	)

	result.WMDTypeIDs = desiredIDs

	return result, nil
}

// ==========================================
// DELETE - XÓA TÀI LIỆU
// ==========================================

func (repo *DocumentRepository) Delete(
	ctx context.Context,
	id int64,
) error {
	rows, err := repo.queries.SoftDeleteDocument(ctx, id)

	if err != nil {
		return err
	}

	if rows == 0 {
		return pgx.ErrNoRows
	}

	return nil
}
