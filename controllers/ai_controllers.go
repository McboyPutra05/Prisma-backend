package controllers

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type GeminiPart struct {
	Text       string            `json:"text,omitempty"`
	InlineData *GeminiInlineData `json:"inline_data,omitempty"`
}

type GeminiInlineData struct {
	MimeType string `json:"mime_type"`
	Data     string `json:"data"`
}

type GeminiContent struct {
	Parts []GeminiPart `json:"parts"`
}

type GeminiGenerationConfig struct {
	ResponseMimeType string  `json:"response_mime_type,omitempty"`
	Temperature      float64 `json:"temperature,omitempty"`
}

type GeminiRequest struct {
	Contents         []GeminiContent        `json:"contents"`
	GenerationConfig GeminiGenerationConfig `json:"generationConfig"`
}

type GeminiCandidate struct {
	Content struct {
		Parts []struct {
			Text string `json:"text"`
		} `json:"parts"`
	} `json:"content"`
}

type GeminiResponse struct {
	Candidates []GeminiCandidate `json:"candidates"`
	Error      *struct {
		Message string `json:"message"`
		Code    int    `json:"code"`
	} `json:"error,omitempty"`
}

type ScanSuratJalanResult struct {
	CustomerName string `json:"customer_name"`
	Tanggal      string `json:"tanggal"`
	Code         string `json:"code"`
	TukangJahit  string `json:"tukang_jahit"`
	JenisBarang  string `json:"jenis_barang"`
	Qty          string `json:"qty"`
	JenisCucian  string `json:"jenis_cucian"`
	Catatan      string `json:"catatan"`
}

func ScanSuratJalan(c *gin.Context) {
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "GEMINI_API_KEY belum dikonfigurasi di server backend (.env atau Railway Variables). Dapatkan API Key gratis di https://aistudio.google.com",
		})
		return
	}

	// 1. Ambil file dari form upload
	fileHeader, err := c.FormFile("image")
	if err != nil {
		// Coba fallback ke key "file"
		fileHeader, err = c.FormFile("file")
	}
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File gambar surat jalan wajib diunggah (form key: 'image' atau 'file')"})
		return
	}

	// Batasi ukuran file maks 12MB
	if fileHeader.Size > 12*1024*1024 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Ukuran gambar terlalu besar (maksimal 12MB)"})
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membaca file gambar yang diunggah"})
		return
	}
	defer file.Close()

	fileBytes, err := io.ReadAll(file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membaca byte gambar"})
		return
	}

	mimeType := fileHeader.Header.Get("Content-Type")
	if mimeType == "" || mimeType == "application/octet-stream" {
		mimeType = http.DetectContentType(fileBytes)
	}

	// Pastikan jenis file adalah gambar
	if !strings.HasPrefix(mimeType, "image/") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File yang diunggah harus berupa gambar (JPEG, PNG, WEBP, dll.)"})
		return
	}

	base64Data := base64.StdEncoding.EncodeToString(fileBytes)

	// 2. Susun prompt cerdas untuk Vision AI
	prompt := `Anda adalah asisten AI OCR untuk operasional konveksi dan laundry garmen 'PRISMA LAUNDRY'.
Tugas Anda adalah membaca dan menganalisis foto surat jalan, bon jalan, nota kirim pakaian, atau catatan penerimaan barang masuk dari konveksi/penjahit.

Ekstrak data ke dalam format JSON dengan skema persis berikut:
{
  "customer_name": "Nama konveksi/customer/brand pakaian (string atau kosong jika tidak ada)",
  "tanggal": "Tanggal surat jalan dalam format YYYY-MM-DD (string, sesuaikan tahun saat ini jika hanya tertera tanggal/bulan)",
  "code": "Nomor Surat Jalan atau Kode PO (contoh: 'PO 89', 'SJ-012', 'PO 77')",
  "tukang_jahit": "Nama tukang jahit / asal penjahit (contoh: 'Pak Kumis', 'Amat', 'Jahit Asep')",
  "jenis_barang": "Nama / jenis pakaian (contoh: 'Celana Panjang Dws', 'Celana Pendek', 'Kemeja Katun')",
  "qty": "Kuantitas atau banyaknya barang beserta satuannya jika ada (contoh: '80 Lusin', '150 Pcs', '25 Potong')",
  "jenis_cucian": "Jenis pencucian atau treatment kimia jika tertera (contoh: 'Bio wash', 'Softener', 'Bio scrub', atau '-' jika tidak tertera)",
  "catatan": "Keterangan tambahan jika ada tulisan khusus di surat jalan"
}

PANDUAN PEMBACAAN:
1. Tulisan di surat jalan seringkali berupa tulisan tangan (handwriting) di kertas nota rangkap. Gunakan konteks industri garmen/laundry untuk menginterpretasi tulisan yang sulit dibaca.
2. Jika ada beberapa baris atau nama barang, gabungkan nama barang atau ambil yang utama.
3. Untuk tanggal, pastikan dalam format YYYY-MM-DD standar agar bisa langsung diproses kalender input.
4. Kembalikan HANYA objek JSON valid tanpa komentar tambahan.`

	defaultModel := os.Getenv("GEMINI_MODEL")
	if defaultModel == "" || defaultModel == "gemini-1.5-flash" {
		defaultModel = "gemini-3.8-flash"
	}

	// Model candidate list untuk fallback jika satu model tidak tersedia
	candidateModels := []string{defaultModel}
	for _, fallback := range []string{"gemini-3.8-flash", "gemini-2.5-flash-lite", "gemini-flash-latest"} {
		if fallback != defaultModel {
			candidateModels = append(candidateModels, fallback)
		}
	}

	geminiReqBody := GeminiRequest{
		Contents: []GeminiContent{
			{
				Parts: []GeminiPart{
					{Text: prompt},
					{
						InlineData: &GeminiInlineData{
							MimeType: mimeType,
							Data:     base64Data,
						},
					},
				},
			},
		},
		GenerationConfig: GeminiGenerationConfig{
			ResponseMimeType: "application/json",
			Temperature:      0.1,
		},
	}

	jsonBytes, err := json.Marshal(geminiReqBody)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyusun request payload ke Gemini AI"})
		return
	}

	client := &http.Client{Timeout: 45 * time.Second}
	var lastErrorMsg string
	var geminiResp GeminiResponse
	success := false

	for _, tryModel := range candidateModels {
		geminiURL := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", tryModel, apiKey)
		resp, err := client.Post(geminiURL, "application/json", bytes.NewBuffer(jsonBytes))
		if err != nil {
			lastErrorMsg = fmt.Sprintf("Gagal menghubungi layanan Gemini: %v", err)
			continue
		}

		respBytes, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			lastErrorMsg = "Gagal membaca respon dari Gemini AI"
			continue
		}

		var currentResp GeminiResponse
		if err := json.Unmarshal(respBytes, &currentResp); err != nil {
			lastErrorMsg = "Gagal mengurai respon JSON dari Gemini AI"
			continue
		}

		if currentResp.Error != nil {
			lastErrorMsg = currentResp.Error.Message
			// Jika model not found / deprecated, lanjut coba model berikutnya
			if strings.Contains(strings.ToLower(currentResp.Error.Message), "not found") ||
				strings.Contains(strings.ToLower(currentResp.Error.Message), "no longer available") {
				continue
			}
			// Error lain (seperti invalid API key) langsung berhenti
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Kesalahan dari Gemini AI: %s", currentResp.Error.Message)})
			return
		}

		if len(currentResp.Candidates) > 0 && len(currentResp.Candidates[0].Content.Parts) > 0 {
			geminiResp = currentResp
			success = true
			break
		}
	}

	if !success {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Gagal memproses dengan Gemini AI: %s", lastErrorMsg)})
		return
	}

	extractedRawText := geminiResp.Candidates[0].Content.Parts[0].Text
	cleanJSON := strings.TrimSpace(extractedRawText)
	if strings.HasPrefix(cleanJSON, "```json") {
		cleanJSON = strings.TrimPrefix(cleanJSON, "```json")
		cleanJSON = strings.TrimSuffix(cleanJSON, "```")
		cleanJSON = strings.TrimSpace(cleanJSON)
	} else if strings.HasPrefix(cleanJSON, "```") {
		cleanJSON = strings.TrimPrefix(cleanJSON, "```")
		cleanJSON = strings.TrimSuffix(cleanJSON, "```")
		cleanJSON = strings.TrimSpace(cleanJSON)
	}

	var result ScanSuratJalanResult
	if err := json.Unmarshal([]byte(cleanJSON), &result); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":     "Gagal memetakan hasil AI ke format data surat jalan",
			"raw_text": cleanJSON,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Surat jalan berhasil dipindai oleh AI!",
		"data":    result,
	})
}
