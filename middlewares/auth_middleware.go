package middlewares

import (
	"net/http"
	"prisma-laundry-backend/config"
	"prisma-laundry-backend/models"
	"prisma-laundry-backend/utils"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// RequireAuth memvalidasi Bearer JWT token dan menyuntikkan user_id serta role ke Gin context.
func RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token autentikasi tidak ditemukan"})
			c.Abort()
			return
		}

		tokenString := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
		if tokenString == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token tidak valid"})
			c.Abort()
			return
		}

		secret, err := utils.GetJWTSecret()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Konfigurasi keamanan server belum lengkap"})
			c.Abort()
			return
		}

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return secret, nil
		}, jwt.WithValidMethods([]string{"HS256"}))

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Sesi login tidak valid atau telah berakhir"})
			c.Abort()
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Klaim token tidak valid"})
			c.Abort()
			return
		}

		rawID, hasID := claims["user_id"]
		rawRole, hasRole := claims["role"]
		if !hasID || !hasRole {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Data identitas di dalam token tidak lengkap"})
			c.Abort()
			return
		}

		var userID uint
		switch v := rawID.(type) {
		case float64:
			if v <= 0 {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID tidak valid"})
				c.Abort()
				return
			}
			userID = uint(v)
		case string:
			parsed, err := strconv.ParseUint(v, 10, 64)
			if err != nil || parsed == 0 {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID tidak valid"})
				c.Abort()
				return
			}
			userID = uint(parsed)
		default:
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Format User ID tidak valid"})
			c.Abort()
			return
		}

		role, ok := rawRole.(string)
		if !ok || (role != "admin" && role != "petugas" && role != "customer") {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Role pengguna tidak valid"})
			c.Abort()
			return
		}

		// Pastikan user masih ada dan belum dihapus di database
		var user models.User
		if err := config.DB.Select("id, role, name").First(&user, userID).Error; err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Akun tidak ditemukan atau telah dinonaktifkan"})
			c.Abort()
			return
		}

		c.Set("user_id", user.ID)
		c.Set("user_id_str", strconv.FormatUint(uint64(user.ID), 10))
		c.Set("role", user.Role)
		c.Set("user_name", user.Name)

		c.Next()
	}
}

// RequireRole membatasi akses endpoint hanya untuk role yang diizinkan.
func RequireRole(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role := c.GetString("role")
		for _, allowed := range allowedRoles {
			if role == allowed {
				c.Next()
				return
			}
		}

		c.JSON(http.StatusForbidden, gin.H{"error": "Anda tidak memiliki izin untuk mengakses fitur ini"})
		c.Abort()
	}
}

type rateEntry struct {
	timestamps []time.Time
}

// RateLimit membatasi jumlah request per IP dalam jendela waktu tertentu.
func RateLimit(maxRequests int, window time.Duration) gin.HandlerFunc {
	var mu sync.Mutex
	clients := make(map[string]*rateEntry)

	return func(c *gin.Context) {
		ip := c.ClientIP()
		now := time.Now()
		cutoff := now.Add(-window)

		mu.Lock()
		entry, exists := clients[ip]
		if !exists {
			entry = &rateEntry{}
			clients[ip] = entry
		}

		// Bersihkan timestamp yang sudah melewati window
		valid := entry.timestamps[:0]
		for _, ts := range entry.timestamps {
			if ts.After(cutoff) {
				valid = append(valid, ts)
			}
		}

		if len(valid) >= maxRequests {
			entry.timestamps = valid
			mu.Unlock()
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "Terlalu banyak permintaan. Silakan tunggu beberapa saat dan coba lagi.",
			})
			c.Abort()
			return
		}

		entry.timestamps = append(valid, now)
		mu.Unlock()

		c.Next()
	}
}
