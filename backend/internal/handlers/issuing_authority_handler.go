package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"example.com/pm-phong-chong-vkhdhl/backend/internal/models"
	"example.com/pm-phong-chong-vkhdhl/backend/internal/repositories"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type IssuingAuthorityHandler struct {
	repo *repositories.IssuingAuthorityRepository
}

func NewIssuingAuthorityHandler(
	repo *repositories.IssuingAuthorityRepository,
) *IssuingAuthorityHandler {
	return &IssuingAuthorityHandler{repo: repo}
}

// GET /api/issuing-authorities
func (h *IssuingAuthorityHandler) List(
	w http.ResponseWriter,
	r *http.Request,
) {
	search := strings.TrimSpace(searchQuery(r))
	status := r.URL.Query().Get("status")
	if status == "" {
		status = "all"
	}
	if status != "all" && status != "active" && status != "inactive" {
		http.Error(w, "Trạng thái lọc không hợp lệ", http.StatusBadRequest)
		return
	}

	if utf8.RuneCountInString(search) > 255 {
		http.Error(
			w,
			"Từ khóa tìm kiếm không được vượt quá 255 ký tự",
			http.StatusBadRequest,
		)
		return
	}

	pagination, err := parsePagination(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	limit, offset := pagination.sqlLimitOffset()
	authorities, err := h.repo.List(r.Context(), search, status, limit, offset)

	if err != nil {
		log.Printf("ListIssuingAuthorities: %v", err)
		http.Error(
			w,
			"Có lỗi hệ thống, vui lòng thử lại",
			http.StatusInternalServerError,
		)
		return
	}

	total := int64(0)
	if !pagination.reference {
		total, err = h.repo.Count(r.Context(), search, status)
		if err != nil {
			log.Printf("CountIssuingAuthorities: %v", err)
			http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
			return
		}
	}
	if err := writeListResponse(w, pagination, authorities, total); err != nil {
		log.Printf("Encode issuing authorities: %v", err)
	}
}

// GET /api/issuing-authorities/{id}
func (h *IssuingAuthorityHandler) Get(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)

	if err != nil || id <= 0 {
		http.Error(w, "ID không hợp lệ", http.StatusBadRequest)
		return
	}

	authority, err := h.repo.Get(r.Context(), id)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(
				w,
				"Không tìm thấy cơ quan ban hành",
				http.StatusNotFound,
			)
			return
		}

		log.Printf("GetIssuingAuthority: %v", err)
		http.Error(
			w,
			"Có lỗi hệ thống, vui lòng thử lại",
			http.StatusInternalServerError,
		)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(authority); err != nil {
		log.Printf("Encode issuing authority: %v", err)
	}
}

// POST /api/issuing-authorities
func (h *IssuingAuthorityHandler) Create(
	w http.ResponseWriter,
	r *http.Request,
) {
	var input models.CreateIssuingAuthorityRequest

	if !decodeJSONBody(w, r, &input, 1<<20) {
		return
	}

	input.Code = strings.TrimSpace(input.Code)
	input.Name = strings.TrimSpace(input.Name)
	input.Description = strings.TrimSpace(input.Description)

	if input.CountryID != nil && *input.CountryID <= 0 {
		http.Error(
			w,
			"Quốc gia không hợp lệ",
			http.StatusBadRequest,
		)
		return
	}

	codeLength := utf8.RuneCountInString(input.Code)
	nameLength := utf8.RuneCountInString(input.Name)

	if codeLength < 2 || codeLength > 50 {
		http.Error(
			w,
			"Mã cơ quan ban hành phải có từ 2 đến 50 ký tự",
			http.StatusBadRequest,
		)
		return
	}

	if nameLength < 2 || nameLength > 255 {
		http.Error(
			w,
			"Tên cơ quan ban hành phải có từ 2 đến 255 ký tự",
			http.StatusBadRequest,
		)
		return
	}

	created, err := h.repo.Create(r.Context(), input)

	if err != nil {
		if writeIssuingAuthorityDatabaseError(w, err) {
			return
		}

		log.Printf("CreateIssuingAuthority: %v", err)
		http.Error(
			w,
			"Có lỗi hệ thống, vui lòng thử lại",
			http.StatusInternalServerError,
		)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(created); err != nil {
		log.Printf("Encode created issuing authority: %v", err)
	}
}

// PUT /api/issuing-authorities/{id}
func (h *IssuingAuthorityHandler) Update(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)

	if err != nil || id <= 0 {
		http.Error(w, "ID không hợp lệ", http.StatusBadRequest)
		return
	}

	var input models.CreateIssuingAuthorityRequest

	if !decodeJSONBody(w, r, &input, 1<<20) {
		return
	}

	input.Code = strings.TrimSpace(input.Code)
	input.Name = strings.TrimSpace(input.Name)
	input.Description = strings.TrimSpace(input.Description)

	if input.CountryID != nil && *input.CountryID <= 0 {
		http.Error(
			w,
			"Quốc gia không hợp lệ",
			http.StatusBadRequest,
		)
		return
	}

	codeLength := utf8.RuneCountInString(input.Code)
	nameLength := utf8.RuneCountInString(input.Name)

	if codeLength < 2 || codeLength > 50 {
		http.Error(
			w,
			"Mã cơ quan ban hành phải có từ 2 đến 50 ký tự",
			http.StatusBadRequest,
		)
		return
	}

	if nameLength < 2 || nameLength > 255 {
		http.Error(
			w,
			"Tên cơ quan ban hành phải có từ 2 đến 255 ký tự",
			http.StatusBadRequest,
		)
		return
	}

	updated, err := h.repo.Update(r.Context(), id, input)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(
				w,
				"Không tìm thấy cơ quan ban hành",
				http.StatusNotFound,
			)
			return
		}

		if writeIssuingAuthorityDatabaseError(w, err) {
			return
		}

		log.Printf("UpdateIssuingAuthority: %v", err)
		http.Error(
			w,
			"Có lỗi hệ thống, vui lòng thử lại",
			http.StatusInternalServerError,
		)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(updated); err != nil {
		log.Printf("Encode updated issuing authority: %v", err)
	}
}

// DELETE /api/issuing-authorities/{id}
func (h *IssuingAuthorityHandler) Delete(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)

	if err != nil || id <= 0 {
		http.Error(w, "ID không hợp lệ", http.StatusBadRequest)
		return
	}

	err = h.repo.Delete(r.Context(), id)

	if writeIssuingAuthorityDeleteError(w, err) {
		return
	}

	if err != nil {
		log.Printf("DeleteIssuingAuthority: %v", err)
		http.Error(
			w,
			"Có lỗi hệ thống, vui lòng thử lại",
			http.StatusInternalServerError,
		)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// Xử lý lỗi database khi thêm và cập nhật.
func writeIssuingAuthorityDatabaseError(
	w http.ResponseWriter,
	err error,
) bool {
	var pgErr *pgconn.PgError

	if !errors.As(err, &pgErr) {
		return false
	}

	switch pgErr.Code {
	case "23505":
		http.Error(
			w,
			"Mã cơ quan ban hành đã tồn tại",
			http.StatusConflict,
		)
		return true

	case "23514":
		http.Error(
			w,
			"Mã và tên cơ quan ban hành phải có ít nhất 2 ký tự",
			http.StatusBadRequest,
		)
		return true

	case "22001":
		http.Error(
			w,
			"Mã hoặc tên cơ quan ban hành vượt quá độ dài cho phép",
			http.StatusBadRequest,
		)
		return true

	case "23503":
		http.Error(
			w,
			"Quốc gia được chọn không tồn tại",
			http.StatusBadRequest,
		)
		return true
	}

	return false
}

// Xử lý lỗi khi xóa.
func writeIssuingAuthorityDeleteError(
	w http.ResponseWriter,
	err error,
) bool {
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(
			w,
			"Không tìm thấy cơ quan ban hành",
			http.StatusNotFound,
		)
		return true
	}

	if errors.Is(err, repositories.ErrIssuingAuthorityHasLegalDocuments) {
		http.Error(
			w,
			"Không thể xóa: Cơ quan ban hành đang được sử dụng",
			http.StatusConflict,
		)
		return true
	}

	var pgErr *pgconn.PgError

	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		http.Error(
			w,
			"Không thể xóa cơ quan ban hành đang được sử dụng",
			http.StatusConflict,
		)
		return true
	}

	return false
}
