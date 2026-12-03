package models

// Dữ liệu React gửi lên khi thêm hoặc cập nhật loại văn bản.
type CreateLegalDocTypeRequest struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
	IsActive    bool   `json:"is_active"`
}

// Dữ liệu Backend trả về React.
type LegalDocTypeResponse struct {
	ID          int64   `json:"id"`
	Code        string  `json:"code"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	IsActive    bool    `json:"is_active"`
}
