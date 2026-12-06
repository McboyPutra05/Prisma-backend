package utils

import (
	"fmt"
	"prisma-laundry-backend/models"
	"prisma-laundry-backend/services"
	"time"

	"github.com/xuri/excelize/v2"
)

func GenerateTagihanRinciExcel(customerName string, tagihans []models.TagihanRinci) (*excelize.File, error) {
	f := excelize.NewFile()
	sheet := "Sheet1"

	styleJudul, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 18},
		Alignment: &excelize.Alignment{Horizontal: "center"},
	})
	styleTengah, _ := f.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{Horizontal: "center"},
	})
	styleBoldTengah, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true},
		Alignment: &excelize.Alignment{Horizontal: "center"},
	})
	styleAngka, _ := f.NewStyle(&excelize.Style{
		NumFmt: 3, 
	})
	
	formatTanggal := "dd/mm/yyyy"
	styleTanggal, _ := f.NewStyle(&excelize.Style{
		CustomNumFmt: &formatTanggal, 
		Alignment:    &excelize.Alignment{Horizontal: "center"},
	})

	f.MergeCell(sheet, "A1", "G1")
	f.SetCellValue(sheet, "A1", "PRISMA LAUNDRY")
	f.SetCellStyle(sheet, "A1", "A1", styleJudul)

	f.MergeCell(sheet, "A2", "G2")
	f.SetCellValue(sheet, "A2", "jl. pahlawan nomor xx, sukabumi selatan, jakarta barat")
	f.SetCellStyle(sheet, "A2", "A2", styleTengah)

	f.MergeCell(sheet, "A3", "G3")
	f.SetCellValue(sheet, "A3", "No. Telp 0812198719823")
	f.SetCellStyle(sheet, "A3", "A3", styleTengah)

	f.SetCellValue(sheet, "A5", "Kpd.")
	f.SetCellValue(sheet, "B5", customerName)

	baris := 7
	nomorUrut := 1

	for i := 0; i < len(tagihans); i++ {
		t := tagihans[i]

		isFirstOfGroup := false
		if i == 0 {
			isFirstOfGroup = true
		} else {
			prev := tagihans[i-1]
			if t.Tanggal != prev.Tanggal || t.Merk != prev.Merk || t.KodePo != prev.KodePo {
				isFirstOfGroup = true
			}
		}

		if isFirstOfGroup {
			f.SetCellValue(sheet, fmt.Sprintf("A%d", baris), nomorUrut)
			
			parsedDate, err := time.Parse("2006-01-02", t.Tanggal)
			cellTgl := fmt.Sprintf("B%d", baris)
			
			if err == nil {
				f.SetCellValue(sheet, cellTgl, parsedDate)
				f.SetCellStyle(sheet, cellTgl, cellTgl, styleTanggal)
			} else {
				f.SetCellValue(sheet, cellTgl, t.Tanggal)
			}
			
			nomorUrut++
		}

		f.SetCellValue(sheet, fmt.Sprintf("C%d", baris), t.Qty)
		itemText := t.Item
		if t.NoCelana != "" {
			itemText = fmt.Sprintf("%s (No. %s)", t.Item, t.NoCelana)
		}
		f.SetCellValue(sheet, fmt.Sprintf("D%d", baris), itemText) 
		f.SetCellValue(sheet, fmt.Sprintf("E%d", baris), t.JenisCucian)
		
		f.SetCellValue(sheet, fmt.Sprintf("F%d", baris), t.Harga)
		f.SetCellStyle(sheet, fmt.Sprintf("F%d", baris), fmt.Sprintf("F%d", baris), styleAngka)
		
		f.SetCellValue(sheet, fmt.Sprintf("G%d", baris), t.Total)
		f.SetCellStyle(sheet, fmt.Sprintf("G%d", baris), fmt.Sprintf("G%d", baris), styleAngka)

		baris++
		isLastOfGroup := false
		if i == len(tagihans)-1 {
			isLastOfGroup = true
		} else {
			next := tagihans[i+1]
			if t.Tanggal != next.Tanggal || t.Merk != next.Merk || t.KodePo != next.KodePo {
				isLastOfGroup = true
			}
		}

		if isLastOfGroup {
			if t.KodePo != "" {
				cellPO := fmt.Sprintf("B%d", baris)
				f.SetCellValue(sheet, cellPO, t.KodePo)
				f.SetCellStyle(sheet, cellPO, cellPO, styleBoldTengah)
			}
			
			if t.Merk != "" {
				cellMerk := fmt.Sprintf("D%d", baris)
				f.SetCellValue(sheet, cellMerk, t.Merk)
				f.SetCellStyle(sheet, cellMerk, cellMerk, styleBoldTengah)
			}

			if t.KodePo != "" || t.Merk != "" {
				baris++ 
			}
		}
	}

	f.SetColWidth(sheet, "A", "A", 5) 
	f.SetColWidth(sheet, "B", "B", 15)
	f.SetColWidth(sheet, "C", "C", 8) 
	f.SetColWidth(sheet, "D", "E", 25)
	f.SetColWidth(sheet, "F", "G", 15) 

	return f, nil
}


// GenerateTagihanGeneralExcel membuat file Excel rekap tagihan bulanan semua customer
func GenerateTagihanGeneralExcel(rekap []services.TagihanBulananRes, bulanFilter string) (*excelize.File, error) {
	f := excelize.NewFile()
	sheet := "Rekap Tagihan"
	f.SetSheetName("Sheet1", sheet)

	styleJudul, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 16},
		Alignment: &excelize.Alignment{Horizontal: "center"},
	})
	styleHeader, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#2F56A6"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	styleAngka, _ := f.NewStyle(&excelize.Style{
		NumFmt: 3,
	})
	styleTotal, _ := f.NewStyle(&excelize.Style{
		Font:   &excelize.Font{Bold: true},
		NumFmt: 3,
		Fill:   excelize.Fill{Type: "pattern", Color: []string{"#E8F0FE"}, Pattern: 1},
	})

	f.MergeCell(sheet, "A1", "O1")
	judul := "REKAP TAGIHAN GENERAL PRISMA LAUNDRY"
	if bulanFilter != "" {
		judul = fmt.Sprintf("REKAP TAGIHAN GENERAL PRISMA LAUNDRY (%s)", bulanFilter)
	}
	f.SetCellValue(sheet, "A1", judul)
	f.SetCellStyle(sheet, "A1", "A1", styleJudul)

	headers := []string{"No", "Customer", "Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des", "Total"}
	cols := []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M", "N", "O"}

	for idx, h := range headers {
		cell := fmt.Sprintf("%s3", cols[idx])
		f.SetCellValue(sheet, cell, h)
		f.SetCellStyle(sheet, cell, cell, styleHeader)
	}

	var grandTotal [13]int
	for i, r := range rekap {
		row := i + 4
		rowTotal := r.Jan + r.Feb + r.Mar + r.Apr + r.May + r.Jun + r.Jul + r.Aug + r.Sep + r.Oct + r.Nov + r.Dec
		vals := []int{r.Jan, r.Feb, r.Mar, r.Apr, r.May, r.Jun, r.Jul, r.Aug, r.Sep, r.Oct, r.Nov, r.Dec, rowTotal}

		f.SetCellValue(sheet, fmt.Sprintf("A%d", row), i+1)
		f.SetCellValue(sheet, fmt.Sprintf("B%d", row), r.CustomerName)
		for mIdx, val := range vals {
			cell := fmt.Sprintf("%s%d", cols[mIdx+2], row)
			f.SetCellValue(sheet, cell, val)
			f.SetCellStyle(sheet, cell, cell, styleAngka)
			grandTotal[mIdx] += val
		}
	}

	totalRow := len(rekap) + 4
	f.SetCellValue(sheet, fmt.Sprintf("A%d", totalRow), "")
	f.SetCellValue(sheet, fmt.Sprintf("B%d", totalRow), "GRAND TOTAL")
	f.SetCellStyle(sheet, fmt.Sprintf("B%d", totalRow), fmt.Sprintf("B%d", totalRow), styleTotal)
	for mIdx, gt := range grandTotal {
		cell := fmt.Sprintf("%s%d", cols[mIdx+2], totalRow)
		f.SetCellValue(sheet, cell, gt)
		f.SetCellStyle(sheet, cell, cell, styleTotal)
	}

	f.SetColWidth(sheet, "A", "A", 5)
	f.SetColWidth(sheet, "B", "B", 24)
	f.SetColWidth(sheet, "C", "O", 14)

	return f, nil
}
