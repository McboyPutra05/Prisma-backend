package config

import (
	"fmt"
	"log"
	"os"

	"prisma-laundry-backend/models"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
	user := os.Getenv("DB_USER")
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	name := os.Getenv("DB_NAME")

	log.Printf("[DB Config] Connecting to Host='%s', Port='%s', User='%s', DBName='%s'", host, port, user, name)

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		user,
		os.Getenv("DB_PASS"),
		host,
		port,
		name,
	)

	database, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("❌ Gagal terhubung ke database MySQL: ", err)
	}

	err = database.AutoMigrate(
		&models.User{},
		&models.Obat{},
		&models.Pengeluaran{},
		&models.StatusBarang{},
		&models.Tagihan{},
		&models.TagihanRinci{},
		&models.Customer{},
		&models.Pembayaran{},
		&models.Notification{},
	)

	if err != nil {
		log.Fatal("❌ Gagal melakukan AutoMigrate: ", err)
	}

	DB = database
	fmt.Println("✅ Berhasil terhubung ke database MySQL dan AutoMigrate sukses!")
}