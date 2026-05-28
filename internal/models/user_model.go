package models

import "time"

type User struct {
	ID            uint       `gorm:"primaryKey" json:"id"`
	FirebaseUID   string     `gorm:"uniqueIndex;not null" json:"firebase_uid"`
	Name          string     `gorm:"not null" json:"name"`
	Email         string     `gorm:"uniqueIndex;not null" json:"email"`
	Phone         string     `json:"phone"`
	Role          string     `gorm:"not null;default:resident" json:"role"`
	Status        string     `gorm:"not null;default:active" json:"status"`
	Block         string     `json:"block"`
	HouseNumber   string     `json:"house_number"`
	EmailVerified bool       `gorm:"not null;default:false" json:"email_verified"`
	LastLoginAt   *time.Time `json:"last_login_at"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}
