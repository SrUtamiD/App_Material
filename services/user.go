package services

import (
	"errors"
	"pos_material/models"
	"pos_material/repositories"

	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	repo *repositories.UserRepository
}

func NewUserService(repo *repositories.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) GetAllUsers(users *[]models.User) error {
	return s.repo.FindAll(users)
}

func (s *UserService) Login(username, password string) (*models.User, error) {
	var user models.User
	if err := s.repo.FindByUsername(username, &user); err != nil {
		return nil, errors.New("username tidak ditemukan")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, errors.New("password salah")
	}

	return &user, nil
}

func (s *UserService) Register(user *models.User) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("gagal mengenkripsi password")
	}
	user.Password = string(hashedPassword)
	if user.Role == "" {
		user.Role = "kasir"
	}
	return s.repo.Create(user)
}

// Tambahan: Logika Bisnis untuk Edit / Update User
func (s *UserService) UpdateUser(id int, input *models.User) error {
	var user models.User
	if err := s.repo.FindByID(id, &user); err != nil {
		return errors.New("user tidak ditemukan")
	}

	user.Username = input.Username
	user.NamaLengkap = input.NamaLengkap
	user.Role = input.Role

	// Jika password diisi, lakukan enkripsi ulang. Jika kosong, biarkan password lama.
	if input.Password != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
		if err != nil {
			return errors.New("gagal mengenkripsi password")
		}
		user.Password = string(hashedPassword)
	}

	return s.repo.Update(&user)
}

// Tambahan: Logika Bisnis untuk Hapus User
func (s *UserService) DeleteUser(id int) error {
	var user models.User
	if err := s.repo.FindByID(id, &user); err != nil {
		return errors.New("user tidak ditemukan")
	}
	return s.repo.Delete(id)
}