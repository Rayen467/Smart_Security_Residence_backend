package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"smart-security-residence-backend/internal/database"
	"smart-security-residence-backend/internal/models"
)

type SecurityReportHandler struct{}

type CreateSecurityReportRequest struct {
	Category     string `json:"category" binding:"required"`
	Title        string `json:"title" binding:"required"`
	Description  string `json:"description" binding:"required"`
	LocationText string `json:"location_text" binding:"required"`
	PhotoURL     string `json:"photo_url"`
	Priority     string `json:"priority"`
}

type UpdateSecurityReportStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

func NewSecurityReportHandler() SecurityReportHandler {
	return SecurityReportHandler{}
}

func (h SecurityReportHandler) CreateSecurityReport(c *gin.Context) {
	userID, ok := getUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "User ID tidak ditemukan di token",
		})
		return
	}

	var request CreateSecurityReportRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Data laporan tidak valid",
			"error":   err.Error(),
		})
		return
	}

	priority := request.Priority
	if priority == "" {
		priority = "medium"
	}

	if !isValidReportPriority(priority) {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Priority laporan tidak valid",
		})
		return
	}

	report := models.SecurityReport{
		UserID:       userID,
		Category:     request.Category,
		Title:        request.Title,
		Description:  request.Description,
		LocationText: request.LocationText,
		PhotoURL:     request.PhotoURL,
		Priority:     priority,
		Status:       "waiting",
	}

	if err := database.DB.Create(&report).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Gagal membuat laporan keamanan",
			"error":   err.Error(),
		})
		return
	}

	createAuditLog(
		userID,
		"CREATE_SECURITY_REPORT",
		"security_reports",
		"Warga membuat laporan keamanan",
		c.ClientIP(),
		c.Request.UserAgent(),
	)

	if err := database.DB.
		Preload("User").
		First(&report, report.ID).Error; err != nil {
		c.JSON(http.StatusCreated, gin.H{
			"success": true,
			"message": "Laporan keamanan berhasil dibuat",
			"data": gin.H{
				"security_report": report,
			},
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Laporan keamanan berhasil dibuat",
		"data": gin.H{
			"security_report": report,
		},
	})
}

func (h SecurityReportHandler) GetSecurityReports(c *gin.Context) {
	userID, ok := getUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "User ID tidak ditemukan di token",
		})
		return
	}

	role := getRoleFromContext(c)

	var reports []models.SecurityReport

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

	if category := c.Query("category"); category != "" {
		query = query.Where("category = ?", category)
	}

	if priority := c.Query("priority"); priority != "" {
		query = query.Where("priority = ?", priority)
	}

	if err := query.Find(&reports).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Gagal mengambil laporan keamanan",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Data laporan keamanan berhasil diambil",
		"data": gin.H{
			"security_reports": reports,
		},
	})
}

func (h SecurityReportHandler) GetSecurityReportByID(c *gin.Context) {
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
			"message": "ID laporan tidak valid",
		})
		return
	}

	var report models.SecurityReport

	if err := database.DB.
		Preload("User").
		Preload("AssignedSecurity").
		First(&report, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Laporan tidak ditemukan",
			"error":   err.Error(),
		})
		return
	}

	if role == "resident" && report.UserID != userID {
		c.JSON(http.StatusForbidden, gin.H{
			"success": false,
			"message": "Kamu tidak memiliki akses ke laporan ini",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Detail laporan berhasil diambil",
		"data": gin.H{
			"security_report": report,
		},
	})
}

func (h SecurityReportHandler) UpdateSecurityReportStatus(c *gin.Context) {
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
			"message": "ID laporan tidak valid",
		})
		return
	}

	var request UpdateSecurityReportStatusRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Status wajib dikirim",
			"error":   err.Error(),
		})
		return
	}

	if !isValidReportStatus(request.Status) {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Status laporan tidak valid",
		})
		return
	}

	var report models.SecurityReport

	if err := database.DB.First(&report, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Laporan tidak ditemukan",
			"error":   err.Error(),
		})
		return
	}

	now := time.Now()

	report.Status = request.Status

	switch request.Status {
	case "accepted":
		report.AssignedSecurityID = &userID
		report.HandledAt = &now
	case "in_progress":
		report.AssignedSecurityID = &userID
		report.HandledAt = &now
	case "completed":
		report.AssignedSecurityID = &userID
		report.CompletedAt = &now
	case "rejected":
		report.CompletedAt = &now
	}

	if err := database.DB.Save(&report).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Gagal update status laporan",
			"error":   err.Error(),
		})
		return
	}

	createAuditLog(
		userID,
		"UPDATE_SECURITY_REPORT_STATUS",
		"security_reports",
		"Status laporan diubah menjadi "+request.Status,
		c.ClientIP(),
		c.Request.UserAgent(),
	)

	if err := database.DB.
		Preload("User").
		Preload("AssignedSecurity").
		First(&report, report.ID).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "Status laporan berhasil diperbarui",
			"data": gin.H{
				"security_report": report,
			},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Status laporan berhasil diperbarui",
		"data": gin.H{
			"security_report": report,
		},
	})
}

func isValidReportStatus(status string) bool {
	validStatuses := map[string]bool{
		"waiting":     true,
		"accepted":    true,
		"in_progress": true,
		"completed":   true,
		"rejected":    true,
	}

	return validStatuses[status]
}

func isValidReportPriority(priority string) bool {
	validPriorities := map[string]bool{
		"low":      true,
		"medium":   true,
		"high":     true,
		"critical": true,
	}

	return validPriorities[priority]
}
