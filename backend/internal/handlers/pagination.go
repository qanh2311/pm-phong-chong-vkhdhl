package handlers

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strconv"

	"example.com/pm-phong-chong-vkhdhl/backend/internal/models"
)

type paginationParams struct {
	page      int
	pageSize  int
	offset    int64
	reference bool
}

func parsePagination(r *http.Request) (paginationParams, error) {
	query := r.URL.Query()
	if query.Get("reference") == "true" {
		if query.Has("page") || query.Has("page_size") {
			return paginationParams{}, fmt.Errorf("reference=true không được kết hợp với page hoặc page_size")
		}
		return paginationParams{reference: true}, nil
	}
	if query.Has("reference") && query.Get("reference") != "false" {
		return paginationParams{}, fmt.Errorf("reference chỉ chấp nhận true hoặc false")
	}

	page, err := parsePositiveQueryInt(query.Get("page"), 1)
	if err != nil {
		return paginationParams{}, fmt.Errorf("page phải là số nguyên dương")
	}
	pageSize, err := parsePositiveQueryInt(query.Get("page_size"), 10)
	if err != nil {
		return paginationParams{}, fmt.Errorf("page_size phải là 10, 20, 50 hoặc 100")
	}
	switch pageSize {
	case 10, 20, 50, 100:
	default:
		return paginationParams{}, fmt.Errorf("page_size phải là 10, 20, 50 hoặc 100")
	}
	if int64(page-1) > math.MaxInt32/int64(pageSize) {
		return paginationParams{}, fmt.Errorf("page vượt quá giới hạn")
	}

	return paginationParams{
		page:     page,
		pageSize: pageSize,
		offset:   int64(page-1) * int64(pageSize),
	}, nil
}

func (params paginationParams) sqlLimitOffset() (int32, int32) {
	if params.reference {
		return 0, 0
	}
	return int32(params.pageSize), int32(params.offset)
}

func searchQuery(r *http.Request) string {
	search := r.URL.Query().Get("search")
	if search == "" {
		search = r.URL.Query().Get("q")
	}
	return search
}

func parsePositiveQueryInt(value string, fallback int) (int, error) {
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.ParseInt(value, 10, 32)
	if err != nil || parsed <= 0 {
		return 0, fmt.Errorf("must be a positive integer")
	}
	return int(parsed), nil
}

func writePaginatedResponse[T any](
	w http.ResponseWriter,
	params paginationParams,
	data []T,
	totalRecords int64,
) error {
	if data == nil {
		data = []T{}
	}
	totalPages := int64(0)
	if totalRecords > 0 {
		totalPages = (totalRecords + int64(params.pageSize) - 1) / int64(params.pageSize)
	}
	w.Header().Set("Content-Type", "application/json")
	return json.NewEncoder(w).Encode(models.PaginatedResponse[T]{
		Data: data,
		Pagination: models.Pagination{
			Page:         params.page,
			PageSize:     params.pageSize,
			TotalRecords: totalRecords,
			TotalPages:   totalPages,
		},
	})
}

func writeListResponse[T any](
	w http.ResponseWriter,
	params paginationParams,
	data []T,
	totalRecords int64,
) error {
	w.Header().Set("Content-Type", "application/json")
	if params.reference {
		if data == nil {
			data = []T{}
		}
		return json.NewEncoder(w).Encode(data)
	}
	return writePaginatedResponse(w, params, data, totalRecords)
}
