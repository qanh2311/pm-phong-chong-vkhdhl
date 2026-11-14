package repositories

import (
	"context"

	"example.com/pm-phong-chong-vkhdhl/backend/internal/db"
	"example.com/pm-phong-chong-vkhdhl/backend/internal/models"

	"github.com/jackc/pgx/v5/pgtype"
)

type DocumentTypeRepository struct {
	queries *db.Queries
}

func NewDocumentTypeRepository(
	queries *db.Queries,
) *DocumentTypeRepository {
	return &DocumentTypeRepository{
		queries: queries,
	}
}

// Chuyển dữ liệu database sang response API.
func toDocumentTypeResponse(
	id int64,
	name string,
	description pgtype.Text,
) models.DocumentTypeResponse {
	var desc *string

	if description.Valid {
		value := description.String
		desc = &value
	}

	return models.DocumentTypeResponse{
		ID:          id,
		Name:        name,
		Description: desc,
	}
}

// GET: Lấy toàn bộ loại tài liệu.
func (repo *DocumentTypeRepository) List(
	ctx context.Context,
) ([]models.DocumentTypeResponse, error) {
	rows, err := repo.queries.ListDocumentTypes(ctx)

	if err != nil {
		return nil, err
	}

	result := make(
		[]models.DocumentTypeResponse,
		0,
		len(rows),
	)

	for _, row := range rows {
		result = append(result, toDocumentTypeResponse(
			row.ID,
			row.Name,
			row.Description,
		))
	}

	return result, nil
}

// POST: Thêm loại tài liệu.
func (repo *DocumentTypeRepository) Create(
	ctx context.Context,
	input models.CreateDocumentTypeRequest,
) (models.DocumentTypeResponse, error) {
	row, err := repo.queries.CreateDocumentType(
		ctx,
		db.CreateDocumentTypeParams{
			Name: input.Name,
			Description: pgtype.Text{
				String: input.Description,
				Valid:  input.Description != "",
			},
		},
	)

	if err != nil {
		return models.DocumentTypeResponse{}, err
	}

	return toDocumentTypeResponse(
		row.ID,
		row.Name,
		row.Description,
	), nil
}


// Update: Cập nhật loại tài liệu theo ID.
func (repo *DocumentTypeRepository) Update(
    ctx context.Context,
    id int64,
    input models.CreateDocumentTypeRequest,
) (models.DocumentTypeResponse, error) {

    row, err := repo.queries.UpdateDocumentType(
        ctx,
        db.UpdateDocumentTypeParams{
            ID:   id,
            Name: input.Name,
            Description: pgtype.Text{
                String: input.Description,
                Valid:  input.Description != "",
            },
        },
    )

    if err != nil {
        return models.DocumentTypeResponse{}, err
    }

    return toDocumentTypeResponse(
        row.ID,
        row.Name,
        row.Description,
    ), nil
}
