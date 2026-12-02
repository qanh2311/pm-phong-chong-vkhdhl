package repositories

import (
	"context"
	"errors"

	"example.com/pm-phong-chong-vkhdhl/backend/internal/db"
	"example.com/pm-phong-chong-vkhdhl/backend/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DocumentTypeRepository struct {
	queries *db.Queries
	pool    *pgxpool.Pool
}

func NewDocumentTypeRepository(
	queries *db.Queries,
	pool *pgxpool.Pool,
) *DocumentTypeRepository {
	return &DocumentTypeRepository{
		queries: queries,
		pool:    pool,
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
	search string,
	pageSize int32,
	offset int32,
) ([]models.DocumentTypeResponse, error) {
	rows, err := repo.queries.ListDocumentTypes(ctx, db.ListDocumentTypesParams{
		Search: search, PageSize: pageSize, RowOffset: offset,
	})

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

func (repo *DocumentTypeRepository) Count(ctx context.Context, search string) (int64, error) {
	return repo.queries.CountDocumentTypes(ctx, search)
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

// DELETE: Xóa loại tài liệu.
// PostgreSQL sẽ chặn nếu documents đang sử dụng loại này.
func (repo *DocumentTypeRepository) Delete(
	ctx context.Context,
	id int64,
) error {
	tx, err := repo.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	queries := repo.queries.WithTx(tx)
	if _, err := queries.GetDocumentTypeForUpdate(ctx, id); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return pgx.ErrNoRows
		}
		return err
	}

	documents, err := queries.CountActiveDocumentsByType(ctx, id)
	if err != nil {
		return err
	}
	if documents > 0 {
		return ErrDocumentTypeHasActiveDocuments
	}

	rows, err := queries.SoftDeleteDocumentType(ctx, id)
	if err != nil {
		return err
	}
	if rows == 0 {
		return pgx.ErrNoRows
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}

	return nil
}
