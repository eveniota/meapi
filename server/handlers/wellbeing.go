package handlers

import (
	"net/http"
	"strings"
	"time"

	"meapi/server/database"
	"meapi/server/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var allowedWellbeingSources = map[string]bool{
	"firefox":         true,
	"firefox-desktop": true,
	"firefox-mobile":  true,
	"android":         true,
}

type SyncWellbeingPayload struct {
	Source string `json:"source"`
	Logs   []struct {
		Domain      string `json:"domain" binding:"required"`
		Date        string `json:"date" binding:"required"`
		Hour        int    `json:"hour"`
		DurationSec int    `json:"duration_sec" binding:"required"`
	} `json:"logs" binding:"required"`
}

func applyWellbeingGroup(query *gorm.DB, group string) *gorm.DB {
	switch strings.ToLower(strings.TrimSpace(group)) {
	case "desktop":
		return query.Where("source IN ?", []string{"firefox", "firefox-desktop"})
	case "mobile":
		return query.Where("source IN ?", []string{"android", "firefox-mobile"})
	default:
		return query
	}
}

func ingestWellbeingLogs(c *gin.Context, defaultSource string) {
	var payload SyncWellbeingPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	source := strings.ToLower(strings.TrimSpace(payload.Source))
	if source == "" {
		source = defaultSource
	}

	if !allowedWellbeingSources[source] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid source"})
		return
	}

	tx := database.DB.Begin()
	ingested := 0

	for _, item := range payload.Logs {
		if item.Hour < 0 || item.Hour > 23 || item.DurationSec <= 0 {
			continue
		}

		duration := item.DurationSec
		if duration > 3600 {
			duration = 3600
		}

		logEntry := models.WellbeingLog{
			Source:      source,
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
		}).Create(&logEntry).Error

		if err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upsert wellbeing log"})
			return
		}
		ingested++
	}

	tx.Commit()
	c.JSON(http.StatusOK, gin.H{
		"status":   "success",
		"source":   source,
		"ingested": ingested,
	})
}

func SyncBrowserTime(c *gin.Context) {
	ingestWellbeingLogs(c, "firefox")
}

func SyncMobileTime(c *gin.Context) {
	ingestWellbeingLogs(c, "android")
}

func GetWellbeingSummary(c *gin.Context) {
	group := c.Query("group")

	type DailyTotal struct {
		Date     string `json:"date"`
		TotalSec int    `json:"total_sec"`
	}

	totals := make([]DailyTotal, 0)
	query := applyWellbeingGroup(database.DB.Model(&models.WellbeingLog{}), group)

	err := query.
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
		"group":        group,
		"daily_totals": totals,
	})
}

func GetWellbeingDay(c *gin.Context) {
	date := c.Query("date")
	if date == "" {
		date = time.Now().Format("2006-01-02")
	}
	group := c.Query("group")

	type DomainTotal struct {
		Domain   string `json:"domain"`
		Source   string `json:"source"`
		TotalSec int    `json:"total_sec"`
	}

	type HourTotal struct {
		Hour     int `json:"hour"`
		TotalSec int `json:"total_sec"`
	}

	domains := make([]DomainTotal, 0)
	domainQuery := applyWellbeingGroup(database.DB.Model(&models.WellbeingLog{}), group)
	err := domainQuery.
		Select("domain_or_app as domain, source, sum(duration_sec) as total_sec").
		Where("date = ?", date).
		Group("domain_or_app, source").
		Order("total_sec desc").
		Scan(&domains).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch domain breakdown"})
		return
	}

	rawHours := make([]HourTotal, 0)
	hourQuery := applyWellbeingGroup(database.DB.Model(&models.WellbeingLog{}), group)
	err = hourQuery.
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
		"group":   group,
		"domains": domains,
		"hours":   hours,
	})
}
