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

func initTelegram() {
	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	chatIDStr := os.Getenv("TELEGRAM_CHAT_ID")

	if token == "" || chatIDStr == "" {
        log.Println("[Telegram] ⚠ TELEGRAM_BOT_TOKEN or TELEGRAM_CHAT_ID not set. Running in
        log-only mode.")
        return
    }

    var err error
    chatID, err = strconv.ParseInt(chatIDStr, 10, 64)
    if err != nil {
    	log.Printf("[Telegram] Invalid")
     	return
    }

    bot, err = tgbotapi.NewBotAPI(token)
    if err != nil {
        log.Printf("[Telegram] Failed to connect: %v\n", err)
        return
    }

    log.Printf("[Telegram] Connected as @%s\n", bot.Self.UserName)
    go startTelegramListener()
}

func SendTelegramMessage(text string) {
	if bot == nil {
		log.Printf("[Telegram Log} %s\n", text)
		return
	}
	msg := tgbotapi.NewMessage(chatID, text)
	_, _ = bot.Send(msg)
}

func SendBathAlert(hours float64) {
	if bot == nil {
    	log.Printf("[BATH ALERT] %.1f hours elapsed (>40h)\n", hours)
	    return
	}

	text := fmt.Sprintf("🚨 *BATH ALERT!*\nIt has been *%.1f hours* (>40h) since your last
    bath.", hours)
    msg := tgbotapi.NewMessage(chatID, text)
    msg.ParseMode = "Markdown"

    button := tgbotapi.NewInlineKeyboardButtonData("🚿 I Just Bathed", "bath_done")
    keyboard := tgbotapi.NewInlineKeyboardMarkup(
        tgbotapi.NewInlineKeyboardRow(button),
    )
    msg.ReplyMarkup = keyboard

    _, _ = bot.Send(msg)
}

func startTelegramListener() {
     u := tgbotapi.NewUpdate(0)
     u.Timeout = 60

     updates := bot.GetUpdatesChan(u)

     for update := range updates {
         // 1. Handle button tap [🚿 I Just Bathed]
         if update.CallbackQuery != nil {
             if update.CallbackQuery.Data == "bath_done" {
                 recordBath()

                 // Acknowledge the button tap on your phone
                 callback := tgbotapi.NewCallback(update.CallbackQuery.ID, "Bath recorded!")
                 bot.Request(callback)

                 // Send confirmation message
                 nowStr := time.Now().Format("03:04 PM")
                 reply := tgbotapi.NewMessage(chatID, fmt.Sprintf("✅ *Bath logged at %s!* Next
                 alert in 40 hours.", nowStr))
                 reply.ParseMode = "Markdown"
                 bot.Send(reply)
             }
             continue
         }

         // 2. Handle text messages
         if update.Message != nil {
             // Ensure only you can talk to the bot
             if update.Message.Chat.ID != chatID {
                 continue
             }

             text := strings.TrimSpace(strings.ToUpper(update.Message.Text))

             switch {
             case text == "/BATH" || text == "BATH DONE":
                 recordBath()
                 nowStr := time.Now().Format("03:04 PM")
                 msg := tgbotapi.NewMessage(chatID, fmt.Sprintf("✅ *Bath logged at %s!* Timer
                 reset.", nowStr))
                 msg.ParseMode = "Markdown"
                 bot.Send(msg)

             case text == "/START":
                 msg := tgbotapi.NewMessage(chatID, "👋 *meapi connected!*\nI will remind you to
                 drink water and track your bathing schedule.")
                 msg.ParseMode = "Markdown"
                 bot.Send(msg)

             case text == "/STATUS":
                 var lastBath models.BathLog
                 err := database.DB.Order("logged_at desc").First(&lastBath).Error
                 if err != nil {
                     msg := tgbotapi.NewMessage(chatID, "ℹ No bath history recorded yet.")
                     bot.Send(msg)
                 } else {
                     hours := time.Since(lastBath.LoggedAt).Hours()
                     msg := tgbotapi.NewMessage(chatID, fmt.Sprintf("ℹ Last bath was *%.1f hours
                     ago*.", hours))
                     msg.ParseMode = "Markdown"
                     bot.Send(msg)
                 }
             }
         }
     }
 }

func recordBath() {
	logEntry := models.BathLog{
		LoggedAt: time.Now(),
		Note: "Logged via Telegram",
	}
	database.DB.Create(&logEntry)
	log.Println("[Telegram] Bath logged successfully via Telegram")
}
