package model

import "time"

type WeatherHistory struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	UserID      uint      `gorm:"not null;index:idx_user_city" json:"user_id"`
	City        string    `gorm:"size:100;not null;index:idx_user_city" json:"city"`
	Temperature float64   `gorm:"type:numeric(5,2)" json:"temperature"`
	Description string    `gorm:"type:text" json:"description"`
	RequestedAt time.Time `gorm:"autoCreateTime;index" json:"requested_at"`
}
