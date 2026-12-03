package models

import "time"

// ==========================================
// UC10 - DESIGNATED ENTITY
// ==========================================

// Loại đối tượng bị chỉ định.
const (
	DesignatedEntityTypeIndividual   = "individual"
	DesignatedEntityTypeOrganization = "organization"
)

// Loại giấy tờ định danh của cá nhân và tổ chức.
const (
	DesignatedEntityIdentificationTypeNationalID           = "national_id"
	DesignatedEntityIdentificationTypeIdentityCard         = "identity_card"
	DesignatedEntityIdentificationTypePassport             = "passport"
	DesignatedEntityIdentificationTypeOtherNationalID      = "other_national_id"
	DesignatedEntityIdentificationTypeOther                = "other"
	DesignatedEntityIdentificationTypeBusinessRegistration = "business_registration"
	DesignatedEntityIdentificationTypeBusinessID           = "business_id"
	DesignatedEntityIdentificationTypeTaxID                = "tax_id"
	DesignatedEntityIdentificationTypeEstablishmentLicense = "establishment_license"
	DesignatedEntityIdentificationTypeOrganizationReg      = "organization_registration"
)

// Loại hoạt động.
const (
	DesignatedEntityActivityTypeProliferation = "proliferation"
	DesignatedEntityActivityTypeFinancing     = "financing"
	DesignatedEntityActivityTypeBoth          = "both"
)

// Trạng thái đối tượng.
const (
	DesignatedEntityStatusActive   = "active"
	DesignatedEntityStatusDelisted = "delisted"
)

// ==========================================
// REQUEST
// ==========================================

// Dữ liệu React gửi lên khi tạo đối tượng.
type CreateDesignatedEntityRequest struct {
	EntityType         string   `json:"entity_type"`
	ActivityType       string   `json:"activity_type"`
	Name               string   `json:"name"`
	CountryID          *int64   `json:"country_id"`
	LegalDocumentID    *int64   `json:"legal_document_id"`
	DateOfBirth        *string  `json:"date_of_birth"`
	PlaceOfBirth       *string  `json:"place_of_birth"`
	IdentificationType *string  `json:"identification_type"`
	IdentificationNo   *string  `json:"identification_no"`
	Address            *string  `json:"address"`
	Reason             *string  `json:"reason"`
	DesignatedDate     *string  `json:"designated_date"`
	DelistedDate       *string  `json:"delisted_date"`
	Status             string   `json:"status"`
	Aliases            []string `json:"aliases"`
}

// Dữ liệu React gửi lên khi cập nhật đối tượng.
type UpdateDesignatedEntityRequest struct {
	EntityType         string   `json:"entity_type"`
	ActivityType       string   `json:"activity_type"`
	Name               string   `json:"name"`
	CountryID          *int64   `json:"country_id"`
	LegalDocumentID    *int64   `json:"legal_document_id"`
	DateOfBirth        *string  `json:"date_of_birth"`
	PlaceOfBirth       *string  `json:"place_of_birth"`
	IdentificationType *string  `json:"identification_type"`
	IdentificationNo   *string  `json:"identification_no"`
	Address            *string  `json:"address"`
	Reason             *string  `json:"reason"`
	DesignatedDate     *string  `json:"designated_date"`
	DelistedDate       *string  `json:"delisted_date"`
	Status             string   `json:"status"`
	Aliases            []string `json:"aliases"`
}

type CheckDesignatedEntitySoftDuplicatesRequest struct {
	EntityType  string  `json:"entity_type"`
	Name        string  `json:"name"`
	CountryID   *int64  `json:"country_id"`
	DateOfBirth *string `json:"date_of_birth"`
	ExcludeID   int64   `json:"exclude_id"`
}

// ==========================================
// RESPONSE
// ==========================================

// Thông tin bí danh của đối tượng.
type DesignatedEntityAliasResponse struct {
	ID                 int64  `json:"id"`
	DesignatedEntityID int64  `json:"designated_entity_id"`
	Alias              string `json:"alias"`
}

type DesignatedEntityDuplicateResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// Dữ liệu Backend trả về React.
type DesignatedEntityResponse struct {
	ID                 int64      `json:"id"`
	EntityType         string     `json:"entity_type"`
	ActivityType       string     `json:"activity_type"`
	Name               string     `json:"name"`
	CountryID          *int64     `json:"country_id"`
	CountryName        *string    `json:"country_name"`
	LegalDocumentID    *int64     `json:"legal_document_id"`
	LegalDocumentTitle *string    `json:"legal_document_title"`
	DateOfBirth        *time.Time `json:"date_of_birth"`
	PlaceOfBirth       *string    `json:"place_of_birth"`
	IdentificationType *string    `json:"identification_type"`
	IdentificationNo   *string    `json:"identification_no"`
	Address            *string    `json:"address"`
	Reason             *string    `json:"reason"`
	DesignatedDate     *time.Time `json:"designated_date"`
	DelistedDate       *time.Time `json:"delisted_date"`
	Status             string     `json:"status"`
	Aliases            []string   `json:"aliases"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}
