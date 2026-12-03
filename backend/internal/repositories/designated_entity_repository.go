package repositories

import (
	"context"
	"fmt"
	"strings"
	"time"

	"example.com/pm-phong-chong-vkhdhl/backend/internal/db"
	"example.com/pm-phong-chong-vkhdhl/backend/internal/models"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DesignatedEntityRepository struct {
	queries *db.Queries
	pool    *pgxpool.Pool
}

func NewDesignatedEntityRepository(
	queries *db.Queries,
	pool *pgxpool.Pool,
) *DesignatedEntityRepository {
	return &DesignatedEntityRepository{
		queries: queries,
		pool:    pool,
	}
}

// ==========================================
// RESPONSE MAPPING
// ==========================================

func toDesignatedEntityResponse(
	id int64,
	entityType string,
	activityType string,
	name string,
	countryID pgtype.Int8,
	countryName pgtype.Text,
	legalDocumentID pgtype.Int8,
	legalDocumentTitle pgtype.Text,
	dateOfBirth pgtype.Date,
	placeOfBirth pgtype.Text,
	identificationType pgtype.Text,
	identificationNo pgtype.Text,
	address pgtype.Text,
	reason pgtype.Text,
	designatedDate pgtype.Date,
	delistedDate pgtype.Date,
	status string,
	createdAt pgtype.Timestamptz,
	updatedAt pgtype.Timestamptz,
	aliases []string,
) models.DesignatedEntityResponse {
	return models.DesignatedEntityResponse{
		ID:                 id,
		EntityType:         entityType,
		ActivityType:       activityType,
		Name:               name,
		CountryID:          int64ToPointer(countryID),
		CountryName:        textToPointer(countryName),
		LegalDocumentID:    int64ToPointer(legalDocumentID),
		LegalDocumentTitle: textToPointer(legalDocumentTitle),
		DateOfBirth:        dateToPointer(dateOfBirth),
		PlaceOfBirth:       textToPointer(placeOfBirth),
		IdentificationType: textToPointer(identificationType),
		IdentificationNo:   textToPointer(identificationNo),
		Address:            textToPointer(address),
		Reason:             textToPointer(reason),
		DesignatedDate:     dateToPointer(designatedDate),
		DelistedDate:       dateToPointer(delistedDate),
		Status:             status,
		Aliases:            aliases,
		CreatedAt:          createdAt.Time,
		UpdatedAt:          updatedAt.Time,
	}
}

// Lấy danh sách aliases của một đối tượng.
func (repo *DesignatedEntityRepository) getAliases(
	ctx context.Context,
	queries *db.Queries,
	entityID int64,
) ([]string, error) {
	rows, err := queries.ListDesignatedEntityAliases(ctx, entityID)
	if err != nil {
		return nil, err
	}

	aliases := make([]string, 0, len(rows))
	for _, row := range rows {
		aliases = append(aliases, row.Alias)
	}

	return aliases, nil
}

// Chuyển dữ liệu aliases thành các bản ghi trong database.
func (repo *DesignatedEntityRepository) createAliases(
	ctx context.Context,
	queries *db.Queries,
	entityID int64,
	aliases []string,
) error {
	for _, alias := range aliases {
		alias = strings.TrimSpace(alias)
		if alias == "" {
			continue
		}

		_, err := queries.CreateDesignatedEntityAlias(
			ctx,
			db.CreateDesignatedEntityAliasParams{
				DesignatedEntityID: entityID,
				Alias:              alias,
			},
		)
		if err != nil {
			return err
		}
	}

	return nil
}

// ==========================================
// LIST DESIGNATED ENTITIES
// ==========================================

func (repo *DesignatedEntityRepository) List(
	ctx context.Context,
	search string,
	entityType string,
	activityType string,
	status string,
	countryID int64,
	pageSize int32,
	offset int32,
) ([]models.DesignatedEntityResponse, error) {
	rows, err := repo.queries.ListDesignatedEntities(
		ctx,
		db.ListDesignatedEntitiesParams{
			Search:       search,
			EntityType:   entityType,
			ActivityType: activityType,
			Status:       status,
			CountryID:    countryID,
			PageSize:     pageSize,
			RowOffset:    offset,
		},
	)
	if err != nil {
		return nil, err
	}

	result := make([]models.DesignatedEntityResponse, 0, len(rows))

	for _, row := range rows {
		aliases, err := repo.getAliases(ctx, repo.queries, row.ID)
		if err != nil {
			return nil, err
		}

		result = append(result, toDesignatedEntityResponse(
			row.ID,
			row.EntityType,
			row.ActivityType,
			row.Name,
			row.CountryID,
			row.CountryName,
			row.LegalDocumentID,
			row.LegalDocumentTitle,
			row.DateOfBirth,
			row.PlaceOfBirth,
			row.IdentificationType,
			row.IdentificationNo,
			row.Address,
			row.Reason,
			row.DesignatedDate,
			row.DelistedDate,
			row.Status,
			row.CreatedAt,
			row.UpdatedAt,
			aliases,
		))
	}

	return result, nil
}

// Đếm tổng số đối tượng theo điều kiện lọc.
func (repo *DesignatedEntityRepository) Count(
	ctx context.Context,
	search string,
	entityType string,
	activityType string,
	status string,
	countryID int64,
) (int64, error) {
	return repo.queries.CountDesignatedEntities(
		ctx,
		db.CountDesignatedEntitiesParams{
			Search:       search,
			EntityType:   entityType,
			ActivityType: activityType,
			Status:       status,
			CountryID:    countryID,
		},
	)
}

// ==========================================
// GET DESIGNATED ENTITY BY ID
// ==========================================

func (repo *DesignatedEntityRepository) GetByID(
	ctx context.Context,
	id int64,
) (models.DesignatedEntityResponse, error) {
	row, err := repo.queries.GetDesignatedEntityByID(ctx, id)
	if err != nil {
		return models.DesignatedEntityResponse{}, err
	}

	aliases, err := repo.getAliases(ctx, repo.queries, id)
	if err != nil {
		return models.DesignatedEntityResponse{}, err
	}

	return toDesignatedEntityResponse(
		row.ID,
		row.EntityType,
		row.ActivityType,
		row.Name,
		row.CountryID,
		row.CountryName,
		row.LegalDocumentID,
		row.LegalDocumentTitle,
		row.DateOfBirth,
		row.PlaceOfBirth,
		row.IdentificationType,
		row.IdentificationNo,
		row.Address,
		row.Reason,
		row.DesignatedDate,
		row.DelistedDate,
		row.Status,
		row.CreatedAt,
		row.UpdatedAt,
		aliases,
	), nil
}

// ==========================================
// CREATE DESIGNATED ENTITY
// ==========================================

func (repo *DesignatedEntityRepository) Create(
	ctx context.Context,
	input models.CreateDesignatedEntityRequest,
	createdBy *int64,
) (*models.DesignatedEntityResponse, error) {
	// 1. Convert dữ liệu nullable.
	countryID := nullableInt64(input.CountryID)
	legalDocumentID := nullableInt64(input.LegalDocumentID)

	placeOfBirth := nullableText(input.PlaceOfBirth)
	identificationType := nullableText(input.IdentificationType)
	identificationNo := nullableText(input.IdentificationNo)
	address := nullableText(input.Address)
	reason := nullableText(input.Reason)

	dateOfBirth, err := nullableDate(input.DateOfBirth)
	if err != nil {
		return nil, fmt.Errorf("invalid date_of_birth: %w", err)
	}

	designatedDate, err := nullableDate(input.DesignatedDate)
	if err != nil {
		return nil, fmt.Errorf("invalid designated_date: %w", err)
	}

	delistedDate, err := nullableDate(input.DelistedDate)
	if err != nil {
		return nil, fmt.Errorf("invalid delisted_date: %w", err)
	}

	// 2. Bắt đầu transaction.
	tx, err := repo.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	queries := repo.queries.WithTx(tx)

	// 3. Tạo designated entity.
	created, err := queries.CreateDesignatedEntity(
		ctx,
		db.CreateDesignatedEntityParams{
			EntityType:         input.EntityType,
			ActivityType:       input.ActivityType,
			Name:               input.Name,
			CountryID:          countryID,
			LegalDocumentID:    legalDocumentID,
			DateOfBirth:        dateOfBirth,
			PlaceOfBirth:       placeOfBirth,
			IdentificationType: identificationType,
			IdentificationNo:   identificationNo,
			Address:            address,
			Reason:             reason,
			DesignatedDate:     designatedDate,
			DelistedDate:       delistedDate,
			Status:             input.Status,
			CreatedBy:          nullableInt64(createdBy),
		},
	)
	if err != nil {
		return nil, err
	}

	// 4. Tạo aliases.
	if err := repo.createAliases(ctx, queries, created.ID, input.Aliases); err != nil {
		return nil, err
	}

	// 5. Lấy dữ liệu vừa tạo.
	row, err := queries.GetDesignatedEntityByID(ctx, created.ID)
	if err != nil {
		return nil, err
	}

	aliases, err := repo.getAliases(ctx, queries, created.ID)
	if err != nil {
		return nil, err
	}

	response := toDesignatedEntityResponse(
		row.ID,
		row.EntityType,
		row.ActivityType,
		row.Name,
		row.CountryID,
		row.CountryName,
		row.LegalDocumentID,
		row.LegalDocumentTitle,
		row.DateOfBirth,
		row.PlaceOfBirth,
		row.IdentificationType,
		row.IdentificationNo,
		row.Address,
		row.Reason,
		row.DesignatedDate,
		row.DelistedDate,
		row.Status,
		row.CreatedAt,
		row.UpdatedAt,
		aliases,
	)

	// 6. Commit transaction.
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &response, nil
}

// ==========================================
// UPDATE DESIGNATED ENTITY
// ==========================================

func (repo *DesignatedEntityRepository) Update(
	ctx context.Context,
	id int64,
	input models.UpdateDesignatedEntityRequest,
	updatedBy *int64,
) (*models.DesignatedEntityResponse, error) {
	// 1. Convert dữ liệu nullable.
	countryID := nullableInt64(input.CountryID)
	legalDocumentID := nullableInt64(input.LegalDocumentID)

	placeOfBirth := nullableText(input.PlaceOfBirth)
	identificationType := nullableText(input.IdentificationType)
	identificationNo := nullableText(input.IdentificationNo)
	address := nullableText(input.Address)
	reason := nullableText(input.Reason)

	dateOfBirth, err := nullableDate(input.DateOfBirth)
	if err != nil {
		return nil, fmt.Errorf("invalid date_of_birth: %w", err)
	}

	designatedDate, err := nullableDate(input.DesignatedDate)
	if err != nil {
		return nil, fmt.Errorf("invalid designated_date: %w", err)
	}

	delistedDate, err := nullableDate(input.DelistedDate)
	if err != nil {
		return nil, fmt.Errorf("invalid delisted_date: %w", err)
	}

	// 2. Bắt đầu transaction.
	tx, err := repo.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	queries := repo.queries.WithTx(tx)

	// 3. Khóa bản ghi cần cập nhật.
	_, err = queries.GetDesignatedEntityForUpdate(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("designated entity not found: %w", err)
	}

	// 4. Cập nhật designated entity.
	_, err = queries.UpdateDesignatedEntity(
		ctx,
		db.UpdateDesignatedEntityParams{
			EntityType:         input.EntityType,
			ActivityType:       input.ActivityType,
			Name:               input.Name,
			CountryID:          countryID,
			LegalDocumentID:    legalDocumentID,
			DateOfBirth:        dateOfBirth,
			PlaceOfBirth:       placeOfBirth,
			IdentificationType: identificationType,
			IdentificationNo:   identificationNo,
			Address:            address,
			Reason:             reason,
			DesignatedDate:     designatedDate,
			DelistedDate:       delistedDate,
			Status:             input.Status,
			UpdatedBy:          nullableInt64(updatedBy),
			ID:                 id,
		},
	)
	if err != nil {
		return nil, err
	}

	// 5. Thay thế toàn bộ aliases cũ bằng danh sách mới.
	if err := queries.DeleteDesignatedEntityAliases(ctx, id); err != nil {
		return nil, err
	}

	if err := repo.createAliases(ctx, queries, id, input.Aliases); err != nil {
		return nil, err
	}

	// 6. Lấy dữ liệu sau cập nhật.
	row, err := queries.GetDesignatedEntityByID(ctx, id)
	if err != nil {
		return nil, err
	}

	aliases, err := repo.getAliases(ctx, queries, id)
	if err != nil {
		return nil, err
	}

	response := toDesignatedEntityResponse(
		row.ID,
		row.EntityType,
		row.ActivityType,
		row.Name,
		row.CountryID,
		row.CountryName,
		row.LegalDocumentID,
		row.LegalDocumentTitle,
		row.DateOfBirth,
		row.PlaceOfBirth,
		row.IdentificationType,
		row.IdentificationNo,
		row.Address,
		row.Reason,
		row.DesignatedDate,
		row.DelistedDate,
		row.Status,
		row.CreatedAt,
		row.UpdatedAt,
		aliases,
	)

	// 7. Commit transaction.
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &response, nil
}

// ==========================================
// DELETE DESIGNATED ENTITY (SOFT DELETE)
// ==========================================

func (repo *DesignatedEntityRepository) Delete(
	ctx context.Context,
	id int64,
	updatedBy *int64,
) error {
	// 1. Bắt đầu transaction.
	tx, err := repo.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	queries := repo.queries.WithTx(tx)

	// 2. Khóa bản ghi cần xóa.
	_, err = queries.GetDesignatedEntityForUpdate(ctx, id)
	if err != nil {
		return fmt.Errorf("designated entity not found: %w", err)
	}

	// 3. Thực hiện soft delete.
	rowsAffected, err := queries.SoftDeleteDesignatedEntity(
		ctx,
		db.SoftDeleteDesignatedEntityParams{
			UpdatedBy: nullableInt64(updatedBy),
			ID:        id,
		},
	)
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("designated entity not found")
	}

	// 4. Commit transaction.
	if err := tx.Commit(ctx); err != nil {
		return err
	}

	return nil
}

// Đảm bảo time được sử dụng trong file khi xử lý kiểu ngày tháng.
var _ = time.Time{}
