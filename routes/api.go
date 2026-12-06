package routes

import (
	"prisma-laundry-backend/controllers"
	"prisma-laundry-backend/middlewares"
	"time"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	api := r.Group("/api/v1")

	// Endpoint Publik (dengan Rate Limiting untuk mencegah brute-force)
	api.POST("/login", middlewares.RateLimit(15, time.Minute), controllers.Login)

	// Semua endpoint di bawah ini wajib menyertakan JWT Token yang valid
	protected := api.Group("")
	protected.Use(middlewares.RequireAuth())
	{
		// Manajemen User (Admin Only)
		protected.POST("/create-user", middlewares.RequireRole("admin"), controllers.CreateUser)
		protected.POST("/customers", middlewares.RequireRole("admin"), controllers.CreateCustomer)
		protected.GET("/petugas", middlewares.RequireRole("admin"), controllers.GetPetugas)
		protected.GET("/admin", middlewares.RequireRole("admin"), controllers.GetAdmin)
		protected.GET("/customers", middlewares.RequireRole("admin", "petugas"), controllers.GetCustomers)

		// Dashboard Summary (Admin Only)
		protected.GET("/dashboard/summary", middlewares.RequireRole("admin"), controllers.GetDashboardSummary)

		// Pengeluaran & Obat (Admin & Petugas)
		protected.POST("/pengeluaran", middlewares.RequireRole("admin", "petugas"), controllers.CreatePengeluaran)
		protected.GET("/pengeluaran", middlewares.RequireRole("admin", "petugas"), controllers.GetPengeluaran)
		protected.GET("/pengeluaran/export", middlewares.RequireRole("admin", "petugas"), controllers.ExportPengeluaran)

		protected.POST("/obat", middlewares.RequireRole("admin", "petugas"), controllers.CreateObat)
		protected.GET("/obat", middlewares.RequireRole("admin", "petugas"), controllers.GetObat)
		protected.DELETE("/obat/:id", middlewares.RequireRole("admin", "petugas"), controllers.DeleteObat)
		protected.GET("/obat/export", middlewares.RequireRole("admin", "petugas"), controllers.ExportObatBulanan)

		// Status Barang & AI Vision Scan
		protected.POST("/status-barang", middlewares.RequireRole("admin"), controllers.CreateStatusBarang)
		protected.POST("/scan-surat-jalan", middlewares.RequireRole("admin"), middlewares.RateLimit(20, time.Minute), controllers.ScanSuratJalan)
		protected.DELETE("/status-barang/:id", middlewares.RequireRole("admin"), controllers.DeleteStatusBarang)

		protected.GET("/status-barang", middlewares.RequireRole("admin", "petugas", "customer"), controllers.GetStatusBarang)
		protected.PUT("/status-barang/:id/status", middlewares.RequireRole("admin", "petugas"), controllers.UpdateStatusBarang)
		protected.PUT("/status-barang/:id/keterangan", middlewares.RequireRole("admin", "customer"), controllers.UpdateKeteranganBarang)

		// Tagihan & Export Excel
		protected.POST("/tagihan", middlewares.RequireRole("admin"), controllers.CreateTagihan)
		protected.PATCH("/tagihan/:id/status", middlewares.RequireRole("admin"), controllers.UpdateStatus)
		protected.GET("/tagihan", middlewares.RequireRole("admin"), controllers.GetAllTagihanRekap)
		protected.POST("/tagihan/rinci", middlewares.RequireRole("admin"), controllers.CreateTagihanRinci)
		protected.GET("/tagihan/export/general", middlewares.RequireRole("admin"), controllers.ExportTagihanGeneral)

		protected.GET("/tagihan/user/:id", middlewares.RequireRole("admin", "customer"), controllers.GetTagihanUser)
		protected.GET("/tagihan/rinci/:id", middlewares.RequireRole("admin", "customer"), controllers.GetTagihanRinci)
		protected.GET("/tagihan/export/rinci/:id", middlewares.RequireRole("admin", "customer"), controllers.ExportTagihanRinci)

		// Pembayaran
		protected.GET("/pembayaran", middlewares.RequireRole("admin"), controllers.GetPembayaran)
		protected.POST("/pembayaran", middlewares.RequireRole("admin"), controllers.CreatePembayaran)
		protected.GET("/pembayaran/customer/:id", middlewares.RequireRole("admin", "customer"), controllers.GetPembayaranCustomer)

		// Notifikasi
		protected.GET("/notifications/:id", middlewares.RequireRole("admin", "petugas", "customer"), controllers.GetNotifications)
		protected.PUT("/notifications/read/:id", middlewares.RequireRole("admin", "petugas", "customer"), controllers.MarkNotificationRead)
	}
}
