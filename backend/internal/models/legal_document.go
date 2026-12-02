
package models

import "time"

// ==========================================
// UC09 - LEGAL DOCUMENT
// ==========================================

// Phạm vi văn bản pháp luật.
const (
    LegalDocumentScopeDomestic       = "domestic"
    LegalDocumentScopeInternational  = "international"
    LegalDocumentScopeUNSCResolution = "unsc_resolution"
    LegalDocumentScopeForeign        = "foreign"
)

// Trạng thái văn bản pháp luật.
const (
    LegalDocumentStatusEffective = "effective"
    LegalDocumentStatusExpired   = "expired"
    LegalDocumentStatusRepealed  = "repealed"
)

// ==========================================
// REQUEST
// ==========================================

// Dữ liệu React gửi lên khi tạo văn bản.
type CreateLegalDocumentRequest struct {
    Scope              string  `json:"scope"`
    LegalDocTypeID     int64   `json:"legal_doc_type_id"`
    IssuingAuthorityID *int64  `json:"issuing_authority_id"`
    CountryID          *int64  `json:"country_id"`
    DocumentNumber     *string `json:"document_number"`
    Title              string  `json:"title"`
    Summary            *string `json:"summary"`
    IssuedDate         *string `json:"issued_date"`
    EffectiveDate      *string `json:"effective_date"`
    ExpiryDate         *string `json:"expiry_date"`
    Status             string  `json:"status"`
}

// Dữ liệu React gửi lên khi cập nhật văn bản.
type UpdateLegalDocumentRequest struct {
    Scope              string  `json:"scope"`
    LegalDocTypeID     int64   `json:"legal_doc_type_id"`
    IssuingAuthorityID *int64  `json:"issuing_authority_id"`
    CountryID          *int64  `json:"country_id"`
    DocumentNumber     *string `json:"document_number"`
    Title              string  `json:"title"`
    Summary            *string `json:"summary"`
    IssuedDate         *string `json:"issued_date"`
    EffectiveDate      *string `json:"effective_date"`
    ExpiryDate         *string `json:"expiry_date"`
    Status             string  `json:"status"`
}

// ==========================================
// RESPONSE
// ==========================================

// Dữ liệu Backend trả về React.
type LegalDocumentResponse struct {
    ID                   int64      `json:"id"`
    Scope                string     `json:"scope"`
    LegalDocTypeID       int64      `json:"legal_doc_type_id"`
    LegalDocTypeName     string     `json:"legal_doc_type_name"`
    IssuingAuthorityID   *int64     `json:"issuing_authority_id"`
    IssuingAuthorityName *string    `json:"issuing_authority_name"`
    CountryID            *int64     `json:"country_id"`
    CountryName          *string    `json:"country_name"`
    DocumentNumber       *string    `json:"document_number"`
    Title                string     `json:"title"`
    Summary              *string    `json:"summary"`
    IssuedDate           *time.Time `json:"issued_date"`
    EffectiveDate        *time.Time `json:"effective_date"`
    ExpiryDate           *time.Time `json:"expiry_date"`
    Status               string     `json:"status"`
    CreatedAt            time.Time  `json:"created_at"`
    UpdatedAt            time.Time  `json:"updated_at"`
}
