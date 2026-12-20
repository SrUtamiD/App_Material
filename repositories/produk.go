package repositories

import (
	"pos_material/models"
	"gorm.io/gorm"
)

type ProdukRepository struct {
	db *gorm.DB
}

func NewProdukRepository(db *gorm.DB) *ProdukRepository {
	return &ProdukRepository{db: db}
}

// Mengambil semua data produk beserta relasi kategorinya
func (r *ProdukRepository) FindAll(produks *[]models.Produk) error {
	return r.db.Preload("Kategori").Find(produks).Error
}

// Tambahan: Mencari produk berdasarkan ID untuk keperluan Edit & Hapus
func (r *ProdukRepository) FindByID(id int, produk *models.Produk) error {
	return r.db.Preload("Kategori").First(produk, id).Error
}

// Menyimpan data produk baru ke database (Create)
func (r *ProdukRepository) Create(produk *models.Produk) error {
	return r.db.Create(produk).Error
}

// Tambahan: Memperbarui data produk di database (Update)
func (r *ProdukRepository) Update(produk *models.Produk) error {
	return r.db.Save(produk).Error
}

// Tambahan: Menghapus produk berdasarkan ID dari database (Delete)
func (r *ProdukRepository) Delete(id int) error {
	return r.db.Delete(&models.Produk{}, id).Error
}