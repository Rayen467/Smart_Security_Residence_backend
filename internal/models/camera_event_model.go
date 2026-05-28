package models

import "time"

type CameraEvent struct {
	ID             uint       `gorm:"primaryKey" json:"id"`
	CameraID       uint       `gorm:"not null;index" json:"camera_id"`
	EventType      string     `gorm:"not null" json:"event_type"`
	DetectedObject string     `json:"detected_object"`
	Confidence     *float64   `json:"confidence"`
	Priority       string     `gorm:"not null;default:medium" json:"priority"`
	Status         string     `gorm:"not null;default:waiting_verification" json:"status"`
	LocationText   string     `gorm:"not null" json:"location_text"`
	SnapshotURL    string     `json:"snapshot_url"`
	DetectedAt     time.Time  `gorm:"not null" json:"detected_at"`
	VerifiedBy     *uint      `json:"verified_by"`
	VerifiedAt     *time.Time `json:"verified_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`

	Camera   CameraDevice `gorm:"foreignKey:CameraID" json:"camera,omitempty"`
	Verifier *User        `gorm:"foreignKey:VerifiedBy" json:"verifier,omitempty"`
}
