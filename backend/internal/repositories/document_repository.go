package repositories

import (
	"context"

	"example.com/pm-phong-chong-vkhdhl/backend/internal/db"
	"example.com/pm-phong-chong-vkhdhl/backend/internal/models"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5"

)

// Repository làm việc với PostgreSQL thông qua sqlc.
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

// Chuyển dữ liệu database sang response API.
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
	}
}

// ======================================
// GET: LẤY DANH SÁCH
// ======================================

func (repo *DocumentRepository) List(
	ctx context.Context,
	search string,
	documentTypeID int64,
) ([]models.DocumentResponse, error) {

	rows, err := repo.queries.ListDocuments(ctx, db.ListDocumentsParams{
		Search:         search,
		DocumentTypeID: documentTypeID,
	})
	if err != nil {
		return nil, err
	}

	result := make(
		[]models.DocumentResponse,
		0,
		len(rows),
	)

	for _, row := range rows {
		result = append(result, toDocumentResponse(
			row.ID,
			row.DocumentTypeID,
			row.Title,
			row.Description,
		))
	}

	return result, nil
}

// ======================================
// POST: THÊM TÀI LIỆU
// ======================================

func (repo *DocumentRepository) Create(
	ctx context.Context,
	input models.CreateDocumentRequest,
) (models.DocumentResponse, error) {

	row, err := repo.queries.CreateDocument(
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

	return toDocumentResponse(
		row.ID,
		row.DocumentTypeID,
		row.Title,
		row.Description,
	), nil
}

// ======================================
// UPDATE: SỬA THÔNG TIN TÀI LIỆU
// ======================================

func (repo *DocumentRepository) Update(
	ctx context.Context,
	id int64,
	input models.CreateDocumentRequest,
) (models.DocumentResponse, error) {

	// Mô tả rỗng sẽ được lưu NULL.
	description := pgtype.Text{
		String: input.Description,
		Valid:  input.Description != "",
	}

	// Chỉ cập nhật thông tin hồ sơ.
	// Không thay đổi bảng document_files.
	row := repo.pool.QueryRow(ctx, `
		UPDATE documents
		SET
			document_type_id = $1,
			title = $2,
			description = $3,
			updated_at = NOW()
		WHERE id = $4
		RETURNING id, document_type_id, title, description
	`,
		input.DocumentTypeID,
		input.Title,
		description,
		id,
	)

	// Nhận dữ liệu sau khi cập nhật.
	var result models.DocumentResponse
	var updatedDescription pgtype.Text

	err := row.Scan(
		&result.ID,
		&result.DocumentTypeID,
		&result.Title,
		&updatedDescription,
	)

	if err != nil {
		return models.DocumentResponse{}, err
	}

	// Chuyển dữ liệu database sang response.
	return toDocumentResponse(
		result.ID,
		result.DocumentTypeID,
		result.Title,
		updatedDescription,
	), nil
}


// DELETE: Xóa hồ sơ tài liệu.
// PostgreSQL chặn nếu còn bản ghi trong document_files.
func (repo *DocumentRepository) Delete(
    ctx context.Context,
    id int64,
) error {
    result, err := repo.pool.Exec(ctx,
        `DELETE FROM documents WHERE id = $1`,
        id,
    )

    if err != nil {
        return err
    }

    if result.RowsAffected() == 0 {
        return pgx.ErrNoRows
    }

    return nil
}
