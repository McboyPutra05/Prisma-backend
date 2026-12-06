package main

import (
	"log"
	"net"
	"net/url"
	"os"
	"strings"
	"time"

	"prisma-laundry-backend/config"
	"prisma-laundry-backend/routes"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func isAllowedDevOrigin(origin string) bool {
	u, err := url.Parse(origin)
	if err != nil {
		return false
	}
	host := u.Hostname()
	if host == "localhost" || host == "127.0.0.1" {
		return true
	}
	ip := net.ParseIP(host)
	if ip != nil && ip.IsPrivate() {
		return true
	}
	return false
}

func main() {
	// 1. Membaca file .env (jika ada, untuk development lokal)
	_ = godotenv.Load()

	// 2. Konek ke Database MySQL
	config.ConnectDatabase()

	// 3. Inisialisasi Router Gin
	r := gin.Default()

	// 4. Setup CORS yang aman sesuai environment
	appEnv := strings.ToLower(os.Getenv("APP_ENV"))
	rawOrigins := os.Getenv("CORS_ALLOWED_ORIGINS")
	allowedMap := make(map[string]bool)
	for _, o := range strings.Split(rawOrigins, ",") {
		trimmed := strings.TrimSpace(o)
		if trimmed != "" {
			allowedMap[trimmed] = true
		}
	}

	r.Use(cors.New(cors.Config{
		AllowOriginFunc: func(origin string) bool {
			if allowedMap[origin] {
				return true
			}
			// Di mode development, izinkan akses dari localhost dan IP LAN lokal (untuk testing kamera HP)
			if appEnv != "production" && isAllowedDevOrigin(origin) {
				return true
			}
			return false
		},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length", "Content-Disposition"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// 5. Daftarkan semua Routes (URL API)
	routes.SetupRoutes(r)

	// 6. Jalankan Server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("🚀 Server Prisma Laundry berjalan di http://localhost:%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("❌ Gagal menjalankan server:", err)
	}
}
