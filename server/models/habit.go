package models

import "time"

type HabitLog struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	HabitType string    `json:"habit_type" gorm:"size:20;not null;index"`
	LoggedAt  time.Time `json:"logged_at" gorm:"not null;index"`
	Note      string    `json:"note"`
}
