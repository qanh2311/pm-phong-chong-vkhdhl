package models

// =====================================
// UC5: NHÓM HÀNG HÓA LƯỠNG DỤNG
// =====================================

// Dữ liệu nhận từ Frontend khi thêm hoặc sửa.
type DualUseGroupRequest struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
	IsActive    bool   `json:"is_active"`
}
