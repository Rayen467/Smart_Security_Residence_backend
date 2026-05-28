package handlers

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"smart-security-residence-backend/internal/config"
	"smart-security-residence-backend/internal/database"
	"smart-security-residence-backend/internal/models"
	"smart-security-residence-backend/internal/services"
	"smart-security-residence-backend/internal/utils"
)

type AuthHandler struct {
	Config config.Config
}

type VerifyTokenRequest struct {
	FirebaseToken string `json:"firebase_token" binding:"required"`

	Name        string `json:"name"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
	Block       string `json:"block"`
	HouseNumber string `json:"house_number"`
}

type ResolveLoginRequest struct {
	Identifier string `json:"identifier" binding:"required"`
}

type DevLoginRequest struct {
	Identifier string `json:"identifier" binding:"required"`
}

func NewAuthHandler(cfg config.Config) AuthHandler {
	return AuthHandler{
		Config: cfg,
	}
}

func (h AuthHandler) VerifyToken(c *gin.Context) {
	var request VerifyTokenRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "firebase_token wajib dikirim",
			"error":   err.Error(),
		})
		return
	}

	verifiedToken, err := services.VerifyIDToken(request.FirebaseToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Firebase token tidak valid",
			"error":   err.Error(),
		})
		return
	}

	firebaseUID := verifiedToken.UID

	email := getStringClaim(verifiedToken.Claims, "email")
	emailVerified := getBoolClaim(verifiedToken.Claims, "email_verified")

	if !emailVerified {
		c.JSON(http.StatusForbidden, gin.H{
			"success": false,
			"message": "Email belum diverifikasi",
		})
		return
	}

	if request.Email != "" {
		email = request.Email
	}

	name := request.Name
	if name == "" {
		name = getStringClaim(verifiedToken.Claims, "name")
	}

	if name == "" {
		name = email
	}

	var user models.User

	err = database.DB.
		Where("firebase_uid = ?", firebaseUID).
		First(&user).Error

	now := time.Now()

	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Gagal mencari user di database",
				"error":   err.Error(),
			})
			return
		}

		user = models.User{
			FirebaseUID:   firebaseUID,
			Name:          name,
			Email:         email,
			Phone:         request.Phone,
			Role:          "resident",
			Status:        "active",
			Block:         request.Block,
			HouseNumber:   request.HouseNumber,
			EmailVerified: emailVerified,
			LastLoginAt:   &now,
		}

		if err := database.DB.Create(&user).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Gagal membuat user baru",
				"error":   err.Error(),
			})
			return
		}
	} else {
		user.LastLoginAt = &now
		user.EmailVerified = emailVerified

		if user.Email == "" {
			user.Email = email
		}

		if user.Name == "" {
			user.Name = name
		}

		if err := database.DB.Save(&user).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Gagal update data login user",
				"error":   err.Error(),
			})
			return
		}
	}

	accessToken, err := utils.GenerateAccessToken(user, h.Config)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Gagal membuat access token",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Token berhasil diverifikasi",
		"data": gin.H{
			"access_token": accessToken,
			"token_type":   "Bearer",
			"expires_in":   h.Config.JWTExpiresHour * 3600,
			"user": gin.H{
				"id":             user.ID,
				"firebase_uid":   user.FirebaseUID,
				"name":           user.Name,
				"email":          user.Email,
				"phone":          user.Phone,
				"role":           user.Role,
				"status":         user.Status,
				"block":          user.Block,
				"house_number":   user.HouseNumber,
				"email_verified": user.EmailVerified,
				"created_at":     user.CreatedAt,
			},
		},
	})
}

func (h AuthHandler) Me(c *gin.Context) {
	userIDValue, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "User ID tidak ditemukan di token",
		})
		return
	}

	userID, ok := userIDValue.(uint)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Format user ID tidak valid",
		})
		return
	}

	var user models.User

	if err := database.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "User tidak ditemukan",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Data user berhasil diambil",
		"data": gin.H{
			"user": gin.H{
				"id":             user.ID,
				"firebase_uid":   user.FirebaseUID,
				"name":           user.Name,
				"email":          user.Email,
				"phone":          user.Phone,
				"role":           user.Role,
				"status":         user.Status,
				"block":          user.Block,
				"house_number":   user.HouseNumber,
				"email_verified": user.EmailVerified,
				"last_login_at":  user.LastLoginAt,
				"created_at":     user.CreatedAt,
				"updated_at":     user.UpdatedAt,
			},
		},
	})
}

func (h AuthHandler) ResolveLogin(c *gin.Context) {
	var request ResolveLoginRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Email atau nama wajib diisi",
			"error":   err.Error(),
		})
		return
	}

	identifier := strings.TrimSpace(request.Identifier)

	if identifier == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Email atau nama wajib diisi",
		})
		return
	}

	var user models.User

	err := database.DB.
		Where("LOWER(email) = LOWER(?) OR LOWER(name) = LOWER(?)", identifier, identifier).
		First(&user).Error

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Akun tidak ditemukan. Periksa email/nama atau daftar terlebih dahulu.",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Akun ditemukan",
		"data": gin.H{
			"email": user.Email,
		},
	})
}

func (h AuthHandler) DevLogin(c *gin.Context) {
	var request DevLoginRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Email atau nama wajib diisi",
			"error":   err.Error(),
		})
		return
	}

	identifier := strings.TrimSpace(request.Identifier)

	if identifier == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Email atau nama wajib diisi",
		})
		return
	}

	var user models.User

	err := database.DB.
		Where("LOWER(email) = LOWER(?) OR LOWER(name) = LOWER(?)", identifier, identifier).
		First(&user).Error

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "User tidak ditemukan di database",
			"error":   err.Error(),
		})
		return
	}

	accessToken, err := utils.GenerateAccessToken(user, h.Config)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Gagal membuat access token",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Dev login berhasil",
		"data": gin.H{
			"access_token": accessToken,
			"token_type":   "Bearer",
			"user": gin.H{
				"id":             user.ID,
				"firebase_uid":   user.FirebaseUID,
				"name":           user.Name,
				"email":          user.Email,
				"phone":          user.Phone,
				"role":           user.Role,
				"status":         user.Status,
				"block":          user.Block,
				"house_number":   user.HouseNumber,
				"email_verified": user.EmailVerified,
			},
		},
	})
}

func getStringClaim(claims map[string]interface{}, key string) string {
	value, ok := claims[key]
	if !ok || value == nil {
		return ""
	}

	strValue, ok := value.(string)
	if !ok {
		return ""
	}

	return strValue
}

func getBoolClaim(claims map[string]interface{}, key string) bool {
	value, ok := claims[key]
	if !ok || value == nil {
		return false
	}

	boolValue, ok := value.(bool)
	if !ok {
		return false
	}

	return boolValue
}
