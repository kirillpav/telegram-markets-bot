package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"time"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/robfig/cron/v3"
	"tg-stocks-bot/polygon"
)

var (
	// Hardcoded stocks to track - can be made configurable later
	trackedStocks = []string{"AAPL", "GOOGL", "MSFT", "TSLA", "AMZN"}
	// Your Telegram chat ID - you'll get this when you start the bot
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

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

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
			b.sendDailyStockUpdate(ctx)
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

	telegramBot.Start(ctx)
}

func (b *Bot) handleStart(ctx context.Context, tgBot *bot.Bot, update *models.Update) {
	chatID = update.Message.Chat.ID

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
