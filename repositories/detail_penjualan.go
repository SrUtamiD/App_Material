package repositories

import (
	"context"

	"pos_material/models"

	"gorm.io/gorm"
)

type DetailPenjualanRow struct {
	DetailID     int     `json:"detail_id"`
	TransaksiID  int     `json:"transaksi_id"`
	NomorFaktur  string  `json:"nomor_faktur"`
	ProdukID     int     `json:"produk_id"`
	Barcode      string  `json:"barcode"`
	NamaProduk   string  `json:"nama_produk"`
	Kategori     string  `json:"kategori"`
	Satuan       string  `json:"satuan"`
	HargaSatuan  float64 `json:"harga_satuan"`
	Qty          int     `json:"qty"`
	Subtotal     float64 `json:"subtotal"`
	Kasir        string  `json:"kasir"`
	TanggalOrder string  `json:"tanggal_order"`
}

type DetailPenjualanSummary struct {
	TotalItemTerjual  int     `json:"total_item_terjual"`
	PendapatanKotor   float64 `json:"pendapatan_kotor"`
	RataRataHargaItem float64 `json:"rata_rata_harga_item"`
	KategoriTerlaris  string  `json:"kategori_terlaris"`
	QtyKategoriTop    int     `json:"qty_kategori_top"`
}

type DetailPenjualanFilter struct {
	Search   string
	Kategori string
	DateFrom string
	DateTo   string
}

type DetailPenjualanRepository interface {
	GetAll(ctx context.Context, filter DetailPenjualanFilter) ([]DetailPenjualanRow, error)
	GetByID(ctx context.Context, id int) (*DetailPenjualanRow, error)
	GetSummary(ctx context.Context, filter DetailPenjualanFilter) (*DetailPenjualanSummary, error)
	Delete(ctx context.Context, id int) error
}

type detailPenjualanRepository struct {
	db *gorm.DB
}

func NewDetailPenjualanRepository(db *gorm.DB) DetailPenjualanRepository {
	return &detailPenjualanRepository{db: db}
}

func (r *detailPenjualanRepository) baseQuery(ctx context.Context, filter DetailPenjualanFilter) *gorm.DB {
	q := r.db.WithContext(ctx).
		Table("detail_penjualan AS dp").
		Select(`
			dp.detail_id,
			dp.transaksi_id,
			COALESCE(t.nomor_faktur, '') AS nomor_faktur,
			dp.produk_id,
			COALESCE(p.barcode, '-') AS barcode,
			COALESCE(p.nama_produk, '') AS nama_produk,
			COALESCE(k.nama_kategori, 'Lainnya') AS kategori,
			COALESCE(p.satuan, 'Pcs') AS satuan,
			dp.harga_satuan,
			dp.qty,
			dp.subtotal,
			COALESCE(u.username, 'admin') AS kasir,
			COALESCE(TO_CHAR(t.created_at AT TIME ZONE 'Asia/Jakarta', 'YYYY-MM-DD HH24:MI'), '') AS tanggal_order
		`).
		Joins("LEFT JOIN transaksi t ON t.transaksi_id = dp.transaksi_id").
		Joins("LEFT JOIN produks p ON p.produk_id = dp.produk_id").
		Joins("LEFT JOIN kategori k ON k.kategori_id = p.kategori_id").
		Joins("LEFT JOIN users u ON u.user_id = t.user_id")

	if filter.Search != "" {
		like := "%" + filter.Search + "%"
		q = q.Where(
			"CAST(dp.detail_id AS TEXT) ILIKE ? OR t.nomor_faktur ILIKE ? OR p.nama_produk ILIKE ? OR p.barcode ILIKE ? OR u.username ILIKE ?",
			like, like, like, like, like,
		)
	}
	if filter.Kategori != "" && filter.Kategori != "Semua" {
		q = q.Where("COALESCE(k.nama_kategori, 'Lainnya') = ?", filter.Kategori)
	}
	if filter.DateFrom != "" {
		q = q.Where("t.created_at::date >= ?", filter.DateFrom)
	}
	if filter.DateTo != "" {
		q = q.Where("t.created_at::date <= ?", filter.DateTo)
	}
	return q
}

func (r *detailPenjualanRepository) GetAll(ctx context.Context, filter DetailPenjualanFilter) ([]DetailPenjualanRow, error) {
	var rows []DetailPenjualanRow
	err := r.baseQuery(ctx, filter).Order("dp.detail_id DESC").Scan(&rows).Error
	return rows, err
}

func (r *detailPenjualanRepository) GetByID(ctx context.Context, id int) (*DetailPenjualanRow, error) {
	var row DetailPenjualanRow
	err := r.baseQuery(ctx, DetailPenjualanFilter{}).
		Where("dp.detail_id = ?", id).
		Take(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *detailPenjualanRepository) GetSummary(ctx context.Context, filter DetailPenjualanFilter) (*DetailPenjualanSummary, error) {
	rows, err := r.GetAll(ctx, filter)
	if err != nil {
		return nil, err
	}

	summary := &DetailPenjualanSummary{
		KategoriTerlaris: "-",
	}
	if len(rows) == 0 {
		return summary, nil
	}

	katQty := make(map[string]int)
	var sumHarga float64
	for _, row := range rows {
		summary.TotalItemTerjual += row.Qty
		summary.PendapatanKotor += row.Subtotal
		sumHarga += row.HargaSatuan
		katQty[row.Kategori] += row.Qty
	}

	summary.RataRataHargaItem = sumHarga / float64(len(rows))
	for kat, qty := range katQty {
		if qty > summary.QtyKategoriTop {
			summary.QtyKategoriTop = qty
			summary.KategoriTerlaris = kat
		}
	}
	return summary, nil
}

func (r *detailPenjualanRepository) Delete(ctx context.Context, id int) error {
	res := r.db.WithContext(ctx).Where("detail_id = ?", id).Delete(&models.DetailPenjualan{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
