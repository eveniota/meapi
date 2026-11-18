package services

import (
	"errors"
	"log"
	"time"

	"meapi/server/database"
	"meapi/server/models"

	"gorm.io/gorm"
)

func CheckBathTimer() {
	var lastBath models.HabitLog

	err := database.DB.Where("habit_type = ?", "bath").
		Order("logged_at desc").
		First(&lastBath).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Println("[Scheduler] No bath habit logged yet.")
			SendTelegramMessage("⚠️ *meapi Alert:* No bath record found yet! Send `/bath` or use the button when you take a bath.")
			return
		}
		log.Printf("[Scheduler] Database error checking bath habit: %v\n", err)
		return
	}

	elapsed := time.Since(lastBath.LoggedAt)
	hours := elapsed.Hours()

	if hours >= 40.0 {
		log.Printf("[Scheduler] BATH ALERT! It has been %.1f hours since last bath.\n", hours)
		SendBathAlert(hours)
	} else {
		log.Printf("[Scheduler] Bath timer OK: %.1f hours elapsed.\n", hours)
	}
}

func RemindWater() {
	currentHour := time.Now().Hour()

	if currentHour >= 8 && currentHour <= 23 {
		log.Println("[Scheduler] Firing 2-hour water reminder.")
		SendTelegramMessage("💧 *Hydration Reminder:* Time to drink a glass of water (250ml)!")
	} else {
		log.Printf("[Scheduler] Skipping water alert at night (Hour: %d).\n", currentHour)
	}
}

func StartScheduler() {
	go func() {
		log.Println("[Scheduler] Background scheduler started successfully")

		bathTicker := time.NewTicker(30 * time.Minute)
		defer bathTicker.Stop()

		waterTicker := time.NewTicker(2 * time.Hour)
		defer waterTicker.Stop()

		CheckBathTimer()

		for {
			select {
			case <-bathTicker.C:
				CheckBathTimer()
			case <-waterTicker.C:
				RemindWater()
			}
		}
	}()
}
