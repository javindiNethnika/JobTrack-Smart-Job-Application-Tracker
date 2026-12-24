package models

import "time"

type User struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Name         string    `json:"name"`
	Email        string    `gorm:"uniqueIndex;not null" json:"email"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

type Application struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"index;not null" json:"-"`
	Company   string    `gorm:"not null" json:"company"`
	Role      string    `gorm:"not null" json:"role"`
	Status    string    `gorm:"not null;default:Applied" json:"status"`
	JobURL    string    `json:"job_url"`
	Notes     string    `json:"notes"`
	AppliedAt time.Time `json:"applied_at"`
	CreatedAt time.Time `json:"created_at"`
}
