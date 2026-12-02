package repositories

import (
	"context"

	"example.com/pm-phong-chong-vkhdhl/backend/internal/db"
	"example.com/pm-phong-chong-vkhdhl/backend/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type LegalDocumentFileRepository struct {
	queries *db.Queries
	pool    *pgxpool.Pool
}

func NewLegalDocumentFileRepository(
	queries *db.Queries,
	pool *pgxpool.Pool,
) *LegalDocumentFileRepository {
	return &LegalDocumentFileRepository{
		queries: queries,
		pool:    pool,
	}
}

// Chuyển nullable PostgreSQL ID thành pointer.
func legalFileInt64Pointer(value pgtype.Int8) *int64 {
	if !value.Valid {
		return nil
	}

	result := value.Int64
	return &result
}

// Kiểm tra Legal Document có tồn tại và chưa bị xóa.
func (repo *LegalDocumentFileRepository) DocumentExists(
	ctx context.Context,
	documentID int64,
) (bool, error) {
	_, err := repo.queries.GetLegalDocumentForFile(ctx, documentID)

	if err == nil {
		return true, nil
	}

	if err == pgx.ErrNoRows {
		return false, nil
	}

	return false, err
}

// Lấy danh sách file đang hoạt động của Legal Document.
func (repo *LegalDocumentFileRepository) List(
	ctx context.Context,
	documentID int64,
) ([]models.LegalDocumentFileResponse, error) {
	rows, err := repo.queries.ListLegalDocumentFiles(
		ctx,
		documentID,
	)
	if err != nil {
		return nil, err
	}

	result := make(
		[]models.LegalDocumentFileResponse,
		0,
		len(rows),
	)

	for _, row := range rows {
		result = append(result, models.LegalDocumentFileResponse{
			ID:              row.ID,
			LegalDocumentID: row.LegalDocumentID,
			OriginalName:    row.OriginalName,
			MimeType:        row.MimeType,
			SizeBytes:       row.SizeBytes,
			Status:          row.Status,
			ReplacesFileID:  legalFileInt64Pointer(row.ReplacesFileID),
			UploadedBy:      legalFileInt64Pointer(row.UploadedBy),
			CreatedAt:       row.CreatedAt.Time,
		})
	}

	return result, nil
}

// Lưu metadata file sau khi upload.
func (repo *LegalDocumentFileRepository) Create(
	ctx context.Context,
	documentID int64,
	name string,
	storagePath string,
	mimeType string,
	size int64,
	uploadedBy *int64,
) (models.LegalDocumentFileResponse, error) {
	var result models.LegalDocumentFileResponse

	tx, err := repo.pool.Begin(ctx)
	if err != nil {
		return result, err
	}
	defer tx.Rollback(ctx)

	queries := repo.queries.WithTx(tx)

	// Khóa Legal Document trong lúc upload.
	_, err = queries.GetLegalDocumentForFile(ctx, documentID)
	if err != nil {
		return result, err
	}

	uploadedByValue := pgtype.Int8{
		Int64: 0,
		Valid: uploadedBy != nil,
	}
	if uploadedBy != nil {
		uploadedByValue.Int64 = *uploadedBy
	}

	row, err := queries.CreateLegalDocumentFile(
		ctx,
		db.CreateLegalDocumentFileParams{
			LegalDocumentID: documentID,
			OriginalName:    name,
			StoragePath:     storagePath,
			MimeType:        mimeType,
			SizeBytes:       size,
			UploadedBy:      uploadedByValue,
		},
	)
	if err != nil {
		return result, err
	}

	result = models.LegalDocumentFileResponse{
		ID:              row.ID,
		LegalDocumentID: row.LegalDocumentID,
		OriginalName:    row.OriginalName,
		MimeType:        row.MimeType,
		SizeBytes:       row.SizeBytes,
		Status:          row.Status,
		ReplacesFileID:  legalFileInt64Pointer(row.ReplacesFileID),
		UploadedBy:      legalFileInt64Pointer(row.UploadedBy),
		CreatedAt:       row.CreatedAt.Time,
	}

	if err := tx.Commit(ctx); err != nil {
		return result, err
	}

	return result, nil
}

// Lấy thông tin file để xem hoặc tải xuống.
func (repo *LegalDocumentFileRepository) Get(
	ctx context.Context,
	fileID int64,
) (models.StoredLegalDocumentFile, error) {
	row, err := repo.queries.GetLegalDocumentFileByID(
		ctx,
		fileID,
	)
	if err != nil {
		return models.StoredLegalDocumentFile{}, err
	}

	return models.StoredLegalDocumentFile{
		LegalDocumentFileResponse: models.LegalDocumentFileResponse{
			ID:              row.ID,
			LegalDocumentID: row.LegalDocumentID,
			OriginalName:    row.OriginalName,
			MimeType:        row.MimeType,
			SizeBytes:       row.SizeBytes,
			Status:          row.Status,
			ReplacesFileID:  legalFileInt64Pointer(row.ReplacesFileID),
			UploadedBy:      legalFileInt64Pointer(row.UploadedBy),
			CreatedAt:       row.CreatedAt.Time,
		},
		StoragePath: row.StoragePath,
	}, nil
}

// Xóa mềm file.
func (repo *LegalDocumentFileRepository) Delete(
	ctx context.Context,
	fileID int64,
) error {
	rowsAffected, err := repo.queries.DeleteLegalDocumentFile(
		ctx,
		fileID,
	)
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

// Đánh dấu file cũ đã được thay thế.
func (repo *LegalDocumentFileRepository) MarkReplaced(
	ctx context.Context,
	fileID int64,
) error {
	rowsAffected, err := repo.queries.MarkLegalDocumentFileReplaced(
		ctx,
		fileID,
	)
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return pgx.ErrNoRows
	}

	return nil
}
