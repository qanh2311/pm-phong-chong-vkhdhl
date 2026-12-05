package handlers

import (
	"encoding/json"
	"net/http"

	"example.com/pm-phong-chong-vkhdhl/backend/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

// RequirePermission checks the authenticated user's effective RBAC permissions.
// It must be nested inside RequireAuth so the verified session is available in context.
func (h *AuthHandler) RequirePermission(
	pool *pgxpool.Pool,
	permissionCode string,
	next http.Handler,
) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session, ok := AuthSessionFromContext(r.Context())
		if !ok || session.UserID <= 0 {
			writePermissionError(w, http.StatusUnauthorized, "Yêu cầu đăng nhập")
			return
		}

		if session.MustChangePassword &&
			permissionCode != "auth:change_password" {
			writePermissionError(w, http.StatusForbidden, "Bạn phải đổi mật khẩu trước khi tiếp tục")
			return
		}

		const query = `
			SELECT EXISTS (
				SELECT 1
				FROM user_roles ur
				JOIN roles ro
				  ON ro.id = ur.role_id
				 AND ro.is_active = TRUE
				 AND ro.deleted_at IS NULL
				JOIN role_permissions rp ON rp.role_id = ro.id
				JOIN permissions p ON p.id = rp.permission_id
				WHERE ur.user_id = $1
				  AND p.code = $2
			)
		`

		var allowed bool
		if err := pool.QueryRow(r.Context(), query, session.UserID, permissionCode).Scan(&allowed); err != nil {
			http.Error(w, `{"error":"Không thể kiểm tra quyền truy cập"}`, http.StatusInternalServerError)
			return
		}
		if !allowed {
			writePermissionError(w, http.StatusForbidden, "Bạn không có quyền thực hiện thao tác này")
			return
		}

		next.ServeHTTP(w, r)
	})
}

func writePermissionError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(models.APIError{Error: message})
}
