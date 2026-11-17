package models

// ==========================================
// UC1 - NHÓM PHÂN LOẠI VKHDHL
// ==========================================

// 1. Request: Dữ liệu client gửi lên khi thêm nhóm.
type CreateWMDGroupRequest struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
	SortOrder   int32  `json:"sort_order"`

	// Dùng con trỏ để phân biệt:
	// nil   = không gửi trường is_active
	// true  = đang sử dụng
	// false = ngừng sử dụng
	IsActive *bool `json:"is_active"`
}
