package models

// ==========================================
// UC2: MODEL QUẢN LÝ LOẠI VKHDHL
// ==========================================

// CreateWMDTypeRequest nhận dữ liệu JSON
// từ frontend khi thêm loại VKHDHL.
type CreateWMDTypeRequest struct {

	// 1. ID nhóm phân loại (khóa ngoại).
	GroupID int64 `json:"group_id"`

	// 2. Mã loại VKHDHL.
	Code string `json:"code"`

	// 3. Tên loại VKHDHL.
	Name string `json:"name"`

	// 4. Các tên gọi khác.
	OtherNames string `json:"other_names"`

	// 5. Thông tin giới thiệu.
	Info string `json:"info"`

	// 6. Đặc điểm.
	Characteristics string `json:"characteristics"`

	// 7. Trạng thái sử dụng.
	IsActive *bool `json:"is_active"`
}
