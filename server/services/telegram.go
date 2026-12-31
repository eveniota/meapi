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

func escapeMarkdown(s string) string {
	r := strings.NewReplacer(
		`_`, `\_`,
		`*`, `\*`,
		"`", "\\`",
		`[`, `\[`,
	)
	return r.Replace(s)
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

			rawText := strings.TrimSpace(update.Message.Text)
			text := strings.ToUpper(rawText)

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
				msg := tgbotapi.NewMessage(chatID, "👋 *meapi connected!*\nCommands: `/bath`, `/status`, `/todo`, `/todos`, `/done <id>`, `/timer <dur> <msg>`, `/timers`, `/cancel <id>`")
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

			case strings.HasPrefix(text, "/TIMER "):
				parts := strings.SplitN(rawText, " ", 3)
				if len(parts) < 3 {
					SendTelegramMessage("Usage: `/timer 25m Take a break` (supports `s`, `m`, `h`)")
					continue
				}
				dur, err := time.ParseDuration(parts[1])
				if err != nil || dur <= 0 {
					SendTelegramMessage("Invalid duration. Example: `10m`, `1h30m`, `45s`")
					continue
				}
				reminder := models.Reminder{
					Message: strings.TrimSpace(parts[2]),
					FireAt:  time.Now().Add(dur),
				}
				if err := database.DB.Create(&reminder).Error; err != nil {
					SendTelegramMessage("Failed to save timer.")
					continue
				}
				SendTelegramMessage(fmt.Sprintf("⏱ Timer #%d set for *%s*: %s", reminder.ID, reminder.FireAt.In(istLocation).Format("03:04 PM"), escapeMarkdown(reminder.Message)))

			case text == "/TIMERS":
				var active []models.Reminder
				database.DB.Where("sent = ?", false).Order("fire_at asc").Find(&active)
				if len(active) == 0 {
					SendTelegramMessage("No active timers.")
					continue
				}
				var lines []string
				for _, r := range active {
					lines = append(lines, fmt.Sprintf("#%d — *%s*: %s", r.ID, r.FireAt.In(istLocation).Format("03:04 PM"), escapeMarkdown(r.Message)))
				}
				SendTelegramMessage("⏱ *Active timers:*\n" + strings.Join(lines, "\n"))

			case strings.HasPrefix(text, "/CANCEL "):
				idStr := strings.TrimSpace(rawText[7:])
				id, err := strconv.Atoi(idStr)
				if err != nil {
					SendTelegramMessage("Usage: `/cancel 3`")
					continue
				}
				res := database.DB.Where("id = ? AND sent = ?", id, false).Delete(&models.Reminder{})
				if res.RowsAffected == 0 {
					SendTelegramMessage("Timer not found (or already sent).")
				} else {
					SendTelegramMessage(fmt.Sprintf("🗑 Cancelled timer #%d.", id))
				}

			case text == "/TODO":
				SendTelegramMessage("Usage: `/todo buy milk` or `/todo high submit assignment`")

			case strings.HasPrefix(text, "/TODO "):
				body := strings.TrimSpace(rawText[5:])
				priority := "medium"

				parts := strings.SplitN(body, " ", 2)
				if len(parts) == 2 {
					switch strings.ToLower(parts[0]) {
					case "high", "low", "medium":
						priority = strings.ToLower(parts[0])
						body = strings.TrimSpace(parts[1])
					case "med":
						priority = "medium"
						body = strings.TrimSpace(parts[1])
					}
				}

				if body == "" {
					SendTelegramMessage("Usage: `/todo buy milk` or `/todo high submit assignment`")
					continue
				}

				todo := models.Todo{Title: body, Priority: priority}
				if err := database.DB.Create(&todo).Error; err != nil {
					SendTelegramMessage("Failed to save todo.")
					continue
				}
				SendTelegramMessage(fmt.Sprintf("✅ Added todo #%d (%s): %s", todo.ID, priority, escapeMarkdown(todo.Title)))

			case text == "/TODOS":
				SendTelegramMessage(FormatPendingTodos("📋 *Pending todos:*"))

			case strings.HasPrefix(text, "/DONE "):
				idStr := strings.TrimSpace(rawText[5:])
				id, err := strconv.Atoi(idStr)
				if err != nil {
					SendTelegramMessage("Usage: `/done 4`")
					continue
				}
				res := database.DB.Model(&models.Todo{}).Where("id = ?", id).Update("completed", true)
				if res.RowsAffected == 0 {
					SendTelegramMessage("Todo not found.")
				} else {
					SendTelegramMessage(fmt.Sprintf("☑️ Marked todo #%d done.", id))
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
