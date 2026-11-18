package models

import "time"

type WellbeingLog struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	Source      string    `json:"source" gorm:"size:20;not null;uniqueIndex:idx_hourly_record"`
	DomainOrApp string    `json:"domain_or_app" gorm:"not null;uniqueIndex:idx_hourly_record"`
	Date        string    `json:"date" gorm:"size:10;not null;uniqueIndex:idx_hourly_record"`
	Hour        int       `json:"hour" gorm:"not null;uniqueIndex:idx_hourly_record"`
	DurationSec int       `json:"duration_sec" gorm:"not null"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
