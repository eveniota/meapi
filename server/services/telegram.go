package services

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"meapi/server/database"
	"meapi/server/models"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

var bot *tgbotapi.BotAPI
var chatID int64

func InitTelegram() {
	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	chatIDStr := os.Getenv("TELEGRAM_CHAT_ID")

	if token == "" || chatIDStr == "" {
		log.Printf("[Telegram] ⚠️ TELEGRAM_BOT_TOKEN (present: %v) or TELEGRAM_CHAT_ID (present: %v) not set in env. Running in log-only mode.\n", token != "", chatIDStr != "")
		return
	}

	var err error
	chatID, err = strconv.ParseInt(chatIDStr, 10, 64)
	if err != nil {
		log.Printf("[Telegram Error] Invalid TELEGRAM_CHAT_ID '%s': %v\n", chatIDStr, err)
		return
	}

	bot, err = tgbotapi.NewBotAPI(token)
	if err != nil {
		log.Printf("[Telegram Error] Failed to connect to Telegram: %v\n", err)
		return
	}

	log.Printf("[Telegram] ✅ Connected as @%s (Listening for Chat ID: %d)\n", bot.Self.UserName, chatID)
	go startTelegramListener()
}

func SendTelegramMessage(text string) {
	if bot == nil {
		log.Printf("[Telegram Log] %s\n", text)
		return
	}
	msg := tgbotapi.NewMessage(chatID, text)
	msg.ParseMode = "Markdown"
	if _, err := bot.Send(msg); err != nil {
		log.Printf("[Telegram Error] Failed to send message: %v\n", err)
	}
}

func SendBathAlert(hours float64) {
	if bot == nil {
		log.Printf("[BATH ALERT] %.1f hours elapsed (>40h)\n", hours)
		return
	}

	text := fmt.Sprintf("🚨 *BATH ALERT!*\nIt has been *%.1f hours* (>40h) since your last bath.", hours)
	msg := tgbotapi.NewMessage(chatID, text)
	msg.ParseMode = "Markdown"

	button := tgbotapi.NewInlineKeyboardButtonData("🚿 I Just Bathed", "bath_done")
	keyboard := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(button),
	)
	msg.ReplyMarkup = keyboard

	if _, err := bot.Send(msg); err != nil {
		log.Printf("[Telegram Error] Failed to send bath alert: %v\n", err)
	}
}

func startTelegramListener() {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := bot.GetUpdatesChan(u)

	for update := range updates {
		if update.CallbackQuery != nil {
			log.Printf("[Telegram] Button tapped: %s from Chat ID: %d\n", update.CallbackQuery.Data, update.CallbackQuery.Message.Chat.ID)
			if update.CallbackQuery.Data == "bath_done" {
				recordBath()

				callback := tgbotapi.NewCallback(update.CallbackQuery.ID, "Bath recorded!")
				bot.Request(callback)

				nowStr := time.Now().Format("03:04 PM")
				reply := tgbotapi.NewMessage(chatID, fmt.Sprintf("✅ *Bath logged at %s!* Next alert in 40 hours.", nowStr))
				reply.ParseMode = "Markdown"
				if _, err := bot.Send(reply); err != nil {
					log.Printf("[Telegram Error] Failed to send callback reply: %v\n", err)
				}
			}
			continue
		}

		if update.Message != nil {
			log.Printf("[Telegram] Received message: '%s' from Chat ID: %d\n", update.Message.Text, update.Message.Chat.ID)

			if update.Message.Chat.ID != chatID {
				log.Printf("[Telegram Security] Blocked message from unauthorized Chat ID: %d (expected: %d)\n", update.Message.Chat.ID, chatID)
				continue
			}

			text := strings.TrimSpace(strings.ToUpper(update.Message.Text))

			switch {
			case text == "/BATH" || text == "BATH DONE":
				recordBath()
				nowStr := time.Now().Format("03:04 PM")
				msg := tgbotapi.NewMessage(chatID, fmt.Sprintf("✅ *Bath logged at %s!* Timer reset.", nowStr))
				msg.ParseMode = "Markdown"
				if _, err := bot.Send(msg); err != nil {
					log.Printf("[Telegram Error] Failed to send /bath response: %v\n", err)
				}

			case text == "/START":
				msg := tgbotapi.NewMessage(chatID, "👋 *meapi connected!*\nI will remind you to drink water and track your bathing schedule.")
				msg.ParseMode = "Markdown"
				if _, err := bot.Send(msg); err != nil {
					log.Printf("[Telegram Error] Failed to send /start response: %v\n", err)
				}

			case text == "/STATUS":
				var lastBath models.HabitLog
				err := database.DB.Where("habit_type = ?", "bath").
					Order("logged_at desc").
					First(&lastBath).Error

				if err != nil {
					msg := tgbotapi.NewMessage(chatID, "ℹ️ No bath history recorded yet.")
					bot.Send(msg)
				} else {
					hours := time.Since(lastBath.LoggedAt).Hours()
					msg := tgbotapi.NewMessage(chatID, fmt.Sprintf("ℹ️ Last bath was *%.1f hours ago*.", hours))
					msg.ParseMode = "Markdown"
					if _, err := bot.Send(msg); err != nil {
						log.Printf("[Telegram Error] Failed to send /status response: %v\n", err)
					}
				}
			}
		}
	}
}

func recordBath() {
	logEntry := models.HabitLog{
		HabitType: "bath",
		LoggedAt:  time.Now(),
		Note:      "Logged via Telegram",
	}
	database.DB.Create(&logEntry)
	log.Println("[Telegram] Bath logged successfully via Telegram")
}
