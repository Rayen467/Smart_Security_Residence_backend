package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"smart-security-residence-backend/internal/database"
	"smart-security-residence-backend/internal/models"
)

type UserHandler struct{}

type UpdateUserRoleRequest struct {
	Role string `json:"role" binding:"required"`
}

type UpdateUserStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

func NewUserHandler() UserHandler {
	return UserHandler{}
}

func (h UserHandler) GetUsers(c *gin.Context) {
	var users []models.User

	query := database.DB.Order("created_at DESC")

	if role := c.Query("role"); role != "" {
		query = query.Where("role = ?", role)
	}

	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}

	if search := strings.TrimSpace(c.Query("search")); search != "" {
		searchKeyword := "%" + strings.ToLower(search) + "%"

		query = query.Where(
			"LOWER(name) LIKE ? OR LOWER(email) LIKE ? OR LOWER(phone) LIKE ?",
			searchKeyword,
			searchKeyword,
			searchKeyword,
		)
	}

	if err := query.Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Gagal mengambil data user",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Data user berhasil diambil",
		"data": gin.H{
			"users": users,
		},
	})
}

func (h UserHandler) GetUserByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "ID user tidak valid",
		})
		return
	}

	var user models.User

	if err := database.DB.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "User tidak ditemukan",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Detail user berhasil diambil",
		"data": gin.H{
			"user": user,
		},
	})
}

func (h UserHandler) UpdateUserRole(c *gin.Context) {
	currentUserID, ok := getUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "User ID tidak ditemukan di token",
		})
		return
	}

	currentRole := getRoleFromContext(c)

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "ID user tidak valid",
		})
		return
	}

	targetUserID := uint(id)

	if targetUserID == currentUserID {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Kamu tidak bisa mengubah role akun sendiri",
		})
		return
	}

	var request UpdateUserRoleRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Role wajib dikirim",
			"error":   err.Error(),
		})
		return
	}

	if !isValidUserRole(request.Role) {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Role tidak valid",
		})
		return
	}

	var user models.User

	if err := database.DB.First(&user, targetUserID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "User tidak ditemukan",
			"error":   err.Error(),
		})
		return
	}

	if currentRole == "security_admin" {
		if user.Role == "security_admin" || user.Role == "master_admin" {
			c.JSON(http.StatusForbidden, gin.H{
				"success": false,
				"message": "Admin sekuriti tidak boleh mengubah role admin lain",
			})
			return
		}

		if request.Role != "resident" && request.Role != "security_guard" {
			c.JSON(http.StatusForbidden, gin.H{
				"success": false,
				"message": "Admin sekuriti hanya boleh mengatur role resident dan security_guard",
			})
			return
		}
	}

	user.Role = request.Role

	if err := database.DB.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Gagal update role user",
			"error":   err.Error(),
		})
		return
	}

	createAuditLog(
		currentUserID,
		"UPDATE_USER_ROLE",
		"users",
		"Role user "+user.Email+" diubah menjadi "+request.Role,
		c.ClientIP(),
		c.Request.UserAgent(),
	)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Role user berhasil diperbarui",
		"data": gin.H{
			"user": user,
		},
	})
}

func (h UserHandler) UpdateUserStatus(c *gin.Context) {
	currentUserID, ok := getUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "User ID tidak ditemukan di token",
		})
		return
	}

	currentRole := getRoleFromContext(c)

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "ID user tidak valid",
		})
		return
	}

	targetUserID := uint(id)

	if targetUserID == currentUserID {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Kamu tidak bisa mengubah status akun sendiri",
		})
		return
	}

	var request UpdateUserStatusRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Status wajib dikirim",
			"error":   err.Error(),
		})
		return
	}

	if !isValidUserStatus(request.Status) {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Status user tidak valid",
		})
		return
	}

	var user models.User

	if err := database.DB.First(&user, targetUserID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "User tidak ditemukan",
			"error":   err.Error(),
		})
		return
	}

	if currentRole == "security_admin" {
		if user.Role == "security_admin" || user.Role == "master_admin" {
			c.JSON(http.StatusForbidden, gin.H{
				"success": false,
				"message": "Admin sekuriti tidak boleh mengubah status admin lain",
			})
			return
		}
	}

	user.Status = request.Status

	if err := database.DB.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Gagal update status user",
			"error":   err.Error(),
		})
		return
	}

	createAuditLog(
		currentUserID,
		"UPDATE_USER_STATUS",
		"users",
		"Status user "+user.Email+" diubah menjadi "+request.Status,
		c.ClientIP(),
		c.Request.UserAgent(),
	)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Status user berhasil diperbarui",
		"data": gin.H{
			"user": user,
		},
	})
}

func isValidUserRole(role string) bool {
	validRoles := map[string]bool{
		"resident":       true,
		"security_guard": true,
		"security_admin": true,
		"master_admin":   true,
	}

	return validRoles[role]
}

func isValidUserStatus(status string) bool {
	validStatuses := map[string]bool{
		"active":    true,
		"inactive":  true,
		"suspended": true,
	}

	return validStatuses[status]
}
