package repositories

import (
	"context"
	"errors"
	"fmt"

	"example.com/pm-phong-chong-vkhdhl/backend/internal/db"
	"example.com/pm-phong-chong-vkhdhl/backend/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrCountryInUse = errors.New(
	"country is being used by other records",
)

type CountryRepository struct {
	queries *db.Queries
	pool    *pgxpool.Pool
}

func NewCountryRepository(
	queries *db.Queries,
	pool *pgxpool.Pool,
) *CountryRepository {
	return &CountryRepository{
		queries: queries,
		pool:    pool,
	}
}

// Chuyển dữ liệu database sang response API.
func toCountryResponse(
	id int64,
	code string,
	name string,
	nameEn pgtype.Text,
	isActive bool,
) models.CountryResponse {
	var englishName *string

	if nameEn.Valid {
		value := nameEn.String
		englishName = &value
	}

	return models.CountryResponse{
		ID:       id,
		Code:     code,
		Name:     name,
		NameEn:   englishName,
		IsActive: isActive,
	}
}

// GET: Lấy danh sách quốc gia.
func (repo *CountryRepository) List(
	ctx context.Context,
	search string,
	status string,
) ([]models.CountryResponse, error) {
	rows, err := repo.queries.ListCountries(
		ctx,
		db.ListCountriesParams{
			Search: search,
			Status: status,
		},
	)

	if err != nil {
		return nil, err
	}

	result := make([]models.CountryResponse, 0, len(rows))

	for _, row := range rows {
		result = append(result, toCountryResponse(
			row.ID,
			row.Code,
			row.Name,
			row.NameEn,
			row.IsActive,
		))
	}

	return result, nil
}

// GET: Lấy chi tiết quốc gia theo ID.
func (repo *CountryRepository) GetByID(
	ctx context.Context,
	id int64,
) (models.CountryResponse, error) {
	row, err := repo.queries.GetCountryByID(ctx, id)

	if err != nil {
		return models.CountryResponse{}, err
	}

	return toCountryResponse(
		row.ID,
		row.Code,
		row.Name,
		row.NameEn,
		row.IsActive,
	), nil
}

// POST: Thêm quốc gia.
func (repo *CountryRepository) Create(
	ctx context.Context,
	input models.CreateCountryRequest,
) (models.CountryResponse, error) {
	row, err := repo.queries.CreateCountry(
		ctx,
		db.CreateCountryParams{
			Code: input.Code,
			Name: input.Name,
			NameEn: pgtype.Text{
				String: input.NameEn,
				Valid:  input.NameEn != "",
			},
			IsActive: *input.IsActive,
		},
	)

	if err != nil {
		return models.CountryResponse{}, err
	}

	return toCountryResponse(
		row.ID,
		row.Code,
		row.Name,
		row.NameEn,
		row.IsActive,
	), nil
}

// PUT: Cập nhật quốc gia theo ID.
func (repo *CountryRepository) Update(
	ctx context.Context,
	id int64,
	input models.CreateCountryRequest,
) (models.CountryResponse, error) {
	row, err := repo.queries.UpdateCountry(
		ctx,
		db.UpdateCountryParams{
			ID:   id,
			Code: input.Code,
			Name: input.Name,
			NameEn: pgtype.Text{
				String: input.NameEn,
				Valid:  input.NameEn != "",
			},
			IsActive: *input.IsActive,
		},
	)

	if err != nil {
		return models.CountryResponse{}, err
	}

	return toCountryResponse(
		row.ID,
		row.Code,
		row.Name,
		row.NameEn,
		row.IsActive,
	), nil
}

func (repo *CountryRepository) Delete(ctx context.Context, id int64) error {
	// 1. Kiểm tra quốc gia có tồn tại không.
	_, err := repo.queries.GetCountryByID(ctx, id)
	if err != nil {
		return err
	}

	// 2. Kiểm tra quốc gia có đang được sử dụng không.
	referenceCount, err := repo.queries.CountCountryReferences(ctx, id)
	if err != nil {
		return err
	}

	if referenceCount > 0 {
		return fmt.Errorf(
			"%w: %d bản ghi",
			ErrCountryInUse,
			referenceCount,
		)
	}

	// 3. Chỉ xóa mềm khi không có dữ liệu tham chiếu.
	rowsAffected, err := repo.queries.SoftDeleteCountry(ctx, id)
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return pgx.ErrNoRows
	}

	return nil
}
