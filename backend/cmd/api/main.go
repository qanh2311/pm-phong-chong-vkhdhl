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
		os.Getenv("JWT_SECRET_BASE64"),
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

	// UC20 - Quản lý vai trò và phân quyền
	roleRepo := repositories.NewRoleRepository(pool)
	roleHandler := handlers.NewRoleHandler(roleRepo)

	// 4.8. UC13 - Quản lý danh mục quốc gia
	countryRepo := repositories.NewCountryRepository(queries, pool)
	countryHandler := handlers.NewCountryHandler(countryRepo)

	// 4.9. UC8 - Quản lý loại văn bản pháp lý và cơ quan ban hành
	legalDocTypeRepo := repositories.NewLegalDocTypeRepository(queries, pool)
	legalDocTypeHandler := handlers.NewLegalDocTypeHandler(legalDocTypeRepo)

	issuingAuthorityRepo := repositories.NewIssuingAuthorityRepository(queries, pool)
	issuingAuthorityHandler := handlers.NewIssuingAuthorityHandler(issuingAuthorityRepo)

	// 4.10. UC9 - Quản lý văn bản pháp lý
	legalDocumentRepo := repositories.NewLegalDocumentRepository(queries, pool)
	legalDocumentHandler := handlers.NewLegalDocumentHandler(legalDocumentRepo)

	// 4.11. UC9 - Quản lý file văn bản pháp luật
	legalDocumentFileRepo := repositories.NewLegalDocumentFileRepository(
		queries,
		pool,
	)

	legalDocumentFileHandler := handlers.NewLegalDocumentFileHandler(
		legalDocumentFileRepo,
		"uploads/legal-documents",
	)

	// 4.12 - UC10: Quản lý đối tượng bị chỉ định
designatedEntityRepo := repositories.NewDesignatedEntityRepository(
	queries,
	pool,
)

designatedEntityHandler := handlers.NewDesignatedEntityHandler(
	designatedEntityRepo,
)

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

	// API làm mới access token
	mux.HandleFunc("POST /api/refresh", authHandler.Refresh)

	// API đăng xuất
	mux.HandleFunc("POST /api/logout", authHandler.Logout)

	// UC20 - Quản lý vai trò và phân quyền.
	// RequirePermission được đặt bên trong RequireAuth để sử dụng session đã xác thực.
	mux.Handle("GET /api/roles", authHandler.RequireAuth(
		authHandler.RequirePermission(pool, "system_role:read", http.HandlerFunc(roleHandler.List)),
	))
	mux.Handle("GET /api/roles/{id}", authHandler.RequireAuth(
		authHandler.RequirePermission(pool, "system_role:read", http.HandlerFunc(roleHandler.Get)),
	))
	mux.Handle("POST /api/roles", authHandler.RequireAuth(
		authHandler.RequirePermission(pool, "system_role:create", http.HandlerFunc(roleHandler.Create)),
	))
	mux.Handle("PUT /api/roles/{id}", authHandler.RequireAuth(
		authHandler.RequirePermission(pool, "system_role:update", http.HandlerFunc(roleHandler.Update)),
	))
	mux.Handle("DELETE /api/roles/{id}", authHandler.RequireAuth(
		authHandler.RequirePermission(pool, "system_role:delete", http.HandlerFunc(roleHandler.Delete)),
	))
	mux.Handle("GET /api/permissions", authHandler.RequireAuth(
		authHandler.RequirePermission(pool, "system_role:read", http.HandlerFunc(roleHandler.Permissions)),
	))

	// =====================================
	// 7. API QUẢN LÝ LOẠI TÀI LIỆU
	// =====================================

	// GET: Danh sách loại tài liệu - yêu cầu đăng nhập
	mux.Handle(
		"GET /api/document-types",
		authHandler.RequireAuth(
			http.HandlerFunc(documentTypeHandler.List),
		),
	)

	// POST: Thêm loại tài liệu
	mux.Handle(
		"POST /api/document-types",
		authHandler.RequireAuth(
			http.HandlerFunc(documentTypeHandler.Create),
		),
	)

	// PUT: Sửa loại tài liệu
	mux.Handle(
		"PUT /api/document-types/{id}",
		authHandler.RequireAuth(
			http.HandlerFunc(documentTypeHandler.Update),
		),
	)

	// =====================================
	// 8. API QUẢN LÝ TÀI LIỆU KỸ THUẬT
	// =====================================

	// GET: Danh sách tài liệu
	mux.Handle(
		"GET /api/documents",
		authHandler.RequireAuth(
			http.HandlerFunc(documentHandler.List),
		),
	)

	// POST: Thêm tài liệu
	mux.Handle(
		"POST /api/documents",
		authHandler.RequireAuth(
			http.HandlerFunc(documentHandler.Create),
		),
	)

	// PUT: Sửa thông tin tài liệu
	mux.Handle(
		"PUT /api/documents/{id}",
		authHandler.RequireAuth(
			http.HandlerFunc(documentHandler.Update),
		),
	)

	// =====================================
	// 9. API QUẢN LÝ FILE ĐÍNH KÈM
	// =====================================

	// GET: Danh sách file thuộc tài liệu
	mux.Handle(
		"GET /api/documents/{id}/files",
		authHandler.RequireAuth(
			http.HandlerFunc(documentFileHandler.List),
		),
	)

	// POST: Upload file vào tài liệu
	mux.Handle(
		"POST /api/documents/{id}/files",
		authHandler.RequireAuth(
			http.HandlerFunc(documentFileHandler.Upload),
		),
	)

	// GET: Xem file PDF hoặc ảnh
	mux.Handle(
		"GET /api/files/{id}/view",
		authHandler.RequireAuth(
			http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				documentFileHandler.ServeFile(w, r, false)
			}),
		),
	)

	// GET: Tải file về máy
	mux.Handle(
		"GET /api/files/{id}/download",
		authHandler.RequireAuth(
			http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				documentFileHandler.ServeFile(w, r, true)
			}),
		),
	)

	// DELETE: Xóa file đính kèm
	mux.Handle(
		"DELETE /api/files/{id}",
		authHandler.RequireAuth(
			http.HandlerFunc(documentFileHandler.Delete),
		),
	)

	// Xóa loại tài liệu chưa được sử dụng.
	mux.Handle(
		"DELETE /api/document-types/{id}",
		authHandler.RequireAuth(
			http.HandlerFunc(documentTypeHandler.Delete),
		),
	)

	// Soft-delete hồ sơ, giữ nguyên các file đính kèm và liên kết.
	mux.Handle(
		"DELETE /api/documents/{id}",
		authHandler.RequireAuth(
			http.HandlerFunc(documentHandler.Delete),
		),
	)

	// =====================================
	// API UC1 - NHÓM PHÂN LOẠI VKHDHL
	// =====================================

	// GET: Lấy danh sách nhóm phân loại
	mux.Handle(
		"GET /api/wmd-groups",
		authHandler.RequireAuth(
			http.HandlerFunc(wmdGroupHandler.List),
		),
	)

	// POST: Thêm nhóm phân loại VKHDHL
	mux.Handle(
		"POST /api/wmd-groups",
		authHandler.RequireAuth(
			http.HandlerFunc(wmdGroupHandler.Create),
		),
	)
	// PUT: Sửa nhóm phân loại VKHDHL.
	mux.Handle(
		"PUT /api/wmd-groups/{id}",
		authHandler.RequireAuth(
			http.HandlerFunc(wmdGroupHandler.Update),
		),
	)
	mux.Handle(
		"DELETE /api/wmd-groups/{id}",
		authHandler.RequireAuth(
			http.HandlerFunc(wmdGroupHandler.Delete),
		),
	)

	// =====================================
	// API UC2 - QUẢN LÝ LOẠI VKHDHL
	// =====================================

	// GET: Lấy danh sách loại VKHDHL.
	mux.Handle(
		"GET /api/wmd-types",
		authHandler.RequireAuth(
			http.HandlerFunc(wmdTypeHandler.List),
		),
	)

	// POST: Thêm loại VKHDHL.
	mux.Handle(
		"POST /api/wmd-types",
		authHandler.RequireAuth(
			http.HandlerFunc(wmdTypeHandler.Create),
		),
	)

	// PUT: Cập nhật thông tin loại VKHDHL
	mux.Handle(
		"PUT /api/wmd-types/{id}",
		authHandler.RequireAuth(
			http.HandlerFunc(wmdTypeHandler.Update),
		),
	)
	mux.Handle(
		"DELETE /api/wmd-types/{id}",
		authHandler.RequireAuth(
			http.HandlerFunc(wmdTypeHandler.Delete),
		),
	)
	// =====================================
	// UC5 - QUẢN LÝ NHÓM HÀNG HÓA LƯỠNG DỤNG
	// =====================================

	// GET - Danh sách
	mux.Handle(
		"GET /api/dual-use-groups",
		authHandler.RequireAuth(
			http.HandlerFunc(dualUseGroupHandler.List),
		),
	)

	// GET - Chi tiết
	mux.Handle(
		"GET /api/dual-use-groups/{id}",
		authHandler.RequireAuth(
			http.HandlerFunc(dualUseGroupHandler.Detail),
		),
	)

	// POST - Thêm nhóm
	mux.Handle(
		"POST /api/dual-use-groups",
		authHandler.RequireAuth(
			http.HandlerFunc(dualUseGroupHandler.Create),
		),
	)

	// PUT - Cập nhật nhóm
	mux.Handle(
		"PUT /api/dual-use-groups/{id}",
		authHandler.RequireAuth(
			http.HandlerFunc(dualUseGroupHandler.Update),
		),
	)

	// DELETE - Xóa nhóm hàng hóa lưỡng dụng
	mux.Handle(
		"DELETE /api/dual-use-groups/{id}",
		authHandler.RequireAuth(
			http.HandlerFunc(dualUseGroupHandler.Delete),
		),
	)

	// GET - Danh sách hàng hóa lưỡng dụng
	mux.Handle(
		"GET /api/dual-use-goods",
		authHandler.RequireAuth(
			http.HandlerFunc(dualUseGoodHandler.List),
		),
	)
	mux.Handle(
		"POST /api/dual-use-goods",
		authHandler.RequireAuth(
			http.HandlerFunc(dualUseGoodHandler.Create),
		),
	)

	mux.Handle(
		"PUT /api/dual-use-goods/{id}",
		authHandler.RequireAuth(
			http.HandlerFunc(dualUseGoodHandler.Update),
		),
	)

	mux.Handle(
		"DELETE /api/dual-use-goods/{id}",
		authHandler.RequireAuth(
			http.HandlerFunc(dualUseGoodHandler.Delete),
		),
	)
	// =====================================
	// UC13 - QUẢN LÝ DANH MỤC QUỐC GIA
	// =====================================

	// GET - Danh sách quốc gia
	mux.Handle(
		"GET /api/countries",
		authHandler.RequireAuth(
			http.HandlerFunc(countryHandler.List),
		),
	)

	// GET - Chi tiết quốc gia
	mux.Handle(
		"GET /api/countries/{id}",
		authHandler.RequireAuth(
			http.HandlerFunc(countryHandler.GetByID),
		),
	)

	// POST - Thêm quốc gia
	mux.Handle(
		"POST /api/countries",
		authHandler.RequireAuth(
			http.HandlerFunc(countryHandler.Create),
		),
	)

	// PUT - Cập nhật quốc gia
	mux.Handle(
		"PUT /api/countries/{id}",
		authHandler.RequireAuth(
			http.HandlerFunc(countryHandler.Update),
		),
	)

	// DELETE - Xóa quốc gia
	mux.Handle(
		"DELETE /api/countries/{id}",
		authHandler.RequireAuth(
			http.HandlerFunc(countryHandler.Delete),
		),
	)

	// =====================================
	// UC8 - QUẢN LÝ LOẠI VĂN BẢN PHÁP LÝ
	// =====================================

	// GET - Danh sách loại văn bản pháp lý
	mux.Handle(
		"GET /api/legal-doc-types",
		authHandler.RequireAuth(
			http.HandlerFunc(legalDocTypeHandler.List),
		),
	)

	// GET - Chi tiết loại văn bản pháp lý
	mux.Handle(
		"GET /api/legal-doc-types/{id}",
		authHandler.RequireAuth(
			http.HandlerFunc(legalDocTypeHandler.Get),
		),
	)

	// POST - Thêm loại văn bản pháp lý
	mux.Handle(
		"POST /api/legal-doc-types",
		authHandler.RequireAuth(
			http.HandlerFunc(legalDocTypeHandler.Create),
		),
	)

	// PUT - Cập nhật loại văn bản pháp lý
	mux.Handle(
		"PUT /api/legal-doc-types/{id}",
		authHandler.RequireAuth(
			http.HandlerFunc(legalDocTypeHandler.Update),
		),
	)

	// DELETE - Xóa loại văn bản pháp lý
	mux.Handle(
		"DELETE /api/legal-doc-types/{id}",
		authHandler.RequireAuth(
			http.HandlerFunc(legalDocTypeHandler.Delete),
		),
	)

	// =====================================
	// UC8 - QUẢN LÝ CƠ QUAN BAN HÀNH
	// =====================================

	// GET - Danh sách cơ quan ban hành
	mux.Handle(
		"GET /api/issuing-authorities",
		authHandler.RequireAuth(
			http.HandlerFunc(issuingAuthorityHandler.List),
		),
	)

	// GET - Chi tiết cơ quan ban hành
	mux.Handle(
		"GET /api/issuing-authorities/{id}",
		authHandler.RequireAuth(
			http.HandlerFunc(issuingAuthorityHandler.Get),
		),
	)

	// POST - Thêm cơ quan ban hành
	mux.Handle(
		"POST /api/issuing-authorities",
		authHandler.RequireAuth(
			http.HandlerFunc(issuingAuthorityHandler.Create),
		),
	)

	// PUT - Cập nhật cơ quan ban hành
	mux.Handle(
		"PUT /api/issuing-authorities/{id}",
		authHandler.RequireAuth(
			http.HandlerFunc(issuingAuthorityHandler.Update),
		),
	)

	// DELETE - Xóa cơ quan ban hành
	mux.Handle(
		"DELETE /api/issuing-authorities/{id}",
		authHandler.RequireAuth(
			http.HandlerFunc(issuingAuthorityHandler.Delete),
		),
	)

	// =====================================
	// UC9 - QUẢN LÝ VĂN BẢN PHÁP LÝ
	// =====================================

	// GET - Danh sách văn bản pháp lý
	mux.Handle(
		"GET /api/legal-documents",
		authHandler.RequireAuth(
			http.HandlerFunc(legalDocumentHandler.List),
		),
	)

	// GET - Chi tiết văn bản pháp lý
	mux.Handle(
		"GET /api/legal-documents/{id}",
		authHandler.RequireAuth(
			http.HandlerFunc(legalDocumentHandler.Get),
		),
	)

	// POST - Thêm văn bản pháp lý
	mux.Handle(
		"POST /api/legal-documents",
		authHandler.RequireAuth(
			http.HandlerFunc(legalDocumentHandler.Create),
		),
	)

	// PUT - Cập nhật văn bản pháp lý
	mux.Handle(
		"PUT /api/legal-documents/{id}",
		authHandler.RequireAuth(
			http.HandlerFunc(legalDocumentHandler.Update),
		),
	)

	// DELETE - Xóa mềm văn bản pháp lý
	mux.Handle(
		"DELETE /api/legal-documents/{id}",
		authHandler.RequireAuth(
			http.HandlerFunc(legalDocumentHandler.Delete),
		),
	)

	// =====================================
	// UC9 - QUẢN LÝ FILE VĂN BẢN PHÁP LUẬT
	// =====================================

	// GET - Danh sách file
	mux.Handle(
		"GET /api/legal-documents/{id}/files",
		authHandler.RequireAuth(
			http.HandlerFunc(legalDocumentFileHandler.List),
		),
	)

	// POST - Upload file
	mux.Handle(
		"POST /api/legal-documents/{id}/files",
		authHandler.RequireAuth(
			http.HandlerFunc(legalDocumentFileHandler.Upload),
		),
	)

	// GET - Xem file
	mux.Handle(
		"GET /api/legal-document-files/{id}/view",
		authHandler.RequireAuth(
			http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				legalDocumentFileHandler.ServeFile(w, r, false)
			}),
		),
	)

	// GET - Download file
	mux.Handle(
		"GET /api/legal-document-files/{id}/download",
		authHandler.RequireAuth(
			http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				legalDocumentFileHandler.ServeFile(w, r, true)
			}),
		),
	)

	// DELETE - Xóa file
	mux.Handle(
		"DELETE /api/legal-document-files/{id}",
		authHandler.RequireAuth(
			http.HandlerFunc(legalDocumentFileHandler.Delete),
		),
	)

	// =====================================
// UC10 - QUẢN LÝ ĐỐI TƯỢNG BỊ CHỈ ĐỊNH
// =====================================

// GET - Danh sách đối tượng
mux.Handle(
	"GET /api/designated-entities",
	authHandler.RequireAuth(
		http.HandlerFunc(designatedEntityHandler.List),
	),
)

// GET - Chi tiết đối tượng
mux.Handle(
	"GET /api/designated-entities/{id}",
	authHandler.RequireAuth(
		http.HandlerFunc(designatedEntityHandler.Get),
	),
)

mux.Handle(
	"POST /api/designated-entities/soft-duplicates",
	authHandler.RequireAuth(
		http.HandlerFunc(designatedEntityHandler.CheckSoftDuplicates),
	),
)

// POST - Thêm đối tượng
mux.Handle(
	"POST /api/designated-entities",
	authHandler.RequireAuth(
		http.HandlerFunc(designatedEntityHandler.Create),
	),
)

// PUT - Cập nhật đối tượng
mux.Handle(
	"PUT /api/designated-entities/{id}",
	authHandler.RequireAuth(
		http.HandlerFunc(designatedEntityHandler.Update),
	),
)

// DELETE - Xóa mềm đối tượng
mux.Handle(
	"DELETE /api/designated-entities/{id}",
	authHandler.RequireAuth(
		http.HandlerFunc(designatedEntityHandler.Delete),
	),
)
	// =====================================
	// 10. KHỞI ĐỘNG HTTP SERVER
	// =====================================

	log.Println("Server chạy tại http://localhost:8080")

	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
