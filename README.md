# Telegram Stock Price Notification Bot

A Telegram bot written in Go that sends daily stock price notifications using the Polygon API.

## Features

- Daily stock price notifications at 9:00 AM
- Tracks multiple stocks (currently hardcoded: AAPL, GOOGL, MSFT, TSLA, AMZN)
- Shows price changes with up/down indicators
- On-demand stock price checking with `/stocks` command

## Prerequisites

1. **Telegram Bot Token**: Create a bot through [@BotFather](https://t.me/BotFather) on Telegram
2. **Polygon API Key**: Sign up at [polygon.io](https://polygon.io/) to get a free API key
3. **Go**: Version 1.21 or higher

## Setup

1. Clone the repository and navigate to the project directory:
```bash
cd tg-stocks-bot
```

2. Copy the example environment file and fill in your credentials:
```bash
cp .env.example .env
```

3. Edit `.env` and add your tokens:
```
TELEGRAM_BOT_TOKEN=your_telegram_bot_token_here
POLYGON_API_KEY=your_polygon_api_key_here
```

4. Install dependencies:
```bash
go mod tidy
```

5. Run the bot:
```bash
export $(cat .env | xargs) && go run main.go
```

## Usage

1. Start a chat with your bot on Telegram
2. Send `/start` to register your chat ID
3. Use `/stocks` to get current stock prices anytime
4. The bot will automatically send daily updates at 9:00 AM

## Configuration

### Changing the notification time

Edit the cron expression in `main.go` line 69:
```go
c.AddFunc("0 9 * * *", func() { // "0 9 * * *" = 9:00 AM daily
```

Common cron patterns:
- `0 9 * * *` - 9:00 AM daily
- `0 8 * * 1-5` - 8:00 AM Monday-Friday
- `30 7 * * *` - 7:30 AM daily

### Changing tracked stocks

Edit the `trackedStocks` variable in `main.go` line 19:
```go
trackedStocks = []string{"AAPL", "GOOGL", "MSFT", "TSLA", "AMZN"}
```

## How it Works

1. The bot uses the Polygon API to fetch previous day's closing prices
2. It calculates price changes and percentage changes
3. A cron scheduler triggers daily notifications
4. Stock updates include trend indicators (📈 up, 📉 down, ➡️ no change)

## Project Structure

```
tg-stocks-bot/
├── main.go              # Main bot logic and handlers
├── polygon/
│   └── client.go        # Polygon API client
├── go.mod
├── .env.example
└── README.md
```

## Notes

- The bot uses Polygon's "previous close" endpoint, which provides the previous trading day's data
- For real-time prices, you would need to use Polygon's snapshot or real-time endpoints (requires paid plan)
- The chat ID is stored in memory, so you'll need to send `/start` again if you restart the bot
- Daily notifications only work if the bot is running continuously

## Future Enhancements

- Persistent storage for chat IDs and user preferences
- Configurable stock lists per user
- Real-time price updates
- Price alerts and notifications
- Historical price charts
- Support for multiple users
