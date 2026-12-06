package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"prisma-laundry-backend/config"
	"prisma-laundry-backend/models"
	"strings"

	"github.com/gin-gonic/gin"
)

func CreateStatusBarang(c *gin.Context) {
	var input models.StatusBarang

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Normalisasi status ke enum MySQL yang valid
	if input.Status == "" || input.Status == "Belum diproses" {
		input.Status = "Belum diproses"
	} else if input.Status == "Sedang diproses" || input.Status == "Diproses" {
		input.Status = "Diproses"
	} else if input.Status != "Selesai" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Status tidak valid"})
		return
	}

	// Jika customer_id tidak dikirim atau 0, cari berdasarkan nama customer
	if input.CustomerID == 0 && strings.TrimSpace(input.CustomerName) != "" {
		var matchedUser models.User
		if err := config.DB.Where("LOWER(name) = LOWER(?) AND role = 'customer'", strings.TrimSpace(input.CustomerName)).First(&matchedUser).Error; err == nil {
			input.CustomerID = matchedUser.ID
			input.CustomerName = matchedUser.Name
		}
	}

	if err := config.DB.Create(&input).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menambahkan data status barang"})
		return
	}

	notifPetugas := models.Notification{
		CustomerID: "PETUGAS",
		Title:      "PO Baru Masuk! 📦",
		Message:    "Ada po baru dari " + input.CustomerName + " dengan kode " + input.Code + " yang menunggu diproses.",
		IsRead:     false,
	}
	config.DB.Create(&notifPetugas)

	notifAdmin := models.Notification{
		CustomerID: "ADMIN",
		Title:      "PO Baru Dicatat 📦",
		Message:    "PO baru dari " + input.CustomerName + " (" + input.Code + ") telah masuk ke antrian.",
		IsRead:     false,
	}
	config.DB.Create(&notifAdmin)

	if input.CustomerID > 0 {
		notifCustomer := models.Notification{
			CustomerID: fmt.Sprintf("%v", input.CustomerID),
			Title:      "Barang Diterima, Input Cucian! 📦",
			Message:    "Cucian Anda dengan PO " + input.Code + " (" + input.JenisBarang + ") telah diterima, segera input cucian nya dan menunggu proses.",
			IsRead:     false,
		}
		config.DB.Create(&notifCustomer)
	}

	c.JSON(http.StatusOK, gin.H{"message": "Data status barang berhasil ditambahkan!", "data": input})
}

func GetStatusBarang(c *gin.Context) {
	var statusBarangs []models.StatusBarang

	status := c.Query("status")
	customerId := c.Query("customer_id")
	role := c.GetString("role")

	query := config.DB
	if status != "" {
		if status == "Sedang diproses" {
			status = "Diproses"
		}
		query = query.Where("status = ?", status)
	}

	// Proteksi IDOR: Jika yang meminta adalah customer, paksa filter hanya miliknya sendiri
	if role == "customer" {
		authUserID := c.GetUint("user_id")
		authUserName := c.GetString("user_name")
		query = query.Where("customer_id = ? OR LOWER(customer_name) = LOWER(?)", authUserID, authUserName)
	} else if customerId != "" {
		var user models.User
		if err := config.DB.First(&user, customerId).Error; err == nil {
			query = query.Where("customer_id = ? OR customer_name = ?", user.ID, user.Name)
		} else {
			query = query.Where("customer_id = ?", customerId)
		}
	}

	if err := query.Order("created_at desc").Find(&statusBarangs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data status barang"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": statusBarangs})
}

type UpdateStatusInput struct {
	Status string `json:"status" binding:"required"`
}

func UpdateStatusBarang(c *gin.Context) {
	id := c.Param("id")
	var input UpdateStatusInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Status tidak boleh kosong"})
		return
	}

	// Normalisasi dan validasi nilai ENUM MySQL
	normalizedStatus := input.Status
	if normalizedStatus == "Sedang diproses" {
		normalizedStatus = "Diproses"
	}
	if normalizedStatus != "Belum diproses" && normalizedStatus != "Diproses" && normalizedStatus != "Selesai" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Status harus berupa 'Belum diproses', 'Diproses', atau 'Selesai'"})
		return
	}

	var barang models.StatusBarang
	if err := config.DB.First(&barang, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Data status barang tidak ditemukan"})
		return
	}

	if err := config.DB.Model(&barang).Update("status", normalizedStatus).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal update status barang"})
		return
	}

	if normalizedStatus == "Selesai" {
		if barang.CustomerID > 0 {
			config.DB.Create(&models.Notification{
				CustomerID: fmt.Sprintf("%v", barang.CustomerID),
				Title:      "Cucian Selesai! 🎉",
				Message:    "Hore! Cucian kamu dengan PO " + barang.Code + " sudah selesai diproses dan siap diambil/dikirim.",
				IsRead:     false,
			})
		}
		config.DB.Create(&models.Notification{
			CustomerID: "ADMIN",
			Title:      "Cucian Selesai Diproses 🎉",
			Message:    "PO " + barang.Code + " milik " + barang.CustomerName + " telah selesai diproses.",
			IsRead:     false,
		})
	} else if normalizedStatus == "Diproses" {
		if barang.CustomerID > 0 {
			config.DB.Create(&models.Notification{
				CustomerID: fmt.Sprintf("%v", barang.CustomerID),
				Title:      "Cucian Sedang Diproses! ⏳",
				Message:    "Cucian kamu dengan PO " + barang.Code + " sedang dikerjakan oleh petugas kami.",
				IsRead:     false,
			})
		}
	}

	c.JSON(http.StatusOK, gin.H{"message": "Status barang berhasil diupdate menjadi: " + normalizedStatus})
}

type UpdateKeteranganInput struct {
	Keterangan interface{} `json:"keterangan" binding:"required"`
}

func UpdateKeteranganBarang(c *gin.Context) {
	id := c.Param("id")
	var input UpdateKeteranganInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid"})
		return
	}

	keteranganBytes, err := json.Marshal(input.Keterangan)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format keterangan tidak valid"})
		return
	}
	keteranganString := string(keteranganBytes)

	var barang models.StatusBarang
	if err := config.DB.First(&barang, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Data status barang tidak ditemukan"})
		return
	}

	// Proteksi IDOR: Customer hanya boleh mengedit keterangan barang miliknya sendiri
	role := c.GetString("role")
	if role == "customer" {
		authUserID := c.GetUint("user_id")
		authUserName := c.GetString("user_name")
		if barang.CustomerID != authUserID && !strings.EqualFold(barang.CustomerName, authUserName) {
			c.JSON(http.StatusForbidden, gin.H{"error": "Anda tidak memiliki izin mengubah barang milik customer lain"})
			return
		}
	}

	if barang.Status == "Diproses" || barang.Status == "Sedang diproses" || barang.Status == "Selesai" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Tidak dapat mengubah rincian karena cucian sudah diproses atau selesai"})
		return
	}

	if err := config.DB.Model(&barang).Update("keterangan", keteranganString).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan keterangan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Keterangan berhasil disimpan!"})
}

func DeleteStatusBarang(c *gin.Context) {
	id := c.Param("id")
	if err := config.DB.Delete(&models.StatusBarang{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus data"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Data barang berhasil dihapus!"})
}
