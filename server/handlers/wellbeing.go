package handlers

import (
	"meapi/server/database"
	"meapi/server/models"
	"net/http"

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
		log := models.WellbeingLog{
			Source:      "firefox",
			DomainOrApp: item.Domain,
			Date:        item.Date,
			Hour:        item.Hour,
			DurationSec: item.DurationSec,
		}

		err := tx.Clauses(clause.OnConflict{
			Columns: []clause.Column{
				{Name: "source"},
				{Name: "domain_or_app"},
				{Name: "date"},
				{Name: "hour"},
			},
			DoUpdates: clause.Assignments(map[string]interface{}{
				"duration_sec": gorm.Expr("wellbeing_logs.duration_sec + EXCLUDED.duration_sec"),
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
