package services

import (
	"errors"
	"fmt"
	"log"
	"strings"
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

var istLocation = func() *time.Location {
	loc, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		return time.FixedZone("IST", 5*3600+30*60)
	}
	return loc
}()

var lastTodoBriefingDate string

func RemindWater() {
	currentHour := time.Now().In(istLocation).Hour()

	if currentHour >= 8 && currentHour <= 23 {
		log.Println("[Scheduler] Firing 2-hour water reminder.")
		SendTelegramMessage("💧 *Hydration Reminder:* Time to drink a glass of water (250ml)!")
	} else {
		log.Printf("[Scheduler] Skipping water alert at night (Hour: %d).\n", currentHour)
	}
}

func FormatPendingTodos(header string) string {
	var todos []models.Todo
	err := database.DB.
		Where("completed = ?", false).
		Order("CASE priority WHEN 'high' THEN 1 WHEN 'medium' THEN 2 ELSE 3 END, created_at asc").
		Find(&todos).Error
	if err != nil {
		log.Printf("[Scheduler] Failed to load todos: %v\n", err)
		return "Failed to load todos."
	}

	if len(todos) == 0 {
		return header + "\nNo pending todos."
	}

	var lines []string
	for _, t := range todos {
		badge := "⚪"
		switch t.Priority {
		case "high":
			badge = "🔴"
		case "medium":
			badge = "🟡"
		}
		lines = append(lines, fmt.Sprintf("#%d %s %s", t.ID, badge, escapeMarkdown(t.Title)))
	}

	return fmt.Sprintf("%s (%d)\n%s", header, len(todos), strings.Join(lines, "\n"))
}

func CheckMorningTodos() {
	now := time.Now().In(istLocation)
	today := now.Format("2006-01-02")

	if now.Hour() != 7 || now.Minute() >= 2 || lastTodoBriefingDate == today {
		return
	}
	lastTodoBriefingDate = today

	log.Println("[Scheduler] Firing 7:00 AM IST morning todo briefing.")
	SendTelegramMessage(FormatPendingTodos("☀️ *Good morning! Pending todos:*"))
}

func CheckReminders() {
	var due []models.Reminder
	err := database.DB.Where("sent = ? AND fire_at <= ?", false, time.Now()).Order("fire_at asc").Find(&due).Error
	if err != nil {
		log.Printf("[Scheduler] Failed to check reminders: %v\n", err)
		return
	}
	for _, r := range due {
		SendTelegramMessage(fmt.Sprintf("⏰ *Timer:* %s", escapeMarkdown(r.Message)))
		database.DB.Model(&r).Update("sent", true)
	}
}

func StartScheduler() {
	go func() {
		log.Println("[Scheduler] Background scheduler started successfully")

		bathTicker := time.NewTicker(30 * time.Minute)
		defer bathTicker.Stop()

		waterTicker := time.NewTicker(2 * time.Hour)
		defer waterTicker.Stop()

		reminderTicker := time.NewTicker(30 * time.Second)
		defer reminderTicker.Stop()

		CheckBathTimer()

		for {
			select {
			case <-bathTicker.C:
				CheckBathTimer()
			case <-waterTicker.C:
				RemindWater()
			case <-reminderTicker.C:
				CheckReminders()
				CheckMorningTodos()
			}
		}
	}()
}
