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

func CreatePengeluaran(c *gin.Context) {
	var input models.Pengeluaran

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if strings.TrimSpace(input.Tanggal) == "" || strings.TrimSpace(input.Barang) == "" || strings.TrimSpace(input.Total) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Tanggal, barang, dan total wajib diisi"})
		return
	}

	if err := config.DB.Create(&input).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan pengeluaran"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Data bon berhasil disimpan!", "data": input})
}

func GetPengeluaran(c *gin.Context) {
	var pengeluaran []models.Pengeluaran

	bulan := c.Query("bulan")

	query := config.DB
	if bulan != "" {
		query = query.Where("bulan = ?", bulan)
	}

	if err := query.Order("created_at desc").Find(&pengeluaran).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": pengeluaran})
}

func ExportPengeluaran(c *gin.Context) {
	bulan := c.Query("bulan")
	format := strings.ToLower(c.Query("format"))

	if bulan == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Parameter bulan wajib diisi"})
		return
	}

	var pengeluarans []models.Pengeluaran
	if err := config.DB.Where("bulan = ?", bulan).Order("tanggal asc").Find(&pengeluarans).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data pengeluaran dari database"})
		return
	}

	if format == "csv" {
		var buf bytes.Buffer
		w := csv.NewWriter(&buf)
		_ = w.Write([]string{"Tanggal", "Barang", "Total"})
		for _, p := range pengeluarans {
			_ = w.Write([]string{
				sanitizeCSVCell(p.Tanggal),
				sanitizeCSVCell(p.Barang),
				sanitizeCSVCell(p.Total),
			})
		}
		w.Flush()
		filename := fmt.Sprintf("Data_Pengeluaran_%s.csv", bulan)
		c.Header("Content-Type", "text/csv; charset=utf-8")
		c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
		c.Data(http.StatusOK, "text/csv; charset=utf-8", buf.Bytes())
		return
	}

	fileExcel, err := utils.GeneratePengeluaranExcel(pengeluarans)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal merakit data Excel"})
		return
	}

	filename := fmt.Sprintf("Data_Pengeluaran_%s.xlsx", bulan)
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))

	if err := fileExcel.Write(c.Writer); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengirim file Excel"})
		return
	}
}
