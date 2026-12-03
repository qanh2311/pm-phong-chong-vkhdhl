package models

// Dữ liệu React gửi lên khi thêm hoặc cập nhật cơ quan ban hành.
type CreateIssuingAuthorityRequest struct {
	CountryID   *int64 `json:"country_id"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
	IsActive    bool   `json:"is_active"`
}

// Dữ liệu Backend trả về React.
type IssuingAuthorityResponse struct {
	ID          int64   `json:"id"`
	CountryID   *int64  `json:"country_id"`
	CountryName *string `json:"country_name"`
	Code        string  `json:"code"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	IsActive    bool    `json:"is_active"`
}
