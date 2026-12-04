package handlers

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"example.com/pm-phong-chong-vkhdhl/backend/internal/models"
	"example.com/pm-phong-chong-vkhdhl/backend/internal/repositories"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestDecodeJSONBody(t *testing.T) {
	type input struct {
		Name string `json:"name"`
	}

	tests := []struct {
		name       string
		body       string
		maxBytes   int64
		wantStatus int
		wantValid  bool
	}{
		{name: "valid JSON", body: `{"name":"valid"}`, maxBytes: 64, wantValid: true},
		{name: "malformed JSON", body: `{"name":`, maxBytes: 64, wantStatus: http.StatusBadRequest},
		{name: "unknown field", body: `{"unknown":true}`, maxBytes: 64, wantStatus: http.StatusBadRequest},
		{name: "multiple JSON values", body: `{"name":"one"} {"name":"two"}`, maxBytes: 64, wantStatus: http.StatusBadRequest},
		{name: "body too large", body: `{"name":"` + strings.Repeat("x", 65) + `"}`, maxBytes: 64, wantStatus: http.StatusRequestEntityTooLarge},
		{name: "wrong field type", body: `{"name":true}`, maxBytes: 64, wantStatus: http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			response := httptest.NewRecorder()
			var destination input

			valid := decodeJSONBody(response, request, &destination, tt.maxBytes)
			if valid != tt.wantValid {
				t.Fatalf("decodeJSONBody() = %v, want %v", valid, tt.wantValid)
			}
			if tt.wantStatus != 0 && response.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", response.Code, tt.wantStatus)
			}
		})
	}
}

func TestCreateHandlersRejectInvalidInput(t *testing.T) {
	tests := []struct {
		name    string
		handler http.HandlerFunc
		body    string
	}{
		{
			name:    "WMD group invalid code",
			handler: (&WMDGroupHandler{}).Create,
			body:    `{"code":"A","name":"valid","sort_order":0}`,
		},
		{
			name:    "WMD group missing name",
			handler: (&WMDGroupHandler{}).Create,
			body:    `{"code":"GROUP_1","name":"   ","sort_order":0}`,
		},
		{
			name:    "WMD type missing group",
			handler: (&WMDTypeHandler{}).Create,
			body:    `{"group_id":0,"code":"TYPE_1","name":"valid"}`,
		},
		{
			name:    "WMD type invalid code",
			handler: (&WMDTypeHandler{}).Create,
			body:    `{"group_id":1,"code":"bad-code","name":"valid"}`,
		},
		{
			name:    "document type blank name",
			handler: (&DocumentTypeHandler{}).Create,
			body:    `{"name":"   "}`,
		},
		{
			name:    "document type name exceeds database limit",
			handler: (&DocumentTypeHandler{}).Create,
			body:    `{"name":"` + strings.Repeat("x", 151) + `"}`,
		},
		{
			name:    "document title exceeds database limit",
			handler: (&DocumentHandler{}).Create,
			body:    `{"document_type_id":1,"title":"` + strings.Repeat("x", 256) + `"}`,
		},
		{
			name:    "document missing type",
			handler: (&DocumentHandler{}).Create,
			body:    `{"document_type_id":0,"title":"valid title"}`,
		},
		{
			name:    "dual-use group blank name",
			handler: (&DualUseGroupHandler{}).Create,
			body:    `{"code":"DU_1","name":"   ","is_active":true}`,
		},
		{
			name:    "dual-use group invalid code",
			handler: (&DualUseGroupHandler{}).Create,
			body:    `{"code":"bad-code","name":"Valid name","is_active":true}`,
		},
		{
			name:    "country invalid code",
			handler: (&CountryHandler{}).Create,
			body:    `{"code":"VNM","name":"Việt Nam","name_en":"Viet Nam","is_active":true}`,
		},
		{
			name:    "country blank name",
			handler: (&CountryHandler{}).Create,
			body:    `{"code":"VN","name":"   ","name_en":"Viet Nam","is_active":true}`,
		},
		{
			name:    "country name exceeds database limit",
			handler: (&CountryHandler{}).Create,
			body:    `{"code":"VN","name":"` + strings.Repeat("x", 256) + `","is_active":true}`,
		},
		{
			name:    "designated entity name exceeds database limit",
			handler: (&DesignatedEntityHandler{}).Create,
			body:    `{"entity_type":"organization","activity_type":"proliferation","name":"` + strings.Repeat("x", 256) + `","country_id":1,"identification_no":"1","status":"active"}`,
		},
		{
			name:    "designated entity identification type exceeds database limit",
			handler: (&DesignatedEntityHandler{}).Create,
			body:    `{"entity_type":"organization","activity_type":"proliferation","name":"Valid entity","country_id":1,"identification_type":"` + strings.Repeat("x", 51) + `","identification_no":"1","status":"active"}`,
		},
		{
			name:    "designated entity identification type does not match entity type",
			handler: (&DesignatedEntityHandler{}).Create,
			body:    `{"entity_type":"organization","activity_type":"proliferation","name":"Valid entity","country_id":1,"identification_type":"passport","identification_no":"1","status":"active"}`,
		},
		{
			name:    "individual cannot use organization identification type",
			handler: (&DesignatedEntityHandler{}).Create,
			body:    `{"entity_type":"individual","activity_type":"proliferation","name":"Valid entity","country_id":1,"identification_type":"business_registration","identification_no":"1","status":"active"}`,
		},
		{
			name:    "designated entity identification number is required",
			handler: (&DesignatedEntityHandler{}).Create,
			body:    `{"entity_type":"organization","activity_type":"proliferation","name":"Valid entity","country_id":1,"identification_type":"business_registration","identification_no":"","status":"active"}`,
		},
		{
			name:    "designated entity identification number cannot be whitespace",
			handler: (&DesignatedEntityHandler{}).Create,
			body:    `{"entity_type":"organization","activity_type":"proliferation","name":"Valid entity","country_id":1,"identification_type":"business_registration","identification_no":"   ","status":"active"}`,
		},
		{
			name:    "designated entity identification number exceeds database limit",
			handler: (&DesignatedEntityHandler{}).Create,
			body:    `{"entity_type":"organization","activity_type":"proliferation","name":"Valid entity","country_id":1,"identification_no":"` + strings.Repeat("x", 101) + `","status":"active"}`,
		},
		{
			name:    "designated entity alias exceeds database limit",
			handler: (&DesignatedEntityHandler{}).Create,
			body:    `{"entity_type":"organization","activity_type":"proliferation","name":"Valid entity","country_id":1,"identification_no":"1","aliases":["` + strings.Repeat("x", 256) + `"],"status":"active"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			response := httptest.NewRecorder()

			tt.handler.ServeHTTP(response, request)

			if response.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
			}
		})
	}
}

func TestDesignatedEntityUpdateRejectsInvalidIdentification(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{
			name: "identification type does not match organization",
			body: `{"entity_type":"organization","activity_type":"proliferation","name":"Valid entity","country_id":1,"identification_type":"passport","identification_no":"123456789012","designated_date":"2024-01-01","status":"active"}`,
		},
		{
			name: "identification number is whitespace",
			body: `{"entity_type":"individual","activity_type":"proliferation","name":"Valid entity","country_id":1,"date_of_birth":"2000-01-01","place_of_birth":"Hanoi","identification_type":"national_id","identification_no":"   ","designated_date":"2024-01-01","status":"active"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPut, "/", strings.NewReader(tt.body))
			request.SetPathValue("id", "1")
			response := httptest.NewRecorder()

			(&DesignatedEntityHandler{}).Update(response, request)

			if response.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
			}
		})
	}
}

func TestDualUseDatabaseErrorsReturnSafeStatusAndMessage(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantBody   string
	}{
		{
			name:       "unique violation",
			err:        &pgconn.PgError{Code: "23505", Detail: "private duplicate detail"},
			wantStatus: http.StatusConflict,
			wantBody:   "Mã nhóm đã tồn tại",
		},
		{
			name:       "check constraint violation",
			err:        &pgconn.PgError{Code: "23514", ConstraintName: "chk_dual_use_group_name"},
			wantStatus: http.StatusBadRequest,
			wantBody:   "Tên nhóm phải có ít nhất 2 ký tự",
		},
		{
			name:       "system error",
			err:        errors.New("private database failure"),
			wantStatus: http.StatusInternalServerError,
			wantBody:   "Có lỗi hệ thống, vui lòng thử lại",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			dualUseDBError(response, tt.err)

			if response.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", response.Code, tt.wantStatus)
			}
			if !strings.Contains(response.Body.String(), tt.wantBody) {
				t.Fatalf("body = %q, want it to contain %q", response.Body.String(), tt.wantBody)
			}
			if strings.Contains(response.Body.String(), "private") {
				t.Fatalf("response leaked internal database details: %q", response.Body.String())
			}
		})
	}
}

func TestDesignatedEntityDuplicateReturnsConflict(t *testing.T) {
	response := httptest.NewRecorder()
	handled := writeDesignatedEntityDatabaseError(
		response,
		repositories.ErrDuplicateDesignatedEntityIdentification,
	)
	if !handled {
		t.Fatal("duplicate identification error was not handled")
	}
	if response.Code != http.StatusConflict {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusConflict)
	}
	if !strings.Contains(response.Body.String(), "Số giấy tờ") {
		t.Fatalf("body = %q, want a clear identification duplicate message", response.Body.String())
	}
}

func TestUpdateRejectsInvalidID(t *testing.T) {
	request := httptest.NewRequest(http.MethodPut, "/", strings.NewReader(`{}`))
	request.SetPathValue("id", "invalid")
	response := httptest.NewRecorder()

	(&DocumentTypeHandler{}).Update(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

func TestDesignatedEntityIdentificationTypeValidation(t *testing.T) {
	tests := []struct {
		name       string
		entityType string
		value      string
		wantValid  bool
	}{
		{name: "individual national ID", entityType: models.DesignatedEntityTypeIndividual, value: models.DesignatedEntityIdentificationTypeNationalID, wantValid: true},
		{name: "individual identity card", entityType: models.DesignatedEntityTypeIndividual, value: models.DesignatedEntityIdentificationTypeIdentityCard, wantValid: true},
		{name: "individual passport", entityType: models.DesignatedEntityTypeIndividual, value: models.DesignatedEntityIdentificationTypePassport, wantValid: true},
		{name: "individual other national ID", entityType: models.DesignatedEntityTypeIndividual, value: models.DesignatedEntityIdentificationTypeOtherNationalID, wantValid: true},
		{name: "individual other", entityType: models.DesignatedEntityTypeIndividual, value: models.DesignatedEntityIdentificationTypeOther, wantValid: true},
		{name: "organization business registration", entityType: models.DesignatedEntityTypeOrganization, value: models.DesignatedEntityIdentificationTypeBusinessRegistration, wantValid: true},
		{name: "organization business ID", entityType: models.DesignatedEntityTypeOrganization, value: models.DesignatedEntityIdentificationTypeBusinessID, wantValid: true},
		{name: "organization tax ID", entityType: models.DesignatedEntityTypeOrganization, value: models.DesignatedEntityIdentificationTypeTaxID, wantValid: true},
		{name: "organization establishment license", entityType: models.DesignatedEntityTypeOrganization, value: models.DesignatedEntityIdentificationTypeEstablishmentLicense, wantValid: true},
		{name: "organization registration", entityType: models.DesignatedEntityTypeOrganization, value: models.DesignatedEntityIdentificationTypeOrganizationReg, wantValid: true},
		{name: "organization other", entityType: models.DesignatedEntityTypeOrganization, value: models.DesignatedEntityIdentificationTypeOther, wantValid: true},
		{name: "wrong entity category", entityType: models.DesignatedEntityTypeOrganization, value: models.DesignatedEntityIdentificationTypePassport},
		{name: "unknown value", entityType: models.DesignatedEntityTypeIndividual, value: "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isValidDesignatedEntityIdentificationType(tt.entityType, tt.value); got != tt.wantValid {
				t.Fatalf("isValidDesignatedEntityIdentificationType() = %v, want %v", got, tt.wantValid)
			}
		})
	}
}

func TestDesignatedEntityIdentificationValidation(t *testing.T) {
	tests := []struct {
		name        string
		entityType  string
		typeValue   *string
		number      *string
		wantMessage string
	}{
		{
			name:        "valid individual national ID",
			entityType:  models.DesignatedEntityTypeIndividual,
			typeValue:   stringPointer(models.DesignatedEntityIdentificationTypeNationalID),
			number:      stringPointer(" 123456 789012 "),
			wantMessage: "",
		},
		{
			name:        "valid organization tax ID",
			entityType:  models.DesignatedEntityTypeOrganization,
			typeValue:   stringPointer(models.DesignatedEntityIdentificationTypeTaxID),
			number:      stringPointer(" 0123456789 "),
			wantMessage: "",
		},
		{
			name:        "wrong category",
			entityType:  models.DesignatedEntityTypeIndividual,
			typeValue:   stringPointer(models.DesignatedEntityIdentificationTypeBusinessRegistration),
			number:      stringPointer("123456789012"),
			wantMessage: "Loại giấy tờ không phù hợp với loại đối tượng",
		},
		{
			name:        "type required",
			entityType:  models.DesignatedEntityTypeOrganization,
			number:      stringPointer("0123456789"),
			wantMessage: "Vui lòng chọn loại giấy tờ",
		},
		{
			name:        "number required",
			entityType:  models.DesignatedEntityTypeOrganization,
			typeValue:   stringPointer(models.DesignatedEntityIdentificationTypeBusinessRegistration),
			wantMessage: "Vui lòng nhập số giấy tờ",
		},
		{
			name:        "invalid format",
			entityType:  models.DesignatedEntityTypeIndividual,
			typeValue:   stringPointer(models.DesignatedEntityIdentificationTypeNationalID),
			number:      stringPointer("123456789"),
			wantMessage: "Số giấy tờ không đúng định dạng",
		},
		{
			name:        "type and number trim and canonicalize",
			entityType:  models.DesignatedEntityTypeIndividual,
			typeValue:   stringPointer(" national_id "),
			number:      stringPointer(" 123456 789012 "),
			wantMessage: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			identificationType := normalizedNullableText(tt.typeValue)
			identificationNo := normalizedNullableText(tt.number)
			if identificationNo != nil {
				normalized := normalizeDesignatedEntityIdentificationNumber(*identificationNo)
				identificationNo = &normalized
			}

			err := validateDesignatedEntityIdentification(
				tt.entityType,
				identificationType,
				identificationNo,
			)
			if tt.wantMessage == "" && err != nil {
				t.Fatalf("validateDesignatedEntityIdentification() error = %v, want nil", err)
			}
			if tt.wantMessage != "" && (err == nil || err.Error() != tt.wantMessage) {
				t.Fatalf("validateDesignatedEntityIdentification() error = %v, want %q", err, tt.wantMessage)
			}
			if err == nil && tt.number != nil && identificationNo != nil {
				wantNumber := normalizeDesignatedEntityIdentificationNumber(*tt.number)
				if *identificationNo != wantNumber {
					t.Fatalf("identification number = %q, want canonical value %q", *identificationNo, wantNumber)
				}
			}
		})
	}
}

func TestDesignatedEntityFieldValidation(t *testing.T) {
	tests := []struct {
		name       string
		change     func(*models.CreateDesignatedEntityRequest)
		wantError  string
		wantEntity *models.CreateDesignatedEntityRequest
	}{
		{name: "valid individual CCCD"},
		{
			name: "empty entity type",
			change: func(input *models.CreateDesignatedEntityRequest) {
				input.EntityType = ""
			},
			wantError: "Vui lòng chọn loại đối tượng",
		},
		{
			name: "invalid entity type",
			change: func(input *models.CreateDesignatedEntityRequest) {
				input.EntityType = "company"
			},
			wantError: "Vui lòng chọn loại đối tượng",
		},
		{
			name: "invalid activity type",
			change: func(input *models.CreateDesignatedEntityRequest) {
				input.ActivityType = "invalid"
			},
			wantError: "Vui lòng chọn loại hoạt động",
		},
		{
			name: "empty activity type",
			change: func(input *models.CreateDesignatedEntityRequest) {
				input.ActivityType = ""
			},
			wantError: "Vui lòng chọn loại hoạt động",
		},
		{
			name: "numeric-only name",
			change: func(input *models.CreateDesignatedEntityRequest) {
				input.Name = "123456"
			},
			wantError: "Tên phải từ 2–255 ký tự và chứa chữ cái",
		},
		{
			name: "invalid name characters",
			change: func(input *models.CreateDesignatedEntityRequest) {
				input.Name = "Valid_Name"
			},
			wantError: "Tên phải từ 2–255 ký tự và chứa chữ cái",
		},
		{
			name: "name exceeds maximum length",
			change: func(input *models.CreateDesignatedEntityRequest) {
				input.Name = strings.Repeat("a", 256)
			},
			wantError: "Tên không được vượt quá 255 ký tự",
		},
		{
			name: "missing country",
			change: func(input *models.CreateDesignatedEntityRequest) {
				input.CountryID = nil
			},
			wantError: "Vui lòng chọn quốc gia",
		},
		{
			name: "invalid legal document ID",
			change: func(input *models.CreateDesignatedEntityRequest) {
				input.LegalDocumentID = int64Pointer(0)
			},
			wantError: "Văn bản pháp lý không hợp lệ",
		},
		{
			name: "invalid status",
			change: func(input *models.CreateDesignatedEntityRequest) {
				input.Status = "unknown"
			},
			wantError: "Vui lòng chọn trạng thái",
		},
		{
			name: "missing designation date",
			change: func(input *models.CreateDesignatedEntityRequest) {
				input.DesignatedDate = nil
			},
			wantError: "Ngày chỉ định không hợp lệ",
		},
		{
			name: "impossible designation date",
			change: func(input *models.CreateDesignatedEntityRequest) {
				input.DesignatedDate = stringPointer("2025-02-31")
			},
			wantError: "Ngày chỉ định không hợp lệ",
		},
		{
			name: "future designation date",
			change: func(input *models.CreateDesignatedEntityRequest) {
				input.DesignatedDate = stringPointer(time.Now().AddDate(0, 0, 1).Format("2006-01-02"))
			},
			wantError: "Ngày chỉ định không hợp lệ",
		},
		{
			name: "active entity cannot have delisting date",
			change: func(input *models.CreateDesignatedEntityRequest) {
				input.DelistedDate = stringPointer(time.Now().Format("2006-01-02"))
			},
			wantError: "Ngày gỡ chỉ được nhập khi trạng thái đã gỡ chỉ định",
		},
		{
			name: "delisted date cannot precede designation date",
			change: func(input *models.CreateDesignatedEntityRequest) {
				input.Status = models.DesignatedEntityStatusDelisted
				input.DesignatedDate = stringPointer("2024-01-02")
				input.DelistedDate = stringPointer("2024-01-01")
			},
			wantError: "Ngày gỡ phải sau ngày chỉ định",
		},
		{
			name: "address maximum",
			change: func(input *models.CreateDesignatedEntityRequest) {
				input.Address = stringPointer(strings.Repeat("x", 501))
			},
			wantError: "Địa chỉ không được vượt quá 500 ký tự",
		},
		{
			name: "reason maximum",
			change: func(input *models.CreateDesignatedEntityRequest) {
				input.Reason = stringPointer(strings.Repeat("x", 1001))
			},
			wantError: "Lý do chỉ định không được vượt quá 1000 ký tự",
		},
		{
			name: "more than 20 aliases",
			change: func(input *models.CreateDesignatedEntityRequest) {
				input.Aliases = make([]string, 21)
				for i := range input.Aliases {
					input.Aliases[i] = "Alias " + string(rune('A'+i))
				}
			},
			wantError: "Tối đa 20 bí danh",
		},
		{
			name: "alias cannot equal primary name",
			change: func(input *models.CreateDesignatedEntityRequest) {
				input.Aliases = []string{"  valid   entity "}
			},
			wantError: "Bí danh không được trùng tên đối tượng",
		},
		{
			name: "missing date of birth",
			change: func(input *models.CreateDesignatedEntityRequest) {
				input.DateOfBirth = nil
			},
			wantError: "Vui lòng nhập ngày sinh",
		},
		{
			name: "delisted requires a delisting date",
			change: func(input *models.CreateDesignatedEntityRequest) {
				input.Status = models.DesignatedEntityStatusDelisted
				input.DesignatedDate = stringPointer("2024-01-01")
			},
			wantError: "Vui lòng nhập ngày gỡ",
		},
		{
			name: "organization rejects date of birth",
			change: func(input *models.CreateDesignatedEntityRequest) {
				input.EntityType = models.DesignatedEntityTypeOrganization
				input.IdentificationType = stringPointer(models.DesignatedEntityIdentificationTypeBusinessRegistration)
				input.IdentificationNo = stringPointer("ABCD-1234")
			},
			wantError: "Ngày sinh chỉ áp dụng cho cá nhân",
		},
		{
			name: "organization rejects place of birth",
			change: func(input *models.CreateDesignatedEntityRequest) {
				input.EntityType = models.DesignatedEntityTypeOrganization
				input.IdentificationType = stringPointer(models.DesignatedEntityIdentificationTypeBusinessRegistration)
				input.IdentificationNo = stringPointer("ABCD-1234")
				input.DateOfBirth = nil
			},
			wantError: "Nơi sinh chỉ áp dụng cho cá nhân",
		},
		{
			name: "impossible date of birth",
			change: func(input *models.CreateDesignatedEntityRequest) {
				input.DateOfBirth = stringPointer("2000-02-31")
			},
			wantError: "Ngày sinh không hợp lệ",
		},
		{
			name: "future date of birth",
			change: func(input *models.CreateDesignatedEntityRequest) {
				input.DateOfBirth = stringPointer(time.Now().AddDate(0, 0, 1).Format("2006-01-02"))
			},
			wantError: "Ngày sinh không được ở tương lai",
		},
		{
			name: "date of birth over 120 years ago",
			change: func(input *models.CreateDesignatedEntityRequest) {
				input.DateOfBirth = stringPointer(time.Now().AddDate(-121, 0, 0).Format("2006-01-02"))
			},
			wantError: "Tuổi không được vượt quá 120 năm",
		},
		{
			name: "missing place of birth",
			change: func(input *models.CreateDesignatedEntityRequest) {
				input.PlaceOfBirth = nil
			},
			wantError: "Nơi sinh phải từ 2–255 ký tự",
		},
		{
			name: "place of birth exceeds maximum length",
			change: func(input *models.CreateDesignatedEntityRequest) {
				input.PlaceOfBirth = stringPointer(strings.Repeat("x", 256))
			},
			wantError: "Nơi sinh phải từ 2–255 ký tự",
		},
		{
			name: "valid CMND",
			change: func(input *models.CreateDesignatedEntityRequest) {
				input.IdentificationType = stringPointer(models.DesignatedEntityIdentificationTypeIdentityCard)
				input.IdentificationNo = stringPointer("123456789")
			},
		},
		{
			name: "valid 12 digit CMND",
			change: func(input *models.CreateDesignatedEntityRequest) {
				input.IdentificationType = stringPointer(models.DesignatedEntityIdentificationTypeIdentityCard)
				input.IdentificationNo = stringPointer("123456789012")
			},
		},
		{
			name: "invalid CMND length",
			change: func(input *models.CreateDesignatedEntityRequest) {
				input.IdentificationType = stringPointer(models.DesignatedEntityIdentificationTypeIdentityCard)
				input.IdentificationNo = stringPointer("12345678")
			},
			wantError: "Số giấy tờ không đúng định dạng",
		},
		{
			name: "invalid CCCD length",
			change: func(input *models.CreateDesignatedEntityRequest) {
				input.IdentificationNo = stringPointer("123456789")
			},
			wantError: "Số giấy tờ không đúng định dạng",
		},
		{
			name: "valid foreign passport",
			change: func(input *models.CreateDesignatedEntityRequest) {
				input.IdentificationType = stringPointer(models.DesignatedEntityIdentificationTypePassport)
				input.IdentificationNo = stringPointer("ab123456")
			},
		},
		{
			name: "invalid passport punctuation",
			change: func(input *models.CreateDesignatedEntityRequest) {
				input.IdentificationType = stringPointer(models.DesignatedEntityIdentificationTypePassport)
				input.IdentificationNo = stringPointer("AB-1234")
			},
			wantError: "Số giấy tờ không đúng định dạng",
		},
		{
			name: "valid other national ID",
			change: func(input *models.CreateDesignatedEntityRequest) {
				input.IdentificationType = stringPointer(models.DesignatedEntityIdentificationTypeOtherNationalID)
				input.IdentificationNo = stringPointer("AB-1234")
			},
		},
		{
			name: "valid organization tax ID with branch suffix",
			change: func(input *models.CreateDesignatedEntityRequest) {
				input.EntityType = models.DesignatedEntityTypeOrganization
				input.IdentificationType = stringPointer(models.DesignatedEntityIdentificationTypeTaxID)
				input.IdentificationNo = stringPointer("0123456789-123")
			},
			wantEntity: organizationEntityInput(),
		},
		{
			name: "valid organization business ID",
			change: func(input *models.CreateDesignatedEntityRequest) {
				input.IdentificationType = stringPointer(models.DesignatedEntityIdentificationTypeBusinessID)
				input.IdentificationNo = stringPointer("0123456789")
			},
			wantEntity: organizationEntityInput(),
		},
		{
			name: "invalid business ID",
			change: func(input *models.CreateDesignatedEntityRequest) {
				input.IdentificationType = stringPointer(models.DesignatedEntityIdentificationTypeBusinessID)
				input.IdentificationNo = stringPointer("012345678")
			},
			wantError:  "Số giấy tờ không đúng định dạng",
			wantEntity: organizationEntityInput(),
		},
		{
			name: "valid organization registration format",
			change: func(input *models.CreateDesignatedEntityRequest) {
				input.IdentificationNo = stringPointer("AB.CD/123")
			},
			wantEntity: organizationEntityInput(),
		},
		{
			name: "invalid organization tax ID",
			change: func(input *models.CreateDesignatedEntityRequest) {
				input.EntityType = models.DesignatedEntityTypeOrganization
				input.IdentificationType = stringPointer(models.DesignatedEntityIdentificationTypeTaxID)
				input.IdentificationNo = stringPointer("01234567890")
			},
			wantError:  "Số giấy tờ không đúng định dạng",
			wantEntity: organizationEntityInput(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := validIndividualEntityInput()
			if tt.wantEntity != nil {
				input = *tt.wantEntity
			}
			if tt.change != nil {
				tt.change(&input)
			}
			err := validateDesignatedEntityRequest(&input)
			if tt.wantError == "" && err != nil {
				t.Fatalf("validateDesignatedEntityRequest() error = %v, want nil", err)
			}
			if tt.wantError != "" && (err == nil || err.Error() != tt.wantError) {
				t.Fatalf("validateDesignatedEntityRequest() error = %v, want %q", err, tt.wantError)
			}
		})
	}
}

func TestDesignatedEntityNormalization(t *testing.T) {
	input := validIndividualEntityInput()
	input.Name = "  Nguyen   Van   A "
	input.Aliases = []string{" Other   Name ", "other name", "", "Second Name"}

	if err := validateDesignatedEntityRequest(&input); err != nil {
		t.Fatalf("validateDesignatedEntityRequest() error = %v, want nil", err)
	}
	if input.Name != "Nguyen Van A" {
		t.Fatalf("normalized name = %q, want %q", input.Name, "Nguyen Van A")
	}
	if len(input.Aliases) != 2 || input.Aliases[0] != "Other Name" {
		t.Fatalf("normalized aliases = %#v, want two case-insensitive unique values", input.Aliases)
	}

	organization := organizationEntityInput()
	organization.DateOfBirth = stringPointer("2000-01-01")
	organization.PlaceOfBirth = stringPointer("Hanoi")
	if err := validateDesignatedEntityRequest(organization); err == nil ||
		err.Error() != "Ngày sinh chỉ áp dụng cho cá nhân" {
		t.Fatalf("organization with individual-only fields error = %v, want date-of-birth field error", err)
	}
	if organization.DateOfBirth == nil || *organization.DateOfBirth != "2000-01-01" ||
		organization.PlaceOfBirth == nil || *organization.PlaceOfBirth != "Hanoi" {
		t.Fatalf("organization request fields were silently removed: %#v", organization)
	}
}

func validIndividualEntityInput() models.CreateDesignatedEntityRequest {
	return models.CreateDesignatedEntityRequest{
		EntityType:         models.DesignatedEntityTypeIndividual,
		ActivityType:       models.DesignatedEntityActivityTypeProliferation,
		Name:               "Valid Entity",
		CountryID:          int64Pointer(1),
		DateOfBirth:        stringPointer("2000-01-01"),
		PlaceOfBirth:       stringPointer("Hanoi"),
		IdentificationType: stringPointer(models.DesignatedEntityIdentificationTypeNationalID),
		IdentificationNo:   stringPointer("123456789012"),
		DesignatedDate:     stringPointer(time.Now().Format("2006-01-02")),
		Status:             models.DesignatedEntityStatusActive,
	}
}

func organizationEntityInput() *models.CreateDesignatedEntityRequest {
	return &models.CreateDesignatedEntityRequest{
		EntityType:         models.DesignatedEntityTypeOrganization,
		ActivityType:       models.DesignatedEntityActivityTypeProliferation,
		Name:               "Valid Organization",
		CountryID:          int64Pointer(1),
		IdentificationType: stringPointer(models.DesignatedEntityIdentificationTypeBusinessRegistration),
		IdentificationNo:   stringPointer("ABCD-1234"),
		DesignatedDate:     stringPointer(time.Now().Format("2006-01-02")),
		Status:             models.DesignatedEntityStatusActive,
	}
}

func validateDesignatedEntityRequest(input *models.CreateDesignatedEntityRequest) error {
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
	return validateDesignatedEntityInput(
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
	)
}

func stringPointer(value string) *string {
	return &value
}

func int64Pointer(value int64) *int64 {
	return &value
}
