package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"
	"unicode"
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

// POST /api/designated-entities/soft-duplicates
func (h *DesignatedEntityHandler) CheckSoftDuplicates(
	w http.ResponseWriter,
	r *http.Request,
) {
	var input models.CheckDesignatedEntitySoftDuplicatesRequest
	if !decodeJSONBody(w, r, &input, 1<<20) {
		return
	}

	input.EntityType = strings.TrimSpace(input.EntityType)
	input.Name = normalizeDesignatedEntityWhitespace(input.Name)
	if !isValidDesignatedEntityType(input.EntityType) {
		http.Error(w, "Vui lòng chọn loại đối tượng", http.StatusBadRequest)
		return
	}
	if input.ExcludeID < 0 {
		http.Error(w, "ID không hợp lệ", http.StatusBadRequest)
		return
	}
	if err := validateDesignatedEntityName(input.Name); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if input.CountryID == nil || *input.CountryID <= 0 {
		http.Error(w, "Vui lòng chọn quốc gia", http.StatusBadRequest)
		return
	}

	if input.EntityType == models.DesignatedEntityTypeIndividual {
		if input.DateOfBirth == nil {
			http.Error(w, "Vui lòng nhập ngày sinh", http.StatusBadRequest)
			return
		}
		if _, err := time.Parse("2006-01-02", *input.DateOfBirth); err != nil {
			http.Error(w, "Ngày sinh không hợp lệ", http.StatusBadRequest)
			return
		}
	} else if input.CountryID == nil || *input.CountryID <= 0 {
		http.Error(w, "Vui lòng chọn quốc gia", http.StatusBadRequest)
		return
	}

	matches, err := h.repo.FindSoftDuplicates(r.Context(), input)
	if err != nil {
		log.Printf("CheckDesignatedEntitySoftDuplicates: %v", err)
		http.Error(w, "Có lỗi hệ thống, vui lòng thử lại", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(matches); err != nil {
		log.Printf("Encode designated entity soft duplicates: %v", err)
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
		&input.DateOfBirth,
		&input.DesignatedDate,
		&input.DelistedDate,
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
		&input.DateOfBirth,
		&input.DesignatedDate,
		&input.DelistedDate,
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
	dateOfBirth **string,
	designatedDate **string,
	delistedDate **string,
	placeOfBirth **string,
	identificationType **string,
	identificationNo **string,
	address **string,
	reason **string,
	aliases *[]string,
) {
	*entityType = strings.TrimSpace(*entityType)
	*activityType = strings.TrimSpace(*activityType)
	*name = normalizeDesignatedEntityWhitespace(*name)
	*status = strings.TrimSpace(*status)

	*dateOfBirth = normalizedNullableText(*dateOfBirth)
	*designatedDate = normalizedNullableText(*designatedDate)
	*delistedDate = normalizedNullableText(*delistedDate)
	*placeOfBirth = normalizedNullableText(*placeOfBirth)
	*identificationType = normalizedNullableText(*identificationType)
	*identificationNo = normalizedNullableText(*identificationNo)
	if *identificationNo != nil {
		normalized := normalizeDesignatedEntityIdentificationNumber(**identificationNo)
		*identificationNo = &normalized
	}
	*address = normalizedNullableText(*address)
	*reason = normalizedNullableText(*reason)

	normalizedAliases := make([]string, 0, len(*aliases))
	seenAliases := make(map[string]struct{}, len(*aliases))

	for _, alias := range *aliases {
		alias = normalizeDesignatedEntityWhitespace(alias)
		if alias == "" {
			continue
		}

		key := strings.ToLower(alias)
		if _, exists := seenAliases[key]; exists {
			continue
		}
		seenAliases[key] = struct{}{}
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
		return fmt.Errorf("Vui lòng chọn loại đối tượng")
	}

	if !isValidDesignatedEntityActivityType(activityType) {
		return fmt.Errorf("Vui lòng chọn loại hoạt động")
	}

	if !isValidDesignatedEntityStatus(status) {
		return fmt.Errorf("Vui lòng chọn trạng thái")
	}

	if err := validateDesignatedEntityName(name); err != nil {
		return err
	}

	if countryID == nil || *countryID <= 0 {
		return fmt.Errorf("Vui lòng chọn quốc gia")
	}

	if legalDocumentID != nil && *legalDocumentID <= 0 {
		return fmt.Errorf("Văn bản pháp lý không hợp lệ")
	}

	if designatedDate == nil {
		return fmt.Errorf("Ngày chỉ định không hợp lệ")
	}
	if _, err := time.Parse("2006-01-02", *designatedDate); err != nil ||
		*designatedDate > time.Now().Format("2006-01-02") {
		return fmt.Errorf("Ngày chỉ định không hợp lệ")
	}

	if entityType == models.DesignatedEntityTypeOrganization {
		if dateOfBirth != nil {
			return fmt.Errorf("Ngày sinh chỉ áp dụng cho cá nhân")
		}
		if placeOfBirth != nil {
			return fmt.Errorf("Nơi sinh chỉ áp dụng cho cá nhân")
		}
	}

	if entityType == models.DesignatedEntityTypeIndividual {
		if dateOfBirth == nil {
			return fmt.Errorf("Vui lòng nhập ngày sinh")
		}
		if _, err := time.Parse("2006-01-02", *dateOfBirth); err != nil {
			return fmt.Errorf("Ngày sinh không hợp lệ")
		}
		today := time.Now()
		if *dateOfBirth > today.Format("2006-01-02") {
			return fmt.Errorf("Ngày sinh không được ở tương lai")
		}
		if *dateOfBirth < today.AddDate(-120, 0, 0).Format("2006-01-02") {
			return fmt.Errorf("Tuổi không được vượt quá 120 năm")
		}
	}

	if entityType == models.DesignatedEntityTypeIndividual {
		placeLength := 0
		if placeOfBirth != nil {
			placeLength = utf8.RuneCountInString(*placeOfBirth)
		}
		if placeLength < 2 || placeLength > 255 {
			return fmt.Errorf("Nơi sinh phải từ 2–255 ký tự")
		}
	}

	if err := validateDesignatedEntityIdentification(
		entityType,
		identificationType,
		identificationNo,
	); err != nil {
		return err
	}

	if status == models.DesignatedEntityStatusDelisted {
		if delistedDate == nil {
			return fmt.Errorf("Vui lòng nhập ngày gỡ")
		}
		if _, err := time.Parse("2006-01-02", *delistedDate); err != nil ||
			*delistedDate < *designatedDate {
			return fmt.Errorf("Ngày gỡ phải sau ngày chỉ định")
		}
	} else if delistedDate != nil {
		return fmt.Errorf("Ngày gỡ chỉ được nhập khi trạng thái đã gỡ chỉ định")
	}

	if address != nil && utf8.RuneCountInString(*address) > 500 {
		return fmt.Errorf("Địa chỉ không được vượt quá 500 ký tự")
	}
	if reason != nil && utf8.RuneCountInString(*reason) > 1000 {
		return fmt.Errorf("Lý do chỉ định không được vượt quá 1000 ký tự")
	}
	if len(aliases) > 20 {
		return fmt.Errorf("Tối đa 20 bí danh")
	}
	seenAliases := make(map[string]struct{}, len(aliases))
	for _, alias := range aliases {
		if utf8.RuneCountInString(alias) > 255 {
			return fmt.Errorf("Mỗi dòng 1 bí danh, tối đa 255 ký tự")
		}
		if strings.EqualFold(alias, name) {
			return fmt.Errorf("Bí danh không được trùng tên đối tượng")
		}
		key := strings.ToLower(alias)
		if _, exists := seenAliases[key]; exists {
			return fmt.Errorf("Bí danh bị trùng")
		}
		seenAliases[key] = struct{}{}
	}

	return nil
}

func validateDesignatedEntityName(name string) error {
	nameLength := utf8.RuneCountInString(name)
	if nameLength > 255 {
		return fmt.Errorf("Tên không được vượt quá 255 ký tự")
	}
	if nameLength < 2 || !hasUnicodeLetter(name) {
		return fmt.Errorf("Tên phải từ 2–255 ký tự và chứa chữ cái")
	}
	for _, character := range name {
		if !unicode.IsLetter(character) && !unicode.IsNumber(character) &&
			!unicode.IsSpace(character) && !strings.ContainsRune(".,-'&()", character) {
			return fmt.Errorf("Tên phải từ 2–255 ký tự và chứa chữ cái")
		}
	}
	return nil
}

func validateDesignatedEntityIdentification(
	entityType string,
	identificationType *string,
	identificationNo *string,
) error {
	if identificationType == nil {
		return fmt.Errorf("Vui lòng chọn loại giấy tờ")
	}
	if identificationNo == nil || *identificationNo == "" {
		return fmt.Errorf("Vui lòng nhập số giấy tờ")
	}
	if !isValidDesignatedEntityIdentificationType(entityType, *identificationType) {
		return fmt.Errorf("Loại giấy tờ không phù hợp với loại đối tượng")
	}
	if !isValidDesignatedEntityIdentificationNumber(entityType, *identificationType, *identificationNo) {
		return fmt.Errorf("Số giấy tờ không đúng định dạng")
	}
	return nil
}

func normalizeDesignatedEntityWhitespace(value string) string {
	return strings.Join(strings.Fields(value), " ")
}

func normalizeDesignatedEntityIdentificationNumber(value string) string {
	return strings.ToUpper(strings.Map(func(character rune) rune {
		if unicode.IsSpace(character) {
			return -1
		}
		return character
	}, value))
}

func hasUnicodeLetter(value string) bool {
	for _, character := range value {
		if unicode.IsLetter(character) {
			return true
		}
	}
	return false
}

func isValidDesignatedEntityIdentificationNumber(entityType, identificationType, value string) bool {
	switch entityType {
	case models.DesignatedEntityTypeIndividual:
		switch identificationType {
		case models.DesignatedEntityIdentificationTypeNationalID:
			return isASCIIDigits(value, 12)
		case models.DesignatedEntityIdentificationTypeIdentityCard:
			return isASCIIDigits(value, 9) || isASCIIDigits(value, 12)
		case models.DesignatedEntityIdentificationTypePassport:
			return isASCIIAlphaNumeric(value, 6, 15)
		case models.DesignatedEntityIdentificationTypeOtherNationalID,
			models.DesignatedEntityIdentificationTypeOther:
			return isUnicodeIdentifier(value, 4, 30, false)
		}
	case models.DesignatedEntityTypeOrganization:
		switch identificationType {
		case models.DesignatedEntityIdentificationTypeTaxID,
			models.DesignatedEntityIdentificationTypeBusinessID:
			return isOrganizationTaxNumber(value)
		case models.DesignatedEntityIdentificationTypeBusinessRegistration,
			models.DesignatedEntityIdentificationTypeEstablishmentLicense,
			models.DesignatedEntityIdentificationTypeOrganizationReg,
			models.DesignatedEntityIdentificationTypeOther:
			return isUnicodeIdentifier(value, 4, 50, true)
		}
	}
	return false
}

func isASCIIDigits(value string, length int) bool {
	if len(value) != length {
		return false
	}
	for _, character := range value {
		if character < '0' || character > '9' {
			return false
		}
	}
	return true
}

func isASCIIAlphaNumeric(value string, minLength, maxLength int) bool {
	if len(value) < minLength || len(value) > maxLength {
		return false
	}
	for _, character := range value {
		if (character < 'A' || character > 'Z') &&
			(character < '0' || character > '9') {
			return false
		}
	}
	return true
}

func isUnicodeIdentifier(value string, minLength, maxLength int, allowPeriod bool) bool {
	length := utf8.RuneCountInString(value)
	if length < minLength || length > maxLength {
		return false
	}
	for _, character := range value {
		if unicode.IsLetter(character) || unicode.IsNumber(character) ||
			character == '-' || character == '/' ||
			(allowPeriod && character == '.') {
			continue
		}
		return false
	}
	return true
}

func isOrganizationTaxNumber(value string) bool {
	if isASCIIDigits(value, 10) {
		return true
	}
	return len(value) == 14 &&
		isASCIIDigits(value[:10], 10) &&
		value[10] == '-' &&
		isASCIIDigits(value[11:], 3)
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
	switch {
	case errors.Is(err, repositories.ErrDuplicateDesignatedEntityIdentification):
		http.Error(w, "Số giấy tờ này đã được sử dụng", http.StatusConflict)
		return true
	case errors.Is(err, repositories.ErrDesignatedEntityCountryNotFound):
		http.Error(w, "Quốc gia không tồn tại", http.StatusNotFound)
		return true
	case errors.Is(err, repositories.ErrDesignatedEntityLegalDocumentNotFound):
		http.Error(w, "Không tìm thấy văn bản pháp lý", http.StatusNotFound)
		return true
	case errors.Is(err, repositories.ErrDesignatedEntityLegalDocumentInactive):
		http.Error(w, "Văn bản pháp lý không hợp lệ", http.StatusBadRequest)
		return true
	}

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
