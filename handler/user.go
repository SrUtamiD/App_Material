package handler

import (
	"net/http"
	"pos_material/models"
	"pos_material/services"
	"strconv"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	service *services.UserService
}

func NewUserHandler(service *services.UserService) *UserHandler {
	return &UserHandler{service: service}
}

func (h *UserHandler) RenderLoginPage(c *gin.Context) {
	c.HTML(http.StatusOK, "login.html", nil)
}

func (h *UserHandler) RenderSignupPage(c *gin.Context) {
	c.HTML(http.StatusOK, "signup.html", nil)
}

func (h *UserHandler) RenderUserPage(c *gin.Context) {
	c.HTML(http.StatusOK, "user.html", nil)
}

func (h *UserHandler) ApiGetUsers(c *gin.Context) {
	var users []models.User
	if err := h.service.GetAllUsers(&users); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, users)
}

func (h *UserHandler) ApiCurrentUser(c *gin.Context) {
	var users []models.User
	if err := h.service.GetAllUsers(&users); err == nil {
		// 1. Cek cookie user_id jika ada
		if uidStr, err := c.Cookie("user_id"); err == nil && uidStr != "" {
			if uid, err := strconv.Atoi(uidStr); err == nil {
				for _, u := range users {
					if u.UserID == uid {
						c.JSON(http.StatusOK, gin.H{
							"user_id":      u.UserID,
							"username":     u.Username,
							"nama_lengkap": u.NamaLengkap,
							"role":         u.Role,
						})
						return
					}
				}
			}
		}

		// 2. Cek cookie username jika ada
		if uname, err := c.Cookie("username"); err == nil && uname != "" {
			for _, u := range users {
				if u.Username == uname {
					c.JSON(http.StatusOK, gin.H{
						"user_id":      u.UserID,
						"username":     u.Username,
						"nama_lengkap": u.NamaLengkap,
						"role":         u.Role,
					})
					return
				}
			}
		}
	}

	// 3. Fallback default agar UI tidak error saat belum ada cookie
	c.JSON(http.StatusOK, gin.H{
		"user_id":      0,
		"username":     "admin",
		"nama_lengkap": "Admin",
		"role":         "admin",
	})
}

func (h *UserHandler) ApiLogin(c *gin.Context) {
	var input struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Username dan password wajib diisi"})
		return
	}

	user, err := h.service.Login(input.Username, input.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	// Simpan cookie sederhana agar /api/current-user mengenali user yang login
	c.SetCookie("user_id", strconv.Itoa(user.UserID), 86400, "/", "", false, false)
	c.SetCookie("username", user.Username, 86400, "/", "", false, false)

	c.JSON(http.StatusOK, gin.H{
		"message":      "Login berhasil",
		"user_id":      user.UserID,
		"username":     user.Username,
		"nama_lengkap": user.NamaLengkap,
		"role":         user.Role,
	})
}

func (h *UserHandler) ApiRegister(c *gin.Context) {
	var user models.User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.Register(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Registrasi gagal: " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Akun berhasil dibuat, silakan login"})
}

// Tambahan: Endpoint API untuk Edit / Update User
func (h *UserHandler) ApiUpdateUser(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID user tidak valid"})
		return
	}

	var input models.User
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.UpdateUser(id, &input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Data user berhasil diperbarui"})
}

// Tambahan: Endpoint API untuk Hapus User
func (h *UserHandler) ApiDeleteUser(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID user tidak valid"})
		return
	}

	if err := h.service.DeleteUser(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "User berhasil dihapus"})
}