package handler

import (
	"net/http"
	"pos_material/models"
	"pos_material/services"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ProdukHandler struct {
	service *services.ProdukService
}

func NewProdukHandler(service *services.ProdukService) *ProdukHandler {
	return &ProdukHandler{service: service}
}

// Render Halaman HTML Produk
func (h *ProdukHandler) RenderProdukPage(c *gin.Context) {
	c.HTML(http.StatusOK, "produk.html", nil)
}

// API: Mengambil seluruh data produk (JSON)
func (h *ProdukHandler) ApiGetProduk(c *gin.Context) {
	var produks []models.Produk
	if err := h.service.GetAllProduk(&produks); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, produks)
}

// API: Menyimpan data produk baru (JSON)
func (h *ProdukHandler) ApiCreateProduk(c *gin.Context) {
	var produk models.Produk
	if err := c.ShouldBindJSON(&produk); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	if err := h.service.CreateProduk(&produk); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusCreated, gin.H{
		"message": "Produk berhasil disimpan ke database", 
		"data":    produk,
	})
}

// API: Memperbarui data produk berdasarkan ID (Edit / Update)
func (h *ProdukHandler) ApiUpdateProduk(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID produk tidak valid"})
		return
	}

	var input models.Produk
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.UpdateProduk(id, &input); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Produk berhasil diperbarui",
		"data":    input,
	})
}

// API: Menghapus data produk berdasarkan ID (Delete)
func (h *ProdukHandler) ApiDeleteProduk(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID produk tidak valid"})
		return
	}

	if err := h.service.DeleteProduk(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Produk berhasil dihapus",
	})
}