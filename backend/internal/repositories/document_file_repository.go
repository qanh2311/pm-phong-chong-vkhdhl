package repositories

import (
	"context"

	"example.com/pm-phong-chong-vkhdhl/backend/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5"
)

type DocumentFileRepository struct {
	pool *pgxpool.Pool
}

func NewDocumentFileRepository(
	pool *pgxpool.Pool,
) *DocumentFileRepository {
	return &DocumentFileRepository{pool: pool}
}

// Kiểm tra tài liệu có tồn tại không.
func (repo *DocumentFileRepository) DocumentExists(
	ctx context.Context,
	documentID int64,
) (bool, error) {
	var exists bool

	err := repo.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM documents WHERE id = $1)`,
		documentID,
	).Scan(&exists)

	return exists, err
}

// GET: Lấy danh sách file đang sử dụng.
func (repo *DocumentFileRepository) List(
	ctx context.Context,
	documentID int64,
) ([]models.DocumentFileResponse, error) {
	rows, err := repo.pool.Query(ctx, `
		SELECT id, document_id, original_name,
		       mime_type, size_bytes, status, created_at
		FROM document_files
		WHERE document_id = $1 AND status = 'active'
		ORDER BY id DESC
	`, documentID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []models.DocumentFileResponse{}

	for rows.Next() {
		var f models.DocumentFileResponse

		err := rows.Scan(
			&f.ID, &f.DocumentID, &f.OriginalName,
			&f.MimeType, &f.SizeBytes, &f.Status, &f.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		result = append(result, f)
	}

	return result, rows.Err()
}

// POST: Lưu thông tin file vào database.
func (repo *DocumentFileRepository) Create(
	ctx context.Context,
	documentID int64,
	name string,
	storagePath string,
	mimeType string,
	size int64,
) (models.DocumentFileResponse, error) {
	var f models.DocumentFileResponse

	err := repo.pool.QueryRow(ctx, `
		INSERT INTO document_files (
			document_id, original_name, storage_path,
			mime_type, size_bytes
		)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, document_id, original_name,
		          mime_type, size_bytes, status, created_at
	`, documentID, name, storagePath, mimeType, size).Scan(
		&f.ID, &f.DocumentID, &f.OriginalName,
		&f.MimeType, &f.SizeBytes, &f.Status, &f.CreatedAt,
	)

	return f, err
}

// GET: Lấy thông tin file để xem hoặc tải xuống.
func (repo *DocumentFileRepository) Get(
	ctx context.Context,
	fileID int64,
) (models.StoredDocumentFile, error) {
	var f models.StoredDocumentFile

	err := repo.pool.QueryRow(ctx, `
		SELECT id, document_id, original_name,
		       storage_path, mime_type, size_bytes,
		       status, created_at
		FROM document_files
		WHERE id = $1 AND status = 'active'
	`, fileID).Scan(
		&f.ID, &f.DocumentID, &f.OriginalName,
		&f.StoragePath, &f.MimeType, &f.SizeBytes,
		&f.Status, &f.CreatedAt,
	)

	return f, err
}


func (repo *DocumentFileRepository) Delete(
    ctx context.Context,
    fileID int64,
) error {
    result, err := repo.pool.Exec(
        ctx,
        `DELETE FROM document_files WHERE id = $1`,
        fileID,
    )
    if err != nil {
        return err
    }

    if result.RowsAffected() == 0 {
        return pgx.ErrNoRows
    }

    return nil
}
