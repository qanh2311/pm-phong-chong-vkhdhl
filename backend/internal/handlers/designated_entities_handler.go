package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"example.com/pm-phong-chong-vkhdhl/backend/internal/models"
	"example.com/pm-phong-chong-vkhdhl/backend/internal/repositories"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type DesignatedEntityHandler struct {
	repo *repositories.DesignatedEntityRepository
}

func NewDesignatedEntityHandler(
	repo *repositories.DesignatedEntityRepository,
) *DesignatedEntityHandler {
	return &DesignatedEntityHandler{repo: repo}
}

// ==========================================
// GET /api/designated-entities
// ==========================================

func (h *DesignatedEntityHandler) List(
	w http.ResponseWriter,
	r *http.Request,
) {
	query := r.URL.Query()

	search := strings.TrimSpace(searchQuery(r))
	entityType := query.Get("entity_type")
	activityType := query.Get("activity_type")
	status := query.Get("status")

	if utf8.RuneCountInString(search) > 255 {
		http.Error(w, "Từ khóa tìm kiếm không được vượt quá 255 ký tự", http.StatusBadRequest)
		return
	}

	if entityType == "" {
		entityType = "all"
	}
	if activityType == "" {
		activityType = "all"
	}
	if status == "" {
		status = "all"
	}

	if !isValidDesignatedEntityTypeFilter(entityType) {
		http.Error(w, "Loại đối tượng không hợp lệ", http.StatusBadRequest)
		return
	}

	if !isValidDesignatedEntityActivityTypeFilter(activityType) {
		http.Error(w, "Loại hoạt động không hợp lệ", http.StatusBadRequest)
		return
	}

	if !isValidDesignatedEntityStatusFilter(status) {
		http.Error(w, "Trạng thái đối tượng không hợp lệ", http.StatusBadRequest)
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
		entityType,
		activityType,
		status,
		countryID,
		limit,
		offset,
	)
	if err != nil {
		log.Printf("ListDesignatedEntities: %v", err)
		http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
		return
	}

	total := int64(0)

	if !pagination.reference {
		total, err = h.repo.Count(
			r.Context(),
			search,
			entityType,
			activityType,
			status,
			countryID,
		)
		if err != nil {
			log.Printf("CountDesignatedEntities: %v", err)
			http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
			return
		}
	}

	if err := writeListResponse(w, pagination, items, total); err != nil {
		log.Printf("Encode designated entities: %v", err)
	}
}

// ==========================================
// GET /api/designated-entities/{id}
// ==========================================

func (h *DesignatedEntityHandler) Get(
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
			http.Error(w, "Không tìm thấy đối tượng bị chỉ định", http.StatusNotFound)
			return
		}

		log.Printf("GetDesignatedEntity: %v", err)
		http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(item); err != nil {
		log.Printf("Encode designated entity: %v", err)
	}
}

// ==========================================
// POST /api/designated-entities
// ==========================================

func (h *DesignatedEntityHandler) Create(
	w http.ResponseWriter,
	r *http.Request,
) {
	var input models.CreateDesignatedEntityRequest

	if !decodeJSONBody(w, r, &input, 1<<20) {
		return
	}

	normalizeDesignatedEntityInput(
		&input.EntityType,
		&input.ActivityType,
		&input.Name,
		&input.Status,
		&input.PlaceOfBirth,
		&input.IdentificationType,
		&input.IdentificationNo,
		&input.Address,
		&input.Reason,
		&input.Aliases,
	)

	if err := validateDesignatedEntityInput(
		input.EntityType,
		input.ActivityType,
		input.Name,
		input.Status,
		input.CountryID,
		input.LegalDocumentID,
		input.DateOfBirth,
		input.DesignatedDate,
		input.DelistedDate,
		input.PlaceOfBirth,
		input.IdentificationType,
		input.IdentificationNo,
		input.Address,
		input.Reason,
		input.Aliases,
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
		if writeDesignatedEntityDatabaseError(w, err) {
			return
		}

		log.Printf("CreateDesignatedEntity: %v", err)
		http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(created); err != nil {
		log.Printf("Encode created designated entity: %v", err)
	}
}

// ==========================================
// PUT /api/designated-entities/{id}
// ==========================================

func (h *DesignatedEntityHandler) Update(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, ok := parsePathID(w, r)
	if !ok {
		return
	}

	var input models.UpdateDesignatedEntityRequest

	if !decodeJSONBody(w, r, &input, 1<<20) {
		return
	}

	normalizeDesignatedEntityInput(
		&input.EntityType,
		&input.ActivityType,
		&input.Name,
		&input.Status,
		&input.PlaceOfBirth,
		&input.IdentificationType,
		&input.IdentificationNo,
		&input.Address,
		&input.Reason,
		&input.Aliases,
	)

	if err := validateDesignatedEntityInput(
		input.EntityType,
		input.ActivityType,
		input.Name,
		input.Status,
		input.CountryID,
		input.LegalDocumentID,
		input.DateOfBirth,
		input.DesignatedDate,
		input.DelistedDate,
		input.PlaceOfBirth,
		input.IdentificationType,
		input.IdentificationNo,
		input.Address,
		input.Reason,
		input.Aliases,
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
			http.Error(w, "Không tìm thấy đối tượng bị chỉ định", http.StatusNotFound)
			return
		}

		if writeDesignatedEntityDatabaseError(w, err) {
			return
		}

		log.Printf("UpdateDesignatedEntity: %v", err)
		http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(updated); err != nil {
		log.Printf("Encode updated designated entity: %v", err)
	}
}

// ==========================================
// DELETE /api/designated-entities/{id}
// ==========================================

func (h *DesignatedEntityHandler) Delete(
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
		http.Error(w, "Không tìm thấy đối tượng bị chỉ định", http.StatusNotFound)
		return
	}

	if err != nil {
		log.Printf("DeleteDesignatedEntity: %v", err)
		http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// ==========================================
// NORMALIZATION
// ==========================================

func normalizeDesignatedEntityInput(
	entityType *string,
	activityType *string,
	name *string,
	status *string,
	placeOfBirth **string,
	identificationType **string,
	identificationNo **string,
	address **string,
	reason **string,
	aliases *[]string,
) {
	*entityType = strings.TrimSpace(*entityType)
	*activityType = strings.TrimSpace(*activityType)
	*name = strings.TrimSpace(*name)
	*status = strings.TrimSpace(*status)

	*placeOfBirth = normalizedNullableText(*placeOfBirth)
	*identificationType = normalizedNullableText(*identificationType)
	*identificationNo = normalizedNullableText(*identificationNo)
	*address = normalizedNullableText(*address)
	*reason = normalizedNullableText(*reason)

	normalizedAliases := make([]string, 0, len(*aliases))

	for _, alias := range *aliases {
		alias = strings.TrimSpace(alias)
		if alias == "" {
			continue
		}

		normalizedAliases = append(normalizedAliases, alias)
	}

	*aliases = normalizedAliases
}

// ==========================================
// VALIDATION
// ==========================================

func validateDesignatedEntityInput(
	entityType string,
	activityType string,
	name string,
	status string,
	countryID *int64,
	legalDocumentID *int64,
	dateOfBirth *string,
	designatedDate *string,
	delistedDate *string,
	placeOfBirth *string,
	identificationType *string,
	identificationNo *string,
	address *string,
	reason *string,
	aliases []string,
) error {
	if !isValidDesignatedEntityType(entityType) {
		return fmt.Errorf("loại đối tượng không hợp lệ")
	}

	if !isValidDesignatedEntityActivityType(activityType) {
		return fmt.Errorf("loại hoạt động không hợp lệ")
	}

	if !isValidDesignatedEntityStatus(status) {
		return fmt.Errorf("trạng thái đối tượng không hợp lệ")
	}

	nameLength := utf8.RuneCountInString(name)
	if nameLength == 0 {
		return fmt.Errorf("tên đối tượng không được để trống")
	}
	if nameLength > 255 {
		return fmt.Errorf("tên đối tượng không được vượt quá 255 ký tự")
	}

	if countryID != nil && *countryID <= 0 {
		return fmt.Errorf("Country ID không hợp lệ")
	}

	if countryID == nil {
		if entityType == models.DesignatedEntityTypeIndividual {
			return fmt.Errorf("Quốc gia/quốc tịch không được để trống")
		}
		return fmt.Errorf("Quốc gia đăng ký không được để trống")
	}

	if dateOfBirth == nil || strings.TrimSpace(*dateOfBirth) == "" {
		if entityType == models.DesignatedEntityTypeIndividual {
			return fmt.Errorf("Ngày sinh không được để trống")
		}
	}

	if placeOfBirth == nil || strings.TrimSpace(*placeOfBirth) == "" {
		if entityType == models.DesignatedEntityTypeIndividual {
			return fmt.Errorf("Nơi sinh không được để trống")
		}
	}

	if identificationNo == nil || strings.TrimSpace(*identificationNo) == "" {
		if entityType == models.DesignatedEntityTypeIndividual {
			return fmt.Errorf("Số CCCD/hộ chiếu không được để trống")
		}
		return fmt.Errorf("Số đăng ký kinh doanh không được để trống")
	}

	if legalDocumentID != nil && *legalDocumentID <= 0 {
		return fmt.Errorf("Legal document ID không hợp lệ")
	}

	dateFields := []struct {
		name  string
		value *string
	}{
		{name: "Ngày sinh", value: dateOfBirth},
		{name: "Ngày chỉ định", value: designatedDate},
		{name: "Ngày gỡ chỉ định", value: delistedDate},
	}

	for _, field := range dateFields {
		if field.value == nil || strings.TrimSpace(*field.value) == "" {
			continue
		}

		if _, err := time.Parse("2006-01-02", *field.value); err != nil {
			return fmt.Errorf("%s không hợp lệ, định dạng phải là YYYY-MM-DD", field.name)
		}
	}

	if dateOfBirth != nil && *dateOfBirth != "" {
		birthDate, _ := time.Parse("2006-01-02", *dateOfBirth)
		if birthDate.After(time.Now()) {
			return fmt.Errorf("Ngày sinh không được là ngày trong tương lai")
		}
	}

	if designatedDate != nil && delistedDate != nil &&
		*designatedDate != "" && *delistedDate != "" {
		designated, _ := time.Parse("2006-01-02", *designatedDate)
		delisted, _ := time.Parse("2006-01-02", *delistedDate)

		if delisted.Before(designated) {
			return fmt.Errorf("Ngày gỡ chỉ định không được trước ngày chỉ định")
		}
	}

	if status == models.DesignatedEntityStatusDelisted &&
		(delistedDate == nil || strings.TrimSpace(*delistedDate) == "") {
		return fmt.Errorf("Đối tượng đã gỡ chỉ định phải có ngày gỡ chỉ định")
	}

	if status == models.DesignatedEntityStatusActive &&
		delistedDate != nil && strings.TrimSpace(*delistedDate) != "" {
		return fmt.Errorf("Đối tượng đang có hiệu lực không được có ngày gỡ chỉ định")
	}

	if placeOfBirth != nil && utf8.RuneCountInString(*placeOfBirth) > 255 {
		return fmt.Errorf("Nơi sinh không được vượt quá 255 ký tự")
	}

	if identificationType != nil && utf8.RuneCountInString(*identificationType) > 50 {
		return fmt.Errorf("Loại giấy tờ không được vượt quá 50 ký tự")
	}

	if identificationType != nil &&
		!isValidDesignatedEntityIdentificationType(entityType, *identificationType) {
		return fmt.Errorf("Loại giấy tờ không hợp lệ")
	}

	if identificationNo != nil && utf8.RuneCountInString(*identificationNo) > 100 {
		return fmt.Errorf("Số giấy tờ không được vượt quá 100 ký tự")
	}

	if address != nil && utf8.RuneCountInString(*address) > 2000 {
		return fmt.Errorf("Địa chỉ không được vượt quá 2000 ký tự")
	}

	if reason != nil && utf8.RuneCountInString(*reason) > 5000 {
		return fmt.Errorf("Lý do không được vượt quá 5000 ký tự")
	}

	for _, alias := range aliases {
		if utf8.RuneCountInString(alias) > 255 {
			return fmt.Errorf("Bí danh không được vượt quá 255 ký tự")
		}
	}

	return nil
}

// ==========================================
// ENUM VALIDATION
// ==========================================

func isValidDesignatedEntityType(value string) bool {
	switch value {
	case models.DesignatedEntityTypeIndividual,
		models.DesignatedEntityTypeOrganization:
		return true
	default:
		return false
	}
}

func isValidDesignatedEntityIdentificationType(entityType string, value string) bool {
	switch entityType {
	case models.DesignatedEntityTypeIndividual:
		switch value {
		case models.DesignatedEntityIdentificationTypeNationalID,
			models.DesignatedEntityIdentificationTypeIdentityCard,
			models.DesignatedEntityIdentificationTypePassport,
			models.DesignatedEntityIdentificationTypeOtherNationalID,
			models.DesignatedEntityIdentificationTypeOther:
			return true
		}
	case models.DesignatedEntityTypeOrganization:
		switch value {
		case models.DesignatedEntityIdentificationTypeBusinessRegistration,
			models.DesignatedEntityIdentificationTypeBusinessID,
			models.DesignatedEntityIdentificationTypeTaxID,
			models.DesignatedEntityIdentificationTypeEstablishmentLicense,
			models.DesignatedEntityIdentificationTypeOrganizationReg,
			models.DesignatedEntityIdentificationTypeOther:
			return true
		}
	}

	return false
}

func isValidDesignatedEntityActivityType(value string) bool {
	switch value {
	case models.DesignatedEntityActivityTypeProliferation,
		models.DesignatedEntityActivityTypeFinancing,
		models.DesignatedEntityActivityTypeBoth:
		return true
	default:
		return false
	}
}

func isValidDesignatedEntityStatus(value string) bool {
	switch value {
	case models.DesignatedEntityStatusActive,
		models.DesignatedEntityStatusDelisted:
		return true
	default:
		return false
	}
}

func isValidDesignatedEntityTypeFilter(value string) bool {
	return value == "all" || isValidDesignatedEntityType(value)
}

func isValidDesignatedEntityActivityTypeFilter(value string) bool {
	return value == "all" || isValidDesignatedEntityActivityType(value)
}

func isValidDesignatedEntityStatusFilter(value string) bool {
	return value == "all" || isValidDesignatedEntityStatus(value)
}

// ==========================================
// DATABASE ERROR HANDLING
// ==========================================

func writeDesignatedEntityDatabaseError(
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
		http.Error(w, "Đối tượng bị chỉ định đã tồn tại", http.StatusConflict)
		return true

	case "23514":
		http.Error(w, "Dữ liệu đối tượng bị chỉ định không hợp lệ", http.StatusBadRequest)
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
