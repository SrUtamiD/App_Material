package handler

import (
	"errors"
	"net/http"
	"strconv"

	"pos_material/repositories"
	"pos_material/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type DetailPenjualanHandler struct {
	service services.DetailPenjualanService
}

func NewDetailPenjualanHandler(service services.DetailPenjualanService) *DetailPenjualanHandler {
	return &DetailPenjualanHandler{service: service}
}

func (h *DetailPenjualanHandler) RenderDetailPenjualanPage(c *gin.Context) {
	c.HTML(http.StatusOK, "detail_penjualan.html", nil)
}

func (h *DetailPenjualanHandler) ApiGetDetailPenjualan(c *gin.Context) {
	filter := repositories.DetailPenjualanFilter{
		Search:   c.Query("search"),
		Kategori: c.Query("kategori"),
		DateFrom: c.Query("date_from"),
		DateTo:   c.Query("date_to"),
	}

	resp, err := h.service.GetAll(c.Request.Context(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *DetailPenjualanHandler) ApiGetDetailPenjualanByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID detail tidak valid"})
		return
	}

	row, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Detail penjualan tidak ditemukan"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, row)
}

func (h *DetailPenjualanHandler) ApiDeleteDetailPenjualan(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID detail tidak valid"})
		return
	}

	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Detail penjualan tidak ditemukan"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Detail penjualan berhasil dihapus"})
}