package services

import (
	"prisma-laundry-backend/config"
	"prisma-laundry-backend/models"
	"strconv"
)

type TagihanBulananRes struct {
	CustomerName string `json:"customer_name"`
	Jan          int    `json:"jan"`
	Feb          int    `json:"feb"`
	Mar          int    `json:"mar"`
	Apr          int    `json:"apr"`
	May          int    `json:"may"`
	Jun          int    `json:"jun"`
	Jul          int    `json:"jul"`
	Aug          int    `json:"aug"`
	Sep          int    `json:"sep"`
	Oct          int    `json:"oct"`
	Nov          int    `json:"nov"`
	Dec          int    `json:"dec"`
}

func CreateTagihan(tagihan *models.Tagihan) error {
	total := 0

	for _, item := range tagihan.Details {
		total += item.Harga
	}

	tagihan.Total = total
	tagihan.Status = "pending"

	return config.DB.Create(tagihan).Error
}

func GetTagihanByUser(userID uint) ([]models.Tagihan, error) {
	var tagihan []models.Tagihan

	err := config.DB.
		Preload("Details").
		Where("user_id = ?", userID).
		Find(&tagihan).Error

	return tagihan, err
}

func UpdateStatusTagihan(id uint, status string) error {
	return config.DB.Model(&models.Tagihan{}).
		Where("id = ?", id).
		Update("status", status).Error
}

func GetRekapTagihanSemuaCustomer() ([]TagihanBulananRes, error) {
	var rincis []models.TagihanRinci
	
	err := config.DB.Find(&rincis).Error
	if err != nil {
		return nil, err
	}

	var users []models.User
	err = config.DB.Where("role = 'customer'").Find(&users).Error
	if err != nil {
		return nil, err
	}

	userMap := make(map[string]string)
	for _, u := range users {
		userMap[strconv.Itoa(int(u.ID))] = u.Name
	}

	rekapMap := make(map[string]*TagihanBulananRes)

	for _, r := range rincis {
		custName := userMap[r.CustomerID]
		if custName == "" {
			custName = "Customer ID " + r.CustomerID
		}

		if _, exists := rekapMap[r.CustomerID]; !exists {
			rekapMap[r.CustomerID] = &TagihanBulananRes{
				CustomerName: custName,
			}
		}

		rekap := rekapMap[r.CustomerID]
		totalVal := int(r.Total)
		
		switch r.Bulan {
		case "Januari":   rekap.Jan += totalVal
		case "Februari":  rekap.Feb += totalVal
		case "Maret":     rekap.Mar += totalVal
		case "April":     rekap.Apr += totalVal
		case "Mei":       rekap.May += totalVal
		case "Juni":      rekap.Jun += totalVal
		case "Juli":      rekap.Jul += totalVal
		case "Agustus":   rekap.Aug += totalVal
		case "September": rekap.Sep += totalVal
		case "Oktober":   rekap.Oct += totalVal
		case "November":  rekap.Nov += totalVal
		case "Desember":  rekap.Dec += totalVal
		}
	}

	for _, u := range users {
		idStr := strconv.Itoa(int(u.ID))
		if _, exists := rekapMap[idStr]; !exists {
			rekapMap[idStr] = &TagihanBulananRes{
				CustomerName: u.Name,
			}
		}
	}

	var result []TagihanBulananRes
	for _, r := range rekapMap {
		result = append(result, *r)
	}

	return result, nil
}