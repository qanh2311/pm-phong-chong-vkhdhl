package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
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

// ========================================
// HANDLER
// ========================================

type DualUseGoodHandler struct {
	repo *repositories.DualUseGoodRepository
}

func NewDualUseGoodHandler(
	repo *repositories.DualUseGoodRepository,
) *DualUseGoodHandler {
	return &DualUseGoodHandler{
		repo: repo,
	}
}

// ========================================
// REQUEST DTO
// ========================================

type createDualUseGoodRequest struct {
	GroupID        int64   `json:"group_id"`
	Code           string  `json:"code"`
	Name           string  `json:"name"`
	OtherNames     string  `json:"other_names"`
	HsCode         string  `json:"hs_code"`
	Description    string  `json:"description"`
	Specifications string  `json:"specifications"`
	IsActive       *bool   `json:"is_active"`
	WMDTypeIDs     []int64 `json:"wmd_type_ids"`
}

type dualUseGoodStatusCounts struct {
	Total    int64 `json:"total"`
	Active   int64 `json:"active"`
	Inactive int64 `json:"inactive"`
}

type dualUseGoodsListResponse struct {
	Data         []repositories.DualUseGoodWithWMDTypes `json:"data"`
	Pagination   models.Pagination                      `json:"pagination"`
	StatusCounts dualUseGoodStatusCounts                `json:"status_counts"`
}

// ========================================
// HELPER
// ========================================

// Chuyển chuỗi rỗng thành NULL trong PostgreSQL.
func dualUseGoodNullableText(value string) pgtype.Text {
	value = strings.TrimSpace(value)

	return pgtype.Text{
		String: value,
		Valid:  value != "",
	}
}

// ========================================
// GET - DANH SÁCH HÀNG HÓA
// ========================================

func (h *DualUseGoodHandler) List(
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
		http.Error(w, "Nhóm hàng hóa không hợp lệ", http.StatusBadRequest)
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
	items, err := h.repo.ListWithWMDTypes(r.Context(), search, groupID, status, limit, offset)

	if err != nil {
		log.Printf("ListDualUseGoods: %v", err)

		http.Error(
			w,
			"Có lỗi hệ thống, vui lòng thử lại",
			http.StatusInternalServerError,
		)
		return
	}

	total := int64(0)
	if pagination.reference {
		if err := writeListResponse(w, pagination, items, total); err != nil {
			log.Printf("Encode dual-use goods: %v", err)
		}
		return
	}

	total, err = h.repo.Count(r.Context(), search, groupID, status)
	if err != nil {
		log.Printf("CountDualUseGoods: %v", err)
		http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
		return
	}
	statusCounts, err := h.repo.CountStatuses(r.Context())
	if err != nil {
		log.Printf("CountDualUseGoodStatuses: %v", err)
		http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
		return
	}

	totalPages := int64(0)
	if total > 0 {
		totalPages = (total + int64(pagination.pageSize) - 1) / int64(pagination.pageSize)
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(dualUseGoodsListResponse{
		Data:       items,
		Pagination: models.Pagination{Page: pagination.page, PageSize: pagination.pageSize, TotalRecords: total, TotalPages: totalPages},
		StatusCounts: dualUseGoodStatusCounts{
			Total:    statusCounts.ActiveCount + statusCounts.InactiveCount,
			Active:   statusCounts.ActiveCount,
			Inactive: statusCounts.InactiveCount,
		},
	}); err != nil {
		log.Printf("Encode dual-use goods: %v", err)
	}
}

// ========================================
// POST - THÊM HÀNG HÓA
// ========================================

func (h *DualUseGoodHandler) Create(
	w http.ResponseWriter,
	r *http.Request,
) {
	var input createDualUseGoodRequest

	// Giới hạn kích thước body tối đa 1 MB.
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	// Đọc dữ liệu JSON.
	if err := decoder.Decode(&input); err != nil {
		http.Error(
			w,
			"Dữ liệu JSON không hợp lệ",
			http.StatusBadRequest,
		)
		return
	}

	// Không cho phép nhiều JSON object trong một request.
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		http.Error(
			w,
			"Body chỉ được chứa một JSON object",
			http.StatusBadRequest,
		)
		return
	}

	// ========================================
	// CHUẨN HÓA DỮ LIỆU
	// ========================================

	input.Code = strings.ToUpper(strings.TrimSpace(input.Code))
	input.Name = strings.TrimSpace(input.Name)
	input.OtherNames = strings.TrimSpace(input.OtherNames)
	input.HsCode = strings.TrimSpace(input.HsCode)

	// ========================================
	// VALIDATION
	// ========================================

	if input.GroupID <= 0 {
		http.Error(
			w,
			"Vui lòng chọn nhóm hàng hóa",
			http.StatusBadRequest,
		)
		return
	}

	if input.Code == "" ||
		utf8.RuneCountInString(input.Code) > 50 {

		http.Error(
			w,
			"Mã hàng hóa phải có từ 1 đến 50 ký tự",
			http.StatusBadRequest,
		)
		return
	}

	if input.Name == "" ||
		utf8.RuneCountInString(input.Name) > 255 {

		http.Error(
			w,
			"Tên hàng hóa phải có từ 1 đến 255 ký tự",
			http.StatusBadRequest,
		)
		return
	}

	if utf8.RuneCountInString(input.OtherNames) > 500 {
		http.Error(
			w,
			"Tên gọi khác tối đa 500 ký tự",
			http.StatusBadRequest,
		)
		return
	}

	if utf8.RuneCountInString(input.HsCode) > 20 {
		http.Error(
			w,
			"Mã HS tối đa 20 ký tự",
			http.StatusBadRequest,
		)
		return
	}

	// ========================================
	// TRẠNG THÁI
	// ========================================

	// Nếu không truyền is_active thì mặc định true.
	isActive := true

	if input.IsActive != nil {
		isActive = *input.IsActive
	}

	// ========================================
	// GỌI REPOSITORY
	// ========================================

	params := db.CreateDualUseGoodParams{
		GroupID:        input.GroupID,
		Code:           input.Code,
		Name:           input.Name,
		OtherNames:     dualUseGoodNullableText(input.OtherNames),
		HsCode:         dualUseGoodNullableText(input.HsCode),
		Description:    dualUseGoodNullableText(input.Description),
		Specifications: dualUseGoodNullableText(input.Specifications),
		IsActive:       isActive,
	}

	good, err := h.repo.CreateWithWMDTypes(
		r.Context(),
		params,
		input.WMDTypeIDs,
	)

	if err != nil {
		if writeDualUseGoodCreateGroupError(w, err) {
			return
		}
		if writeDualUseGoodWMDTypesError(w, err) {
			return
		}

		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) {
			switch pgErr.Code {

			// Trùng mã hàng hóa.
			case "23505":
				http.Error(
					w,
					"Mã hàng hóa đã tồn tại",
					http.StatusConflict,
				)
				return

			// group_id không tồn tại.
			case "23503":
				http.Error(
					w,
					"Nhóm hàng hóa không tồn tại",
					http.StatusBadRequest,
				)
				return

			// Chuỗi vượt quá kích thước cột.
			case "22001":
				http.Error(
					w,
					"Dữ liệu vượt quá độ dài cho phép",
					http.StatusBadRequest,
				)
				return
			}
		}

		log.Printf("CreateDualUseGood: %v", err)

		http.Error(
			w,
			"Không thể thêm hàng hóa",
			http.StatusInternalServerError,
		)
		return
	}

	// ========================================
	// RESPONSE
	// ========================================

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(good); err != nil {
		log.Printf("Encode created dual-use good: %v", err)
	}
}

// ========================================
// PUT - SỬA HÀNG HÓA LƯỠNG DỤNG
// ========================================

func (h *DualUseGoodHandler) Update(
	w http.ResponseWriter,
	r *http.Request,
) {
	// ========================================
	// 1. LẤY ID TỪ URL
	// ========================================

	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)

	if err != nil || id <= 0 {
		http.Error(
			w,
			"ID hàng hóa không hợp lệ",
			http.StatusBadRequest,
		)
		return
	}

	// ========================================
	// 2. ĐỌC JSON
	// ========================================

	var input createDualUseGoodRequest

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&input); err != nil {
		http.Error(
			w,
			"Dữ liệu JSON không hợp lệ",
			http.StatusBadRequest,
		)
		return
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		http.Error(
			w,
			"Body chỉ được chứa một JSON object",
			http.StatusBadRequest,
		)
		return
	}

	// ========================================
	// 3. CHUẨN HÓA DỮ LIỆU
	// ========================================

	input.Code = strings.ToUpper(strings.TrimSpace(input.Code))
	input.Name = strings.TrimSpace(input.Name)
	input.OtherNames = strings.TrimSpace(input.OtherNames)
	input.HsCode = strings.TrimSpace(input.HsCode)

	// ========================================
	// 4. VALIDATION
	// ========================================

	if input.GroupID <= 0 {
		http.Error(
			w,
			"Vui lòng chọn nhóm hàng hóa",
			http.StatusBadRequest,
		)
		return
	}

	if input.Code == "" ||
		utf8.RuneCountInString(input.Code) > 50 {

		http.Error(
			w,
			"Mã hàng hóa phải có từ 1 đến 50 ký tự",
			http.StatusBadRequest,
		)
		return
	}

	if input.Name == "" ||
		utf8.RuneCountInString(input.Name) > 255 {

		http.Error(
			w,
			"Tên hàng hóa phải có từ 1 đến 255 ký tự",
			http.StatusBadRequest,
		)
		return
	}

	if utf8.RuneCountInString(input.OtherNames) > 500 {
		http.Error(
			w,
			"Tên gọi khác tối đa 500 ký tự",
			http.StatusBadRequest,
		)
		return
	}

	if utf8.RuneCountInString(input.HsCode) > 20 {
		http.Error(
			w,
			"Mã HS tối đa 20 ký tự",
			http.StatusBadRequest,
		)
		return
	}

	if input.IsActive == nil {
		http.Error(
			w,
			"Vui lòng chọn trạng thái hàng hóa",
			http.StatusBadRequest,
		)
		return
	}

	// ========================================
	// 5. GỌI REPOSITORY
	// ========================================

	params := db.UpdateDualUseGoodParams{
		ID:             id,
		GroupID:        input.GroupID,
		Code:           input.Code,
		Name:           input.Name,
		OtherNames:     dualUseGoodNullableText(input.OtherNames),
		HsCode:         dualUseGoodNullableText(input.HsCode),
		Description:    dualUseGoodNullableText(input.Description),
		Specifications: dualUseGoodNullableText(input.Specifications),
		IsActive:       *input.IsActive,
	}

	good, err := h.repo.UpdateWithWMDTypes(
		r.Context(),
		params,
		input.WMDTypeIDs,
	)

	if err != nil {
		if writeDualUseGoodUpdateGroupError(w, err) {
			return
		}
		if writeDualUseGoodWMDTypesError(w, err) {
			return
		}

		// Không tìm thấy hàng hóa.
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(
				w,
				"Không tìm thấy hàng hóa",
				http.StatusNotFound,
			)
			return
		}

		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) {
			switch pgErr.Code {

			case "23505":
				http.Error(
					w,
					"Mã hàng hóa đã tồn tại",
					http.StatusConflict,
				)
				return

			case "23503":
				http.Error(
					w,
					"Nhóm hàng hóa không tồn tại",
					http.StatusBadRequest,
				)
				return

			case "22001":
				http.Error(
					w,
					"Dữ liệu vượt quá độ dài cho phép",
					http.StatusBadRequest,
				)
				return
			}
		}

		log.Printf("UpdateDualUseGood: %v", err)

		http.Error(
			w,
			"Không thể cập nhật hàng hóa",
			http.StatusInternalServerError,
		)
		return
	}

	// ========================================
	// 6. RESPONSE
	// ========================================

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(good); err != nil {
		log.Printf("Encode updated dual-use good: %v", err)
	}
}

// ========================================
// DELETE - XÓA HÀNG HÓA LƯỠNG DỤNG
// ========================================

func (h *DualUseGoodHandler) Delete(
	w http.ResponseWriter,
	r *http.Request,
) {
	// 1. Lấy ID từ URL.
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)

	if err != nil || id <= 0 {
		http.Error(
			w,
			"ID hàng hóa không hợp lệ",
			http.StatusBadRequest,
		)
		return
	}

	// 3. Thực hiện xóa.
	rowsAffected, err := h.repo.Delete(r.Context(), id)

	if err != nil {
		if writeDualUseGoodDeleteError(w, err) {
			return
		}

		var pgErr *pgconn.PgError

		// PostgreSQL báo vi phạm khóa ngoại.
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			http.Error(
				w,
				"Hàng hóa đang được sử dụng, không thể xóa",
				http.StatusConflict,
			)
			return
		}

		log.Printf("DeleteDualUseGood: %v", err)

		http.Error(
			w,
			"Không thể xóa hàng hóa",
			http.StatusInternalServerError,
		)
		return
	}

	// 4. SQL không xóa được vì đang có liên kết.
	if rowsAffected == 0 {
		http.Error(w, "Không tìm thấy hàng hóa", http.StatusNotFound)
		return
	}

	// 5. Xóa thành công.
	w.WriteHeader(http.StatusNoContent)
}

func writeDualUseGoodCreateGroupError(w http.ResponseWriter, err error) bool {
	if errors.Is(err, repositories.ErrDualUseGroupNotFound) {
		http.Error(w, "Nhóm hàng hóa không tồn tại", http.StatusBadRequest)
		return true
	}
	if errors.Is(err, repositories.ErrDualUseGroupInactive) {
		http.Error(w, "Nhóm hàng hóa đã ngừng sử dụng, không thể thêm hàng hóa", http.StatusConflict)
		return true
	}
	return false
}

func writeDualUseGoodUpdateGroupError(w http.ResponseWriter, err error) bool {
	if errors.Is(err, repositories.ErrDualUseGroupNotFound) {
		http.Error(w, "Nhóm hàng hóa không tồn tại", http.StatusBadRequest)
		return true
	}
	if errors.Is(err, repositories.ErrDualUseGroupInactive) {
		http.Error(w, "Nhóm hàng hóa đã ngừng sử dụng, không thể chuyển hoặc kích hoạt hàng hóa", http.StatusConflict)
		return true
	}
	return false
}

func writeDualUseGoodWMDTypesError(w http.ResponseWriter, err error) bool {
	if errors.Is(err, repositories.ErrDualUseGoodWMDTypeIDsInvalid) {
		http.Error(w, "Danh sách loại VKHDHL không hợp lệ hoặc có mã bị trùng", http.StatusBadRequest)
		return true
	}
	if errors.Is(err, repositories.ErrDualUseGoodWMDTypeNotFound) {
		http.Error(w, "Một hoặc nhiều loại VKHDHL không tồn tại hoặc đã bị xóa", http.StatusBadRequest)
		return true
	}
	if errors.Is(err, repositories.ErrDualUseGoodWMDTypeInactive) {
		http.Error(w, "Không thể liên kết loại VKHDHL đã ngừng sử dụng", http.StatusConflict)
		return true
	}
	return false
}

func writeDualUseGoodDeleteError(w http.ResponseWriter, err error) bool {
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "Không tìm thấy hàng hóa", http.StatusNotFound)
		return true
	}
	if errors.Is(err, repositories.ErrDualUseGoodHasWMDTypes) {
		http.Error(w, "Hàng hóa đang được liên kết với loại VKHDHL, không thể xóa", http.StatusConflict)
		return true
	}
	return false
}
