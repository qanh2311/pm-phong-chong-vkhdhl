package repositories

import (
	"context"

	"example.com/pm-phong-chong-vkhdhl/backend/internal/db"
	"example.com/pm-phong-chong-vkhdhl/backend/internal/models"

	"github.com/jackc/pgx/v5/pgtype"
)

// Repository làm việc với PostgreSQL thông qua sqlc.
type DocumentRepository struct {
	queries *db.Queries
}

// Constructor.
func NewDocumentRepository(
	queries *db.Queries,
) *DocumentRepository {
	return &DocumentRepository{
		queries: queries,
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
) ([]models.DocumentResponse, error) {

	rows, err := repo.queries.ListDocuments(ctx)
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
