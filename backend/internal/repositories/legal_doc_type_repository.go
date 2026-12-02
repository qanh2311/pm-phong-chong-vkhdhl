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

var ErrLegalDocTypeHasLegalDocuments = errors.New(
	"loại văn bản đang được sử dụng",
)

type LegalDocTypeRepository struct {
	queries *db.Queries
	pool    *pgxpool.Pool
}

func NewLegalDocTypeRepository(
	queries *db.Queries,
	pool *pgxpool.Pool,
) *LegalDocTypeRepository {
	return &LegalDocTypeRepository{
		queries: queries,
		pool:    pool,
	}
}

// Chuyển dữ liệu database sang response API.
func toLegalDocTypeResponse(
	id int64,
	code string,
	name string,
	description pgtype.Text,
	isActive bool,
) models.LegalDocTypeResponse {
	var desc *string

	if description.Valid {
		value := description.String
		desc = &value
	}

	return models.LegalDocTypeResponse{
		ID:          id,
		Code:        code,
		Name:        name,
		Description: desc,
		IsActive:    isActive,
	}
}

// GET: Lấy danh sách loại văn bản.
func (repo *LegalDocTypeRepository) List(
	ctx context.Context,
	search string,
	status string,
	pageSize int32,
	offset int32,
) ([]models.LegalDocTypeResponse, error) {
	rows, err := repo.queries.ListLegalDocTypes(ctx, db.ListLegalDocTypesParams{
		Search: search, Status: status, PageSize: pageSize, RowOffset: offset,
	})
	if err != nil {
		return nil, err
	}

	result := make([]models.LegalDocTypeResponse, 0, len(rows))

	for _, row := range rows {
		result = append(result, toLegalDocTypeResponse(
			row.ID,
			row.Code,
			row.Name,
			row.Description,
			row.IsActive,
		))
	}

	return result, nil
}

func (repo *LegalDocTypeRepository) Count(ctx context.Context, search, status string) (int64, error) {
	return repo.queries.CountLegalDocTypes(ctx, db.CountLegalDocTypesParams{
		Search: search, Status: status,
	})
}

// GET: Lấy chi tiết loại văn bản theo ID.
func (repo *LegalDocTypeRepository) Get(
	ctx context.Context,
	id int64,
) (models.LegalDocTypeResponse, error) {
	row, err := repo.queries.GetLegalDocType(ctx, id)
	if err != nil {
		return models.LegalDocTypeResponse{}, err
	}

	return toLegalDocTypeResponse(
		row.ID,
		row.Code,
		row.Name,
		row.Description,
		row.IsActive,
	), nil
}

// POST: Thêm loại văn bản.
func (repo *LegalDocTypeRepository) Create(
	ctx context.Context,
	input models.CreateLegalDocTypeRequest,
) (models.LegalDocTypeResponse, error) {
	row, err := repo.queries.CreateLegalDocType(
		ctx,
		db.CreateLegalDocTypeParams{
			Code: input.Code,
			Name: input.Name,
			Description: pgtype.Text{
				String: input.Description,
				Valid:  input.Description != "",
			},
			IsActive: input.IsActive,
		},
	)
	if err != nil {
		return models.LegalDocTypeResponse{}, err
	}

	return toLegalDocTypeResponse(
		row.ID,
		row.Code,
		row.Name,
		row.Description,
		row.IsActive,
	), nil
}

// PUT: Cập nhật loại văn bản.
func (repo *LegalDocTypeRepository) Update(
	ctx context.Context,
	id int64,
	input models.CreateLegalDocTypeRequest,
) (models.LegalDocTypeResponse, error) {
	row, err := repo.queries.UpdateLegalDocType(
		ctx,
		db.UpdateLegalDocTypeParams{
			ID:   id,
			Code: input.Code,
			Name: input.Name,
			Description: pgtype.Text{
				String: input.Description,
				Valid:  input.Description != "",
			},
			IsActive: input.IsActive,
		},
	)
	if err != nil {
		return models.LegalDocTypeResponse{}, err
	}

	return toLegalDocTypeResponse(
		row.ID,
		row.Code,
		row.Name,
		row.Description,
		row.IsActive,
	), nil
}

// DELETE: Soft delete loại văn bản.
func (repo *LegalDocTypeRepository) Delete(
	ctx context.Context,
	id int64,
) error {
	tx, err := repo.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	queries := repo.queries.WithTx(tx)

	if _, err := queries.GetLegalDocTypeForUpdate(ctx, id); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return pgx.ErrNoRows
		}
		return err
	}

	documents, err := queries.CountActiveLegalDocumentsByType(ctx, id)
	if err != nil {
		return err
	}

	if documents > 0 {
		return ErrLegalDocTypeHasLegalDocuments
	}

	rows, err := queries.SoftDeleteLegalDocType(ctx, id)
	if err != nil {
		return err
	}

	if rows == 0 {
		return pgx.ErrNoRows
	}

	return tx.Commit(ctx)
}

// Chuyển string pointer thành string.
func valueOrEmpty(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
