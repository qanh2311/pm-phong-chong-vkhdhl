package handlers

import (
	"encoding/json"
	"errors"
	"io"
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
	search := strings.TrimSpace(r.URL.Query().Get("q"))
	if utf8.RuneCountInString(search) > 255 {
		http.Error(
			w,
			"Từ khóa tìm kiếm không được vượt quá 255 ký tự",
			http.StatusBadRequest,
		)
		return
	}

	types, err := h.repo.List(r.Context(), search)

	if err != nil {
		log.Printf("ListDocumentTypes: %v", err)
		http.Error(
			w,
			"Lỗi khi lấy danh sách",
			http.StatusInternalServerError,
		)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(types); err != nil {
		log.Printf("Encode document types: %v", err)
	}
}

// POST /api/document-types
func (h *DocumentTypeHandler) Create(
	w http.ResponseWriter,
	r *http.Request,
) {
	var input models.CreateDocumentTypeRequest

	// Giới hạn request body tối đa 1 MB.
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&input); err != nil {
		http.Error(w, "JSON không hợp lệ", http.StatusBadRequest)
		return
	}

	// Không chấp nhận nhiều JSON trong cùng request.
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		http.Error(w, "JSON không hợp lệ", http.StatusBadRequest)
		return
	}

	// Chuẩn hóa và validate.
	input.Name = strings.TrimSpace(input.Name)
	input.Description = strings.TrimSpace(input.Description)

	nameLength := utf8.RuneCountInString(input.Name)

	if nameLength < 2 || nameLength > 150 {
		http.Error(
			w,
			"Tên phải có từ 2 đến 150 ký tự",
			http.StatusBadRequest,
		)
		return
	}

	// Gọi Repository.
	created, err := h.repo.Create(r.Context(), input)

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			http.Error(
				w,
				"Tên loại tài liệu đã tồn tại",
				http.StatusConflict,
			)
			return
		}

		log.Printf("CreateDocumentType: %v", err)
		http.Error(
			w,
			"Lỗi khi thêm loại tài liệu",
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

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&input); err != nil {
		http.Error(w, "JSON không hợp lệ", http.StatusBadRequest)
		return
	}

	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		http.Error(w, "JSON không hợp lệ", http.StatusBadRequest)
		return
	}

	// 3. Validate.
	input.Name = strings.TrimSpace(input.Name)
	input.Description = strings.TrimSpace(input.Description)

	length := utf8.RuneCountInString(input.Name)

	if length < 2 || length > 150 {
		http.Error(
			w,
			"Tên phải từ 2 đến 150 ký tự",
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

		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			http.Error(w, "Tên loại tài liệu đã tồn tại", http.StatusConflict)
			return
		}

		log.Printf("UpdateDocumentType: %v", err)
		http.Error(w, "Không thể cập nhật", http.StatusInternalServerError)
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

    if errors.Is(err, pgx.ErrNoRows) {
        http.Error(w, "Không tìm thấy loại tài liệu", http.StatusNotFound)
        return
    }

    // 3. Kiểm tra khóa ngoại.
    var pgErr *pgconn.PgError
    if errors.As(err, &pgErr) && pgErr.Code == "23503" {
        http.Error(
            w,
            "Không thể xóa: Loại tài liệu đang được sử dụng",
            http.StatusConflict,
        )
        return
    }

    if err != nil {
        log.Printf("DeleteDocumentType: %v", err)
        http.Error(w, "Không thể xóa loại tài liệu", http.StatusInternalServerError)
        return
    }

    // 4. Xóa thành công.
    w.WriteHeader(http.StatusNoContent)
}
