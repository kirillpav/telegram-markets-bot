package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"time"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/robfig/cron/v3"
	"tg-stocks-bot/polygon"
)

const chatIDFile = "/data/chat_id.txt"

var (
	// Hardcoded stocks to track - can be made configurable later
	trackedStocks = []string{"AAPL", "GOOGL", "MSFT", "TSLA", "AMZN"}
	// Your Telegram chat ID - persisted to file
	chatID int64
)

type Bot struct {
	telegram *bot.Bot
	polygon  *polygon.Client
}

func main() {
	telegramToken := os.Getenv("TELEGRAM_BOT_TOKEN")
	if telegramToken == "" {
		log.Fatal("TELEGRAM_BOT_TOKEN environment variable is required")
	}

	polygonAPIKey := os.Getenv("POLYGON_API_KEY")
	if polygonAPIKey == "" {
		log.Fatal("POLYGON_API_KEY environment variable is required")
	}

	webhookURL := os.Getenv("WEBHOOK_URL")
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	// Load saved chat ID
	loadChatID()

	// Initialize Polygon client
	polygonClient := polygon.NewClient(polygonAPIKey)

	// Initialize Telegram bot
	opts := []bot.Option{
		bot.WithDefaultHandler(defaultHandler),
	}

	telegramBot, err := bot.New(telegramToken, opts...)
	if err != nil {
		log.Fatalf("Failed to create bot: %v", err)
	}

	b := &Bot{
		telegram: telegramBot,
		polygon:  polygonClient,
	}

	// Register command handlers
	telegramBot.RegisterHandler(bot.HandlerTypeMessageText, "/start", bot.MatchTypeExact, b.handleStart)
	telegramBot.RegisterHandler(bot.HandlerTypeMessageText, "/stocks", bot.MatchTypeExact, b.handleStocks)

	// Set up cron scheduler for daily notifications
	// Format: "0 9 * * *" = every day at 9:00 AM
	// Adjust the time as needed (this is in the server's timezone)
	c := cron.New()
	_, err = c.AddFunc("0 9 * * *", func() {
		if chatID != 0 {
			b.sendDailyStockUpdate(context.Background())
		}
	})
	if err != nil {
		log.Fatalf("Failed to set up cron job: %v", err)
	}
	c.Start()
	defer c.Stop()

	log.Println("Bot started successfully!")
	log.Println("Send /start to the bot to register your chat ID")
	log.Println("Daily stock updates are scheduled for 9:00 AM")

	// Use webhooks if WEBHOOK_URL is set, otherwise use long polling
	if webhookURL != "" {
		log.Printf("Using webhook mode at %s", webhookURL)

		// Set webhook
		webhookPath := "/webhook/" + telegramToken
		fullWebhookURL := strings.TrimSuffix(webhookURL, "/") + webhookPath

		_, err = telegramBot.SetWebhook(ctx, &bot.SetWebhookParams{
			URL: fullWebhookURL,
		})
		if err != nil {
			log.Fatalf("Failed to set webhook: %v", err)
		}
		log.Printf("Webhook set to: %s", fullWebhookURL)

		// Set up HTTP server for webhooks
		http.HandleFunc(webhookPath, func(w http.ResponseWriter, r *http.Request) {
			telegramBot.WebhookHandler()(w, r)
		})

		// Health check endpoint
		http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]string{"status": "healthy"})
		})

		log.Printf("Starting HTTP server on port %s", port)

		// Start server in a goroutine
		go func() {
			if err := http.ListenAndServe(":"+port, nil); err != nil {
				log.Fatalf("Failed to start HTTP server: %v", err)
			}
		}()

		// Wait for interrupt signal
		<-ctx.Done()
		log.Println("Shutting down...")
	} else {
		log.Println("Using long polling mode (no WEBHOOK_URL set)")
		telegramBot.Start(ctx)
	}
}

func (b *Bot) handleStart(ctx context.Context, tgBot *bot.Bot, update *models.Update) {
	chatID = update.Message.Chat.ID
	saveChatID()

	message := fmt.Sprintf(
		"Welcome to Stock Price Tracker Bot!\n\n"+
			"Your chat ID has been registered: %d\n\n"+
			"I'll send you daily stock updates at 9:00 AM.\n\n"+
			"Tracked stocks: %v\n\n"+
			"Use /stocks to get the current stock prices.",
		chatID,
		trackedStocks,
	)

	tgBot.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: chatID,
		Text:   message,
	})

	log.Printf("Registered chat ID: %d", chatID)
}

func (b *Bot) handleStocks(ctx context.Context, tgBot *bot.Bot, update *models.Update) {
	message := b.buildStockMessage()

	tgBot.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:    update.Message.Chat.ID,
		Text:      message,
		ParseMode: models.ParseModeMarkdown,
	})
}

func (b *Bot) sendDailyStockUpdate(ctx context.Context) {
	message := "📊 *Daily Stock Update*\n\n" + b.buildStockMessage()

	_, err := b.telegram.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:    chatID,
		Text:      message,
		ParseMode: models.ParseModeMarkdown,
	})

	if err != nil {
		log.Printf("Failed to send daily update: %v", err)
	} else {
		log.Println("Daily stock update sent successfully")
	}
}

func (b *Bot) buildStockMessage() string {
	message := ""
	currentTime := time.Now().Format("January 2, 2006 at 3:04 PM")
	message += fmt.Sprintf("_Updated: %s_\n\n", currentTime)

	for _, ticker := range trackedStocks {
		stockPrice, err := b.polygon.GetStockPrice(ticker)
		if err != nil {
			log.Printf("Error fetching price for %s: %v", ticker, err)
			message += fmt.Sprintf("*%s*: ❌ Error fetching data\n\n", ticker)
			continue
		}

		// Determine if stock went up or down
		var trend string
		if stockPrice.Change > 0 {
			trend = "📈"
		} else if stockPrice.Change < 0 {
			trend = "📉"
		} else {
			trend = "➡️"
		}

		message += fmt.Sprintf(
			"*%s* %s\n"+
				"Price: $%.2f\n"+
				"Change: $%.2f (%.2f%%)\n\n",
			ticker,
			trend,
			stockPrice.CurrentPrice,
			stockPrice.Change,
			stockPrice.ChangePercent,
		)
	}

	return message
}

func defaultHandler(ctx context.Context, tgBot *bot.Bot, update *models.Update) {
	tgBot.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: update.Message.Chat.ID,
		Text:   "Unknown command. Use /start to register or /stocks to check current prices.",
	})
}

// loadChatID loads the chat ID from persistent storage
func loadChatID() {
	// Create /data directory if it doesn't exist
	os.MkdirAll("/data", 0755)

	data, err := os.ReadFile(chatIDFile)
	if err != nil {
		log.Printf("No saved chat ID found (this is normal on first run)")
		return
	}

	id, err := strconv.ParseInt(strings.TrimSpace(string(data)), 10, 64)
	if err != nil {
		log.Printf("Error parsing saved chat ID: %v", err)
		return
	}

	chatID = id
	log.Printf("Loaded saved chat ID: %d", chatID)
}

// saveChatID saves the chat ID to persistent storage
func saveChatID() {
	// Create /data directory if it doesn't exist
	os.MkdirAll("/data", 0755)

	err := os.WriteFile(chatIDFile, []byte(fmt.Sprintf("%d", chatID)), 0644)
	if err != nil {
		log.Printf("Error saving chat ID: %v", err)
		return
	}

	log.Printf("Saved chat ID: %d", chatID)
}
