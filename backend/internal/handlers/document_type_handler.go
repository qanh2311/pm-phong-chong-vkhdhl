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

type DocumentTypeHandler struct {
	repo *repositories.DocumentTypeRepository
}

func NewDocumentTypeHandler(
	repo *repositories.DocumentTypeRepository,
) *DocumentTypeHandler {
	return &DocumentTypeHandler{repo: repo}
}

// GET /api/document-types
func (h *DocumentTypeHandler) List(
	w http.ResponseWriter,
	r *http.Request,
) {
	search := strings.TrimSpace(searchQuery(r))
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
	types, err := h.repo.List(r.Context(), search, limit, offset)

	if err != nil {
		log.Printf("ListDocumentTypes: %v", err)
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
			log.Printf("CountDocumentTypes: %v", err)
			http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
			return
		}
	}
	if err := writeListResponse(w, pagination, types, total); err != nil {
		log.Printf("Encode document types: %v", err)
	}
}

// POST /api/document-types
func (h *DocumentTypeHandler) Create(
	w http.ResponseWriter,
	r *http.Request,
) {
	var input models.CreateDocumentTypeRequest

	if !decodeJSONBody(w, r, &input, 1<<20) {
		return
	}

	// Chuẩn hóa và validate.
	input.Name = strings.TrimSpace(input.Name)
	input.Description = strings.TrimSpace(input.Description)

	nameLength := utf8.RuneCountInString(input.Name)

	if input.Name == "" {
		http.Error(w, "Tên loại tài liệu không được để trống", http.StatusBadRequest)
		return
	}
	if nameLength < 2 || nameLength > 150 {
		http.Error(
			w,
			"Tên loại tài liệu phải có từ 2 đến 150 ký tự",
			http.StatusBadRequest,
		)
		return
	}

	// Gọi Repository.
	created, err := h.repo.Create(r.Context(), input)

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case "23505":
				http.Error(w, "Tên loại tài liệu đã tồn tại", http.StatusConflict)
				return
			case "23514":
				http.Error(w, "Tên loại tài liệu phải có ít nhất 2 ký tự", http.StatusBadRequest)
				return
			case "22001":
				http.Error(w, "Tên loại tài liệu không được vượt quá 150 ký tự", http.StatusBadRequest)
				return
			}
		}

		log.Printf("CreateDocumentType: %v", err)
		http.Error(
			w,
			"Có lỗi hệ thống, vui lòng thử lại",
			http.StatusInternalServerError,
		)
		return
	}

	// Trả về bản ghi vừa tạo.
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(created); err != nil {
		log.Printf("Encode created document type: %v", err)
	}
}

// PUT /api/document-types/{id}
func (h *DocumentTypeHandler) Update(
	w http.ResponseWriter,
	r *http.Request,
) {
	// 1. Lấy ID từ URL.
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)

	if err != nil || id <= 0 {
		http.Error(w, "ID không hợp lệ", http.StatusBadRequest)
		return
	}

	// 2. Nhận JSON.
	var input models.CreateDocumentTypeRequest

	if !decodeJSONBody(w, r, &input, 1<<20) {
		return
	}

	// 3. Validate.
	input.Name = strings.TrimSpace(input.Name)
	input.Description = strings.TrimSpace(input.Description)

	length := utf8.RuneCountInString(input.Name)

	if input.Name == "" {
		http.Error(w, "Tên loại tài liệu không được để trống", http.StatusBadRequest)
		return
	}
	if length < 2 || length > 150 {
		http.Error(
			w,
			"Tên loại tài liệu phải có từ 2 đến 150 ký tự",
			http.StatusBadRequest,
		)
		return
	}

	// 4. Gọi Repository.
	updated, err := h.repo.Update(r.Context(), id, input)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "Không tìm thấy loại tài liệu", http.StatusNotFound)
			return
		}

		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case "23505":
				http.Error(w, "Tên loại tài liệu đã tồn tại", http.StatusConflict)
				return
			case "23514":
				http.Error(w, "Tên loại tài liệu phải có ít nhất 2 ký tự", http.StatusBadRequest)
				return
			case "22001":
				http.Error(w, "Tên loại tài liệu không được vượt quá 150 ký tự", http.StatusBadRequest)
				return
			}
		}

		log.Printf("UpdateDocumentType: %v", err)
		http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
		return
	}

	// 5. Trả dữ liệu sau khi sửa.
	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(updated); err != nil {
		log.Printf("Encode updated document type: %v", err)
	}
}

// DELETE /api/document-types/{id}
func (h *DocumentTypeHandler) Delete(
	w http.ResponseWriter,
	r *http.Request,
) {
	// 1. Kiểm tra ID.
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "ID không hợp lệ", http.StatusBadRequest)
		return
	}

	// 2. Yêu cầu Repository xóa.
	err = h.repo.Delete(r.Context(), id)

	if writeDocumentTypeDeleteError(w, err) {
		return
	}

	if err != nil {
		log.Printf("DeleteDocumentType: %v", err)
		http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
		return
	}

	// 4. Xóa thành công.
	w.WriteHeader(http.StatusNoContent)
}

func writeDocumentTypeDeleteError(w http.ResponseWriter, err error) bool {
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "Không tìm thấy loại tài liệu", http.StatusNotFound)
		return true
	}
	if errors.Is(err, repositories.ErrDocumentTypeHasActiveDocuments) {
		http.Error(w, "Không thể xóa: Loại tài liệu đang được sử dụng", http.StatusConflict)
		return true
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		http.Error(w, "Không thể xóa loại tài liệu đang được sử dụng", http.StatusConflict)
		return true
	}
	return false
}
