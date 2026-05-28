package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"smart-security-residence-backend/internal/database"
	"smart-security-residence-backend/internal/models"
)

type CameraEventHandler struct{}

type CreateCameraEventRequest struct {
	CameraID       uint     `json:"camera_id"`
	EventType      string   `json:"event_type"`
	DetectedObject string   `json:"detected_object"`
	Confidence     *float64 `json:"confidence"`
	Priority       string   `json:"priority"`
	LocationText   string   `json:"location_text"`
	SnapshotURL    string   `json:"snapshot_url"`
	DetectedAt     string   `json:"detected_at"`
}

type VerifyCameraEventRequest struct {
	Status string `json:"status" binding:"required"`
}

func NewCameraEventHandler() CameraEventHandler {
	return CameraEventHandler{}
}

func (h CameraEventHandler) CreateCameraEvent(c *gin.Context) {
	userID, ok := getUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "User ID tidak ditemukan di token",
		})
		return
	}

	var request CreateCameraEventRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Data camera event tidak valid",
			"error":   err.Error(),
		})
		return
	}

	if request.CameraID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "camera_id wajib dikirim",
		})
		return
	}

	var camera models.CameraDevice

	if err := database.DB.First(&camera, request.CameraID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Camera device tidak ditemukan",
			"error":   err.Error(),
		})
		return
	}

	if !camera.IsActive {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Camera device sedang tidak aktif",
		})
		return
	}

	eventType := strings.TrimSpace(request.EventType)
	if eventType == "" {
		eventType = "motion_detected"
	}

	if !isValidCameraEventType(eventType) {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Event type tidak valid",
		})
		return
	}

	priority := strings.TrimSpace(request.Priority)
	if priority == "" {
		priority = "medium"
	}

	if !isValidCameraEventPriority(priority) {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Priority tidak valid",
		})
		return
	}

	if request.Confidence != nil {
		if *request.Confidence < 0 || *request.Confidence > 1 {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "Confidence harus di antara 0 sampai 1",
			})
			return
		}
	}

	locationText := strings.TrimSpace(request.LocationText)
	if locationText == "" {
		locationText = camera.LocationText
	}

	detectedAt := time.Now()

	if strings.TrimSpace(request.DetectedAt) != "" {
		parsedTime, err := time.Parse(time.RFC3339, request.DetectedAt)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "Format detected_at harus RFC3339, contoh: 2026-05-26T10:00:00Z",
			})
			return
		}

		detectedAt = parsedTime
	}

	event := models.CameraEvent{
		CameraID:       request.CameraID,
		EventType:      eventType,
		DetectedObject: request.DetectedObject,
		Confidence:     request.Confidence,
		Priority:       priority,
		Status:         "waiting_verification",
		LocationText:   locationText,
		SnapshotURL:    request.SnapshotURL,
		DetectedAt:     detectedAt,
	}

	if err := database.DB.Create(&event).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Gagal membuat camera event",
			"error":   err.Error(),
		})
		return
	}

	createAuditLog(
		userID,
		"CREATE_CAMERA_EVENT",
		"camera_events",
		"Camera event dibuat dari "+camera.CameraCode,
		c.ClientIP(),
		c.Request.UserAgent(),
	)

	if err := database.DB.
		Preload("Camera").
		Preload("Verifier").
		First(&event, event.ID).Error; err != nil {
		c.JSON(http.StatusCreated, gin.H{
			"success": true,
			"message": "Camera event berhasil dibuat",
			"data": gin.H{
				"camera_event": event,
			},
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Camera event berhasil dibuat",
		"data": gin.H{
			"camera_event": event,
		},
	})
}

func (h CameraEventHandler) GetCameraEvents(c *gin.Context) {
	var events []models.CameraEvent

	query := database.DB.
		Preload("Camera").
		Preload("Verifier").
		Order("detected_at DESC")

	if cameraID := c.Query("camera_id"); cameraID != "" {
		query = query.Where("camera_id = ?", cameraID)
	}

	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}

	if eventType := c.Query("event_type"); eventType != "" {
		query = query.Where("event_type = ?", eventType)
	}

	if priority := c.Query("priority"); priority != "" {
		query = query.Where("priority = ?", priority)
	}

	if err := query.Find(&events).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Gagal mengambil camera events",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Camera events berhasil diambil",
		"data": gin.H{
			"camera_events": events,
		},
	})
}

func (h CameraEventHandler) GetCameraEventByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "ID camera event tidak valid",
		})
		return
	}

	var event models.CameraEvent

	if err := database.DB.
		Preload("Camera").
		Preload("Verifier").
		First(&event, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Camera event tidak ditemukan",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Detail camera event berhasil diambil",
		"data": gin.H{
			"camera_event": event,
		},
	})
}

func (h CameraEventHandler) VerifyCameraEvent(c *gin.Context) {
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
			"message": "ID camera event tidak valid",
		})
		return
	}

	var request VerifyCameraEventRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Status wajib dikirim",
			"error":   err.Error(),
		})
		return
	}

	if !isValidCameraEventStatus(request.Status) {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Status camera event tidak valid",
		})
		return
	}

	var event models.CameraEvent

	if err := database.DB.First(&event, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Camera event tidak ditemukan",
			"error":   err.Error(),
		})
		return
	}

	now := time.Now()

	event.Status = request.Status
	event.VerifiedBy = &userID
	event.VerifiedAt = &now

	if err := database.DB.Save(&event).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Gagal verifikasi camera event",
			"error":   err.Error(),
		})
		return
	}

	createAuditLog(
		userID,
		"VERIFY_CAMERA_EVENT",
		"camera_events",
		"Camera event diverifikasi menjadi "+request.Status,
		c.ClientIP(),
		c.Request.UserAgent(),
	)

	if err := database.DB.
		Preload("Camera").
		Preload("Verifier").
		First(&event, event.ID).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "Camera event berhasil diverifikasi",
			"data": gin.H{
				"camera_event": event,
			},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Camera event berhasil diverifikasi",
		"data": gin.H{
			"camera_event": event,
		},
	})
}

func isValidCameraEventType(eventType string) bool {
	validTypes := map[string]bool{
		"motion_detected": true,
		"person_detected": true,
		"object_detected": true,
		"manual_snapshot": true,
	}

	return validTypes[eventType]
}

func isValidCameraEventPriority(priority string) bool {
	validPriorities := map[string]bool{
		"low":      true,
		"medium":   true,
		"high":     true,
		"critical": true,
	}

	return validPriorities[priority]
}

func isValidCameraEventStatus(status string) bool {
	validStatuses := map[string]bool{
		"waiting_verification": true,
		"verified":             true,
		"false_alarm":          true,
		"resolved":             true,
	}

	return validStatuses[status]
}
