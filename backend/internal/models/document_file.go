package models

import "time"

// Dữ liệu API trả về cho React.
type DocumentFileResponse struct {
	ID           int64     `json:"id"`
	DocumentID   int64     `json:"document_id"`
	OriginalName string    `json:"original_name"`
	MimeType     string    `json:"mime_type"`
	SizeBytes    int64     `json:"size_bytes"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
}

// Dữ liệu nội bộ để backend đọc file.
// Không trả StoragePath cho React.
type StoredDocumentFile struct {
	DocumentFileResponse
	StoragePath string `json:"-"`
}
