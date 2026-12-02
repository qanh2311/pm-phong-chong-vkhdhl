package repositories

import (
	"context"
	"fmt"
	"time"

	"example.com/pm-phong-chong-vkhdhl/backend/internal/db"
	"example.com/pm-phong-chong-vkhdhl/backend/internal/models"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type LegalDocumentRepository struct {
	queries *db.Queries
	pool    *pgxpool.Pool
}

func NewLegalDocumentRepository(
	queries *db.Queries,
	pool *pgxpool.Pool,
) *LegalDocumentRepository {
	return &LegalDocumentRepository{
		queries: queries,
		pool:    pool,
	}
}

// ==========================================
// DATA CONVERSION
// ==========================================

func nullableInt64(value *int64) pgtype.Int8 {
	return pgtype.Int8{
		Int64: valueOrZero(value),
		Valid: value != nil,
	}
}

func nullableText(value *string) pgtype.Text {
	return pgtype.Text{
		String: valueOrEmpty(value),
		Valid:  value != nil,
	}
}

func nullableDate(value *string) (pgtype.Date, error) {
	if value == nil || *value == "" {
		return pgtype.Date{}, nil
	}

	parsed, err := time.Parse("2006-01-02", *value)
	if err != nil {
		return pgtype.Date{}, err
	}

	return pgtype.Date{
		Time:  parsed,
		Valid: true,
	}, nil
}

func dateToPointer(value pgtype.Date) *time.Time {
	if !value.Valid {
		return nil
	}

	result := value.Time
	return &result
}

func textToPointer(value pgtype.Text) *string {
	if !value.Valid {
		return nil
	}

	result := value.String
	return &result
}

func int64ToPointer(value pgtype.Int8) *int64 {
	if !value.Valid {
		return nil
	}

	result := value.Int64
	return &result
}

// ==========================================
// RESPONSE MAPPING
// ==========================================

func toLegalDocumentResponse(
	id int64,
	scope string,
	legalDocTypeID int64,
	legalDocTypeName string,
	issuingAuthorityID pgtype.Int8,
	issuingAuthorityName pgtype.Text,
	countryID pgtype.Int8,
	countryName pgtype.Text,
	documentNumber pgtype.Text,
	title string,
	summary pgtype.Text,
	issuedDate pgtype.Date,
	effectiveDate pgtype.Date,
	expiryDate pgtype.Date,
	status string,
	createdAt pgtype.Timestamptz,
	updatedAt pgtype.Timestamptz,
) models.LegalDocumentResponse {
	return models.LegalDocumentResponse{
		ID:                   id,
		Scope:                scope,
		LegalDocTypeID:       legalDocTypeID,
		LegalDocTypeName:     legalDocTypeName,
		IssuingAuthorityID:   int64ToPointer(issuingAuthorityID),
		IssuingAuthorityName: textToPointer(issuingAuthorityName),
		CountryID:            int64ToPointer(countryID),
		CountryName:          textToPointer(countryName),
		DocumentNumber:       textToPointer(documentNumber),
		Title:                title,
		Summary:              textToPointer(summary),
		IssuedDate:           dateToPointer(issuedDate),
		EffectiveDate:        dateToPointer(effectiveDate),
		ExpiryDate:           dateToPointer(expiryDate),
		Status:               status,
		CreatedAt:            createdAt.Time,
		UpdatedAt:            updatedAt.Time,
	}
}

// ==========================================
// LIST LEGAL DOCUMENTS
// ==========================================

func (repo *LegalDocumentRepository) List(
	ctx context.Context,
	search string,
	scope string,
	status string,
	legalDocTypeID int64,
	issuingAuthorityID int64,
	countryID int64,
	pageSize int32,
	offset int32,
) ([]models.LegalDocumentResponse, error) {

	rows, err := repo.queries.ListLegalDocuments(
		ctx,
		db.ListLegalDocumentsParams{
			Search:             search,
			Scope:              scope,
			Status:             status,
			LegalDocTypeID:     legalDocTypeID,
			IssuingAuthorityID: issuingAuthorityID,
			CountryID:          countryID,
			PageSize:           pageSize,
			RowOffset:          offset,
		},
	)

	if err != nil {
		return nil, err
	}

	result := make([]models.LegalDocumentResponse, 0, len(rows))

	for _, row := range rows {
		result = append(result, toLegalDocumentResponse(
			row.ID,
			row.Scope,
			row.LegalDocTypeID,
			row.LegalDocTypeName,
			row.IssuingAuthorityID,
			row.IssuingAuthorityName,
			row.CountryID,
			row.CountryName,
			row.DocumentNumber,
			row.Title,
			row.Summary,
			row.IssuedDate,
			row.EffectiveDate,
			row.ExpiryDate,
			row.Status,
			row.CreatedAt,
			row.UpdatedAt,
		))
	}

	return result, nil
}

func (repo *LegalDocumentRepository) Count(
	ctx context.Context,
	search string,
	scope string,
	status string,
	legalDocTypeID int64,
	issuingAuthorityID int64,
	countryID int64,
) (int64, error) {
	return repo.queries.CountLegalDocuments(ctx, db.CountLegalDocumentsParams{
		Search:             search,
		Scope:              scope,
		Status:             status,
		LegalDocTypeID:     legalDocTypeID,
		IssuingAuthorityID: issuingAuthorityID,
		CountryID:          countryID,
	})
}

// ==========================================
// GET LEGAL DOCUMENT BY ID
// ==========================================

func (repo *LegalDocumentRepository) GetByID(
	ctx context.Context,
	id int64,
) (models.LegalDocumentResponse, error) {

	row, err := repo.queries.GetLegalDocumentByID(ctx, id)

	if err != nil {
		return models.LegalDocumentResponse{}, err
	}

	return toLegalDocumentResponse(
		row.ID,
		row.Scope,
		row.LegalDocTypeID,
		row.LegalDocTypeName,
		row.IssuingAuthorityID,
		row.IssuingAuthorityName,
		row.CountryID,
		row.CountryName,
		row.DocumentNumber,
		row.Title,
		row.Summary,
		row.IssuedDate,
		row.EffectiveDate,
		row.ExpiryDate,
		row.Status,
		row.CreatedAt,
		row.UpdatedAt,
	), nil
}

func (repo *LegalDocumentRepository) Create(
	ctx context.Context,
	input models.CreateLegalDocumentRequest,
	createdBy *int64,
) (*models.LegalDocumentResponse, error) {
	// 1. Validate dữ liệu bắt buộc
	if input.Scope == models.LegalDocumentScopeForeign && input.CountryID == nil {
		return nil, fmt.Errorf("country_id is required for foreign legal documents")
	}

	// 2. Convert dữ liệu sang kiểu PostgreSQL
	issuingAuthorityID := nullableInt64(input.IssuingAuthorityID)
	countryID := nullableInt64(input.CountryID)
	documentNumber := nullableText(input.DocumentNumber)
	summary := nullableText(input.Summary)

	issuedDate, err := nullableDate(input.IssuedDate)
	if err != nil {
		return nil, fmt.Errorf("invalid issued_date: %w", err)
	}

	effectiveDate, err := nullableDate(input.EffectiveDate)
	if err != nil {
		return nil, fmt.Errorf("invalid effective_date: %w", err)
	}

	expiryDate, err := nullableDate(input.ExpiryDate)
	if err != nil {
		return nil, fmt.Errorf("invalid expiry_date: %w", err)
	}

	// 3. Bắt đầu transaction
	tx, err := repo.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	queries := repo.queries.WithTx(tx)

	// 4. Kiểm tra Legal Document Type
	_, err = queries.LockLegalDocTypeForDocument(ctx, input.LegalDocTypeID)
	if err != nil {
		return nil, fmt.Errorf("legal document type not found: %w", err)
	}

	// 5. Kiểm tra Issuing Authority nếu có
	if input.IssuingAuthorityID != nil {
		_, err = queries.LockIssuingAuthorityForDocument(
			ctx,
			*input.IssuingAuthorityID,
		)
		if err != nil {
			return nil, fmt.Errorf("issuing authority not found: %w", err)
		}
	}

	// 6. Kiểm tra Country nếu có
	if input.CountryID != nil {
		_, err = queries.LockCountryForLegalDocument(ctx, *input.CountryID)
		if err != nil {
			return nil, fmt.Errorf("country not found: %w", err)
		}
	}

	// 7. Tạo Legal Document
	id, err := queries.CreateLegalDocument(ctx, db.CreateLegalDocumentParams{
		Scope:              input.Scope,
		LegalDocTypeID:     input.LegalDocTypeID,
		IssuingAuthorityID: issuingAuthorityID,
		CountryID:          countryID,
		DocumentNumber:     documentNumber,
		Title:              input.Title,
		Summary:            summary,
		IssuedDate:         issuedDate,
		EffectiveDate:      effectiveDate,
		ExpiryDate:         expiryDate,
		Status:             input.Status,
		CreatedBy:          nullableInt64(createdBy),
	})
	if err != nil {
		return nil, err
	}

	// 8. Lấy dữ liệu vừa tạo
	row, err := queries.GetLegalDocumentByID(ctx, id)
	if err != nil {
		return nil, err
	}

	response := toLegalDocumentResponse(
		row.ID,
		row.Scope,
		row.LegalDocTypeID,
		row.LegalDocTypeName,
		row.IssuingAuthorityID,
		row.IssuingAuthorityName,
		row.CountryID,
		row.CountryName,
		row.DocumentNumber,
		row.Title,
		row.Summary,
		row.IssuedDate,
		row.EffectiveDate,
		row.ExpiryDate,
		row.Status,
		row.CreatedAt,
		row.UpdatedAt,
	)

	// 9. Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &response, nil
}

// ==========================================
// UPDATE LEGAL DOCUMENT
// ==========================================

func (repo *LegalDocumentRepository) Update(
	ctx context.Context,
	id int64,
	input models.UpdateLegalDocumentRequest,
	updatedBy *int64,
) (*models.LegalDocumentResponse, error) {

	// 1. Validate dữ liệu
	if input.Scope == models.LegalDocumentScopeForeign && input.CountryID == nil {
		return nil, fmt.Errorf("country_id is required for foreign legal documents")
	}

	// 2. Convert dữ liệu
	issuingAuthorityID := nullableInt64(input.IssuingAuthorityID)
	countryID := nullableInt64(input.CountryID)
	documentNumber := nullableText(input.DocumentNumber)
	summary := nullableText(input.Summary)

	issuedDate, err := nullableDate(input.IssuedDate)
	if err != nil {
		return nil, fmt.Errorf("invalid issued_date: %w", err)
	}

	effectiveDate, err := nullableDate(input.EffectiveDate)
	if err != nil {
		return nil, fmt.Errorf("invalid effective_date: %w", err)
	}

	expiryDate, err := nullableDate(input.ExpiryDate)
	if err != nil {
		return nil, fmt.Errorf("invalid expiry_date: %w", err)
	}

	// 3. Bắt đầu transaction
	tx, err := repo.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	queries := repo.queries.WithTx(tx)

	// 4. Khóa Legal Document hiện tại
	_, err = queries.GetLegalDocumentForUpdate(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("legal document not found: %w", err)
	}

	// 5. Kiểm tra Legal Document Type
	_, err = queries.LockLegalDocTypeForDocument(ctx, input.LegalDocTypeID)
	if err != nil {
		return nil, fmt.Errorf("legal document type not found: %w", err)
	}

	// 6. Kiểm tra Issuing Authority nếu có
	if input.IssuingAuthorityID != nil {
		_, err = queries.LockIssuingAuthorityForDocument(
			ctx,
			*input.IssuingAuthorityID,
		)
		if err != nil {
			return nil, fmt.Errorf("issuing authority not found: %w", err)
		}
	}

	// 7. Kiểm tra Country nếu có
	if input.CountryID != nil {
		_, err = queries.LockCountryForLegalDocument(ctx, *input.CountryID)
		if err != nil {
			return nil, fmt.Errorf("country not found: %w", err)
		}
	}

	// 8. Cập nhật Legal Document
	_, err = queries.UpdateLegalDocument(ctx, db.UpdateLegalDocumentParams{
		Scope:              input.Scope,
		LegalDocTypeID:     input.LegalDocTypeID,
		IssuingAuthorityID: issuingAuthorityID,
		CountryID:          countryID,
		DocumentNumber:     documentNumber,
		Title:              input.Title,
		Summary:            summary,
		IssuedDate:         issuedDate,
		EffectiveDate:      effectiveDate,
		ExpiryDate:         expiryDate,
		Status:             input.Status,
		UpdatedBy:          nullableInt64(updatedBy),
		ID:                 id,
	})
	if err != nil {
		return nil, err
	}

	// 9. Lấy dữ liệu sau khi cập nhật
	row, err := queries.GetLegalDocumentByID(ctx, id)
	if err != nil {
		return nil, err
	}

	response := toLegalDocumentResponse(
		row.ID,
		row.Scope,
		row.LegalDocTypeID,
		row.LegalDocTypeName,
		row.IssuingAuthorityID,
		row.IssuingAuthorityName,
		row.CountryID,
		row.CountryName,
		row.DocumentNumber,
		row.Title,
		row.Summary,
		row.IssuedDate,
		row.EffectiveDate,
		row.ExpiryDate,
		row.Status,
		row.CreatedAt,
		row.UpdatedAt,
	)

	// 10. Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &response, nil
}

// ==========================================
// DELETE LEGAL DOCUMENT (SOFT DELETE)
// ==========================================

func (repo *LegalDocumentRepository) Delete(
	ctx context.Context,
	id int64,
	updatedBy *int64,
) error {

	// 1. Bắt đầu transaction
	tx, err := repo.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	queries := repo.queries.WithTx(tx)

	// 2. Khóa Legal Document cần xóa
	_, err = queries.GetLegalDocumentForUpdate(ctx, id)
	if err != nil {
		return fmt.Errorf("legal document not found: %w", err)
	}

	// 3. Thực hiện soft delete
	rowsAffected, err := queries.SoftDeleteLegalDocument(
		ctx,
		db.SoftDeleteLegalDocumentParams{
			UpdatedBy: nullableInt64(updatedBy),
			ID:        id,
		},
	)
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("legal document not found")
	}

	// 4. Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return err
	}

	return nil
}
