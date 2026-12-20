package handler

import (
	"errors"
	"net/http"
	"strconv"

	"pos_material/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type TransaksiHandler struct {
	service services.TransaksiService
}

func NewTransaksiHandler(service services.TransaksiService) *TransaksiHandler {
	return &TransaksiHandler{service: service}
}

func (h *TransaksiHandler) Create(c *gin.Context) {
	var req services.CreateTransaksiRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Ambil user_id bertipe *int jika diset di middleware/session Gin
	if req.UserID == nil {
		if uid, exists := c.Get("user_id"); exists {
			if idVal, ok := uid.(int); ok {
				req.UserID = &idVal
			}
		}
	}

	created, err := h.service.CreateTransaksi(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Transaksi berhasil disimpan",
		"data":    created,
	})
}

func (h *TransaksiHandler) GetAll(c *gin.Context) {
	list, err := h.service.GetAllTransaksi(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, list)
}

func (h *TransaksiHandler) GetByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID transaksi tidak valid"})
		return
	}

	trx, err := h.service.GetTransaksiByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Transaksi tidak ditemukan"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, trx)
}

func (h *TransaksiHandler) UpdateStatus(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID transaksi tidak valid"})
		return
	}

	var body struct {
		StatusTransaksi string `json:"status_transaksi" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.UpdateStatusTransaksi(c.Request.Context(), id, body.StatusTransaksi); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Transaksi tidak ditemukan"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Status transaksi berhasil diperbarui"})
}

func (h *TransaksiHandler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID transaksi tidak valid"})
		return
	}

	if err := h.service.DeleteTransaksi(c.Request.Context(), id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Transaksi tidak ditemukan"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Transaksi berhasil dihapus"})
}