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
	// Đọc biến môi trường, sau đó kết nối PostgreSQL.
	if err := godotenv.Load(".env"); err != nil {
		log.Println("Không tìm thấy .env, dùng biến môi trường hiện có")
	}

	pool, err := database.ConnectDB(context.Background())
	if err != nil {
		log.Fatal("Không kết nối được database: ", err)
	}
	defer pool.Close()

	queries := db.New(pool)

	// Tái sử dụng các tầng Handler -> Repository -> sqlc đang có.
	documentTypeRepo := repositories.NewDocumentTypeRepository(queries)
	documentTypeHandler := handlers.NewDocumentTypeHandler(documentTypeRepo)

	documentRepo := repositories.NewDocumentRepository(queries)
	documentHandler := handlers.NewDocumentHandler(documentRepo)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Server OK"))
	})

	// Danh mục loại tài liệu.
	mux.HandleFunc("GET /api/document-types", documentTypeHandler.List)
	mux.HandleFunc("POST /api/document-types", documentTypeHandler.Create)
	mux.HandleFunc("PUT /api/document-types/{id}", documentTypeHandler.Update)

	// Tài liệu kỹ thuật: trước mắt quản lý thông tin, chưa upload file.
	mux.HandleFunc("GET /api/documents", documentHandler.List)
	mux.HandleFunc("POST /api/documents", documentHandler.Create)

	// Phải đăng ký tất cả route TRƯỚC khi chạy server.
	log.Println("Server chạy tại http://localhost:8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
