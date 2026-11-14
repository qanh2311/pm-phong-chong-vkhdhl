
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

	// 4. Khởi tạo Repository và Handler.
	documentTypeRepo := repositories.NewDocumentTypeRepository(queries)
	documentTypeHandler := handlers.NewDocumentTypeHandler(documentTypeRepo)

	documentRepo := repositories.NewDocumentRepository(queries)
	documentHandler := handlers.NewDocumentHandler(documentRepo)

	// 5. Khởi tạo router.
	mux := http.NewServeMux()

	// Health check.
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Server OK"))
	})

	// API quản lý loại tài liệu.
	mux.HandleFunc("GET /api/document-types", documentTypeHandler.List)
	mux.HandleFunc("POST /api/document-types", documentTypeHandler.Create)
	mux.HandleFunc("PUT /api/document-types/{id}", documentTypeHandler.Update)

	// API quản lý tài liệu kỹ thuật.
	mux.HandleFunc("GET /api/documents", documentHandler.List)
	mux.HandleFunc("POST /api/documents", documentHandler.Create)

	// 6. Khởi động server.
	log.Println("Server chạy tại http://localhost:8080")

	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
