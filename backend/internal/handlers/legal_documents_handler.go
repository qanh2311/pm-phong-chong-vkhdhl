package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"example.com/pm-phong-chong-vkhdhl/backend/internal/models"
	"example.com/pm-phong-chong-vkhdhl/backend/internal/repositories"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type LegalDocumentHandler struct {
	repo *repositories.LegalDocumentRepository
}

func NewLegalDocumentHandler(
	repo *repositories.LegalDocumentRepository,
) *LegalDocumentHandler {
	return &LegalDocumentHandler{repo: repo}
}

// ==========================================
// GET /api/legal-documents
// ==========================================

func (h *LegalDocumentHandler) List(
	w http.ResponseWriter,
	r *http.Request,
) {
	query := r.URL.Query()

	search := strings.TrimSpace(searchQuery(r))
	scope := query.Get("scope")
	status := query.Get("status")

	if utf8.RuneCountInString(search) > 255 {
		http.Error(w, "Từ khóa tìm kiếm không được vượt quá 255 ký tự", http.StatusBadRequest)
		return
	}

	if scope == "" {
		scope = "all"
	}

	if status == "" {
		status = "all"
	}

	if !isValidLegalDocumentScopeFilter(scope) {
		http.Error(w, "Phạm vi văn bản không hợp lệ", http.StatusBadRequest)
		return
	}

	if !isValidLegalDocumentStatusFilter(status) {
		http.Error(w, "Trạng thái văn bản không hợp lệ", http.StatusBadRequest)
		return
	}

	legalDocTypeID, ok := parseOptionalID(query.Get("legal_doc_type_id"))
	if !ok {
		http.Error(w, "Legal document type ID không hợp lệ", http.StatusBadRequest)
		return
	}

	issuingAuthorityID, ok := parseOptionalID(query.Get("issuing_authority_id"))
	if !ok {
		http.Error(w, "Issuing authority ID không hợp lệ", http.StatusBadRequest)
		return
	}

	countryID, ok := parseOptionalID(query.Get("country_id"))
	if !ok {
		http.Error(w, "Country ID không hợp lệ", http.StatusBadRequest)
		return
	}

	pagination, err := parsePagination(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	limit, offset := pagination.sqlLimitOffset()

	items, err := h.repo.List(
		r.Context(),
		search,
		scope,
		status,
		legalDocTypeID,
		issuingAuthorityID,
		countryID,
		limit,
		offset,
	)
	if err != nil {
		log.Printf("ListLegalDocuments: %v", err)
		http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
		return
	}

	total := int64(0)
	if !pagination.reference {
		total, err = h.repo.Count(
			r.Context(),
			search,
			scope,
			status,
			legalDocTypeID,
			issuingAuthorityID,
			countryID,
		)
		if err != nil {
			log.Printf("CountLegalDocuments: %v", err)
			http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
			return
		}
	}
	if err := writeListResponse(w, pagination, items, total); err != nil {
		log.Printf("Encode legal documents: %v", err)
	}
}

// ==========================================
// GET /api/legal-documents/{id}
// ==========================================

func (h *LegalDocumentHandler) Get(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, ok := parsePathID(w, r)
	if !ok {
		return
	}

	item, err := h.repo.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "Không tìm thấy văn bản pháp luật", http.StatusNotFound)
			return
		}

		log.Printf("GetLegalDocument: %v", err)
		http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(item); err != nil {
		log.Printf("Encode legal document: %v", err)
	}
}

// ==========================================
// POST /api/legal-documents
// ==========================================

func (h *LegalDocumentHandler) Create(
	w http.ResponseWriter,
	r *http.Request,
) {
	var input models.CreateLegalDocumentRequest

	if !decodeJSONBody(w, r, &input, 1<<20) {
		return
	}

	normalizeLegalDocumentInput(
		&input.Scope,
		&input.Status,
		&input.Title,
		input.DocumentNumber,
		input.Summary,
	)
	input.DocumentNumber = normalizedNullableText(input.DocumentNumber)
	input.Summary = normalizedNullableText(input.Summary)

	if err := validateLegalDocumentInput(
		input.Scope,
		input.Status,
		input.Title,
		input.LegalDocTypeID,
		input.IssuingAuthorityID,
		input.CountryID,
		input.DocumentNumber,
		input.IssuedDate,
		input.EffectiveDate,
		input.ExpiryDate,
	); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	session, ok := AuthSessionFromContext(r.Context())
	if !ok {
		http.Error(w, "Yêu cầu đăng nhập", http.StatusUnauthorized)
		return
	}

	created, err := h.repo.Create(r.Context(), input, &session.UserID)
	if err != nil {
		if writeLegalDocumentDatabaseError(w, err) {
			return
		}

		log.Printf("CreateLegalDocument: %v", err)
		http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(created); err != nil {
		log.Printf("Encode created legal document: %v", err)
	}
}

// ==========================================
// PUT /api/legal-documents/{id}
// ==========================================

func (h *LegalDocumentHandler) Update(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, ok := parsePathID(w, r)
	if !ok {
		return
	}

	var input models.UpdateLegalDocumentRequest

	if !decodeJSONBody(w, r, &input, 1<<20) {
		return
	}

	normalizeLegalDocumentInput(
		&input.Scope,
		&input.Status,
		&input.Title,
		input.DocumentNumber,
		input.Summary,
	)
	input.DocumentNumber = normalizedNullableText(input.DocumentNumber)
	input.Summary = normalizedNullableText(input.Summary)

	if err := validateLegalDocumentInput(
		input.Scope,
		input.Status,
		input.Title,
		input.LegalDocTypeID,
		input.IssuingAuthorityID,
		input.CountryID,
		input.DocumentNumber,
		input.IssuedDate,
		input.EffectiveDate,
		input.ExpiryDate,
	); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	session, ok := AuthSessionFromContext(r.Context())
	if !ok {
		http.Error(w, "Yêu cầu đăng nhập", http.StatusUnauthorized)
		return
	}

	updated, err := h.repo.Update(r.Context(), id, input, &session.UserID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "Không tìm thấy văn bản pháp luật", http.StatusNotFound)
			return
		}

		if writeLegalDocumentDatabaseError(w, err) {
			return
		}

		log.Printf("UpdateLegalDocument: %v", err)
		http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(updated); err != nil {
		log.Printf("Encode updated legal document: %v", err)
	}
}

// ==========================================
// DELETE /api/legal-documents/{id}
// ==========================================

func (h *LegalDocumentHandler) Delete(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, ok := parsePathID(w, r)
	if !ok {
		return
	}

	session, ok := AuthSessionFromContext(r.Context())
	if !ok {
		http.Error(w, "Yêu cầu đăng nhập", http.StatusUnauthorized)
		return
	}

	err := h.repo.Delete(r.Context(), id, &session.UserID)

	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "Không tìm thấy văn bản pháp luật", http.StatusNotFound)
		return
	}

	if err != nil {
		log.Printf("DeleteLegalDocument: %v", err)
		http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// ==========================================
// VALIDATION HELPERS
// ==========================================

func normalizeLegalDocumentInput(
	scope *string,
	status *string,
	title *string,
	documentNumber *string,
	summary *string,
) {
	*scope = strings.TrimSpace(*scope)
	*status = strings.TrimSpace(*status)
	*title = strings.TrimSpace(*title)

	if documentNumber != nil {
		*documentNumber = strings.TrimSpace(*documentNumber)
	}

	if summary != nil {
		*summary = strings.TrimSpace(*summary)
	}
}

func normalizedNullableText(value *string) *string {
	if value == nil {
		return nil
	}

	normalized := strings.TrimSpace(*value)
	if normalized == "" {
		return nil
	}

	return &normalized
}

func validateLegalDocumentInput(
	scope string,
	status string,
	title string,
	legalDocTypeID int64,
	issuingAuthorityID *int64,
	countryID *int64,
	documentNumber *string,
	issuedDate *string,
	effectiveDate *string,
	expiryDate *string,
) error {
	if !isValidLegalDocumentScope(scope) {
		return fmt.Errorf("phạm vi văn bản không hợp lệ")
	}

	if !isValidLegalDocumentStatus(status) {
		return fmt.Errorf("trạng thái văn bản không hợp lệ")
	}

	titleLength := utf8.RuneCountInString(title)
	if titleLength < 2 {
		return fmt.Errorf("tiêu đề phải có ít nhất 2 ký tự")
	}
	if titleLength > 500 {
		return fmt.Errorf("tiêu đề không được vượt quá 500 ký tự")
	}

	if documentNumber != nil &&
		utf8.RuneCountInString(*documentNumber) > 100 {
		return fmt.Errorf("số hiệu văn bản không được vượt quá 100 ký tự")
	}

	if legalDocTypeID <= 0 {
		return fmt.Errorf("Legal document type ID không hợp lệ")
	}

	if issuingAuthorityID != nil && *issuingAuthorityID <= 0 {
		return fmt.Errorf("Issuing authority ID không hợp lệ")
	}

	if countryID != nil && *countryID <= 0 {
		return fmt.Errorf("Country ID không hợp lệ")
	}

	if scope == models.LegalDocumentScopeForeign && countryID == nil {
		return fmt.Errorf("Văn bản nước ngoài bắt buộc phải có quốc gia")
	}

	dateFields := []struct {
		name  string
		value *string
	}{
		{name: "Ngày ban hành", value: issuedDate},
		{name: "Ngày có hiệu lực", value: effectiveDate},
		{name: "Ngày hết hiệu lực", value: expiryDate},
	}

	for _, field := range dateFields {
		if field.value == nil || *field.value == "" {
			continue
		}
		if _, err := time.Parse("2006-01-02", *field.value); err != nil {
			return fmt.Errorf("%s không hợp lệ, định dạng phải là YYYY-MM-DD", field.name)
		}
	}

	if effectiveDate != nil && expiryDate != nil &&
		*effectiveDate != "" && *expiryDate != "" &&
		*expiryDate < *effectiveDate {
		return fmt.Errorf("Ngày hết hiệu lực không được trước ngày có hiệu lực")
	}

	return nil
}

func isValidLegalDocumentScope(scope string) bool {
	switch scope {
	case models.LegalDocumentScopeDomestic,
		models.LegalDocumentScopeInternational,
		models.LegalDocumentScopeUNSCResolution,
		models.LegalDocumentScopeForeign:
		return true
	default:
		return false
	}
}

func isValidLegalDocumentStatus(status string) bool {
	switch status {
	case models.LegalDocumentStatusEffective,
		models.LegalDocumentStatusExpired,
		models.LegalDocumentStatusRepealed:
		return true
	default:
		return false
	}
}

func isValidLegalDocumentScopeFilter(scope string) bool {
	return scope == "all" || isValidLegalDocumentScope(scope)
}

func isValidLegalDocumentStatusFilter(status string) bool {
	return status == "all" || isValidLegalDocumentStatus(status)
}

func parseOptionalID(value string) (int64, bool) {
	if value == "" {
		return 0, true
	}

	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}

	return id, true
}

func parsePathID(
	w http.ResponseWriter,
	r *http.Request,
) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "ID không hợp lệ", http.StatusBadRequest)
		return 0, false
	}

	return id, true
}

// ==========================================
// DATABASE ERROR HANDLING
// ==========================================

func writeLegalDocumentDatabaseError(
	w http.ResponseWriter,
	err error,
) bool {
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "Không tìm thấy dữ liệu tham chiếu", http.StatusNotFound)
		return true
	}

	var pgErr *pgconn.PgError

	if !errors.As(err, &pgErr) {
		return false
	}

	switch pgErr.Code {
	case "23505":
		http.Error(w, "Văn bản pháp luật đã tồn tại", http.StatusConflict)
		return true

	case "23514":
		http.Error(w, "Dữ liệu văn bản pháp luật không hợp lệ", http.StatusBadRequest)
		return true

	case "23503":
		http.Error(w, "Dữ liệu tham chiếu không tồn tại hoặc đang được sử dụng", http.StatusBadRequest)
		return true

	case "22001":
		http.Error(w, "Một trường dữ liệu vượt quá độ dài cho phép", http.StatusBadRequest)
		return true
	}

	return false
}
