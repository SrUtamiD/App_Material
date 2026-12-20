package repositories

import (
	"pos_material/models"
	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) FindAll(users *[]models.User) error {
	return r.db.Find(users).Error
}

// Tambahan: Mencari user berdasarkan ID untuk keperluan Edit & Hapus
func (r *UserRepository) FindByID(id int, user *models.User) error {
	return r.db.First(user, id).Error
}

func (r *UserRepository) FindByUsername(username string, user *models.User) error {
	return r.db.Where("username = ?", username).First(user).Error
}

func (r *UserRepository) Create(user *models.User) error {
	return r.db.Create(user).Error
}

// Tambahan: Memperbarui data user di database
func (r *UserRepository) Update(user *models.User) error {
	return r.db.Save(user).Error
}

// Tambahan: Menghapus user berdasarkan ID dari database
func (r *UserRepository) Delete(id int) error {
	return r.db.Delete(&models.User{}, id).Error
}