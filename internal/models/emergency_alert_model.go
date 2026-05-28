package models

import "time"

type EmergencyAlert struct {
	ID uint `gorm:"primaryKey" json:"id"`

	UserID        uint     `gorm:"not null;index" json:"user_id"`
	EmergencyType string   `gorm:"not null" json:"emergency_type"`
	Message       string   `gorm:"type:text" json:"message"`
	LocationText  string   `gorm:"not null" json:"location_text"`
	Latitude      *float64 `json:"latitude"`
	Longitude     *float64 `json:"longitude"`

	Priority string `gorm:"not null;default:critical" json:"priority"`
	Status   string `gorm:"not null;default:waiting" json:"status"`

	AssignedSecurityID *uint      `gorm:"index" json:"assigned_security_id"`
	AcceptedAt         *time.Time `json:"accepted_at"`
	CompletedAt        *time.Time `json:"completed_at"`
	CancelledAt        *time.Time `json:"cancelled_at"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User             User  `gorm:"foreignKey:UserID" json:"user,omitempty"`
	AssignedSecurity *User `gorm:"foreignKey:AssignedSecurityID" json:"assigned_security,omitempty"`
}
