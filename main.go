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

	// Produk (Tambahan Inisialisasi)
	prodRepo := repositories.NewProdukRepository(database.DB)
	prodService := services.NewProdukService(prodRepo)
	prodHandler := handler.NewProdukHandler(prodService)

	// 3. Setup Router Gin
	r := gin.Default()

	// PENTING: Load HTML templates dari folder template/
	r.LoadHTMLGlob("template/*")
	r.Static("/static", "./static")

	// 4. Daftarkan Rute Halaman (HTML Render)
	r.GET("/", userHandler.RenderLoginPage)        // Akses http://localhost:8080/
	r.GET("/login", userHandler.RenderLoginPage)   // Akses http://localhost:8080/login
	r.GET("/signup", userHandler.RenderSignupPage) // Akses http://localhost:8080/signup
	r.GET("/index", func(c *gin.Context) {         // Tambahkan rute ini untuk index.html
		c.HTML(http.StatusOK, "index.html", nil)
	})

	// Rute Halaman Produk (HTML)
	r.GET("/produk", prodHandler.RenderProdukPage)
	r.GET("/user", userHandler.RenderUserPage) // <--- TAMBAHKAN INI UNTUK Menampilkan halaman user.html       // Menampilkan halaman produk.html
	// r.GET("/laporan-produk", prodHandler.RenderReportProduk)   // Menampilkan halaman laporan produk

	// 5. Daftarkan Endpoint API Backend
	r.POST("/api/login", userHandler.ApiLogin)
	r.POST("/api/register", userHandler.ApiRegister)
	r.GET("/api/users", userHandler.ApiGetUsers)

	// Tambahkan rute API PUT (Edit) dan DELETE (Hapus) untuk User di sini:
	r.PUT("/api/users/:id", userHandler.ApiUpdateUser)
	r.DELETE("/api/users/:id", userHandler.ApiDeleteUser)

	// Endpoint API Produk (Lengkap dengan CRUD: Get, Create, Update, Delete)
	api := r.Group("/api")
	{
		api.GET("/produk", prodHandler.ApiGetProduk)           // Mengambil data seluruh produk (JSON)
		api.POST("/produk", prodHandler.ApiCreateProduk)       // Menambahkan produk baru (Create)
		api.PUT("/produk/:id", prodHandler.ApiUpdateProduk)    // Memperbarui data produk (Edit/Update)
		api.DELETE("/produk/:id", prodHandler.ApiDeleteProduk) // Menghapus produk (Delete)
	}

	// 6. Jalankan Server di port yang dikonfigurasi
	log.Printf("Server berjalan di port %s", cfg.AppPort)
	if err := r.Run(cfg.AppPort); err != nil {
		log.Fatalf("Gagal menjalankan server: %v", err)
	}
}
