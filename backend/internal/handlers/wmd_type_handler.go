package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"

	"example.com/pm-phong-chong-vkhdhl/backend/internal/db"
	"example.com/pm-phong-chong-vkhdhl/backend/internal/models"
	"example.com/pm-phong-chong-vkhdhl/backend/internal/repositories"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"strconv"

	"github.com/jackc/pgx/v5"
)

// ==========================================
// 1. KHAI BÁO HANDLER
// ==========================================

type WMDTypeHandler struct {
	repo *repositories.WMDTypeRepository
}

// ==========================================
// 2. CONSTRUCTOR
// ==========================================

func NewWMDTypeHandler(
	repo *repositories.WMDTypeRepository,
) *WMDTypeHandler {

	return &WMDTypeHandler{
		repo: repo,
	}
}

// ==========================================
// 3. GET /api/wmd-types
// LẤY DANH SÁCH LOẠI VKHDHL
// ==========================================

func (h *WMDTypeHandler) List(
	w http.ResponseWriter,
	r *http.Request,
) {
	search := strings.TrimSpace(searchQuery(r))
	if utf8.RuneCountInString(search) > 255 {
		http.Error(w, "Từ khóa tìm kiếm không được vượt quá 255 ký tự", http.StatusBadRequest)
		return
	}
	groupID, ok := parseOptionalID(r.URL.Query().Get("group_id"))
	if !ok {
		http.Error(w, "Nhóm VKHDHL không hợp lệ", http.StatusBadRequest)
		return
	}
	status := r.URL.Query().Get("status")
	if status == "" {
		status = "all"
	}
	if status != "all" && status != "active" && status != "inactive" {
		http.Error(w, "Trạng thái lọc không hợp lệ", http.StatusBadRequest)
		return
	}
	pagination, err := parsePagination(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	limit, offset := pagination.sqlLimitOffset()
	types, err := h.repo.List(r.Context(), search, groupID, status, limit, offset)

	// 2. Xử lý lỗi database.
	if err != nil {
		log.Printf("ListWMDTypes: %v", err)

		http.Error(
			w,
			"Có lỗi hệ thống, vui lòng thử lại",
			http.StatusInternalServerError,
		)
		return
	}

	total := int64(0)
	if !pagination.reference {
		total, err = h.repo.Count(r.Context(), search, groupID, status)
		if err != nil {
			log.Printf("CountWMDTypes: %v", err)
			http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
			return
		}
	}
	if err := writeListResponse(w, pagination, types, total); err != nil {
		log.Printf("Encode WMD types: %v", err)
	}
}

// ==========================================
// 4. POST /api/wmd-types
// THÊM LOẠI VKHDHL
// ==========================================

func (h *WMDTypeHandler) Create(
	w http.ResponseWriter,
	r *http.Request,
) {

	// --------------------------------------
	// BƯỚC 1: NHẬN JSON TỪ FRONTEND
	// --------------------------------------

	var input models.CreateWMDTypeRequest

	if !decodeJSONBody(w, r, &input, 1<<20) {
		return
	}

	// --------------------------------------
	// BƯỚC 2: CHUẨN HÓA DỮ LIỆU
	// --------------------------------------

	input.Code = strings.ToUpper(strings.TrimSpace(input.Code))
	input.Name = strings.TrimSpace(input.Name)
	input.OtherNames = strings.TrimSpace(input.OtherNames)
	input.Info = strings.TrimSpace(input.Info)
	input.Characteristics = strings.TrimSpace(input.Characteristics)

	// --------------------------------------
	// BƯỚC 3: KIỂM TRA GROUP_ID
	// --------------------------------------

	if input.GroupID <= 0 {
		http.Error(
			w,
			"Nhóm phân loại không hợp lệ",
			http.StatusBadRequest,
		)
		return
	}

	// --------------------------------------
	// BƯỚC 4: KIỂM TRA MÃ LOẠI
	// --------------------------------------

	validCode := regexp.MustCompile(`^[A-Z0-9_]{2,50}$`)

	if input.Code == "" {
		http.Error(w, "Mã loại không được để trống", http.StatusBadRequest)
		return
	}
	if !validCode.MatchString(input.Code) {
		http.Error(
			w,
			"Mã loại phải có từ 2 đến 50 ký tự A-Z, 0-9 hoặc _",
			http.StatusBadRequest,
		)
		return
	}

	// --------------------------------------
	// BƯỚC 5: KIỂM TRA TÊN LOẠI
	// --------------------------------------

	nameLength := utf8.RuneCountInString(input.Name)

	if input.Name == "" {
		http.Error(w, "Tên loại không được để trống", http.StatusBadRequest)
		return
	}
	if nameLength < 2 || nameLength > 255 {
		http.Error(
			w,
			"Tên loại phải có từ 2 đến 255 ký tự",
			http.StatusBadRequest,
		)
		return
	}

	// Tên gọi khác tối đa 500 ký tự.
	if utf8.RuneCountInString(input.OtherNames) > 500 {
		http.Error(
			w,
			"Tên gọi khác không được vượt quá 500 ký tự",
			http.StatusBadRequest,
		)
		return
	}

	// --------------------------------------
	// BƯỚC 6: XÁC ĐỊNH TRẠNG THÁI
	// --------------------------------------

	// Mặc định đang sử dụng.
	isActive := true

	if input.IsActive != nil {
		isActive = *input.IsActive
	}

	// --------------------------------------
	// BƯỚC 7: CHUYỂN SANG PARAMS CỦA SQLC
	// --------------------------------------

	params := db.CreateWMDTypeParams{
		GroupID: input.GroupID,
		Code:    input.Code,
		Name:    input.Name,

		OtherNames: pgtype.Text{
			String: input.OtherNames,
			Valid:  input.OtherNames != "",
		},

		Info: pgtype.Text{
			String: input.Info,
			Valid:  input.Info != "",
		},

		Characteristics: pgtype.Text{
			String: input.Characteristics,
			Valid:  input.Characteristics != "",
		},

		IsActive: isActive,
	}

	// --------------------------------------
	// BƯỚC 8: LƯU VÀO DATABASE
	// --------------------------------------

	created, err := h.repo.Create(r.Context(), params)

	if err != nil {
		if writeWMDTypeCreateGroupError(w, err) {
			return
		}

		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) {

			switch pgErr.Code {

			// Mã loại bị trùng.
			case "23505":
				http.Error(
					w,
					"Mã loại VKHDHL đã tồn tại",
					http.StatusConflict,
				)
				return

			// group_id không tồn tại.
			case "23503":
				http.Error(
					w,
					"Không tìm thấy nhóm phân loại được chọn",
					http.StatusBadRequest,
				)
				return

			case "23514", "22001":
				http.Error(
					w,
					wmdTypeConstraintMessage(pgErr),
					http.StatusBadRequest,
				)
				return
			}
		}

		log.Printf("CreateWMDType: %v", err)

		http.Error(
			w,
			"Có lỗi hệ thống, vui lòng thử lại",
			http.StatusInternalServerError,
		)
		return
	}

	// --------------------------------------
	// BƯỚC 9: TRẢ KẾT QUẢ THÀNH CÔNG
	// --------------------------------------

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(created); err != nil {
		log.Printf("Encode created WMD type: %v", err)
	}
}

// ==========================================
// 5. PUT /api/wmd-types/{id}
// CẬP NHẬT LOẠI VKHDHL
// ==========================================

func (h *WMDTypeHandler) Update(
	w http.ResponseWriter,
	r *http.Request,
) {

	// --------------------------------------
	// BƯỚC 1: LẤY ID TỪ URL
	// --------------------------------------

	id, err := strconv.ParseInt(
		r.PathValue("id"),
		10,
		64,
	)

	if err != nil || id <= 0 {
		http.Error(
			w,
			"ID loại VKHDHL không hợp lệ",
			http.StatusBadRequest,
		)
		return
	}

	// --------------------------------------
	// BƯỚC 2: NHẬN JSON TỪ FRONTEND
	// --------------------------------------

	var input models.CreateWMDTypeRequest

	if !decodeJSONBody(w, r, &input, 1<<20) {
		return
	}

	// --------------------------------------
	// BƯỚC 3: CHUẨN HÓA DỮ LIỆU
	// --------------------------------------

	input.Code = strings.ToUpper(strings.TrimSpace(input.Code))
	input.Name = strings.TrimSpace(input.Name)
	input.OtherNames = strings.TrimSpace(input.OtherNames)
	input.Info = strings.TrimSpace(input.Info)
	input.Characteristics = strings.TrimSpace(input.Characteristics)

	// --------------------------------------
	// BƯỚC 4: KIỂM TRA DỮ LIỆU
	// --------------------------------------

	// Kiểm tra nhóm phân loại.
	if input.GroupID <= 0 {
		http.Error(
			w,
			"Nhóm phân loại không hợp lệ",
			http.StatusBadRequest,
		)
		return
	}

	// Kiểm tra mã loại.
	validCode := regexp.MustCompile(`^[A-Z0-9_]{2,50}$`)

	if input.Code == "" {
		http.Error(w, "Mã loại không được để trống", http.StatusBadRequest)
		return
	}
	if !validCode.MatchString(input.Code) {
		http.Error(
			w,
			"Mã loại phải có từ 2 đến 50 ký tự A-Z, 0-9 hoặc _",
			http.StatusBadRequest,
		)
		return
	}

	// Kiểm tra tên loại.
	nameLength := utf8.RuneCountInString(input.Name)

	if input.Name == "" {
		http.Error(w, "Tên loại không được để trống", http.StatusBadRequest)
		return
	}
	if nameLength < 2 || nameLength > 255 {
		http.Error(
			w,
			"Tên loại phải có từ 2 đến 255 ký tự",
			http.StatusBadRequest,
		)
		return
	}

	// Kiểm tra tên gọi khác.
	if utf8.RuneCountInString(input.OtherNames) > 500 {
		http.Error(
			w,
			"Tên gọi khác không được vượt quá 500 ký tự",
			http.StatusBadRequest,
		)
		return
	}

	// PUT yêu cầu gửi trạng thái rõ ràng.
	if input.IsActive == nil {
		http.Error(
			w,
			"Thiếu trạng thái is_active",
			http.StatusBadRequest,
		)
		return
	}

	// --------------------------------------
	// BƯỚC 5: CHUYỂN SANG PARAMS CỦA SQLC
	// --------------------------------------

	params := db.UpdateWMDTypeParams{
		ID:      id,
		GroupID: input.GroupID,
		Code:    input.Code,
		Name:    input.Name,

		OtherNames: pgtype.Text{
			String: input.OtherNames,
			Valid:  input.OtherNames != "",
		},

		Info: pgtype.Text{
			String: input.Info,
			Valid:  input.Info != "",
		},

		Characteristics: pgtype.Text{
			String: input.Characteristics,
			Valid:  input.Characteristics != "",
		},

		IsActive: *input.IsActive,
	}

	// --------------------------------------
	// BƯỚC 6: GỌI REPOSITORY ĐỂ CẬP NHẬT
	// --------------------------------------

	updated, err := h.repo.Update(r.Context(), params)

	if err != nil {
		if writeWMDTypeUpdateGroupError(w, err) {
			return
		}

		// Không tìm thấy ID cần sửa.
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(
				w,
				"Không tìm thấy loại VKHDHL",
				http.StatusNotFound,
			)
			return
		}

		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) {
			switch pgErr.Code {

			// Mã loại bị trùng.
			case "23505":
				http.Error(
					w,
					"Mã loại VKHDHL đã tồn tại",
					http.StatusConflict,
				)
				return

			// Nhóm phân loại không tồn tại.
			case "23503":
				http.Error(
					w,
					"Không tìm thấy nhóm phân loại được chọn",
					http.StatusBadRequest,
				)
				return

			case "23514", "22001":
				http.Error(
					w,
					wmdTypeConstraintMessage(pgErr),
					http.StatusBadRequest,
				)
				return
			}
		}

		log.Printf("UpdateWMDType: %v", err)

		http.Error(
			w,
			"Có lỗi hệ thống, vui lòng thử lại",
			http.StatusInternalServerError,
		)
		return
	}

	// --------------------------------------
	// BƯỚC 7: TRẢ KẾT QUẢ
	// --------------------------------------

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(updated); err != nil {
		log.Printf("Encode updated WMD type: %v", err)
	}
}

func wmdTypeConstraintMessage(pgErr *pgconn.PgError) string {
	switch pgErr.Code {
	case "23514":
		switch pgErr.ConstraintName {
		case "chk_wmd_type_code":
			return "Mã loại phải có ít nhất 2 ký tự"
		case "chk_wmd_type_name":
			return "Tên loại phải có ít nhất 2 ký tự"
		}
	case "22001":
		switch pgErr.ColumnName {
		case "code":
			return "Mã loại không được vượt quá 50 ký tự"
		case "name":
			return "Tên loại không được vượt quá 255 ký tự"
		case "other_names":
			return "Tên gọi khác không được vượt quá 500 ký tự"
		}
	}

	return "Dữ liệu loại VKHDHL không đáp ứng giới hạn lưu trữ"
}

func writeWMDTypeCreateGroupError(w http.ResponseWriter, err error) bool {
	if errors.Is(err, repositories.ErrWMDGroupNotFound) {
		http.Error(w, "Không tìm thấy nhóm phân loại được chọn", http.StatusBadRequest)
		return true
	}
	if errors.Is(err, repositories.ErrWMDGroupInactive) {
		http.Error(w, "Nhóm phân loại đã ngừng sử dụng, không thể thêm loại VKHDHL", http.StatusConflict)
		return true
	}
	return false
}

func writeWMDTypeUpdateGroupError(w http.ResponseWriter, err error) bool {
	if errors.Is(err, repositories.ErrWMDGroupNotFound) {
		http.Error(w, "Không tìm thấy nhóm phân loại được chọn", http.StatusBadRequest)
		return true
	}
	if errors.Is(err, repositories.ErrWMDGroupInactive) {
		http.Error(w, "Nhóm phân loại đã ngừng sử dụng, không thể chuyển hoặc kích hoạt loại VKHDHL", http.StatusConflict)
		return true
	}
	return false
}

func (h *WMDTypeHandler) Delete(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "ID loại VKHDHL không hợp lệ", http.StatusBadRequest)
		return
	}

	rows, err := h.repo.Delete(r.Context(), id)
	if err != nil {
		if writeWMDTypeDeleteError(w, err) {
			return
		}

		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			http.Error(w, "Loại VKHDHL đang được tài liệu hoặc hàng hóa sử dụng, không thể xóa", http.StatusConflict)
			return
		}

		log.Printf("DeleteWMDType: %v", err)
		http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
		return
	}
	if rows == 0 {
		http.Error(w, "Không tìm thấy loại VKHDHL", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func writeWMDTypeDeleteError(w http.ResponseWriter, err error) bool {
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "Không tìm thấy loại VKHDHL", http.StatusNotFound)
		return true
	}
	if errors.Is(err, repositories.ErrWMDTypeHasReferences) {
		http.Error(w, "Loại VKHDHL đang được tài liệu hoặc hàng hóa hoạt động sử dụng, không thể xóa", http.StatusConflict)
		return true
	}
	return false
}
