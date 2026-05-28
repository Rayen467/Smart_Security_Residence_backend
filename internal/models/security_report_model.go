package models

import "time"

type SecurityReport struct {
	ID                 uint       `gorm:"primaryKey" json:"id"`
	UserID             uint       `gorm:"not null;index" json:"user_id"`
	Category           string     `gorm:"not null" json:"category"`
	Title              string     `gorm:"not null" json:"title"`
	Description        string     `gorm:"type:text;not null" json:"description"`
	LocationText       string     `gorm:"not null" json:"location_text"`
	PhotoURL           string     `json:"photo_url"`
	Priority           string     `gorm:"not null;default:medium" json:"priority"`
	Status             string     `gorm:"not null;default:waiting" json:"status"`
	AssignedSecurityID *uint      `json:"assigned_security_id"`
	HandledAt          *time.Time `json:"handled_at"`
	CompletedAt        *time.Time `json:"completed_at"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`

	User             User  `gorm:"foreignKey:UserID" json:"user,omitempty"`
	AssignedSecurity *User `gorm:"foreignKey:AssignedSecurityID" json:"assigned_security,omitempty"`
}
