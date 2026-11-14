
package models

// Dữ liệu React gửi lên khi thêm loại tài liệu.
type CreateDocumentTypeRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// Dữ liệu Backend trả về React.
type DocumentTypeResponse struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
}
