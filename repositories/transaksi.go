package repositories

import (
	"context"
	"fmt"

	"gorm.io/gorm"
	"pos_material/models" // sesuaikan dengan nama module di go.mod Anda
)

type TransaksiRepository interface {
	Create(ctx context.Context, txData *models.Transaksi) (*models.Transaksi, error)
	GetAll(ctx context.Context) ([]models.Transaksi, error)
	GetByID(ctx context.Context, id int) (*models.Transaksi, error)
	UpdateStatus(ctx context.Context, id int, status string) error
	Delete(ctx context.Context, id int) error
}

type transaksiRepository struct {
	db *gorm.DB
}

func NewTransaksiRepository(db *gorm.DB) TransaksiRepository {
	return &transaksiRepository{db: db}
}

func (r *transaksiRepository) Create(ctx context.Context, txData *models.Transaksi) (*models.Transaksi, error) {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Simpan header transaksi sekaligus Details ([]DetailTransaksi) via asosiasi GORM
		if err := tx.Create(txData).Error; err != nil {
			return fmt.Errorf("gagal menyimpan transaksi: %w", err)
		}

		// Jika status transaksi 'Selesai', kurangi stok pada masing-masing produk
		if txData.StatusTransaksi == "Selesai" {
			for _, item := range txData.Details {
				res := tx.Model(&models.Produk{}).
					Where("produk_id = ? AND stok >= ?", item.ProdukID, item.Qty).
					Update("stok", gorm.Expr("stok - ?", item.Qty))

				if res.Error != nil {
					return fmt.Errorf("gagal update stok produk ID %d: %w", item.ProdukID, res.Error)
				}
				if res.RowsAffected == 0 {
					return fmt.Errorf("stok produk ID %d tidak mencukupi atau tidak ditemukan", item.ProdukID)
				}
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	// Muat ulang relasi lengkap setelah berhasil disimpan
	return r.GetByID(ctx, txData.TransaksiID)
}

func (r *transaksiRepository) GetAll(ctx context.Context) ([]models.Transaksi, error) {
	var list []models.Transaksi
	err := r.db.WithContext(ctx).
		Preload("User").
		Preload("Pelanggan").
		Preload("Details").
		Order("transaksi_id DESC").
		Find(&list).Error
	return list, err
}

func (r *transaksiRepository) GetByID(ctx context.Context, id int) (*models.Transaksi, error) {
	var trx models.Transaksi
	err := r.db.WithContext(ctx).
		Preload("User").
		Preload("Pelanggan").
		Preload("Details").
		First(&trx, "transaksi_id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &trx, nil
}

func (r *transaksiRepository) UpdateStatus(ctx context.Context, id int, status string) error {
	res := r.db.WithContext(ctx).
		Model(&models.Transaksi{}).
		Where("transaksi_id = ?", id).
		Update("status_transaksi", status)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *transaksiRepository) Delete(ctx context.Context, id int) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Hapus detail transaksi terkait terlebih dahulu
		if err := tx.Where("transaksi_id = ?", id).Delete(&models.DetailTransaksi{}).Error; err != nil {
			return err
		}
		res := tx.Where("transaksi_id = ?", id).Delete(&models.Transaksi{})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
}