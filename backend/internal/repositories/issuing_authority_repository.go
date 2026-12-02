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

var ErrIssuingAuthorityHasLegalDocuments = errors.New(
	"cơ quan ban hành đang được sử dụng",
)

type IssuingAuthorityRepository struct {
	queries *db.Queries
	pool    *pgxpool.Pool
}

func NewIssuingAuthorityRepository(
	queries *db.Queries,
	pool *pgxpool.Pool,
) *IssuingAuthorityRepository {
	return &IssuingAuthorityRepository{
		queries: queries,
		pool:    pool,
	}
}

// Chuyển dữ liệu database sang response API.
func toIssuingAuthorityResponse(
	id int64,
	countryID pgtype.Int8,
	countryName pgtype.Text,
	code string,
	name string,
	description pgtype.Text,
	isActive bool,
) models.IssuingAuthorityResponse {
	var countryIDValue *int64
	var countryNameValue *string
	var desc *string

	if countryID.Valid {
		value := countryID.Int64
		countryIDValue = &value
	}

	if countryName.Valid {
		value := countryName.String
		countryNameValue = &value
	}

	if description.Valid {
		value := description.String
		desc = &value
	}

	return models.IssuingAuthorityResponse{
		ID:          id,
		CountryID:   countryIDValue,
		CountryName: countryNameValue,
		Code:        code,
		Name:        name,
		Description: desc,
		IsActive:    isActive,
	}
}

// GET: Lấy danh sách cơ quan ban hành.
func (repo *IssuingAuthorityRepository) List(
	ctx context.Context,
	search string,
	status string,
	pageSize int32,
	offset int32,
) ([]models.IssuingAuthorityResponse, error) {
	rows, err := repo.queries.ListIssuingAuthorities(ctx, db.ListIssuingAuthoritiesParams{
		Search: search, Status: status, PageSize: pageSize, RowOffset: offset,
	})
	if err != nil {
		return nil, err
	}

	result := make([]models.IssuingAuthorityResponse, 0, len(rows))

	for _, row := range rows {
		result = append(result, toIssuingAuthorityResponse(
			row.ID,
			row.CountryID,
			row.CountryName,
			row.Code,
			row.Name,
			row.Description,
			row.IsActive,
		))
	}

	return result, nil
}

func (repo *IssuingAuthorityRepository) Count(ctx context.Context, search, status string) (int64, error) {
	return repo.queries.CountIssuingAuthorities(ctx, db.CountIssuingAuthoritiesParams{
		Search: search, Status: status,
	})
}

// GET: Lấy chi tiết cơ quan ban hành theo ID.
func (repo *IssuingAuthorityRepository) Get(
	ctx context.Context,
	id int64,
) (models.IssuingAuthorityResponse, error) {
	row, err := repo.queries.GetIssuingAuthority(ctx, id)
	if err != nil {
		return models.IssuingAuthorityResponse{}, err
	}

	return toIssuingAuthorityResponse(
		row.ID,
		row.CountryID,
		row.CountryName,
		row.Code,
		row.Name,
		row.Description,
		row.IsActive,
	), nil
}

// POST: Thêm cơ quan ban hành.
func (repo *IssuingAuthorityRepository) Create(
	ctx context.Context,
	input models.CreateIssuingAuthorityRequest,
) (models.IssuingAuthorityResponse, error) {
	row, err := repo.queries.CreateIssuingAuthority(
		ctx,
		db.CreateIssuingAuthorityParams{
			CountryID: pgtype.Int8{
				Int64: valueOrZero(input.CountryID),
				Valid: input.CountryID != nil,
			},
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
		return models.IssuingAuthorityResponse{}, err
	}

	return repo.Get(ctx, row.ID)
}

// PUT: Cập nhật cơ quan ban hành.
func (repo *IssuingAuthorityRepository) Update(
	ctx context.Context,
	id int64,
	input models.CreateIssuingAuthorityRequest,
) (models.IssuingAuthorityResponse, error) {
	_, err := repo.queries.UpdateIssuingAuthority(
		ctx,
		db.UpdateIssuingAuthorityParams{
			ID: id,
			CountryID: pgtype.Int8{
				Int64: valueOrZero(input.CountryID),
				Valid: input.CountryID != nil,
			},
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
		return models.IssuingAuthorityResponse{}, err
	}

	return repo.Get(ctx, id)
}

// DELETE: Soft delete cơ quan ban hành.
func (repo *IssuingAuthorityRepository) Delete(
	ctx context.Context,
	id int64,
) error {
	tx, err := repo.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	queries := repo.queries.WithTx(tx)

	if _, err := queries.GetIssuingAuthorityForUpdate(ctx, id); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return pgx.ErrNoRows
		}
		return err
	}

	documents, err := queries.CountActiveLegalDocumentsByAuthority(
		ctx,
		pgtype.Int8{
			Int64: id,
			Valid: true,
		},
	)
	if err != nil {
		return err
	}

	if documents > 0 {
		return ErrIssuingAuthorityHasLegalDocuments
	}

	rows, err := queries.SoftDeleteIssuingAuthority(ctx, id)
	if err != nil {
		return err
	}

	if rows == 0 {
		return pgx.ErrNoRows
	}

	return tx.Commit(ctx)
}

// Chuyển int64 pointer thành int64.
func valueOrZero(value *int64) int64 {
	if value == nil {
		return 0
	}
	return *value
}
