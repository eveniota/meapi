package handlers

import (
	"errors"
	"math"
	"net/http"
	"time"

	"meapi/server/database"
	"meapi/server/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func LogBath(c *gin.Context) {
	log := models.HabitLog{
		HabitType: "bath",
		LoggedAt:  time.Now(),
	}

	if err := database.DB.Create(&log).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to log bath"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":   "Bath logged successfully",
		"logged_at": log.LoggedAt,
	})
}

func GetBathStatus(c *gin.Context) {
	var lastBath models.HabitLog

	err := database.DB.Where("habit_type = ?", "bath").
		Order("logged_at desc").
		First(&lastBath).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusOK, gin.H{
				"has_history":           false,
				"hours_since_last_bath": 0,
				"needs_alert":           true,
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	elapsed := time.Since(lastBath.LoggedAt)
	hours := math.Round(elapsed.Hours()*10) / 10

	c.JSON(http.StatusOK, gin.H{
		"has_history":           true,
		"last_bath_at":          lastBath.LoggedAt,
		"hours_since_last_bath": hours,
		"needs_alert":           hours >= 40.0,
	})
}
