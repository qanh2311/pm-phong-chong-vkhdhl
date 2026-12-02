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
	search := strings.TrimSpace(searchQuery(r))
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

	pagination, err := parsePagination(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	limit, offset := pagination.sqlLimitOffset()
	documents, err := h.repo.List(r.Context(), search, documentTypeID, limit, offset)

	if err != nil {
		log.Printf("ListDocuments: %v", err)

		http.Error(
			w,
			"Có lỗi hệ thống, vui lòng thử lại",
			http.StatusInternalServerError,
		)
		return
	}

	total := int64(0)
	if !pagination.reference {
		total, err = h.repo.Count(r.Context(), search, documentTypeID)
		if err != nil {
			log.Printf("CountDocuments: %v", err)
			http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
			return
		}
	}
	if err := writeListResponse(w, pagination, documents, total); err != nil {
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

	if !decodeJSONBody(w, r, &input, 1<<20) {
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
	titleLength := utf8.RuneCountInString(input.Title)
	if input.Title == "" {
		http.Error(w, "Tiêu đề tài liệu không được để trống", http.StatusBadRequest)
		return
	}
	if titleLength < 2 || titleLength > 255 {
		http.Error(
			w,
			"Tiêu đề phải có từ 2 đến 255 ký tự",
			http.StatusBadRequest,
		)
		return
	}

	// Gọi Repository để lưu database.
	created, err := h.repo.Create(r.Context(), input)

	if err != nil {
		// Kiểm tra lỗi liên kết VKHDHL
		if writeDocumentWMDTypeError(w, err) {
			return
		}
		if errors.Is(err, repositories.ErrDocumentTypeNotFound) {
			http.Error(w, "Loại tài liệu không tồn tại hoặc đã bị xóa", http.StatusBadRequest)
			return
		}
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

		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case "23514":
				http.Error(w, "Tiêu đề tài liệu phải có ít nhất 2 ký tự", http.StatusBadRequest)
				return
			case "22001":
				http.Error(w, "Tiêu đề tài liệu không được vượt quá 255 ký tự", http.StatusBadRequest)
				return
			}
		}

		log.Printf("CreateDocument: %v", err)

		http.Error(
			w,
			"Có lỗi hệ thống, vui lòng thử lại",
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

	if !decodeJSONBody(w, r, &input, 1<<20) {
		return
	}

	// 3. Chuẩn hóa dữ liệu.
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	// Kiểm tra tiêu đề.
	titleLength := utf8.RuneCountInString(input.Title)

	if input.Title == "" {
		http.Error(w, "Tiêu đề tài liệu không được để trống", http.StatusBadRequest)
		return
	}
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

	// Kiểm tra lỗi liên kết loại VKHDHL
	if writeDocumentWMDTypeError(w, err) {
		return
	}
	if errors.Is(err, repositories.ErrDocumentTypeNotFound) {
		http.Error(w, "Loại tài liệu không tồn tại hoặc đã bị xóa", http.StatusBadRequest)
		return
	}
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
			http.Error(w, "Không tìm thấy loại tài liệu được chọn", http.StatusBadRequest)
			return

		case "23514":
			http.Error(w, "Tiêu đề tài liệu phải có ít nhất 2 ký tự", http.StatusBadRequest)
			return

		case "22001":
			http.Error(w, "Tiêu đề tài liệu không được vượt quá 255 ký tự", http.StatusBadRequest)
			return
		}
	}

	// Lỗi khác.
	if err != nil {
		log.Printf("UpdateDocument: %v", err)
		http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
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

	if err != nil {
		log.Printf("DeleteDocument: %v", err)
		http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
		return
	}

	// 4. Xóa thành công.
	w.WriteHeader(http.StatusNoContent)
}

func decodeJSONBody(
	w http.ResponseWriter,
	r *http.Request,
	destination any,
	maxBytes int64,
) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
	defer r.Body.Close()

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(destination); err != nil {
		writeJSONDecodeError(w, err)
		return false
	}

	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		writeJSONDecodeError(w, err)
		return false
	}

	return true
}

func writeJSONDecodeError(w http.ResponseWriter, err error) {
	var maxBytesError *http.MaxBytesError
	if errors.As(err, &maxBytesError) {
		http.Error(w, "Dung lượng request vượt giới hạn 1 MB", http.StatusRequestEntityTooLarge)
		return
	}

	var typeError *json.UnmarshalTypeError
	if errors.As(err, &typeError) {
		if typeError.Field == "" {
			http.Error(w, "Cấu trúc dữ liệu JSON không hợp lệ", http.StatusBadRequest)
			return
		}
		http.Error(w, "Kiểu dữ liệu của trường "+typeError.Field+" không hợp lệ", http.StatusBadRequest)
		return
	}

	if err == nil {
		http.Error(w, "Request chỉ được chứa một đối tượng JSON", http.StatusBadRequest)
		return
	}

	if strings.HasPrefix(err.Error(), "json: unknown field ") {
		http.Error(w, "Request chứa trường không được hỗ trợ", http.StatusBadRequest)
		return
	}

	http.Error(w, "JSON không hợp lệ", http.StatusBadRequest)
}

func isRequestTooLarge(err error) bool {
	var maxBytesError *http.MaxBytesError
	return errors.As(err, &maxBytesError)
}

func writeDocumentWMDTypeError(
	w http.ResponseWriter,
	err error,
) bool {
	switch {
	case errors.Is(err, repositories.ErrDocumentWMDTypeIDsInvalid):
		http.Error(
			w,
			"Danh sách loại VKHDHL không hợp lệ",
			http.StatusBadRequest,
		)

	case errors.Is(err, repositories.ErrDocumentWMDTypeNotFound):
		http.Error(
			w,
			"Loại VKHDHL không tồn tại",
			http.StatusBadRequest,
		)

	case errors.Is(err, repositories.ErrDocumentWMDTypeInactive):
		http.Error(
			w,
			"Loại VKHDHL đã ngừng sử dụng, không thể liên kết với tài liệu",
			http.StatusConflict,
		)

	default:
		return false
	}
	return true
}
