package models

import "time"

// Dữ liệu file trả về cho frontend.
type LegalDocumentFileResponse struct {
	ID              int64     `json:"id"`
	LegalDocumentID int64     `json:"legal_document_id"`
	OriginalName    string    `json:"original_name"`
	MimeType        string    `json:"mime_type"`
	SizeBytes       int64     `json:"size_bytes"`
	Status          string    `json:"status"`
	ReplacesFileID  *int64    `json:"replaces_file_id"`
	UploadedBy      *int64    `json:"uploaded_by"`
	CreatedAt       time.Time `json:"created_at"`
}

// Thông tin nội bộ để backend đọc file.
// Không trả StoragePath về frontend.
type StoredLegalDocumentFile struct {
	LegalDocumentFileResponse
	StoragePath string `json:"-"`
}
