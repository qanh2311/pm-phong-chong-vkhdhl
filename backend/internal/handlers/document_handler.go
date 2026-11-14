package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"
	"unicode/utf8"

	"example.com/pm-phong-chong-vkhdhl/backend/internal/models"
	"example.com/pm-phong-chong-vkhdhl/backend/internal/repositories"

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
	documents, err := h.repo.List(r.Context())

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
