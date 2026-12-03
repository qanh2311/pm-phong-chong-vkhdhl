package models


// Dữ liệu React gửi lên khi thêm hoặc sửa tài liệu.
type CreateDocumentRequest struct {
	DocumentTypeID int64   `json:"document_type_id"`
	Title          string  `json:"title"`
	Description    string  `json:"description"`
	WMDTypeIDs     []int64 `json:"wmd_type_ids"`
}

// Dữ liệu Backend trả về React.
type DocumentResponse struct {
	ID             int64   `json:"id"`
	DocumentTypeID int64   `json:"document_type_id"`
	Title          string  `json:"title"`
	Description    *string `json:"description"`
	WMDTypeIDs     []int64 `json:"wmd_type_ids"`
}
