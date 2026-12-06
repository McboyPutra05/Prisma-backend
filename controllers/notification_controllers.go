package controllers

import (
	"net/http"
	"prisma-laundry-backend/config"
	"prisma-laundry-backend/models"

	"github.com/gin-gonic/gin"
)

func GetNotifications(c *gin.Context) {
	customerID := c.Param("id")
	role := c.GetString("role")
	authUserID := c.GetString("user_id_str")

	// Proteksi IDOR: Batasi scope notifikasi berdasarkan role
	switch role {
	case "customer":
		customerID = authUserID
	case "petugas":
		if customerID != "PETUGAS" && customerID != authUserID {
			customerID = "PETUGAS"
		}
	case "admin":
		if customerID == "" {
			customerID = "ADMIN"
		}
	}

	var notifications []models.Notification
	if err := config.DB.Where("customer_id = ?", customerID).Order("created_at desc").Find(&notifications).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil notifikasi"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": notifications})
}

func MarkNotificationRead(c *gin.Context) {
	id := c.Param("id")
	role := c.GetString("role")
	authUserID := c.GetString("user_id_str")

	var notification models.Notification
	if err := config.DB.First(&notification, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Notifikasi tidak ditemukan"})
		return
	}

	// Proteksi IDOR: Pastikan notifikasi memang milik caller
	if role == "customer" && notification.CustomerID != authUserID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Anda tidak memiliki izin mengubah notifikasi ini"})
		return
	}
	if role == "petugas" && notification.CustomerID != "PETUGAS" && notification.CustomerID != authUserID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Anda tidak memiliki izin mengubah notifikasi ini"})
		return
	}

	if err := config.DB.Model(&notification).Update("is_read", true).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal update notifikasi"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Notifikasi telah dibaca"})
}
