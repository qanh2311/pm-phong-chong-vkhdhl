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

// Handler nhận HTTP request.
type DocumentHandler struct {
	repo *repositories.DocumentRepository
}

// Constructor.
func NewDocumentHandler(
	repo *repositories.DocumentRepository,
) *DocumentHandler {
	return &DocumentHandler{
		repo: repo,
	}
}

// ======================================
// GET /api/documents
// ======================================

func (h *DocumentHandler) List(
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

	documentTypeID := int64(0)
	if rawTypeID := r.URL.Query().Get("type_id"); rawTypeID != "" {
		parsedID, err := strconv.ParseInt(rawTypeID, 10, 64)
		if err != nil || parsedID <= 0 {
			http.Error(w, "Loại tài liệu không hợp lệ", http.StatusBadRequest)
			return
		}
		documentTypeID = parsedID
	}

	documents, err := h.repo.List(r.Context(), search, documentTypeID)

	if err != nil {
		log.Printf("ListDocuments: %v", err)

		http.Error(
			w,
			"Không thể lấy danh sách tài liệu",
			http.StatusInternalServerError,
		)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(documents); err != nil {
		log.Printf("Encode documents: %v", err)
	}
}

// ======================================
// POST /api/documents
// ======================================

func (h *DocumentHandler) Create(
	w http.ResponseWriter,
	r *http.Request,
) {
	var input models.CreateDocumentRequest

	// Giới hạn kích thước JSON tối đa 1 MB.
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	// Đọc dữ liệu từ React.
	if err := decoder.Decode(&input); err != nil {
		http.Error(
			w,
			"JSON không hợp lệ",
			http.StatusBadRequest,
		)
		return
	}

	// Không chấp nhận nhiều JSON trong request.
	var extra any

	if err := decoder.Decode(&extra); err != io.EOF {
		http.Error(
			w,
			"JSON không hợp lệ",
			http.StatusBadRequest,
		)
		return
	}

	// Chuẩn hóa dữ liệu.
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	// Kiểm tra loại tài liệu.
	if input.DocumentTypeID <= 0 {
		http.Error(
			w,
			"Loại tài liệu không hợp lệ",
			http.StatusBadRequest,
		)
		return
	}

	// Kiểm tra tiêu đề.
	if utf8.RuneCountInString(input.Title) < 2 {
		http.Error(
			w,
			"Tiêu đề phải có ít nhất 2 ký tự",
			http.StatusBadRequest,
		)
		return
	}

	// Gọi Repository để lưu database.
	created, err := h.repo.Create(r.Context(), input)

	if err != nil {
		var pgErr *pgconn.PgError

		// FK không tồn tại, ví dụ document_type_id sai.
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			http.Error(
				w,
				"Loại tài liệu không tồn tại",
				http.StatusBadRequest,
			)
			return
		}

		// Dữ liệu vi phạm CHECK hoặc vượt giới hạn cột.
		if errors.As(err, &pgErr) &&
			(pgErr.Code == "23514" || pgErr.Code == "22001") {
			http.Error(
				w,
				"Dữ liệu tài liệu không hợp lệ",
				http.StatusBadRequest,
			)
			return
		}

		log.Printf("CreateDocument: %v", err)

		http.Error(
			w,
			"Lỗi khi tạo tài liệu",
			http.StatusInternalServerError,
		)
		return
	}

	// Trả dữ liệu tạo thành công.
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(created); err != nil {
		log.Printf("Encode created document: %v", err)
	}
}

// ======================================
// PUT /api/documents/{id}
// CẬP NHẬT THÔNG TIN TÀI LIỆU
// ======================================

func (h *DocumentHandler) Update(
	w http.ResponseWriter,
	r *http.Request,
) {
	// 1. Lấy ID tài liệu từ URL.
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)

	if err != nil || id <= 0 {
		http.Error(w, "ID tài liệu không hợp lệ", http.StatusBadRequest)
		return
	}

	// 2. Đọc JSON từ React.
	var input models.CreateDocumentRequest

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&input); err != nil {
		http.Error(w, "JSON không hợp lệ", http.StatusBadRequest)
		return
	}

	// Không cho phép gửi nhiều JSON.
	var extra any

	if err := decoder.Decode(&extra); err != io.EOF {
		http.Error(w, "JSON không hợp lệ", http.StatusBadRequest)
		return
	}

	// 3. Chuẩn hóa dữ liệu.
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	// Kiểm tra tiêu đề.
	titleLength := utf8.RuneCountInString(input.Title)

	if titleLength < 2 || titleLength > 255 {
		http.Error(
			w,
			"Tiêu đề phải có từ 2 đến 255 ký tự",
			http.StatusBadRequest,
		)
		return
	}

	// Kiểm tra loại tài liệu.
	if input.DocumentTypeID <= 0 {
		http.Error(
			w,
			"Loại tài liệu không hợp lệ",
			http.StatusBadRequest,
		)
		return
	}

	// 4. Gọi Repository cập nhật PostgreSQL.
	updated, err := h.repo.Update(r.Context(), id, input)

	// Không tìm thấy hồ sơ.
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "Không tìm thấy tài liệu", http.StatusNotFound)
		return
	}

	// Kiểm tra lỗi ràng buộc PostgreSQL.
	var pgErr *pgconn.PgError

	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23503":
			http.Error(w, "Loại tài liệu không tồn tại", http.StatusBadRequest)
			return

		case "23514", "22001":
			http.Error(w, "Dữ liệu không hợp lệ", http.StatusBadRequest)
			return
		}
	}

	// Lỗi khác.
	if err != nil {
		log.Printf("UpdateDocument: %v", err)
		http.Error(w, "Không thể cập nhật tài liệu", http.StatusInternalServerError)
		return
	}

	// 5. Trả tài liệu vừa cập nhật về React.
	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(updated); err != nil {
		log.Printf("Encode updated document: %v", err)
	}
}


// DELETE /api/documents/{id}
func (h *DocumentHandler) Delete(
    w http.ResponseWriter,
    r *http.Request,
) {
    // 1. Kiểm tra ID.
    id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
    if err != nil || id <= 0 {
        http.Error(w, "ID không hợp lệ", http.StatusBadRequest)
        return
    }

    // 2. Xóa hồ sơ trong database.
    err = h.repo.Delete(r.Context(), id)

    if errors.Is(err, pgx.ErrNoRows) {
        http.Error(w, "Không tìm thấy tài liệu", http.StatusNotFound)
        return
    }

    // 3. Chặn xóa nếu còn file đính kèm.
    var pgErr *pgconn.PgError
    if errors.As(err, &pgErr) && pgErr.Code == "23503" {
        http.Error(
            w,
            "Không thể xóa: Tài liệu vẫn còn file đính kèm",
            http.StatusConflict,
        )
        return
    }

    if err != nil {
        log.Printf("DeleteDocument: %v", err)
        http.Error(w, "Không thể xóa tài liệu", http.StatusInternalServerError)
        return
    }

    // 4. Xóa thành công.
    w.WriteHeader(http.StatusNoContent)
}
