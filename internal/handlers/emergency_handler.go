package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"smart-security-residence-backend/internal/database"
	"smart-security-residence-backend/internal/models"
)

type EmergencyHandler struct{}

type CreateEmergencyRequest struct {
	EmergencyType string   `json:"emergency_type" binding:"required"`
	Message       string   `json:"message"`
	LocationText  string   `json:"location_text" binding:"required"`
	Latitude      *float64 `json:"latitude"`
	Longitude     *float64 `json:"longitude"`
}

type UpdateEmergencyStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

func NewEmergencyHandler() EmergencyHandler {
	return EmergencyHandler{}
}

func (h EmergencyHandler) CreateEmergencyAlert(c *gin.Context) {
	userID, ok := getUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "User ID tidak ditemukan di token",
		})
		return
	}

	var request CreateEmergencyRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Data SOS tidak valid",
			"error":   err.Error(),
		})
		return
	}

	alert := models.EmergencyAlert{
		UserID:        userID,
		EmergencyType: request.EmergencyType,
		Message:       request.Message,
		LocationText:  request.LocationText,
		Latitude:      request.Latitude,
		Longitude:     request.Longitude,
		Priority:      "critical",
		Status:        "waiting",
	}

	if err := database.DB.Create(&alert).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Gagal membuat SOS darurat",
			"error":   err.Error(),
		})
		return
	}

	createAuditLog(
		userID,
		"CREATE_EMERGENCY_ALERT",
		"emergency_alerts",
		"Warga mengirim SOS darurat",
		c.ClientIP(),
		c.Request.UserAgent(),
	)

	if err := database.DB.
		Preload("User").
		First(&alert, alert.ID).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "SOS darurat berhasil dikirim",
			"data": gin.H{
				"emergency_alert": alert,
			},
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "SOS darurat berhasil dikirim",
		"data": gin.H{
			"emergency_alert": alert,
		},
	})
}

func (h EmergencyHandler) GetEmergencyAlerts(c *gin.Context) {
	userID, ok := getUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "User ID tidak ditemukan di token",
		})
		return
	}

	role := getRoleFromContext(c)

	var alerts []models.EmergencyAlert

	query := database.DB.
		Preload("User").
		Preload("AssignedSecurity").
		Order("created_at DESC")

	if role == "resident" {
		query = query.Where("user_id = ?", userID)
	}

	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}

	if emergencyType := c.Query("type"); emergencyType != "" {
		query = query.Where("emergency_type = ?", emergencyType)
	}

	if err := query.Find(&alerts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Gagal mengambil data SOS",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Data SOS berhasil diambil",
		"data": gin.H{
			"emergency_alerts": alerts,
		},
	})
}

func (h EmergencyHandler) GetEmergencyAlertByID(c *gin.Context) {
	userID, ok := getUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "User ID tidak ditemukan di token",
		})
		return
	}

	role := getRoleFromContext(c)

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "ID SOS tidak valid",
		})
		return
	}

	var alert models.EmergencyAlert

	if err := database.DB.
		Preload("User").
		Preload("AssignedSecurity").
		First(&alert, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Data SOS tidak ditemukan",
			"error":   err.Error(),
		})
		return
	}

	if role == "resident" && alert.UserID != userID {
		c.JSON(http.StatusForbidden, gin.H{
			"success": false,
			"message": "Kamu tidak memiliki akses ke data SOS ini",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Detail SOS berhasil diambil",
		"data": gin.H{
			"emergency_alert": alert,
		},
	})
}

func (h EmergencyHandler) UpdateEmergencyStatus(c *gin.Context) {
	userID, ok := getUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "User ID tidak ditemukan di token",
		})
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "ID SOS tidak valid",
		})
		return
	}

	var request UpdateEmergencyStatusRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Status wajib dikirim",
			"error":   err.Error(),
		})
		return
	}

	if !isValidEmergencyStatus(request.Status) {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Status SOS tidak valid",
		})
		return
	}

	var alert models.EmergencyAlert

	if err := database.DB.First(&alert, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Data SOS tidak ditemukan",
			"error":   err.Error(),
		})
		return
	}

	now := time.Now()

	alert.Status = request.Status

	switch request.Status {
	case "accepted":
		alert.AssignedSecurityID = &userID
		alert.AcceptedAt = &now
	case "in_progress":
		alert.AssignedSecurityID = &userID
	case "completed":
		alert.AssignedSecurityID = &userID
		alert.CompletedAt = &now
	case "cancelled":
		alert.CancelledAt = &now
	case "false_alarm":
		alert.AssignedSecurityID = &userID
		alert.CompletedAt = &now
	}

	if err := database.DB.Save(&alert).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Gagal update status SOS",
			"error":   err.Error(),
		})
		return
	}

	createAuditLog(
		userID,
		"UPDATE_EMERGENCY_STATUS",
		"emergency_alerts",
		"Status SOS diubah menjadi "+request.Status,
		c.ClientIP(),
		c.Request.UserAgent(),
	)

	if err := database.DB.
		Preload("User").
		Preload("AssignedSecurity").
		First(&alert, alert.ID).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "Status SOS berhasil diperbarui",
			"data": gin.H{
				"emergency_alert": alert,
			},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Status SOS berhasil diperbarui",
		"data": gin.H{
			"emergency_alert": alert,
		},
	})
}

func isValidEmergencyStatus(status string) bool {
	validStatuses := map[string]bool{
		"waiting":     true,
		"accepted":    true,
		"in_progress": true,
		"completed":   true,
		"cancelled":   true,
		"false_alarm": true,
	}

	return validStatuses[status]
}

func getUserIDFromContext(c *gin.Context) (uint, bool) {
	value, exists := c.Get("user_id")
	if !exists {
		return 0, false
	}

	userID, ok := value.(uint)
	return userID, ok
}

func getRoleFromContext(c *gin.Context) string {
	value, exists := c.Get("role")
	if !exists {
		return ""
	}

	role, ok := value.(string)
	if !ok {
		return ""
	}

	return role
}

func createAuditLog(
	userID uint,
	action string,
	module string,
	description string,
	ipAddress string,
	userAgent string,
) {
	log := models.AuditLog{
		UserID:      &userID,
		Action:      action,
		Module:      module,
		Description: description,
		IPAddress:   ipAddress,
		UserAgent:   userAgent,
	}

	database.DB.Create(&log)
}
