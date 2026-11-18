package handlers

import (
	"archive/zip"
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"example.com/pm-phong-chong-vkhdhl/backend/internal/repositories"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const maxFileSize = 10 << 20 // 10 MB

type DocumentFileHandler struct {
	repo       *repositories.DocumentFileRepository
	storageDir string
}

func NewDocumentFileHandler(
	repo *repositories.DocumentFileRepository,
	storageDir string,
) *DocumentFileHandler {
	return &DocumentFileHandler{
		repo:       repo,
		storageDir: storageDir,
	}
}

func parseFileID(r *http.Request, key string) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue(key), 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("ID không hợp lệ")
	}
	return id, nil
}

// GET /api/documents/{id}/files
func (h *DocumentFileHandler) List(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := parseFileID(r, "id")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	exists, err := h.repo.DocumentExists(r.Context(), id)
	if err != nil {
		log.Printf("Check document for files: %v", err)
		http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
		return
	}
	if !exists {
		http.Error(w, "Không tìm thấy tài liệu", http.StatusNotFound)
		return
	}

	files, err := h.repo.List(r.Context(), id)
	if err != nil {
		log.Printf("ListDocumentFiles: %v", err)
		http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(files)
}

// POST /api/documents/{id}/files
func (h *DocumentFileHandler) Upload(
	w http.ResponseWriter,
	r *http.Request,
) {
	documentID, err := parseFileID(r, "id")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	exists, err := h.repo.DocumentExists(r.Context(), documentID)
	if err != nil {
		log.Printf("Check document for upload: %v", err)
		http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
		return
	}
	if !exists {
		http.Error(w, "Tài liệu không tồn tại", http.StatusNotFound)
		return
	}

	// Giới hạn tổng kích thước request.
	r.Body = http.MaxBytesReader(w, r.Body, 11<<20)
	defer r.Body.Close()
	if r.ContentLength > 11<<20 {
		http.Error(w, "Dung lượng tải lên vượt giới hạn 10 MB", http.StatusRequestEntityTooLarge)
		return
	}

	reader, err := r.MultipartReader()
	if err != nil {
		http.Error(w, "Yêu cầu multipart không hợp lệ", http.StatusBadRequest)
		return
	}

	part, err := reader.NextPart()
	if err != nil {
		if isRequestTooLarge(err) {
			http.Error(w, "Dung lượng tải lên vượt giới hạn 10 MB", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "Chưa có file", http.StatusBadRequest)
		return
	}
	defer part.Close()

	if part.FormName() != "file" || part.FileName() == "" {
		http.Error(w, "Trường file không hợp lệ", http.StatusBadRequest)
		return
	}

	// Chỉ lấy tên file, loại bỏ đường dẫn từ client.
	name := path.Base(strings.ReplaceAll(part.FileName(), "\\", "/"))
	if name == "." || name == ".." || strings.TrimSpace(name) == "" ||
		utf8.RuneCountInString(name) > 255 ||
		strings.IndexFunc(name, unicode.IsControl) >= 0 {
		http.Error(w, "Tên file không hợp lệ", http.StatusBadRequest)
		return
	}

	ext := strings.ToLower(filepath.Ext(name))

	// Đọc tối đa 10 MB + 1 byte để phát hiện quá giới hạn.
	data, err := io.ReadAll(io.LimitReader(part, maxFileSize+1))
	if err != nil {
		if isRequestTooLarge(err) {
			http.Error(w, "Dung lượng tải lên vượt giới hạn 10 MB", http.StatusRequestEntityTooLarge)
			return
		}
		log.Printf("Read uploaded document file: %v", err)
		http.Error(w, "Không thể đọc file", http.StatusBadRequest)
		return
	}

	if len(data) == 0 {
		http.Error(w, "File trống", http.StatusBadRequest)
		return
	}
	if len(data) > maxFileSize {
		http.Error(w, "Dung lượng tải lên vượt giới hạn 10 MB", http.StatusRequestEntityTooLarge)
		return
	}

	// Kiểm tra nội dung file, không chỉ dựa vào phần mở rộng.

	detected := http.DetectContentType(data)
	valid := false

	switch ext {
	case ".pdf":
		valid = detected == "application/pdf"

	case ".png":
		valid = detected == "image/png"

	case ".jpg", ".jpeg":
		valid = detected == "image/jpeg"

	case ".docx", ".xlsx":
		// Word và Excel hiện đại sử dụng cấu trúc ZIP.
		reader, err := zip.NewReader(
			bytes.NewReader(data),
			int64(len(data)),
		)

		if err == nil {
			hasContentTypes := false
			hasMainFile := false

			expectedFile := "word/document.xml"
			mimeType := "application/vnd.openxmlformats-officedocument.wordprocessingml.document"

			if ext == ".xlsx" {
				expectedFile = "xl/workbook.xml"
				mimeType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
			}

			for _, entry := range reader.File {
				if entry.Name == "[Content_Types].xml" {
					hasContentTypes = true
				}

				if entry.Name == expectedFile {
					hasMainFile = true
				}
			}

			if hasContentTypes && hasMainFile {
				valid = true
				detected = mimeType
			}
		}
	}

	if !valid {
		http.Error(
			w,
			"File không hợp lệ. Chỉ hỗ trợ PDF, DOCX, XLSX, PNG, JPG",
			http.StatusUnsupportedMediaType,
		)
		return
	}

	// Tạo thư mục lưu trữ khi upload lần đầu.
	if err := os.MkdirAll(h.storageDir, 0700); err != nil {
		log.Printf("Create upload directory: %v", err)
		http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
		return
	}

	// Đặt tên ngẫu nhiên để tránh trùng hoặc ghi đè file.
	var token [16]byte
	if _, err := rand.Read(token[:]); err != nil {
		log.Printf("Generate stored filename: %v", err)
		http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
		return
	}

	storedName := hex.EncodeToString(token[:]) + ext
	destination := filepath.Join(h.storageDir, storedName)

	f, err := os.OpenFile(
		destination,
		os.O_CREATE|os.O_EXCL|os.O_WRONLY,
		0600,
	)
	if err != nil {
		log.Printf("Create uploaded file: %v", err)
		http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
		return
	}

	_, writeErr := f.Write(data)
	closeErr := f.Close()
	if writeErr != nil || closeErr != nil {
		_ = os.Remove(destination)
		if writeErr != nil {
			log.Printf("Write uploaded file: %v", writeErr)
		}
		if closeErr != nil {
			log.Printf("Close uploaded file: %v", closeErr)
		}
		http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
		return
	}

	// Lưu metadata vào PostgreSQL.
	created, err := h.repo.Create(
		r.Context(),
		documentID,
		name,
		storedName,
		detected,
		int64(len(data)),
	)
	if err != nil {
		_ = os.Remove(destination)
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case "23503":
				http.Error(w, "Tài liệu không tồn tại", http.StatusNotFound)
				return
			case "23514":
				http.Error(w, "Dung lượng file phải lớn hơn 0", http.StatusBadRequest)
				return
			case "22001":
				message := "Thông tin file vượt quá giới hạn lưu trữ"
				if pgErr.ColumnName == "original_name" {
					message = "Tên file không được vượt quá 255 ký tự"
				}
				http.Error(w, message, http.StatusBadRequest)
				return
			}
		}
		log.Printf("CreateDocumentFile: %v", err)
		http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(created)
}

// GET /api/files/{id}/view
// GET /api/files/{id}/download
func (h *DocumentFileHandler) ServeFile(
	w http.ResponseWriter,
	r *http.Request,
	download bool,
) {
	id, err := parseFileID(r, "id")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	stored, err := h.repo.Get(r.Context(), id)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "File không tồn tại", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("Get document file: %v", err)
		http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
		return
	}

	// Chỉ cho đọc tên file lưu trữ, không chấp nhận đường dẫn.
	if stored.StoragePath == "" ||
		stored.StoragePath == "." ||
		stored.StoragePath == ".." ||
		strings.ContainsAny(stored.StoragePath, "/\\") {
		http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
		return
	}

	filePath := filepath.Join(h.storageDir, stored.StoragePath)
	file, err := os.Open(filePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			http.Error(w, "Không tìm thấy file trên máy chủ", http.StatusNotFound)
			return
		}
		log.Printf("Open document file: %v", err)
		http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		log.Printf("Stat document file: %v", err)
		http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
		return
	}

	disposition := "inline"
	if download {
		disposition = "attachment"
	}

	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Type", stored.MimeType)
	w.Header().Set(
		"Content-Disposition",
		mime.FormatMediaType(disposition, map[string]string{
			"filename": stored.OriginalName,
		}),
	)

	http.ServeContent(
		w, r, stored.OriginalName, info.ModTime(), file,
	)
}

// DELETE /api/files/{id}
func (h *DocumentFileHandler) Delete(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := parseFileID(r, "id")
	if err != nil {
		http.Error(w, "ID không hợp lệ", http.StatusBadRequest)
		return
	}

	// 1. Lấy thông tin file từ PostgreSQL.
	stored, err := h.repo.Get(r.Context(), id)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "Không tìm thấy file", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("Get file for deletion: %v", err)
		http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
		return
	}

	// 2. Kiểm tra tên file lưu trữ, chặn đường dẫn bất hợp lệ.
	name := stored.StoragePath
	if name == "" || name == "." || name == ".." ||
		strings.ContainsAny(name, "/\\") {
		http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
		return
	}

	filePath := filepath.Join(h.storageDir, name)

	// 3. Xóa file vật lý.
	err = os.Remove(filePath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Printf("Delete physical file: %v", err)
		http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
		return
	}

	// 4. Xóa bản ghi database.
	if err := h.repo.Delete(r.Context(), id); err != nil {
		log.Printf("Delete file metadata: %v", err)
		http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
		return
	}

	// 204: Xóa thành công.
	w.WriteHeader(http.StatusNoContent)
}
