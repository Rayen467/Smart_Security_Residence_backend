package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"smart-security-residence-backend/internal/database"
	"smart-security-residence-backend/internal/models"
	"smart-security-residence-backend/internal/utils"
)

type CameraDeviceHandler struct{}

type CreateCameraDeviceRequest struct {
	CameraCode    string `json:"camera_code"`
	CameraName    string `json:"camera_name" binding:"required"`
	DeviceName    string `json:"device_name"`
	DeviceType    string `json:"device_type"`
	LocationText  string `json:"location_text" binding:"required"`
	Status        string `json:"status"`
	DetectionMode string `json:"detection_mode"`
	IsActive      *bool  `json:"is_active"`
}

type UpdateCameraDeviceRequest struct {
	CameraName    string `json:"camera_name"`
	DeviceName    string `json:"device_name"`
	DeviceType    string `json:"device_type"`
	LocationText  string `json:"location_text"`
	DetectionMode string `json:"detection_mode"`
	IsActive      *bool  `json:"is_active"`
}

type UpdateCameraDeviceStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

func NewCameraDeviceHandler() CameraDeviceHandler {
	return CameraDeviceHandler{}
}

func (h CameraDeviceHandler) CreateCameraDevice(c *gin.Context) {
	userID, ok := getUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "User ID tidak ditemukan di token",
		})
		return
	}

	var request CreateCameraDeviceRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Data CCTV tidak valid",
			"error":   err.Error(),
		})
		return
	}

	cameraCode := strings.TrimSpace(request.CameraCode)
	if cameraCode == "" {
		cameraCode = generateCameraCode()
	}

	deviceType := strings.TrimSpace(request.DeviceType)
	if deviceType == "" {
		deviceType = "smartphone_mockup_cctv"
	}

	status := strings.TrimSpace(request.Status)
	if status == "" {
		status = "online"
	}

	detectionMode := strings.TrimSpace(request.DetectionMode)
	if detectionMode == "" {
		detectionMode = "motion_detection"
	}

	if !isValidCameraStatus(status) {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Status CCTV tidak valid",
		})
		return
	}

	if !isValidDetectionMode(detectionMode) {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Detection mode tidak valid",
		})
		return
	}

	isActive := true
	if request.IsActive != nil {
		isActive = *request.IsActive
	}

	deviceKey, err := utils.GenerateDeviceKey()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Gagal membuat device key",
			"error":   err.Error(),
		})
		return
	}

	deviceKeyHash := utils.HashDeviceKey(deviceKey)

	camera := models.CameraDevice{
		CameraCode:    cameraCode,
		CameraName:    request.CameraName,
		DeviceName:    request.DeviceName,
		DeviceType:    deviceType,
		LocationText:  request.LocationText,
		Status:        status,
		DetectionMode: detectionMode,
		IsActive:      isActive,
		DeviceKeyHash: &deviceKeyHash,
		CreatedBy:     userID,
	}

	if err := database.DB.Create(&camera).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Gagal membuat data CCTV",
			"error":   err.Error(),
		})
		return
	}

	createAuditLog(
		userID,
		"CREATE_CAMERA_DEVICE",
		"camera_devices",
		"CCTV "+camera.CameraCode+" berhasil dibuat",
		c.ClientIP(),
		c.Request.UserAgent(),
	)

	if err := database.DB.
		Preload("Creator").
		First(&camera, camera.ID).Error; err != nil {
		c.JSON(http.StatusCreated, gin.H{
			"success": true,
			"message": "Data CCTV berhasil dibuat",
			"data": gin.H{
				"camera_device": camera,
				"device_key":    deviceKey,
			},
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Data CCTV berhasil dibuat",
		"data": gin.H{
			"camera_device": camera,
			"device_key":    deviceKey,
		},
	})
}

func (h CameraDeviceHandler) GetCameraDevices(c *gin.Context) {
	var cameras []models.CameraDevice

	query := database.DB.
		Preload("Creator").
		Order("created_at DESC")

	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}

	if active := c.Query("is_active"); active != "" {
		if active == "true" {
			query = query.Where("is_active = ?", true)
		}

		if active == "false" {
			query = query.Where("is_active = ?", false)
		}
	}

	if search := strings.TrimSpace(c.Query("search")); search != "" {
		searchKeyword := "%" + strings.ToLower(search) + "%"

		query = query.Where(
			"LOWER(camera_code) LIKE ? OR LOWER(camera_name) LIKE ? OR LOWER(location_text) LIKE ? OR LOWER(device_name) LIKE ?",
			searchKeyword,
			searchKeyword,
			searchKeyword,
			searchKeyword,
		)
	}

	if err := query.Find(&cameras).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Gagal mengambil data CCTV",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Data CCTV berhasil diambil",
		"data": gin.H{
			"camera_devices": cameras,
		},
	})
}

func (h CameraDeviceHandler) GetCameraDeviceByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "ID CCTV tidak valid",
		})
		return
	}

	var camera models.CameraDevice

	if err := database.DB.
		Preload("Creator").
		First(&camera, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Data CCTV tidak ditemukan",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Detail CCTV berhasil diambil",
		"data": gin.H{
			"camera_device": camera,
		},
	})
}

func (h CameraDeviceHandler) UpdateCameraDevice(c *gin.Context) {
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
			"message": "ID CCTV tidak valid",
		})
		return
	}

	var request UpdateCameraDeviceRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Data CCTV tidak valid",
			"error":   err.Error(),
		})
		return
	}

	var camera models.CameraDevice

	if err := database.DB.First(&camera, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Data CCTV tidak ditemukan",
			"error":   err.Error(),
		})
		return
	}

	if strings.TrimSpace(request.CameraName) != "" {
		camera.CameraName = request.CameraName
	}

	if strings.TrimSpace(request.DeviceName) != "" {
		camera.DeviceName = request.DeviceName
	}

	if strings.TrimSpace(request.DeviceType) != "" {
		camera.DeviceType = request.DeviceType
	}

	if strings.TrimSpace(request.LocationText) != "" {
		camera.LocationText = request.LocationText
	}

	if strings.TrimSpace(request.DetectionMode) != "" {
		if !isValidDetectionMode(request.DetectionMode) {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "Detection mode tidak valid",
			})
			return
		}

		camera.DetectionMode = request.DetectionMode
	}

	if request.IsActive != nil {
		camera.IsActive = *request.IsActive
	}

	if err := database.DB.Save(&camera).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Gagal update data CCTV",
			"error":   err.Error(),
		})
		return
	}

	createAuditLog(
		userID,
		"UPDATE_CAMERA_DEVICE",
		"camera_devices",
		"CCTV "+camera.CameraCode+" berhasil diperbarui",
		c.ClientIP(),
		c.Request.UserAgent(),
	)

	if err := database.DB.
		Preload("Creator").
		First(&camera, camera.ID).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "Data CCTV berhasil diperbarui",
			"data": gin.H{
				"camera_device": camera,
			},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Data CCTV berhasil diperbarui",
		"data": gin.H{
			"camera_device": camera,
		},
	})
}

func (h CameraDeviceHandler) UpdateCameraDeviceStatus(c *gin.Context) {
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
			"message": "ID CCTV tidak valid",
		})
		return
	}

	var request UpdateCameraDeviceStatusRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Status wajib dikirim",
			"error":   err.Error(),
		})
		return
	}

	if !isValidCameraStatus(request.Status) {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Status CCTV tidak valid",
		})
		return
	}

	var camera models.CameraDevice

	if err := database.DB.First(&camera, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Data CCTV tidak ditemukan",
			"error":   err.Error(),
		})
		return
	}

	camera.Status = request.Status

	if request.Status == "offline" || request.Status == "maintenance" {
		camera.IsActive = false
	}

	if request.Status == "online" {
		camera.IsActive = true
	}

	if err := database.DB.Save(&camera).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Gagal update status CCTV",
			"error":   err.Error(),
		})
		return
	}

	createAuditLog(
		userID,
		"UPDATE_CAMERA_STATUS",
		"camera_devices",
		"Status CCTV "+camera.CameraCode+" diubah menjadi "+request.Status,
		c.ClientIP(),
		c.Request.UserAgent(),
	)

	if err := database.DB.
		Preload("Creator").
		First(&camera, camera.ID).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "Status CCTV berhasil diperbarui",
			"data": gin.H{
				"camera_device": camera,
			},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Status CCTV berhasil diperbarui",
		"data": gin.H{
			"camera_device": camera,
		},
	})
}

func generateCameraCode() string {
	return fmt.Sprintf("CAM-%d", time.Now().UnixNano())
}

func isValidCameraStatus(status string) bool {
	validStatuses := map[string]bool{
		"online":      true,
		"offline":     true,
		"maintenance": true,
	}

	return validStatuses[status]
}

func isValidDetectionMode(mode string) bool {
	validModes := map[string]bool{
		"motion_detection":  true,
		"manual_monitoring": true,
		"hybrid":            true,
	}

	return validModes[mode]
}
func (h CameraDeviceHandler) RegenerateCameraDeviceKey(c *gin.Context) {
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
			"message": "ID CCTV tidak valid",
		})
		return
	}

	var camera models.CameraDevice

	if err := database.DB.First(&camera, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Data CCTV tidak ditemukan",
			"error":   err.Error(),
		})
		return
	}

	deviceKey, err := utils.GenerateDeviceKey()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Gagal membuat device key baru",
			"error":   err.Error(),
		})
		return
	}

	deviceKeyHash := utils.HashDeviceKey(deviceKey)

	camera.DeviceKeyHash = &deviceKeyHash

	if err := database.DB.Save(&camera).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Gagal menyimpan device key baru",
			"error":   err.Error(),
		})
		return
	}

	createAuditLog(
		userID,
		"REGENERATE_CAMERA_DEVICE_KEY",
		"camera_devices",
		"Device key CCTV "+camera.CameraCode+" dibuat ulang",
		c.ClientIP(),
		c.Request.UserAgent(),
	)

	if err := database.DB.
		Preload("Creator").
		First(&camera, camera.ID).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "Device key CCTV berhasil dibuat ulang",
			"data": gin.H{
				"camera_device": camera,
				"device_key":    deviceKey,
			},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Device key CCTV berhasil dibuat ulang",
		"data": gin.H{
			"camera_device": camera,
			"device_key":    deviceKey,
		},
	})
}

func (h CameraEventHandler) CreateCameraEventFromDevice(c *gin.Context) {
	deviceKey := strings.TrimSpace(c.GetHeader("X-Device-Key"))

	if deviceKey == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "X-Device-Key wajib dikirim",
		})
		return
	}

	deviceKeyHash := utils.HashDeviceKey(deviceKey)

	var camera models.CameraDevice

	if err := database.DB.
		Where("device_key_hash = ?", deviceKeyHash).
		First(&camera).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Device key tidak valid",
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

	if camera.Status != "online" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Camera device tidak dalam status online",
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

	now := time.Now()
	detectedAt := now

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

	camera.LastSeenAt = &now

	if err := database.DB.Save(&camera).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Gagal update last seen camera device",
			"error":   err.Error(),
		})
		return
	}

	event := models.CameraEvent{
		CameraID:       camera.ID,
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
			"message": "Gagal membuat camera event dari device",
			"error":   err.Error(),
		})
		return
	}

	systemLog := models.AuditLog{
		Action:      "DEVICE_CREATE_CAMERA_EVENT",
		Module:      "camera_events",
		Description: "Device " + camera.CameraCode + " mengirim camera event",
		IPAddress:   c.ClientIP(),
		UserAgent:   c.Request.UserAgent(),
	}

	database.DB.Create(&systemLog)

	if err := database.DB.
		Preload("Camera").
		Preload("Verifier").
		First(&event, event.ID).Error; err != nil {
		c.JSON(http.StatusCreated, gin.H{
			"success": true,
			"message": "Camera event dari device berhasil dibuat",
			"data": gin.H{
				"camera_event": event,
			},
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Camera event dari device berhasil dibuat",
		"data": gin.H{
			"camera_event": event,
		},
	})
}
