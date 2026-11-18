package services

import (
	"errors"
	"pos_material/models"
	"pos_material/repositories"
)

type ProdukService struct {
	repo *repositories.ProdukRepository
}

func NewProdukService(repo *repositories.ProdukRepository) *ProdukService {
	return &ProdukService{repo: repo}
}

// Mengambil seluruh data produk
func (s *ProdukService) GetAllProduk(produks *[]models.Produk) error {
	return s.repo.FindAll(produks)
}

// Menambahkan produk baru (Create)
func (s *ProdukService) CreateProduk(produk *models.Produk) error {
	return s.repo.Create(produk)
}

// Memperbarui data produk (Update / Edit)
func (s *ProdukService) UpdateProduk(id int, input *models.Produk) error {
	var produk models.Produk
	if err := s.repo.FindByID(id, &produk); err != nil {
		return errors.New("produk tidak ditemukan")
	}

	// Perbarui atribut produk sesuai data baru
	produk.Barcode = input.Barcode
	produk.KategoriID = input.KategoriID
	produk.NamaProduk = input.NamaProduk
	produk.Satuan = input.Satuan
	produk.HargaJual = input.HargaJual
	produk.Stok = input.Stok

	return s.repo.Update(&produk)
}

// Menghapus data produk (Delete)
func (s *ProdukService) DeleteProduk(id int) error {
	var produk models.Produk
	if err := s.repo.FindByID(id, &produk); err != nil {
		return errors.New("produk tidak ditemukan")
	}
	return s.repo.Delete(id)
}