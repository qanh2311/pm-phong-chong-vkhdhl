package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/pm-phong-chong-vkhdhl/backend/internal/repositories"

	"github.com/jackc/pgx/v5"
)

func TestBusinessErrorResponses(t *testing.T) {
	tests := []struct {
		name    string
		write   func(http.ResponseWriter, error) bool
		err     error
		status  int
		message string
	}{
		{
			name:    "missing document type on delete",
			write:   writeDocumentTypeDeleteError,
			err:     pgx.ErrNoRows,
			status:  http.StatusNotFound,
			message: "Không tìm thấy loại tài liệu",
		},
		{
			name:    "active documents prevent document type deletion",
			write:   writeDocumentTypeDeleteError,
			err:     repositories.ErrDocumentTypeHasActiveDocuments,
			status:  http.StatusConflict,
			message: "Loại tài liệu đang được sử dụng",
		},
		{
			name:    "missing dual-use group",
			write:   writeDualUseGoodCreateGroupError,
			err:     repositories.ErrDualUseGroupNotFound,
			status:  http.StatusBadRequest,
			message: "không tồn tại",
		},
		{
			name:    "inactive dual-use group on create",
			write:   writeDualUseGoodCreateGroupError,
			err:     repositories.ErrDualUseGroupInactive,
			status:  http.StatusConflict,
			message: "không thể thêm hàng hóa",
		},
		{
			name:    "inactive dual-use group on update",
			write:   writeDualUseGoodUpdateGroupError,
			err:     repositories.ErrDualUseGroupInactive,
			status:  http.StatusConflict,
			message: "không thể chuyển hoặc kích hoạt hàng hóa",
		},
		{
			name:    "missing dual-use good",
			write:   writeDualUseGoodDeleteError,
			err:     pgx.ErrNoRows,
			status:  http.StatusNotFound,
			message: "Không tìm thấy hàng hóa",
		},
		{
			name:    "linked dual-use good",
			write:   writeDualUseGoodDeleteError,
			err:     repositories.ErrDualUseGoodHasWMDTypes,
			status:  http.StatusConflict,
			message: "liên kết",
		},
		{
			name:    "invalid WMD type IDs",
			write:   writeDualUseGoodWMDTypesError,
			err:     repositories.ErrDualUseGoodWMDTypeIDsInvalid,
			status:  http.StatusBadRequest,
			message: "không hợp lệ",
		},
		{
			name:    "missing or soft-deleted WMD type",
			write:   writeDualUseGoodWMDTypesError,
			err:     repositories.ErrDualUseGoodWMDTypeNotFound,
			status:  http.StatusBadRequest,
			message: "không tồn tại",
		},
		{
			name:    "inactive WMD type",
			write:   writeDualUseGoodWMDTypesError,
			err:     repositories.ErrDualUseGoodWMDTypeInactive,
			status:  http.StatusConflict,
			message: "đã ngừng sử dụng",
		},
		{
			name:    "active goods prevent group deactivation",
			write:   writeDualUseGroupUpdateError,
			err:     repositories.ErrDualUseGroupHasActiveGoods,
			status:  http.StatusConflict,
			message: "đang hoạt động",
		},
		{
			name:    "missing dual-use group",
			write:   writeDualUseGroupDeleteError,
			err:     pgx.ErrNoRows,
			status:  http.StatusNotFound,
			message: "Không tìm thấy nhóm",
		},
		{
			name:    "goods prevent group deletion",
			write:   writeDualUseGroupDeleteError,
			err:     repositories.ErrDualUseGroupHasGoods,
			status:  http.StatusConflict,
			message: "đang có hàng hóa",
		},
		{
			name:    "missing WMD group",
			write:   writeWMDTypeCreateGroupError,
			err:     repositories.ErrWMDGroupNotFound,
			status:  http.StatusBadRequest,
			message: "Không tìm thấy nhóm",
		},
		{
			name:    "inactive WMD group on create",
			write:   writeWMDTypeCreateGroupError,
			err:     repositories.ErrWMDGroupInactive,
			status:  http.StatusConflict,
			message: "không thể thêm loại VKHDHL",
		},
		{
			name:    "inactive WMD group on update",
			write:   writeWMDTypeUpdateGroupError,
			err:     repositories.ErrWMDGroupInactive,
			status:  http.StatusConflict,
			message: "không thể chuyển hoặc kích hoạt loại VKHDHL",
		},
		{
			name:    "active types prevent WMD group deactivation",
			write:   writeWMDGroupUpdateError,
			err:     repositories.ErrWMDGroupHasActiveTypes,
			status:  http.StatusConflict,
			message: "đang hoạt động",
		},
		{
			name:    "missing WMD group on delete",
			write:   writeWMDGroupDeleteError,
			err:     pgx.ErrNoRows,
			status:  http.StatusNotFound,
			message: "Không tìm thấy nhóm",
		},
		{
			name:    "types prevent WMD group deletion",
			write:   writeWMDGroupDeleteError,
			err:     repositories.ErrWMDGroupHasTypes,
			status:  http.StatusConflict,
			message: "đang có loại VKHDHL",
		},
		{
			name:    "missing WMD type on delete",
			write:   writeWMDTypeDeleteError,
			err:     pgx.ErrNoRows,
			status:  http.StatusNotFound,
			message: "Không tìm thấy loại VKHDHL",
		},
		{
			name:    "references prevent WMD type deletion",
			write:   writeWMDTypeDeleteError,
			err:     repositories.ErrWMDTypeHasReferences,
			status:  http.StatusConflict,
			message: "đang được tài liệu hoặc hàng hóa hoạt động sử dụng",
		},
		{
			name:    "missing country on delete",
			write:   writeCountryDeleteError,
			err:     pgx.ErrNoRows,
			status:  http.StatusNotFound,
			message: "Không tìm thấy quốc gia",
		},
		{
			name:    "linked records prevent country deletion",
			write:   writeCountryDeleteError,
			err:     repositories.ErrCountryInUse,
			status:  http.StatusConflict,
			message: "đang liên kết",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			if !tt.write(response, tt.err) {
				t.Fatal("business error was not handled")
			}
			if response.Code != tt.status {
				t.Fatalf("status = %d, want %d", response.Code, tt.status)
			}
			if !strings.Contains(response.Body.String(), tt.message) {
				t.Fatalf("body = %q, want it to contain %q", response.Body.String(), tt.message)
			}
		})
	}
}
