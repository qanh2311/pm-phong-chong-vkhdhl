package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"errors"
	"example.com/pm-phong-chong-vkhdhl/backend/internal/repositories"
	"regexp"
	"strings"
	"unicode/utf8"

	"example.com/pm-phong-chong-vkhdhl/backend/internal/db"
	"example.com/pm-phong-chong-vkhdhl/backend/internal/models"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"strconv"

	"github.com/jackc/pgx/v5"
)

// ==========================================
// 1. HANDLER - NHẬN REQUEST TỪ CLIENT
// ==========================================

type WMDGroupHandler struct {
	repo *repositories.WMDGroupRepository
}

// ==========================================
// 2. CONSTRUCTOR - KHỞI TẠO HANDLER
// ==========================================

func NewWMDGroupHandler(
	repo *repositories.WMDGroupRepository,
) *WMDGroupHandler {
	return &WMDGroupHandler{
		repo: repo,
	}
}

// ==========================================
// 3. GET - LẤY DANH SÁCH NHÓM VKHDHL
// ==========================================

func (h *WMDGroupHandler) List(
	w http.ResponseWriter,
	r *http.Request,
) {
	search := strings.TrimSpace(searchQuery(r))
	if utf8.RuneCountInString(search) > 255 {
		http.Error(w, "Từ khóa tìm kiếm không được vượt quá 255 ký tự", http.StatusBadRequest)
		return
	}
	pagination, err := parsePagination(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	limit, offset := pagination.sqlLimitOffset()
	groups, err := h.repo.List(r.Context(), search, limit, offset)

	// 2. Xử lý nếu truy vấn thất bại.
	if err != nil {
		log.Printf("ListWMDGroups: %v", err)

		http.Error(
			w,
			"Có lỗi hệ thống, vui lòng thử lại",
			http.StatusInternalServerError,
		)
		return
	}

	total := int64(0)
	if !pagination.reference {
		total, err = h.repo.Count(r.Context(), search)
		if err != nil {
			log.Printf("CountWMDGroups: %v", err)
			http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
			return
		}
	}
	if err := writeListResponse(w, pagination, groups, total); err != nil {
		log.Printf("Encode WMD groups: %v", err)
	}
}

// ==========================================
// POST /api/wmd-groups
// THÊM NHÓM PHÂN LOẠI VKHDHL
// ==========================================

func (h *WMDGroupHandler) Create(
	w http.ResponseWriter,
	r *http.Request,
) {
	// 1. Khai báo biến nhận JSON từ client.
	var input models.CreateWMDGroupRequest

	if !decodeJSONBody(w, r, &input, 1<<20) {
		return
	}

	// 3. Chuẩn hóa dữ liệu.
	input.Code = strings.ToUpper(strings.TrimSpace(input.Code))
	input.Name = strings.TrimSpace(input.Name)
	input.Description = strings.TrimSpace(input.Description)

	// 4. Kiểm tra mã nhóm.
	validCode := regexp.MustCompile(`^[A-Z0-9_]{2,50}$`)

	if input.Code == "" {
		http.Error(w, "Mã nhóm không được để trống", http.StatusBadRequest)
		return
	}
	if !validCode.MatchString(input.Code) {
		http.Error(
			w,
			"Mã nhóm phải có từ 2 đến 50 ký tự A-Z, 0-9 hoặc _",
			http.StatusBadRequest,
		)
		return
	}

	// 5. Kiểm tra tên nhóm.
	nameLength := utf8.RuneCountInString(input.Name)

	if input.Name == "" {
		http.Error(w, "Tên nhóm không được để trống", http.StatusBadRequest)
		return
	}
	if nameLength < 2 || nameLength > 255 {
		http.Error(
			w,
			"Tên nhóm phải có từ 2 đến 255 ký tự",
			http.StatusBadRequest,
		)
		return
	}

	// 6. Kiểm tra thứ tự hiển thị.
	if input.SortOrder < 0 {
		http.Error(
			w,
			"Thứ tự hiển thị không được âm",
			http.StatusBadRequest,
		)
		return
	}

	// 7. Mặc định nhóm đang hoạt động.
	isActive := true

	if input.IsActive != nil {
		isActive = *input.IsActive
	}

	// 8. Chuyển dữ liệu sang kiểu sqlc yêu cầu.
	params := db.CreateWMDGroupParams{
		Code: input.Code,
		Name: input.Name,
		Description: pgtype.Text{
			String: input.Description,
			Valid:  input.Description != "",
		},
		SortOrder: input.SortOrder,
		IsActive:  isActive,
	}

	// 9. Gọi Repository để lưu PostgreSQL.
	created, err := h.repo.Create(r.Context(), params)

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case "23505":
				http.Error(
					w,
					"Mã nhóm đã tồn tại",
					http.StatusConflict,
				)
				return

			case "23514", "22001":
				http.Error(w, wmdGroupConstraintMessage(pgErr), http.StatusBadRequest)
				return
			}
		}

		log.Printf("CreateWMDGroup: %v", err)

		http.Error(
			w,
			"Có lỗi hệ thống, vui lòng thử lại",
			http.StatusInternalServerError,
		)
		return
	}

	// 10. Trả nhóm vừa tạo và HTTP 201.
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(created); err != nil {
		log.Printf("Encode created WMD group: %v", err)
	}
}

// ==========================================
// PUT /api/wmd-groups/{id}
// CẬP NHẬT NHÓM PHÂN LOẠI VKHDHL
// ==========================================

func (h *WMDGroupHandler) Update(
	w http.ResponseWriter,
	r *http.Request,
) {
	// 1. Lấy ID nhóm từ URL.
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)

	if err != nil || id <= 0 {
		http.Error(w, "ID không hợp lệ", http.StatusBadRequest)
		return
	}

	// 2. Nhận JSON từ client.
	var input models.CreateWMDGroupRequest

	if !decodeJSONBody(w, r, &input, 1<<20) {
		return
	}

	// 3. Chuẩn hóa dữ liệu.
	input.Code = strings.ToUpper(strings.TrimSpace(input.Code))
	input.Name = strings.TrimSpace(input.Name)
	input.Description = strings.TrimSpace(input.Description)

	// 4. Validate giống POST.
	validCode := regexp.MustCompile(`^[A-Z0-9_]{2,50}$`)

	if !validCode.MatchString(input.Code) {
		if input.Code == "" {
			http.Error(w, "Mã nhóm không được để trống", http.StatusBadRequest)
		} else {
			http.Error(w, "Mã nhóm phải có từ 2 đến 50 ký tự A-Z, 0-9 hoặc _", http.StatusBadRequest)
		}
		return
	}

	nameLength := utf8.RuneCountInString(input.Name)

	if input.Name == "" {
		http.Error(w, "Tên nhóm không được để trống", http.StatusBadRequest)
		return
	}
	if nameLength < 2 || nameLength > 255 {
		http.Error(w, "Tên nhóm phải có từ 2 đến 255 ký tự", http.StatusBadRequest)
		return
	}

	if input.SortOrder < 0 {
		http.Error(w, "Thứ tự không được âm", http.StatusBadRequest)
		return
	}

	// PUT yêu cầu gửi trạng thái rõ ràng.
	if input.IsActive == nil {
		http.Error(w, "Thiếu trạng thái is_active", http.StatusBadRequest)
		return
	}

	// 5. Chuyển Request sang tham số sqlc.
	params := db.UpdateWMDGroupParams{
		ID:        id,
		Code:      input.Code,
		Name:      input.Name,
		SortOrder: input.SortOrder,
		IsActive:  *input.IsActive,
		Description: pgtype.Text{
			String: input.Description,
			Valid:  input.Description != "",
		},
	}

	// 6. Gọi Repository để cập nhật PostgreSQL.
	updated, err := h.repo.Update(r.Context(), params)

	if writeWMDGroupUpdateError(w, err) {
		return
	}

	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "Không tìm thấy nhóm", http.StatusNotFound)
		return
	}

	var pgErr *pgconn.PgError

	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			http.Error(w, "Mã nhóm đã tồn tại", http.StatusConflict)
			return

		case "23514", "22001":
			http.Error(w, wmdGroupConstraintMessage(pgErr), http.StatusBadRequest)
			return
		}
	}

	if err != nil {
		log.Printf("UpdateWMDGroup: %v", err)
		http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
		return
	}

	// 7. Trả dữ liệu sau cập nhật.
	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(updated); err != nil {
		log.Printf("Encode updated WMD group: %v", err)
	}
}

func wmdGroupConstraintMessage(pgErr *pgconn.PgError) string {
	switch pgErr.Code {
	case "23514":
		switch pgErr.ConstraintName {
		case "chk_wmd_group_code":
			return "Mã nhóm phải có ít nhất 2 ký tự"
		case "chk_wmd_group_name":
			return "Tên nhóm phải có ít nhất 2 ký tự"
		}
	case "22001":
		switch pgErr.ColumnName {
		case "code":
			return "Mã nhóm không được vượt quá 50 ký tự"
		case "name":
			return "Tên nhóm không được vượt quá 255 ký tự"
		}
	}

	return "Dữ liệu nhóm không đáp ứng giới hạn lưu trữ"
}

func writeWMDGroupUpdateError(w http.ResponseWriter, err error) bool {
	if errors.Is(err, repositories.ErrWMDGroupHasActiveTypes) {
		http.Error(w, "Không thể ngừng sử dụng nhóm khi còn loại VKHDHL đang hoạt động; hãy xử lý các loại trước", http.StatusConflict)
		return true
	}
	return false
}

func (h *WMDGroupHandler) Delete(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "ID nhóm không hợp lệ", http.StatusBadRequest)
		return
	}

	rows, err := h.repo.Delete(r.Context(), id)
	if err != nil {
		if writeWMDGroupDeleteError(w, err) {
			return
		}

		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			http.Error(w, "Nhóm đang có loại VKHDHL liên kết, không thể xóa", http.StatusConflict)
			return
		}

		log.Printf("DeleteWMDGroup: %v", err)
		http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
		return
	}
	if rows == 0 {
		http.Error(w, "Không tìm thấy nhóm", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func writeWMDGroupDeleteError(w http.ResponseWriter, err error) bool {
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "Không tìm thấy nhóm", http.StatusNotFound)
		return true
	}
	if errors.Is(err, repositories.ErrWMDGroupHasTypes) {
		http.Error(w, "Nhóm đang có loại VKHDHL hoạt động, không thể xóa", http.StatusConflict)
		return true
	}
	return false
}
