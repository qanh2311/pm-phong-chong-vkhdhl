package main

import (
	"context"
	"log"
	"net/http"

	"example.com/pm-phong-chong-vkhdhl/backend/internal/database"
	"example.com/pm-phong-chong-vkhdhl/backend/internal/db"
	"example.com/pm-phong-chong-vkhdhl/backend/internal/handlers"
	"example.com/pm-phong-chong-vkhdhl/backend/internal/repositories"

	"github.com/joho/godotenv"
)

func main() {
	// 1. Đọc biến môi trường.
	if err := godotenv.Load(".env"); err != nil {
		log.Println("Không tìm thấy .env, dùng biến môi trường hiện có")
	}

	// 2. Kết nối PostgreSQL.
	pool, err := database.ConnectDB(context.Background())
	if err != nil {
		log.Fatal("Không kết nối được database: ", err)
	}
	defer pool.Close()

	// 3. Khởi tạo sqlc.
	queries := db.New(pool)

	// =====================================
	// 4. KHỞI TẠO REPOSITORY VÀ HANDLER
	// =====================================

	// Quản lý loại tài liệu.
	documentTypeRepo := repositories.NewDocumentTypeRepository(queries)
	documentTypeHandler := handlers.NewDocumentTypeHandler(documentTypeRepo)

	// Quản lý tài liệu.
	documentRepo := repositories.NewDocumentRepository(queries)
	documentHandler := handlers.NewDocumentHandler(documentRepo)

	// Quản lý file đính kèm.
	documentFileRepo := repositories.NewDocumentFileRepository(pool)
	documentFileHandler := handlers.NewDocumentFileHandler(
		documentFileRepo,
		"uploads",
	)

	// =====================================
	// 5. KHỞI TẠO ROUTER
	// =====================================

	mux := http.NewServeMux()

	// Health check.
	mux.HandleFunc("GET /api/health", func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		w.Write([]byte("Server OK"))
	})

	// =====================================
	// 6. API LOẠI TÀI LIỆU
	// =====================================

	mux.HandleFunc("GET /api/document-types", documentTypeHandler.List)
	mux.HandleFunc("POST /api/document-types", documentTypeHandler.Create)
	mux.HandleFunc("PUT /api/document-types/{id}", documentTypeHandler.Update)

	// =====================================
	// 7. API TÀI LIỆU
	// =====================================

	mux.HandleFunc("GET /api/documents", documentHandler.List)
	mux.HandleFunc("POST /api/documents", documentHandler.Create)

	// =====================================
	// 8. API FILE ĐÍNH KÈM
	// =====================================

	// GET danh sách file theo tài liệu.
	mux.HandleFunc(
		"GET /api/documents/{id}/files",
		documentFileHandler.List,
	)

	// POST upload file.
	mux.HandleFunc(
		"POST /api/documents/{id}/files",
		documentFileHandler.Upload,
	)

	// Xem file.
	mux.HandleFunc(
		"GET /api/files/{id}/view",
		func(w http.ResponseWriter, r *http.Request) {
			documentFileHandler.ServeFile(w, r, false)
		},
	)

	// Tải file xuống.
	mux.HandleFunc(
		"GET /api/files/{id}/download",
		func(w http.ResponseWriter, r *http.Request) {
			documentFileHandler.ServeFile(w, r, true)
		},
	)

    // Xóa file
    mux.HandleFunc(
    "DELETE /api/files/{id}",
    documentFileHandler.Delete,
)
	// =====================================
	// 9. KHỞI ĐỘNG SERVER
	// =====================================

	log.Println("Server chạy tại http://localhost:8080")

	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
