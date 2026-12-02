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

const maxLegalDocumentFileSize = 10 << 20 // 10 MB

type LegalDocumentFileHandler struct {
	repo       *repositories.LegalDocumentFileRepository
	storageDir string
}

func NewLegalDocumentFileHandler(
	repo *repositories.LegalDocumentFileRepository,
	storageDir string,
) *LegalDocumentFileHandler {
	return &LegalDocumentFileHandler{
		repo:       repo,
		storageDir: storageDir,
	}
}

func parseLegalDocumentFileID(
	r *http.Request,
	key string,
) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue(key), 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("ID không hợp lệ")
	}
	return id, nil
}

// GET /api/legal-documents/{id}/files
func (h *LegalDocumentFileHandler) List(
	w http.ResponseWriter,
	r *http.Request,
) {
	documentID, err := parseLegalDocumentFileID(r, "id")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	exists, err := h.repo.DocumentExists(r.Context(), documentID)
	if err != nil {
		log.Printf("Check legal document: %v", err)
		http.Error(w, "Có lỗi hệ thống", http.StatusInternalServerError)
		return
	}

	if !exists {
		http.Error(w, "Không tìm thấy văn bản pháp luật", http.StatusNotFound)
		return
	}

	files, err := h.repo.List(r.Context(), documentID)
	if err != nil {
		log.Printf("ListLegalDocumentFiles: %v", err)
		http.Error(w, "Có lỗi hệ thống", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(files)
}

// POST /api/legal-documents/{id}/files
func (h *LegalDocumentFileHandler) Upload(
	w http.ResponseWriter,
	r *http.Request,
) {
	documentID, err := parseLegalDocumentFileID(r, "id")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	exists, err := h.repo.DocumentExists(r.Context(), documentID)
	if err != nil {
		log.Printf("Check legal document for upload: %v", err)
		http.Error(w, "Có lỗi hệ thống", http.StatusInternalServerError)
		return
	}

	if !exists {
		http.Error(w, "Không tìm thấy văn bản pháp luật", http.StatusNotFound)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 11<<20)
	defer r.Body.Close()

	if r.ContentLength > 11<<20 {
		http.Error(w, "Dung lượng file vượt quá 10 MB", http.StatusRequestEntityTooLarge)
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
			http.Error(w, "Dung lượng file vượt quá 10 MB", http.StatusRequestEntityTooLarge)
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

	name := path.Base(strings.ReplaceAll(part.FileName(), "\\", "/"))

	if name == "." ||
		name == ".." ||
		strings.TrimSpace(name) == "" ||
		utf8.RuneCountInString(name) > 255 ||
		strings.IndexFunc(name, unicode.IsControl) >= 0 {
		http.Error(w, "Tên file không hợp lệ", http.StatusBadRequest)
		return
	}

	ext := strings.ToLower(filepath.Ext(name))

	data, err := io.ReadAll(
		io.LimitReader(part, maxLegalDocumentFileSize+1),
	)
	if err != nil {
		if isRequestTooLarge(err) {
			http.Error(w, "Dung lượng file vượt quá 10 MB", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "Không thể đọc file", http.StatusBadRequest)
		return
	}

	if len(data) == 0 {
		http.Error(w, "File trống", http.StatusBadRequest)
		return
	}

	if len(data) > maxLegalDocumentFileSize {
		http.Error(w, "Dung lượng file vượt quá 10 MB", http.StatusRequestEntityTooLarge)
		return
	}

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
		reader, zipErr := zip.NewReader(
			bytes.NewReader(data),
			int64(len(data)),
		)

		if zipErr == nil {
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

	if err := os.MkdirAll(h.storageDir, 0700); err != nil {
		log.Printf("Create legal document upload directory: %v", err)
		http.Error(w, "Có lỗi hệ thống", http.StatusInternalServerError)
		return
	}

	var token [16]byte
	if _, err := rand.Read(token[:]); err != nil {
		log.Printf("Generate stored filename: %v", err)
		http.Error(w, "Có lỗi hệ thống", http.StatusInternalServerError)
		return
	}

	storedName := hex.EncodeToString(token[:]) + ext
	destination := filepath.Join(h.storageDir, storedName)

	file, err := os.OpenFile(
		destination,
		os.O_CREATE|os.O_EXCL|os.O_WRONLY,
		0600,
	)
	if err != nil {
		log.Printf("Create uploaded legal document file: %v", err)
		http.Error(w, "Có lỗi hệ thống", http.StatusInternalServerError)
		return
	}

	_, writeErr := file.Write(data)
	closeErr := file.Close()

	if writeErr != nil || closeErr != nil {
		_ = os.Remove(destination)
		log.Printf("Write uploaded legal document file: %v %v", writeErr, closeErr)
		http.Error(w, "Có lỗi hệ thống", http.StatusInternalServerError)
		return
	}

	// uploaded_by hiện để nil; sẽ nối với thông tin user
	// trong authentication context ở bước hoàn thiện.
	created, err := h.repo.Create(
		r.Context(),
		documentID,
		name,
		storedName,
		detected,
		int64(len(data)),
		nil,
	)
	if err != nil {
		_ = os.Remove(destination)

		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "Không tìm thấy văn bản pháp luật", http.StatusNotFound)
			return
		}

		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case "23503":
				http.Error(w, "Văn bản pháp luật không tồn tại", http.StatusBadRequest)
				return
			case "23514":
				http.Error(w, "Dung lượng file không hợp lệ", http.StatusBadRequest)
				return
			case "22001":
				http.Error(w, "Tên file vượt quá giới hạn lưu trữ", http.StatusBadRequest)
				return
			}
		}

		log.Printf("CreateLegalDocumentFile: %v", err)
		http.Error(w, "Có lỗi hệ thống", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(created)
}

// GET /api/legal-document-files/{id}/view
// GET /api/legal-document-files/{id}/download
func (h *LegalDocumentFileHandler) ServeFile(
	w http.ResponseWriter,
	r *http.Request,
	download bool,
) {
	id, err := parseLegalDocumentFileID(r, "id")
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
		log.Printf("Get legal document file: %v", err)
		http.Error(w, "Có lỗi hệ thống", http.StatusInternalServerError)
		return
	}

	if stored.StoragePath == "" ||
		stored.StoragePath == "." ||
		stored.StoragePath == ".." ||
		strings.ContainsAny(stored.StoragePath, "/\\") {
		http.Error(w, "Đường dẫn file không hợp lệ", http.StatusInternalServerError)
		return
	}

	filePath := filepath.Join(h.storageDir, stored.StoragePath)

	file, err := os.Open(filePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			http.Error(w, "Không tìm thấy file trên máy chủ", http.StatusNotFound)
			return
		}
		log.Printf("Open legal document file: %v", err)
		http.Error(w, "Có lỗi hệ thống", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		log.Printf("Stat legal document file: %v", err)
		http.Error(w, "Có lỗi hệ thống", http.StatusInternalServerError)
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

	http.ServeContent(w, r, stored.OriginalName, info.ModTime(), file)
}

// DELETE /api/legal-document-files/{id}
func (h *LegalDocumentFileHandler) Delete(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := parseLegalDocumentFileID(r, "id")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := h.repo.Delete(r.Context(), id); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "Không tìm thấy file", http.StatusNotFound)
			return
		}

		log.Printf("Delete legal document file: %v", err)
		http.Error(w, "Có lỗi hệ thống", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
