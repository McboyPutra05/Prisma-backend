package main

import (
	"log"
	"os"
	"time"

	"prisma-laundry-backend/config"
	"prisma-laundry-backend/routes"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// 1. Membaca file .env (jika ada, untuk development lokal)
	_ = godotenv.Load()

	// 2. Konek ke Database MySQL
	config.ConnectDatabase()

	// 3. Inisialisasi Router Gin
	r := gin.Default()

	// 4. Setup CORS (SANGAT PENTING!)
	allowedOrigins := []string{"http://localhost:5173", "http://localhost:3000"}
	if frontendURL := os.Getenv("FRONTEND_URL"); frontendURL != "" {
		allowedOrigins = append(allowedOrigins, frontendURL)
	}

	r.Use(cors.New(cors.Config{
		AllowOrigins:     allowedOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// 5. Daftarkan semua Routes (URL API)
	routes.SetupRoutes(r)

	// 6. Jalankan Server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // Default port kalau di .env tidak ditulis
	}
	
	log.Printf("🚀 Server Prisma Laundry berjalan di http://localhost:%s", port)
	r.Run(":" + port)
}