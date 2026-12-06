package controllers

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"net/http"
	"prisma-laundry-backend/config"
	"prisma-laundry-backend/models"
	"prisma-laundry-backend/utils"
	"strings"

	"github.com/gin-gonic/gin"
)

type InputObatRequest struct {
	Bulan   string `json:"bulan"`
	Tanggal string `json:"tanggal"`
	Items   []struct {
		Name string `json:"name"`
		Qty  string `json:"qty"`
	} `json:"items"`
}

func sanitizeCSVCell(val string) string {
	if val != "" && (val[0] == '=' || val[0] == '+' || val[0] == '-' || val[0] == '@') {
		return "'" + val
	}
	return val
}

func CreateObat(c *gin.Context) {
	var input InputObatRequest

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format data obat salah!"})
		return
	}

	var savedObats []models.Obat
	for _, item := range input.Items {
		obatBaru := models.Obat{
			Bulan:   input.Bulan,
			Tanggal: input.Tanggal,
			Name:    item.Name,
			Qty:     item.Qty,
		}

		if err := config.DB.Create(&obatBaru).Error; err == nil {
			savedObats = append(savedObats, obatBaru)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Data kebutuhan obat berhasil disimpan!",
		"data":    savedObats,
	})
}

// 2. Ambil Semua Data Obat (Bisa di-filter berdasarkan Bulan)
func GetObat(c *gin.Context) {
	var obats []models.Obat
	bulan := c.Query("bulan")

	query := config.DB
	if bulan != "" {
		query = query.Where("bulan = ?", bulan)
	}

	if err := query.Order("created_at desc").Find(&obats).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data obat"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": obats})
}

// 3. Hapus Data Obat (Berdasarkan ID)
func DeleteObat(c *gin.Context) {
	id := c.Param("id")

	if err := config.DB.Delete(&models.Obat{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus data obat"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Data obat berhasil dihapus"})
}

func ExportObatBulanan(c *gin.Context) {
	bulan := c.Query("bulan")
	format := strings.ToLower(c.Query("format"))

	if bulan == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Parameter bulan wajib diisi"})
		return
	}

	var obats []models.Obat
	if err := config.DB.Where("bulan = ?", bulan).Order("tanggal asc").Find(&obats).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data obat dari database"})
		return
	}

	if format == "csv" {
		var buf bytes.Buffer
		w := csv.NewWriter(&buf)
		_ = w.Write([]string{"Tanggal", "Jenis Obat", "Banyaknya"})
		for _, o := range obats {
			_ = w.Write([]string{
				sanitizeCSVCell(o.Tanggal),
				sanitizeCSVCell(o.Name),
				sanitizeCSVCell(o.Qty),
			})
		}
		w.Flush()
		filename := fmt.Sprintf("Data_Obat_%s.csv", bulan)
		c.Header("Content-Type", "text/csv; charset=utf-8")
		c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
		c.Data(http.StatusOK, "text/csv; charset=utf-8", buf.Bytes())
		return
	}

	fileExcel, err := utils.GenerateObatExcel(obats)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal merakit data Excel"})
		return
	}

	filename := fmt.Sprintf("Data_Obat_%s.xlsx", bulan)
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))

	if err := fileExcel.Write(c.Writer); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengirim file Excel"})
		return
	}
}
