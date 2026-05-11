package model

import (
	"gorm.io/gorm"
	"time"
)

type User struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	Name         string         `gorm:"size:100;not null" json:"name" binding:"required"`
	Email        string         `gorm:"size:100;uniqueIndex;not null" json:"email" binding:"required,email"`
	Role         string         `gorm:"size:100;not null" json:"role" binding:"required"`
	PasswordHash string         `gorm:"size:255;not null" json:"-" binding:"required"`
	CreatedAt    time.Time      `json:"created_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

type UserCity struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	UserID   uint   `gorm:"index" json:"user_id"`
	CityName string `gorm:"size:100;index" json:"city_name" binding:"required"`
}

type UserContext struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
	Role  string `json:"role"`
}
