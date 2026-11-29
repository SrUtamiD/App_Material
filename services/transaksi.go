package services

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"pos_material/models"
	"pos_material/repositories"
)

type CreateTransaksiItemRequest struct {
	ProdukID    int     `json:"produk_id" binding:"required"`
	Qty         int     `json:"qty" binding:"required,min=1"`
	HargaSatuan float64 `json:"harga_satuan" binding:"required"`
	Subtotal    float64 `json:"subtotal"`
}

type CreateTransaksiRequest struct {
	NomorFaktur      string                       `json:"nomor_faktur"`
	UserID           *int                         `json:"user_id"`
	PelangganID      *int                         `json:"pelanggan_id"`
	Subtotal         float64                      `json:"subtotal"`
	PajakPersen      *float64                     `json:"pajak_persen"`
	PajakNominal     *float64                     `json:"pajak_nominal"`
	TotalBayar       *float64                     `json:"total_bayar"`
	MetodePembayaran string                       `json:"metode_pembayaran" binding:"required"`
	StatusTransaksi  string                       `json:"status_transaksi"`
	Items            []CreateTransaksiItemRequest `json:"items" binding:"required,min=1"`
}

type TransaksiService interface {
	CreateTransaksi(ctx context.Context, req CreateTransaksiRequest) (*models.Transaksi, error)
	GetAllTransaksi(ctx context.Context) ([]models.Transaksi, error)
	GetTransaksiByID(ctx context.Context, id int) (*models.Transaksi, error)
	UpdateStatusTransaksi(ctx context.Context, id int, status string) error
	DeleteTransaksi(ctx context.Context, id int) error
}

type transaksiService struct {
	repo repositories.TransaksiRepository
}

func NewTransaksiService(repo repositories.TransaksiRepository) TransaksiService {
	return &transaksiService{repo: repo}
}

func (s *transaksiService) CreateTransaksi(ctx context.Context, req CreateTransaksiRequest) (*models.Transaksi, error) {
	if len(req.Items) == 0 {
		return nil, errors.New("item transaksi tidak boleh kosong")
	}

	nomorFaktur := req.NomorFaktur
	if nomorFaktur == "" {
		nomorFaktur = fmt.Sprintf("FJ%s%d", time.Now().Format("060102"), time.Now().Unix()%10000)
	}

	// Hitung ulang subtotal & susun Details ([]models.DetailTransaksi)
	var calculatedSubtotal float64
	details := make([]models.DetailTransaksi, 0, len(req.Items))
	for _, item := range req.Items {
		itemSub := float64(item.Qty) * item.HargaSatuan
		calculatedSubtotal += itemSub
		details = append(details, models.DetailTransaksi{
			ProdukID:    item.ProdukID,
			Qty:         item.Qty,
			HargaSatuan: item.HargaSatuan,
			Subtotal:    itemSub,
		})
	}

	subtotal := calculatedSubtotal
	if req.Subtotal > 0 {
		subtotal = req.Subtotal
	}

	pajakPersen := 11.0
	if req.PajakPersen != nil {
		pajakPersen = *req.PajakPersen
	}

	pajakNominal := math.Round((subtotal*pajakPersen)/100*100) / 100
	if req.PajakNominal != nil && *req.PajakNominal > 0 {
		pajakNominal = *req.PajakNominal
	}

	totalBayar := math.Round((subtotal+pajakNominal)*100) / 100
	if req.TotalBayar != nil && *req.TotalBayar > 0 {
		totalBayar = *req.TotalBayar
	}

	status := req.StatusTransaksi
	if status == "" {
		status = "Selesai"
	}

	trxModel := &models.Transaksi{
		NomorFaktur:      nomorFaktur,
		UserID:           req.UserID,
		PelangganID:      req.PelangganID,
		Subtotal:         subtotal,
		PajakPersen:      pajakPersen,
		PajakNominal:     pajakNominal,
		TotalBayar:       totalBayar,
		MetodePembayaran: req.MetodePembayaran,
		StatusTransaksi:  status,
		Details:          details,
	}

	return s.repo.Create(ctx, trxModel)
}

func (s *transaksiService) GetAllTransaksi(ctx context.Context) ([]models.Transaksi, error) {
	return s.repo.GetAll(ctx)
}

func (s *transaksiService) GetTransaksiByID(ctx context.Context, id int) (*models.Transaksi, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *transaksiService) UpdateStatusTransaksi(ctx context.Context, id int, status string) error {
	if status != "Selesai" && status != "Draft" && status != "Batal" {
		return errors.New("status_transaksi harus Selesai, Draft, atau Batal")
	}
	return s.repo.UpdateStatus(ctx, id, status)
}

func (s *transaksiService) DeleteTransaksi(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
}