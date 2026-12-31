package models

import "time"

type Reminder struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Message   string    `json:"message" gorm:"not null"`
	FireAt    time.Time `json:"fire_at" gorm:"not null;index"`
	Sent      bool      `json:"sent" gorm:"default:false;index"`
	CreatedAt time.Time `json:"created_at"`
}
