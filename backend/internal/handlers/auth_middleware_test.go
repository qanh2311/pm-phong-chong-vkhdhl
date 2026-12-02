package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequireAuth(t *testing.T) {
	tests := []struct {
		name          string
		authorization string
	}{
		{
			name:          "Không có Authorization",
			authorization: "",
		},
		{
			name:          "Sai loại xác thực",
			authorization: "Basic abc123",
		},
		{
			name:          "Bearer thiếu token",
			authorization: "Bearer",
		},
		{
			name:          "JWT không hợp lệ",
			authorization: "Bearer abc.def.ghi",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := &AuthHandler{
				jwtKey: []byte(
					"0123456789abcdef0123456789abcdef",
				),
			}

			next := http.HandlerFunc(func(
				w http.ResponseWriter,
				r *http.Request,
			) {
				t.Error("Request không hợp lệ đã vượt qua middleware")
			})

			req := httptest.NewRequest(
				http.MethodGet,
				"/api/documents",
				nil,
			)

			if tt.authorization != "" {
				req.Header.Set(
					"Authorization",
					tt.authorization,
				)
			}

			rec := httptest.NewRecorder()

			handler.RequireAuth(next).ServeHTTP(
				rec,
				req,
			)
			if rec.Code != http.StatusUnauthorized {
				t.Errorf(
					"Muốn status 401, nhận được %d",
					rec.Code,
				)
			}
		})
	}
}
