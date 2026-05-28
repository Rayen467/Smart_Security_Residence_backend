package models

import "time"

type CameraDevice struct {
	ID            uint   `gorm:"primaryKey" json:"id"`
	CameraCode    string `gorm:"uniqueIndex;not null" json:"camera_code"`
	CameraName    string `gorm:"not null" json:"camera_name"`
	DeviceName    string `json:"device_name"`
	DeviceType    string `gorm:"not null;default:smartphone_mockup_cctv" json:"device_type"`
	LocationText  string `gorm:"not null" json:"location_text"`
	Status        string `gorm:"not null;default:online" json:"status"`
	DetectionMode string `gorm:"not null;default:motion_detection" json:"detection_mode"`
	IsActive      bool   `gorm:"not null;default:true" json:"is_active"`

	DeviceKeyHash *string    `gorm:"uniqueIndex" json:"-"`
	StreamURL     string     `json:"stream_url"`
	SnapshotURL   string     `json:"snapshot_url"`
	LastSeenAt    *time.Time `json:"last_seen_at"`
	BatteryLevel  *int       `json:"battery_level"`

	CreatedBy uint      `gorm:"not null;index" json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Creator User `gorm:"foreignKey:CreatedBy" json:"creator,omitempty"`
}
