package handlers

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/pm-phong-chong-vkhdhl/backend/internal/models"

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
