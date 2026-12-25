package handlers

import (
	"meapi/server/database"
	"meapi/server/models"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type SyncBrowserPayload struct {
	Logs []struct {
		Domain      string `json:"domain" binding:"required"`
		Date        string `json:"date" binding:"required"`
		Hour        int    `json:"hour"`
		DurationSec int    `json:"duration_sec" binding:"required"`
	} `json:"logs" binding:"required"`
}

func SyncBrowserTime(c *gin.Context) {
	var payload SyncBrowserPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tx := database.DB.Begin()

	for _, item := range payload.Logs {
		if item.Hour < 0 || item.Hour > 23 || item.DurationSec <= 0 {
			continue
		}

		duration := item.DurationSec
		if duration > 3600 {
			duration = 3600
		}

		log := models.WellbeingLog{
			Source:      "firefox",
			DomainOrApp: item.Domain,
			Date:        item.Date,
			Hour:        item.Hour,
			DurationSec: duration,
		}

		err := tx.Clauses(clause.OnConflict{
			Columns: []clause.Column{
				{Name: "source"},
				{Name: "domain_or_app"},
				{Name: "date"},
				{Name: "hour"},
			},
			DoUpdates: clause.Assignments(map[string]interface{}{
				"duration_sec": gorm.Expr("GREATEST(wellbeing_logs.duration_sec, EXCLUDED.duration_sec)"),
			}),
		}).Create(&log).Error

		if err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upsert wellbeing log"})
			return
		}
	}

	tx.Commit()
	c.JSON(http.StatusOK, gin.H{
		"status":   "success",
		"ingested": len(payload.Logs),
	})
}

func GetWellbeingSummary(c *gin.Context) {
	type DailyTotal struct {
		Date     string `json:"date"`
		TotalSec int    `json:"total_sec"`
	}

	var totals []DailyTotal
	err := database.DB.Model(&models.WellbeingLog{}).
		Select("date, sum(duration_sec) as total_sec").
		Group("date").
		Order("date desc").
		Limit(30).
		Scan(&totals).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch summary"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"daily_totals": totals,
	})
}

func GetWellbeingDay(c *gin.Context) {
	date := c.Query("date")
	if date == "" {
		date = time.Now().Format("2006-01-02")
	}

	type DomainTotal struct {
		Domain   string `json:"domain"`
		TotalSec int    `json:"total_sec"`
	}

	type HourTotal struct {
		Hour     int `json:"hour"`
		TotalSec int `json:"total_sec"`
	}

	domains := make([]DomainTotal, 0)
	err := database.DB.Model(&models.WellbeingLog{}).
		Select("domain_or_app as domain, sum(duration_sec) as total_sec").
		Where("date = ?", date).
		Group("domain_or_app").
		Order("total_sec desc").
		Scan(&domains).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch domain breakdown"})
		return
	}

	rawHours := make([]HourTotal, 0)
	err = database.DB.Model(&models.WellbeingLog{}).
		Select("hour, sum(duration_sec) as total_sec").
		Where("date = ?", date).
		Group("hour").
		Order("hour asc").
		Scan(&rawHours).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch hourly breakdown"})
		return
	}

	hourMap := make(map[int]int, len(rawHours))
	for _, h := range rawHours {
		hourMap[h.Hour] = h.TotalSec
	}

	hours := make([]HourTotal, 24)
	for i := 0; i < 24; i++ {
		hours[i] = HourTotal{Hour: i, TotalSec: hourMap[i]}
	}

	c.JSON(http.StatusOK, gin.H{
		"date":    date,
		"domains": domains,
		"hours":   hours,
	})
}
