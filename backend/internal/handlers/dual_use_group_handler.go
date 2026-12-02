package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"example.com/pm-phong-chong-vkhdhl/backend/internal/repositories"

	"github.com/jackc/pgx/v5"
	"regexp"
	"strings"
	"unicode/utf8"

	"example.com/pm-phong-chong-vkhdhl/backend/internal/models"

	"github.com/jackc/pgx/v5/pgconn"
)

// 1. Handler sử dụng Repository.
type DualUseGroupHandler struct {
	repo *repositories.DualUseGroupRepository
}

// 2. Constructor.
func NewDualUseGroupHandler(
	repo *repositories.DualUseGroupRepository,
) *DualUseGroupHandler {
	return &DualUseGroupHandler{repo: repo}
}

// 3. GET - Danh sách nhóm hàng hóa.
func (h *DualUseGroupHandler) List(
	w http.ResponseWriter,
	r *http.Request,
) {
	search := strings.TrimSpace(searchQuery(r))
	if utf8.RuneCountInString(search) > 255 {
		http.Error(w, "Từ khóa tìm kiếm không được vượt quá 255 ký tự", http.StatusBadRequest)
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
	items, err := h.repo.List(r.Context(), search, status, limit, offset)

	if err != nil {
		log.Printf("ListDualUseGroups: %v", err)
		http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
		return
	}

	total := int64(0)
	if !pagination.reference {
		total, err = h.repo.Count(r.Context(), search, status)
		if err != nil {
			log.Printf("CountDualUseGroups: %v", err)
			http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
			return
		}
	}
	if err := writeListResponse(w, pagination, items, total); err != nil {
		log.Printf("Encode dual-use groups: %v", err)
	}
}

// 4. GET - Chi tiết nhóm theo ID.
func (h *DualUseGroupHandler) Detail(
	w http.ResponseWriter,
	r *http.Request,
) {
	// Lấy ID từ URL.
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)

	if err != nil || id <= 0 {
		http.Error(w, "ID nhóm hàng hóa không hợp lệ", http.StatusBadRequest)
		return
	}

	// Truy vấn database.
	item, err := h.repo.GetByID(r.Context(), id)

	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "Không tìm thấy nhóm hàng hóa", http.StatusNotFound)
		return
	}

	if err != nil {
		log.Printf("GetDualUseGroup: %v", err)
		http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(item); err != nil {
		log.Printf("Encode dual-use group: %v", err)
	}
}

// 5. POST - Thêm nhóm hàng hóa.
func (h *DualUseGroupHandler) Create(
	w http.ResponseWriter,
	r *http.Request,
) {
	input, ok := readDualUseInput(w, r)
	if !ok {
		return
	}

	item, err := h.repo.Create(r.Context(), input)
	if err != nil {
		dualUseDBError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(item)
}

// 6. PUT - Cập nhật nhóm hàng hóa.
func (h *DualUseGroupHandler) Update(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "ID nhóm hàng hóa không hợp lệ", http.StatusBadRequest)
		return
	}

	input, ok := readDualUseInput(w, r)
	if !ok {
		return
	}

	item, err := h.repo.Update(r.Context(), id, input)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "Không tìm thấy nhóm", http.StatusNotFound)
			return
		}
		if writeDualUseGroupUpdateError(w, err) {
			return
		}
		dualUseDBError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(item)
}

// 7. Đọc và kiểm tra dữ liệu từ Frontend.
func readDualUseInput(
	w http.ResponseWriter,
	r *http.Request,
) (models.DualUseGroupRequest, bool) {
	var input models.DualUseGroupRequest

	if !decodeJSONBody(w, r, &input, 1<<20) {
		return input, false
	}

	input.Code = strings.ToUpper(strings.TrimSpace(input.Code))
	input.Name = strings.TrimSpace(input.Name)
	input.Description = strings.TrimSpace(input.Description)

	codePattern := regexp.MustCompile(`^[A-Z0-9_]{2,50}$`)

	if input.Code == "" {
		http.Error(w, "Mã nhóm không được để trống", http.StatusBadRequest)
		return input, false
	}
	if !codePattern.MatchString(input.Code) {
		http.Error(w, "Mã nhóm phải có từ 2 đến 50 ký tự A-Z, 0-9 hoặc _", http.StatusBadRequest)
		return input, false
	}

	nameLength := utf8.RuneCountInString(input.Name)
	if input.Name == "" {
		http.Error(w, "Tên nhóm không được để trống", http.StatusBadRequest)
		return input, false
	}
	if nameLength < 2 || nameLength > 255 {
		http.Error(w, "Tên nhóm phải có từ 2 đến 255 ký tự", http.StatusBadRequest)
		return input, false
	}

	return input, true
}

// 8. Xử lý lỗi PostgreSQL.
func dualUseDBError(w http.ResponseWriter, err error) {
	var pgErr *pgconn.PgError

	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			http.Error(w, "Mã nhóm đã tồn tại", http.StatusConflict)
			return
		case "23514", "22001":
			http.Error(w, dualUseConstraintMessage(pgErr), http.StatusBadRequest)
			return
		}
	}

	log.Printf("DualUseGroup: %v", err)
	http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
}

func dualUseConstraintMessage(pgErr *pgconn.PgError) string {
	switch pgErr.Code {
	case "23514":
		switch pgErr.ConstraintName {
		case "chk_dual_use_group_code":
			return "Mã nhóm phải có ít nhất 2 ký tự"
		case "chk_dual_use_group_name":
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

	return "Dữ liệu nhóm hàng hóa vượt quá giới hạn lưu trữ"
}

func (h *DualUseGroupHandler) Delete(
	w http.ResponseWriter,
	r *http.Request,
) {
	// 1. Lấy ID từ URL
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)

	if err != nil || id <= 0 {
		http.Error(w, "ID không hợp lệ", http.StatusBadRequest)
		return
	}

	// 2. Gọi Repository để xóa
	rows, err := h.repo.Delete(r.Context(), id)

	if err != nil {
		if writeDualUseGroupDeleteError(w, err) {
			return
		}

		var pgErr *pgconn.PgError

		// Có khóa ngoại tham chiếu
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			http.Error(
				w,
				"Nhóm đang có dữ liệu liên kết, không thể xóa",
				http.StatusConflict,
			)
			return
		}

		log.Printf("DeleteDualUseGroup: %v", err)
		http.Error(
			w,
			"Có lỗi hệ thống, vui lòng thử lại",
			http.StatusInternalServerError,
		)
		return
	}

	// 3. Không xóa được bản ghi nào
	if rows == 0 {
		http.Error(w, "Không tìm thấy nhóm", http.StatusNotFound)
		return
	}

	// 4. Xóa thành công
	w.WriteHeader(http.StatusNoContent)
}

func writeDualUseGroupUpdateError(w http.ResponseWriter, err error) bool {
	if errors.Is(err, repositories.ErrDualUseGroupHasActiveGoods) {
		http.Error(w, "Không thể ngừng sử dụng nhóm khi còn hàng hóa đang hoạt động; hãy xử lý hàng hóa trước", http.StatusConflict)
		return true
	}
	return false
}

func writeDualUseGroupDeleteError(w http.ResponseWriter, err error) bool {
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "Không tìm thấy nhóm", http.StatusNotFound)
		return true
	}
	if errors.Is(err, repositories.ErrDualUseGroupHasGoods) {
		http.Error(w, "Nhóm đang có hàng hóa hoạt động, không thể xóa", http.StatusConflict)
		return true
	}
	return false
}
