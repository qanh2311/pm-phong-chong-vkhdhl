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

type CountryHandler struct {
	repo *repositories.CountryRepository
}

func NewCountryHandler(
	repo *repositories.CountryRepository,
) *CountryHandler {
	return &CountryHandler{repo: repo}
}

// GET /api/countries
func (h *CountryHandler) List(
	w http.ResponseWriter,
	r *http.Request,
) {
	search := strings.TrimSpace(searchQuery(r))
	status := strings.TrimSpace(r.URL.Query().Get("status"))

	if status == "" {
		status = "all"
	}

	if utf8.RuneCountInString(search) > 255 {
		http.Error(w, "Từ khóa tìm kiếm không được vượt quá 255 ký tự", http.StatusBadRequest)
		return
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

	countries, err := h.repo.List(r.Context(), search, status, limit, offset)

	if err != nil {
		log.Printf("ListCountries: %v", err)
		http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
		return
	}

	total := int64(0)
	if !pagination.reference {
		total, err = h.repo.Count(r.Context(), search, status)
		if err != nil {
			log.Printf("CountCountries: %v", err)
			http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
			return
		}
	}
	if err := writeListResponse(w, pagination, countries, total); err != nil {
		log.Printf("Encode countries: %v", err)
	}
}

// GET /api/countries/{id}
func (h *CountryHandler) GetByID(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)

	if err != nil || id <= 0 {
		http.Error(w, "ID không hợp lệ", http.StatusBadRequest)
		return
	}

	country, err := h.repo.GetByID(r.Context(), id)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "Không tìm thấy quốc gia", http.StatusNotFound)
			return
		}

		log.Printf("GetCountryByID: %v", err)
		http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(country); err != nil {
		log.Printf("Encode country: %v", err)
	}
}

// POST /api/countries

func (h *CountryHandler) Create(
	w http.ResponseWriter,
	r *http.Request,
) {
	var input models.CreateCountryRequest

	if !decodeJSONBody(w, r, &input, 1<<20) {
		return
	}

	if !validateCountryInput(w, &input) {
		return
	}

	// Mặc định quốc gia được kích hoạt nếu không truyền is_active.
	isActive := true

	if input.IsActive != nil {
		isActive = *input.IsActive
	}

	input.IsActive = &isActive

	created, err := h.repo.Create(r.Context(), input)

	if err != nil {
		if handleCountryDatabaseError(w, err) {
			return
		}

		log.Printf("CreateCountry: %v", err)
		http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(created); err != nil {
		log.Printf("Encode created country: %v", err)
	}
}

// PUT /api/countries/{id}
func (h *CountryHandler) Update(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)

	if err != nil || id <= 0 {
		http.Error(w, "ID không hợp lệ", http.StatusBadRequest)
		return
	}

	var input models.CreateCountryRequest

	if !decodeJSONBody(w, r, &input, 1<<20) {
		return
	}

	if input.IsActive == nil {
		http.Error(
			w,
			"Trạng thái hoạt động là bắt buộc",
			http.StatusBadRequest,
		)
		return
	}

	if !validateCountryInput(w, &input) {
		return
	}

	updated, err := h.repo.Update(r.Context(), id, input)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "Không tìm thấy quốc gia", http.StatusNotFound)
			return
		}

		if handleCountryDatabaseError(w, err) {
			return
		}

		log.Printf("UpdateCountry: %v", err)
		http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(updated); err != nil {
		log.Printf("Encode updated country: %v", err)
	}
}

// DELETE /api/countries/{id}
func (h *CountryHandler) Delete(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)

	if err != nil || id <= 0 {
		http.Error(w, "ID không hợp lệ", http.StatusBadRequest)
		return
	}

	err = h.repo.Delete(r.Context(), id)

	if writeCountryDeleteError(w, err) {
		return
	}

	if err != nil {
		log.Printf("DeleteCountry: %v", err)
		http.Error(
			w,
			"Có lỗi hệ thống, vui lòng thử lại",
			http.StatusInternalServerError,
		)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func writeCountryDeleteError(w http.ResponseWriter, err error) bool {
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "Không tìm thấy quốc gia", http.StatusNotFound)
		return true
	}

	if errors.Is(err, repositories.ErrCountryInUse) {
		http.Error(
			w,
			"Không thể xóa quốc gia vì vẫn còn cơ quan ban hành hoặc dữ liệu nghiệp vụ khác đang liên kết.",
			http.StatusConflict,
		)
		return true
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		http.Error(
			w,
			"Không thể xóa quốc gia vì vẫn còn cơ quan ban hành hoặc dữ liệu nghiệp vụ khác đang liên kết.",
			http.StatusConflict,
		)
		return true
	}

	return false
}

func isValidCountryCodeFormat(code string) bool {
	if len(code) != 2 {
		return false
	}

	for _, char := range code {
		if char < 'A' || char > 'Z' {
			return false
		}
	}

	return true
}

// Chuẩn hóa và kiểm tra dữ liệu quốc gia.
func validateCountryInput(
	w http.ResponseWriter,
	input *models.CreateCountryRequest,
) bool {
	input.Code = strings.ToUpper(strings.TrimSpace(input.Code))
	input.Name = strings.TrimSpace(input.Name)
	input.NameEn = strings.TrimSpace(input.NameEn)

	nameLength := utf8.RuneCountInString(input.Name)
	nameEnLength := utf8.RuneCountInString(input.NameEn)

	if !isValidCountryCodeFormat(input.Code) {
		http.Error(
			w,
			"Mã quốc gia phải gồm đúng 2 chữ cái tiếng Anh (A-Z)",
			http.StatusBadRequest,
		)
		return false
	}

	if nameLength < 2 || nameLength > 255 {
		http.Error(w, "Tên quốc gia phải có từ 2 đến 255 ký tự", http.StatusBadRequest)
		return false
	}

	if nameEnLength > 255 {
		http.Error(w, "Tên tiếng Anh không được vượt quá 255 ký tự", http.StatusBadRequest)
		return false
	}

	return true
}

// Xử lý các lỗi ràng buộc từ PostgreSQL.
func handleCountryDatabaseError(
	w http.ResponseWriter,
	err error,
) bool {
	var pgErr *pgconn.PgError

	if !errors.As(err, &pgErr) {
		return false
	}

	switch pgErr.Code {
	case "23505":
		http.Error(w, "Mã quốc gia đã tồn tại", http.StatusConflict)
		return true

	case "23514":
		http.Error(w, "Dữ liệu quốc gia không đáp ứng điều kiện hợp lệ", http.StatusBadRequest)
		return true

	case "22001":
		http.Error(w, "Dữ liệu vượt quá độ dài cho phép", http.StatusBadRequest)
		return true
	}

	return false
}
