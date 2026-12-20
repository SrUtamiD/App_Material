package main

import (
	"log"
	"net/http"

	"pos_material/config"
	"pos_material/database"
	"pos_material/handler"
	"pos_material/repositories"
	"pos_material/services"

	"github.com/gin-gonic/gin"
)

func main() {
	// 1. Load Konfigurasi & Database
	cfg := config.LoadConfig()
	database.InitDB(cfg)

	// 2. Inisialisasi Repository, Service, dan Handler
	// User
	userRepo := repositories.NewUserRepository(database.DB)
	userService := services.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService)

	// Produk
	prodRepo := repositories.NewProdukRepository(database.DB)
	prodService := services.NewProdukService(prodRepo)
	prodHandler := handler.NewProdukHandler(prodService)

	// Transaksi
	trxRepo := repositories.NewTransaksiRepository(database.DB)
	trxService := services.NewTransaksiService(trxRepo)
	trxHandler := handler.NewTransaksiHandler(trxService)

	// Detail Penjualan
	detailRepo := repositories.NewDetailPenjualanRepository(database.DB)
	detailService := services.NewDetailPenjualanService(detailRepo)
	detailHandler := handler.NewDetailPenjualanHandler(detailService)

	// 3. Setup Router Gin
	r := gin.Default()

	// Load HTML templates dari folder template/ dan file statis
	r.LoadHTMLGlob("template/*")
	r.Static("/static", "./static")

	// 4. Daftarkan Rute Halaman (HTML Render)
	r.GET("/", userHandler.RenderLoginPage)
	r.GET("/login", userHandler.RenderLoginPage)
	r.GET("/signup", userHandler.RenderSignupPage)

	r.GET("/index", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", nil)
	})
	r.GET("/user", userHandler.RenderUserPage)
	r.GET("/produk", prodHandler.RenderProdukPage)
	r.GET("/detail-penjualan", detailHandler.RenderDetailPenjualanPage)
	r.GET("/transaksi", func(c *gin.Context) {
		c.HTML(http.StatusOK, "transaksi.html", nil)
	})

	// 5. Daftarkan Endpoint API Backend
	r.POST("/api/login", userHandler.ApiLogin)
	r.POST("/api/register", userHandler.ApiRegister)
	r.GET("/api/users", userHandler.ApiGetUsers)
	r.PUT("/api/users/:id", userHandler.ApiUpdateUser)
	r.DELETE("/api/users/:id", userHandler.ApiDeleteUser)

	api := r.Group("/api")
	{
		// Endpoint API User / Session
		api.GET("/current-user", userHandler.ApiCurrentUser)

		// Endpoint API Produk
		api.GET("/produk", prodHandler.ApiGetProduk)
		api.POST("/produk", prodHandler.ApiCreateProduk)
		api.PUT("/produk/:id", prodHandler.ApiUpdateProduk)
		api.DELETE("/produk/:id", prodHandler.ApiDeleteProduk)

		// Endpoint API Transaksi
		api.GET("/transaksi", trxHandler.GetAll)
		api.GET("/transaksi/:id", trxHandler.GetByID)
		api.POST("/transaksi", trxHandler.Create)
		api.PATCH("/transaksi/:id/status", trxHandler.UpdateStatus)
		api.DELETE("/transaksi/:id", trxHandler.Delete)

		// Endpoint API Detail Penjualan
		api.GET("/detail-penjualan", detailHandler.ApiGetDetailPenjualan)
		api.GET("/detail-penjualan/:id", detailHandler.ApiGetDetailPenjualanByID)
		api.DELETE("/detail-penjualan/:id", detailHandler.ApiDeleteDetailPenjualan)
	}

	// 6. Jalankan Server di port yang dikonfigurasi
	log.Printf("Server berjalan di port %s", cfg.AppPort)
	if err := r.Run(cfg.AppPort); err != nil {
		log.Fatalf("Gagal menjalankan server: %v", err)
	}
}