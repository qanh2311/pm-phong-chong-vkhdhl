package main

import (
	"context"
	"encoding/base64"
	"log"
	"net/http"
	"os"
	"strings"

	"example.com/pm-phong-chong-vkhdhl/backend/internal/database"
	"example.com/pm-phong-chong-vkhdhl/backend/internal/db"
	"example.com/pm-phong-chong-vkhdhl/backend/internal/handlers"
	"example.com/pm-phong-chong-vkhdhl/backend/internal/repositories"

	"github.com/joho/godotenv"
)

func main() {

	// =====================================
	// 1. ĐỌC BIẾN MÔI TRƯỜNG
	// =====================================

	if err := godotenv.Load(".env"); err != nil {
		log.Println("Không tìm thấy .env, dùng biến môi trường hiện có")
	}

	// 1.1 Đọc khóa ký JWT
	// Đọc khóa Base64 từ biến môi trường
	jwtSecretBase64 := strings.TrimSpace(
		os. Getenv("JWT_SECRET_BASE64"),
	)

	// Giải mã Base64 thành []byte
	jwtKey, err := base64.StdEncoding.DecodeString(
		jwtSecretBase64,
	)

	// Kiểm tra khóa có đúng 32 byte không
	if err != nil || len(jwtKey) != 32 {
		log.Fatal(
			"JWT_SECRET_BASE64 không hợp lệ: yêu cầu khóa 32 byte được mã hóa Base64",
		)
	}


	// =====================================
	// 2. KẾT NỐI POSTGRESQL
	// =====================================

	pool, err := database.ConnectDB(context.Background())
	if err != nil {
		log.Fatal("Không kết nối được database: ", err)
	}
	defer pool.Close()

	// =====================================
	// 3. KHỞI TẠO SQLC
	// =====================================

	queries := db.New(pool)

	// =====================================
	// 4. KHỞI TẠO REPOSITORY & HANDLER
	// =====================================

	// 4.1. Quản lý loại tài liệu
	documentTypeRepo := repositories.NewDocumentTypeRepository(queries, pool)
	documentTypeHandler := handlers.NewDocumentTypeHandler(documentTypeRepo)

	// 4.2. Quản lý tài liệu kỹ thuật
	// Truyền cả queries và pool để hỗ trợ Update().
	documentRepo := repositories.NewDocumentRepository(queries, pool)
	documentHandler := handlers.NewDocumentHandler(documentRepo)

	// 4.3. Quản lý file đính kèm
	documentFileRepo := repositories.NewDocumentFileRepository(pool)
	documentFileHandler := handlers.NewDocumentFileHandler(
		documentFileRepo,
		"uploads",
	)
	// 4.4. Quản lý nhóm phân loại VKHDHL
	wmdGroupRepo := repositories.NewWMDGroupRepository(queries, pool)
	wmdGroupHandler := handlers.NewWMDGroupHandler(wmdGroupRepo)

	// 4.5. Quản lý loại VKHDHL
	wmdTypeRepo := repositories.NewWMDTypeRepository(queries, pool)
	wmdTypeHandler := handlers.NewWMDTypeHandler(wmdTypeRepo)

	// 4.6. UC5 - Quản lý nhóm hàng hóa lưỡng dụng
	dualUseGroupRepo := repositories.NewDualUseGroupRepository(queries, pool)
	dualUseGroupHandler := handlers.NewDualUseGroupHandler(dualUseGroupRepo)

	dualUseGoodRepo := repositories.NewDualUseGoodRepository(queries, pool)

	dualUseGoodHandler := handlers.NewDualUseGoodHandler(
		dualUseGoodRepo,
	)

	// 4.7. Đăng nhập người dùng
	userRepo := repositories.NewUserRepository(queries)
	sessionRepo := repositories.NewUserSessionRepository(queries)
	authHandler := handlers.NewAuthHandler(userRepo, sessionRepo, jwtKey)

	// =====================================
	// 5. KHỞI TẠO HTTP ROUTER
	// =====================================

	mux := http.NewServeMux()

	// =====================================
	// 6. API KIỂM TRA SERVER
	// =====================================

	mux.HandleFunc("GET /api/health", func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		w.Write([]byte("Server OK"))
	})

	// API đăng nhập
	mux.HandleFunc("POST /api/login", authHandler.Login)

	// =====================================
	// 7. API QUẢN LÝ LOẠI TÀI LIỆU
	// =====================================

	// GET: Danh sách loại tài liệu
	mux.HandleFunc(
		"GET /api/document-types",
		documentTypeHandler.List,
	)

	// POST: Thêm loại tài liệu
	mux.HandleFunc(
		"POST /api/document-types",
		documentTypeHandler.Create,
	)

	// PUT: Sửa loại tài liệu
	mux.HandleFunc(
		"PUT /api/document-types/{id}",
		documentTypeHandler.Update,
	)

	// =====================================
	// 8. API QUẢN LÝ TÀI LIỆU KỸ THUẬT
	// =====================================

	// GET: Danh sách tài liệu
	mux.HandleFunc(
		"GET /api/documents",
		documentHandler.List,
	)

	// POST: Thêm tài liệu
	mux.HandleFunc(
		"POST /api/documents",
		documentHandler.Create,
	)

	// PUT: Sửa thông tin tài liệu
	mux.HandleFunc(
		"PUT /api/documents/{id}",
		documentHandler.Update,
	)

	// =====================================
	// 9. API QUẢN LÝ FILE ĐÍNH KÈM
	// =====================================

	// GET: Danh sách file thuộc tài liệu
	mux.HandleFunc(
		"GET /api/documents/{id}/files",
		documentFileHandler.List,
	)

	// POST: Upload file vào tài liệu
	mux.HandleFunc(
		"POST /api/documents/{id}/files",
		documentFileHandler.Upload,
	)

	// GET: Xem file PDF hoặc ảnh
	mux.HandleFunc(
		"GET /api/files/{id}/view",
		func(w http.ResponseWriter, r *http.Request) {
			documentFileHandler.ServeFile(w, r, false)
		},
	)

	// GET: Tải file về máy
	mux.HandleFunc(
		"GET /api/files/{id}/download",
		func(w http.ResponseWriter, r *http.Request) {
			documentFileHandler.ServeFile(w, r, true)
		},
	)

	// DELETE: Xóa file đính kèm
	mux.HandleFunc(
		"DELETE /api/files/{id}",
		documentFileHandler.Delete,
	)

	// Xóa loại tài liệu chưa được sử dụng.
	mux.HandleFunc(
		"DELETE /api/document-types/{id}",
		documentTypeHandler.Delete,
	)

	// Xóa hồ sơ chưa có file đính kèm.
	mux.HandleFunc(
		"DELETE /api/documents/{id}",
		documentHandler.Delete,
	)

	// =====================================
	// API UC1 - NHÓM PHÂN LOẠI VKHDHL
	// =====================================

	// GET: Lấy danh sách nhóm phân loại
	mux.HandleFunc(
		"GET /api/wmd-groups",
		wmdGroupHandler.List,
	)

	// POST: Thêm nhóm phân loại VKHDHL
	mux.HandleFunc(
		"POST /api/wmd-groups",
		wmdGroupHandler.Create,
	)
	// PUT: Sửa nhóm phân loại VKHDHL.
	mux.HandleFunc(
		"PUT /api/wmd-groups/{id}",
		wmdGroupHandler.Update,
	)
	mux.HandleFunc(
		"DELETE /api/wmd-groups/{id}",
		wmdGroupHandler.Delete,
	)

	// =====================================
	// API UC2 - QUẢN LÝ LOẠI VKHDHL
	// =====================================

	// GET: Lấy danh sách loại VKHDHL.
	mux.HandleFunc(
		"GET /api/wmd-types",
		wmdTypeHandler.List,
	)

	// POST: Thêm loại VKHDHL.
	mux.HandleFunc(
		"POST /api/wmd-types",
		wmdTypeHandler.Create,
	)

	// PUT: Cập nhật thông tin loại VKHDHL
	mux.HandleFunc(
		"PUT /api/wmd-types/{id}",
		wmdTypeHandler.Update,
	)
	mux.HandleFunc(
		"DELETE /api/wmd-types/{id}",
		wmdTypeHandler.Delete,
	)
	// =====================================
	// UC5 - QUẢN LÝ NHÓM HÀNG HÓA LƯỠNG DỤNG
	// =====================================

	// GET - Danh sách
	mux.HandleFunc(
		"GET /api/dual-use-groups",
		dualUseGroupHandler.List,
	)

	// GET - Chi tiết
	mux.HandleFunc(
		"GET /api/dual-use-groups/{id}",
		dualUseGroupHandler.Detail,
	)

	// POST - Thêm nhóm
	mux.HandleFunc(
		"POST /api/dual-use-groups",
		dualUseGroupHandler.Create,
	)

	// PUT - Cập nhật nhóm
	mux.HandleFunc(
		"PUT /api/dual-use-groups/{id}",
		dualUseGroupHandler.Update,
	)

	// DELETE - Xóa nhóm hàng hóa lưỡng dụng
	mux.HandleFunc(
		"DELETE /api/dual-use-groups/{id}",
		dualUseGroupHandler.Delete,
	)

	// GET - Danh sách hàng hóa lưỡng dụng
	mux.HandleFunc(
		"GET /api/dual-use-goods",
		dualUseGoodHandler.List,
	)
	mux.HandleFunc("POST /api/dual-use-goods", dualUseGoodHandler.Create)

	mux.HandleFunc("PUT /api/dual-use-goods/{id}", dualUseGoodHandler.Update)

	mux.HandleFunc("DELETE /api/dual-use-goods/{id}", dualUseGoodHandler.Delete)

	// =====================================
	// 10. KHỞI ĐỘNG HTTP SERVER
	// =====================================

	log.Println("Server chạy tại http://localhost:8080")

	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
