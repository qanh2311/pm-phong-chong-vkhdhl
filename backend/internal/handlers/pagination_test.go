package handlers

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"example.com/pm-phong-chong-vkhdhl/backend/internal/models"
)

func TestParsePagination(t *testing.T) {
	tests := []struct {
		name       string
		query      string
		wantPage   int
		wantSize   int
		wantOffset int64
		wantAll    bool
		wantErr    bool
	}{
		{name: "defaults", wantPage: 1, wantSize: 10},
		{name: "middle page", query: "?page=3&page_size=20", wantPage: 3, wantSize: 20, wantOffset: 40},
		{name: "reference list", query: "?reference=true", wantAll: true},
		{name: "reference with pagination", query: "?reference=true&page=1", wantErr: true},
		{name: "invalid page", query: "?page=0", wantErr: true},
		{name: "invalid page size", query: "?page_size=15", wantErr: true},
		{name: "page size over maximum", query: "?page_size=101", wantErr: true},
		{name: "offset overflow", query: "?page=2147483647&page_size=100", wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest("GET", "/api/items"+test.query, nil)
			got, err := parsePagination(request)
			if (err != nil) != test.wantErr {
				t.Fatalf("parsePagination() error = %v, wantErr %v", err, test.wantErr)
			}
			if err != nil {
				return
			}
			if got.page != test.wantPage || got.pageSize != test.wantSize ||
				got.offset != test.wantOffset || got.reference != test.wantAll {
				t.Fatalf("parsePagination() = %+v", got)
			}
		})
	}
}

func TestWritePaginatedResponse(t *testing.T) {
	response := httptest.NewRecorder()
	params := paginationParams{page: 2, pageSize: 10}
	if err := writePaginatedResponse(response, params, []string{"record"}, 25); err != nil {
		t.Fatal(err)
	}

	var result models.PaginatedResponse[string]
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Pagination.TotalPages != 3 || result.Pagination.TotalRecords != 25 ||
		result.Pagination.Page != 2 || result.Pagination.PageSize != 10 {
		t.Fatalf("unexpected pagination metadata: %+v", result.Pagination)
	}
}

func TestWritePaginatedResponseEmpty(t *testing.T) {
	response := httptest.NewRecorder()
	if err := writePaginatedResponse(response, paginationParams{page: 1, pageSize: 10}, []string(nil), 0); err != nil {
		t.Fatal(err)
	}

	var result models.PaginatedResponse[string]
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Data == nil || len(result.Data) != 0 || result.Pagination.TotalPages != 0 {
		t.Fatalf("unexpected empty page response: %+v", result)
	}
}
