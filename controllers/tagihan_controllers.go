package controllers

import (
	"fmt"
	"net/http"
	"prisma-laundry-backend/config"
	"prisma-laundry-backend/models"
	"prisma-laundry-backend/services"
	"prisma-laundry-backend/utils"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

var nonDigitRegex = regexp.MustCompile(`[^0-9]`)

func parseNumericTotal(raw string) float64 {
	cleaned := nonDigitRegex.ReplaceAllString(raw, "")
	if cleaned == "" {
		return 0
	}
	val, err := strconv.ParseFloat(cleaned, 64)
	if err != nil {
		return 0
	}
	return val
}

func formatPercentChange(current, previous float64) string {
	if previous == 0 {
		if current > 0 {
			return "+100 %"
		}
		return "+0 %"
	}
	diff := ((current - previous) / previous) * 100
	if diff >= 0 {
		return fmt.Sprintf("+%.0f %%", diff)
	}
	return fmt.Sprintf("%.0f %%", diff)
}

func GetDashboardSummary(c *gin.Context) {
	var totalCustomer int64
	config.DB.Model(&models.User{}).Where("role = 'customer'").Count(&totalCustomer)

	var jumlahPO int64
	config.DB.Model(&models.StatusBarang{}).Count(&jumlahPO)

	var totalTagihan float64
	config.DB.Table("tagihan_rincis").Select("COALESCE(SUM(total), 0)").Scan(&totalTagihan)

	var pengeluarans []models.Pengeluaran
	config.DB.Find(&pengeluarans)

	daftarBulan := []string{"", "Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}
	now := time.Now()
	currBulan := daftarBulan[int(now.Month())]
	prevTime := now.AddDate(0, -1, 0)
	prevBulan := daftarBulan[int(prevTime.Month())]

	var totalPengeluaran float64
	var currPengeluaran float64
	var prevPengeluaran float64
	for _, p := range pengeluarans {
		val := parseNumericTotal(p.Total)
		totalPengeluaran += val
		if strings.EqualFold(p.Bulan, currBulan) {
			currPengeluaran += val
		} else if strings.EqualFold(p.Bulan, prevBulan) {
			prevPengeluaran += val
		}
	}

	var currTagihan, prevTagihan float64
	config.DB.Table("tagihan_rincis").Where("bulan = ?", currBulan).Select("COALESCE(SUM(total), 0)").Scan(&currTagihan)
	config.DB.Table("tagihan_rincis").Where("bulan = ?", prevBulan).Select("COALESCE(SUM(total), 0)").Scan(&prevTagihan)

	currMonthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	prevMonthStart := currMonthStart.AddDate(0, -1, 0)

	var currCust, prevCust int64
	config.DB.Model(&models.User{}).Where("role = 'customer' AND created_at >= ?", currMonthStart).Count(&currCust)
	config.DB.Model(&models.User{}).Where("role = 'customer' AND created_at >= ? AND created_at < ?", prevMonthStart, currMonthStart).Count(&prevCust)

	var currPO, prevPO int64
	config.DB.Model(&models.StatusBarang{}).Where("created_at >= ?", currMonthStart).Count(&currPO)
	config.DB.Model(&models.StatusBarang{}).Where("created_at >= ? AND created_at < ?", prevMonthStart, currMonthStart).Count(&prevPO)

	c.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"total_customer":      totalCustomer,
			"jumlah_po":           jumlahPO,
			"total_tagihan":       totalTagihan,
			"pengeluaran":         totalPengeluaran,
			"percent_customer":    formatPercentChange(float64(currCust), float64(prevCust)),
			"percent_po":          formatPercentChange(float64(currPO), float64(prevPO)),
			"percent_tagihan":     formatPercentChange(currTagihan, prevTagihan),
			"percent_pengeluaran": formatPercentChange(currPengeluaran, prevPengeluaran),
		},
	})
}

func CreateTagihan(c *gin.Context) {
	var input models.Tagihan

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := services.CreateTagihan(&input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, input)
}

func GetTagihanUser(c *gin.Context) {
	idParam := c.Param("id")
	if c.GetString("role") == "customer" && idParam != c.GetString("user_id_str") {
		c.JSON(http.StatusForbidden, gin.H{"error": "Anda tidak memiliki izin melihat tagihan customer lain"})
		return
	}

	id, _ := strconv.Atoi(idParam)
	data, err := services.GetTagihanByUser(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, data)
}

func UpdateStatus(c *gin.Context) {
	idParam := c.Param("id")
	id, _ := strconv.Atoi(idParam)

	var body struct {
		Status string `json:"status"`
	}

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format input salah"})
		return
	}

	err := services.UpdateStatusTagihan(uint(id), body.Status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Status updated"})
}

func GetAllTagihanRekap(c *gin.Context) {
	data, err := services.GetRekapTagihanSemuaCustomer()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil rekap tagihan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": data})
}

func GetTagihanRinci(c *gin.Context) {
	customerId := c.Param("id")
	bulan := c.Query("bulan")
	tahun := c.Query("tahun")

	// Proteksi IDOR: Customer hanya boleh mengakses datanya sendiri
	if c.GetString("role") == "customer" && customerId != c.GetString("user_id_str") {
		c.JSON(http.StatusForbidden, gin.H{"error": "Anda tidak memiliki izin melihat tagihan customer lain"})
		return
	}

	var customer struct {
		Name string
	}
	config.DB.Table("users").Select("name").Where("id = ? AND role = 'customer'", customerId).Scan(&customer)

	var totalBulanIni float64
	var totalKeseluruhan float64
	var totalPembayaran float64

	queryTotal := config.DB.Table("tagihan_rincis").Where("customer_id = ?", customerId)
	if bulan != "" && bulan != "Semua Bulan" {
		queryTotal = queryTotal.Where("bulan = ?", bulan)
	}
	if tahun != "" && tahun != "Semua Tahun" {
		queryTotal = queryTotal.Where("tanggal LIKE ?", "%"+tahun+"%")
	}
	queryTotal.Select("COALESCE(SUM(total), 0)").Scan(&totalBulanIni)

	queryAll := config.DB.Table("tagihan_rincis").Where("customer_id = ?", customerId)
	queryPay := config.DB.Table("pembayarans").Where("customer_id = ?", customerId)
	if tahun != "" && tahun != "Semua Tahun" {
		queryAll = queryAll.Where("tanggal LIKE ?", "%"+tahun+"%")
		queryPay = queryPay.Where("tanggal LIKE ?", "%"+tahun+"%")
	}
	queryAll.Select("COALESCE(SUM(total), 0)").Scan(&totalKeseluruhan)
	queryPay.Select("COALESCE(SUM(nominal), 0)").Scan(&totalPembayaran)

	totalBelumDibayar := totalKeseluruhan - totalPembayaran
	if totalBelumDibayar < 0 {
		totalBelumDibayar = 0
	}

	var details []models.TagihanRinci
	query := config.DB.Where("customer_id = ?", customerId)
	if bulan != "" && bulan != "Semua Bulan" {
		query = query.Where("bulan = ?", bulan)
	}
	if tahun != "" && tahun != "Semua Tahun" {
		query = query.Where("tanggal LIKE ?", "%"+tahun+"%")
	}
	query.Order("tanggal asc").Find(&details)

	var jumlahPO int64 = 0
	formattedDetails := make([]map[string]interface{}, 0, len(details))

	for i, d := range details {
		isFirstOfGroup := false
		if i == 0 {
			isFirstOfGroup = true
		} else {
			prev := details[i-1]
			if d.Tanggal != prev.Tanggal || d.Merk != prev.Merk || d.KodePo != prev.KodePo {
				isFirstOfGroup = true
			}
		}

		if isFirstOfGroup {
			jumlahPO++
		}

		formattedDetails = append(formattedDetails, map[string]interface{}{
			"tgl":       d.Tanggal,
			"qty":       d.Qty,
			"item":      d.Item,
			"trt":       d.JenisCucian,
			"harga":     d.Harga,
			"total":     d.Total,
			"merk":      d.Merk,
			"kode_po":   d.KodePo,
			"no_celana": d.NoCelana,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"customer_name": customer.Name,
			"summary": gin.H{
				"total_bulan_ini":     totalBulanIni,
				"total_keseluruhan":   totalKeseluruhan,
				"total_belum_dibayar": totalBelumDibayar,
				"total_sudah_dibayar": totalPembayaran,
				"jumlah_po":           jumlahPO,
			},
			"details": formattedDetails,
		},
	})
}

func CreateTagihanRinci(c *gin.Context) {
	var input struct {
		CustomerID string `json:"customer_id" binding:"required"`
		Tanggal    string `json:"tanggal" binding:"required"`
		Merk       string `json:"merk"`
		KodePO     string `json:"kode_po"`
		NoCelana   string `json:"no_celana"`
		Rincian    []struct {
			Qty         string `json:"qty"`
			Item        string `json:"item"`
			JenisCucian string `json:"jenisCucian"`
			Harga       string `json:"harga"`
		} `json:"rincian" binding:"required,min=1"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Data tagihan tidak lengkap: " + err.Error()})
		return
	}

	bulan := "Januari"
	if len(input.Tanggal) >= 7 {
		monthStr := input.Tanggal[5:7]
		monthInt, _ := strconv.Atoi(monthStr)
		daftarBulan := []string{"", "Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}
		if monthInt >= 1 && monthInt <= 12 {
			bulan = daftarBulan[monthInt]
		}
	}

	for _, r := range input.Rincian {
		hargaFloat, _ := strconv.ParseFloat(r.Harga, 64)
		qtyFloat, _ := strconv.ParseFloat(r.Qty, 64)
		if hargaFloat < 0 || qtyFloat < 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Qty dan harga tidak boleh bernilai negatif"})
			return
		}
		total := hargaFloat * qtyFloat

		tagihan := models.TagihanRinci{
			CustomerID:  input.CustomerID,
			Bulan:       bulan,
			Tanggal:     input.Tanggal,
			Merk:        input.Merk,
			KodePo:      input.KodePO,
			Qty:         r.Qty,
			Item:        r.Item,
			JenisCucian: r.JenisCucian,
			Harga:       hargaFloat,
			Total:       total,
			Status:      "Belum Lunas",
			NoCelana:    input.NoCelana,
		}
		if err := config.DB.Create(&tagihan).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan rincian tagihan"})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"message": "Data Tagihan Rinci berhasil disimpan ke Database!"})
}

func ExportTagihanRinci(c *gin.Context) {
	customerId := c.Param("id")
	bulan := c.Query("bulan")

	// Proteksi IDOR
	if c.GetString("role") == "customer" && customerId != c.GetString("user_id_str") {
		c.JSON(http.StatusForbidden, gin.H{"error": "Anda tidak memiliki izin mengunduh tagihan customer lain"})
		return
	}

	var customer struct {
		Name string
	}
	config.DB.Table("users").Select("name").Where("id = ? AND role = 'customer'", customerId).Scan(&customer)

	if customer.Name == "" {
		c.JSON(http.StatusNotFound, gin.H{"error": "Data Customer tidak ditemukan atau role bukan customer"})
		return
	}

	var tagihans []models.TagihanRinci
	query := config.DB.Where("customer_id = ?", customerId)
	if bulan != "" {
		query = query.Where("bulan = ?", bulan)
	}
	query.Order("tanggal asc").Find(&tagihans)

	fileExcel, err := utils.GenerateTagihanRinciExcel(customer.Name, tagihans)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal merakit Excel Nota Tagihan"})
		return
	}

	filename := fmt.Sprintf("Nota_Tagihan_%s_%s.xlsx", strings.ReplaceAll(customer.Name, " ", "_"), bulan)
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))

	if err := fileExcel.Write(c.Writer); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengirim file Excel"})
		return
	}
}

func ExportTagihanGeneral(c *gin.Context) {
	bulan := c.Query("bulan")

	rekap, err := services.GetRekapTagihanSemuaCustomer()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil rekap tagihan dari database"})
		return
	}

	fileExcel, err := utils.GenerateTagihanGeneralExcel(rekap, bulan)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal merakit file Excel Rekap Tagihan"})
		return
	}

	suffix := "Semua_Bulan"
	if bulan != "" {
		suffix = bulan
	}
	filename := fmt.Sprintf("Rekap_Tagihan_General_%s.xlsx", suffix)
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))

	if err := fileExcel.Write(c.Writer); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengirim file Excel"})
		return
	}
}
