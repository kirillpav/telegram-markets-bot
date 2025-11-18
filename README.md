# Telegram Stock Price Notification Bot

A Telegram bot written in Go that sends daily stock price notifications using the Polygon API. Supports both webhook and long polling modes, with Docker support for easy deployment.

## Features

- 📊 Daily stock price notifications at 9:00 AM
- 📈 Tracks multiple stocks (AAPL, GOOGL, MSFT, TSLA, AMZN)
- 🔄 Shows price changes with up/down indicators
- ⚡ On-demand stock price checking with `/stocks` command
- 🐳 Docker support with webhook mode
- 💾 Persistent chat ID storage

## Prerequisites

1. **Telegram Bot Token**: Create a bot through [@BotFather](https://t.me/BotFather) on Telegram
2. **Polygon API Key**: Sign up at [polygon.io](https://polygon.io/) to get a free API key
3. **Docker** (for containerized deployment) or **Go 1.21+** (for local development)

## Quick Start with Docker

### Option 1: Using Docker Compose (Recommended)

1. Clone and configure:
```bash
git clone <your-repo-url>
cd tg-stocks-bot
cp .env.example .env
```

2. Edit `.env` with your credentials:
```env
TELEGRAM_BOT_TOKEN=your_bot_token
POLYGON_API_KEY=your_polygon_key
WEBHOOK_URL=https://yourdomain.com  # Your public URL
```

3. Run with Docker Compose:
```bash
docker-compose up -d
```

4. View logs:
```bash
docker-compose logs -f
```

### Option 2: Using Docker directly

```bash
docker build -t tg-stocks-bot .

docker run -d \
  --name tg-stocks-bot \
  -p 8080:8080 \
  -e TELEGRAM_BOT_TOKEN=your_token \
  -e POLYGON_API_KEY=your_key \
  -e WEBHOOK_URL=https://yourdomain.com \
  -v $(pwd)/data:/data \
  tg-stocks-bot
```

## Local Development

### Running without Docker

1. Install dependencies:
```bash
go mod tidy
```

2. Set up environment:
```bash
cp .env.example .env
# Edit .env with your credentials
```

3. Run the bot:
```bash
export $(cat .env | xargs) && go run main.go
```

## Deployment Options

### Webhook Mode (Recommended for Production)

Webhook mode is more efficient and suitable for production deployments. You'll need a public HTTPS URL.

**Requirements:**
- Public HTTPS URL (domain or ngrok)
- Port 8080 exposed (or custom via PORT env var)

**Popular deployment platforms:**

#### Railway
```bash
# Install Railway CLI
npm i -g @railway/cli

# Deploy
railway login
railway init
railway up
```

Set environment variables in Railway dashboard:
- `TELEGRAM_BOT_TOKEN`
- `POLYGON_API_KEY`
- `WEBHOOK_URL` (use your Railway URL: https://yourapp.railway.app)

#### Render
1. Create new Web Service
2. Connect your GitHub repo
3. Set environment variables
4. Deploy

#### DigitalOcean App Platform
1. Create new app from GitHub
2. Configure environment variables
3. Set HTTP port to 8080

#### Using ngrok (for testing)
```bash
# Start ngrok
ngrok http 8080

# In another terminal, run the bot with the ngrok URL
export WEBHOOK_URL=https://your-ngrok-url.ngrok.io
docker-compose up
```

### Long Polling Mode (Local Development)

If `WEBHOOK_URL` is not set, the bot automatically uses long polling mode (like your original setup).

```bash
# Leave WEBHOOK_URL empty in .env
TELEGRAM_BOT_TOKEN=your_token
POLYGON_API_KEY=your_key
WEBHOOK_URL=

# Run
docker-compose up
```

## Usage

1. Start a chat with your bot on Telegram
2. Send `/start` to register your chat ID
3. Use `/stocks` to get current stock prices anytime
4. Receive automatic daily updates at 9:00 AM

## Configuration

### Environment Variables

| Variable | Required | Description | Default |
|----------|----------|-------------|---------|
| `TELEGRAM_BOT_TOKEN` | Yes | Bot token from @BotFather | - |
| `POLYGON_API_KEY` | Yes | API key from polygon.io | - |
| `WEBHOOK_URL` | No | Public HTTPS URL for webhooks | (uses polling if empty) |
| `PORT` | No | HTTP server port | 8080 |
| `TZ` | No | Timezone for cron jobs | UTC |

### Changing the notification time

Edit `main.go` line 84:
```go
c.AddFunc("0 9 * * *", func() { // "0 9 * * *" = 9:00 AM daily
```

Common cron patterns:
- `0 9 * * *` - 9:00 AM daily
- `0 8 * * 1-5` - 8:00 AM Monday-Friday
- `30 7 * * *` - 7:30 AM daily

**Note:** Make sure to set the `TZ` environment variable in docker-compose.yml to your timezone!

### Changing tracked stocks

Edit `main.go` line 25:
```go
trackedStocks = []string{"AAPL", "GOOGL", "MSFT", "TSLA", "AMZN"}
```

## How it Works

1. **Data Fetching**: Uses Polygon API to fetch previous trading day's data (open and close prices)
2. **Price Calculation**: Calculates intraday change (close price - open price)
3. **Scheduling**: Cron job triggers daily notifications at 9:00 AM
4. **Persistence**: Chat ID saved to `/data/chat_id.txt` (survives container restarts)
5. **Webhooks**: Telegram sends updates to your bot via HTTPS POST requests

### Webhook vs Polling

**Webhook Mode:**
- ✅ More efficient (no constant polling)
- ✅ Lower resource usage
- ✅ Better for production
- ❌ Requires public HTTPS URL

**Long Polling Mode:**
- ✅ Easy local development
- ✅ No public URL needed
- ❌ Higher resource usage
- ❌ Not ideal for production

## Project Structure

```
tg-stocks-bot/
├── main.go              # Main bot logic with webhook support
├── polygon/
│   └── client.go        # Polygon API client
├── Dockerfile           # Multi-stage Docker build
├── docker-compose.yml   # Docker Compose configuration
├── go.mod
├── go.sum
├── .env.example         # Environment variables template
├── .gitignore
└── README.md
```

## Monitoring

### Health Check

The bot exposes a health check endpoint at `/health`:

```bash
curl http://localhost:8080/health
# Response: {"status":"healthy"}
```

### Logs

```bash
# Docker Compose
docker-compose logs -f

# Docker
docker logs -f tg-stocks-bot
```

## Troubleshooting

### Bot not responding
1. Check if container is running: `docker ps`
2. Check logs: `docker-compose logs`
3. Verify webhook is set: Check Telegram API
4. Test health endpoint: `curl http://localhost:8080/health`

### Webhook setup failed
1. Ensure WEBHOOK_URL is publicly accessible via HTTPS
2. Telegram requires HTTPS (not HTTP)
3. Check firewall rules allow port 8080

### Chat ID not persisting
1. Check `/data` volume is mounted
2. Verify permissions on data directory
3. Check logs for save/load errors

## Production Checklist

- [ ] Set up HTTPS domain or use a platform that provides it
- [ ] Configure WEBHOOK_URL environment variable
- [ ] Set correct timezone in docker-compose.yml
- [ ] Set up persistent volume for /data
- [ ] Configure log rotation
- [ ] Set up monitoring/alerting
- [ ] Secure your .env file (never commit to git)

## Notes

- The bot shows intraday performance (open to close of previous trading day)
- For day-over-day changes, you'd need to fetch 2 days of data
- Polygon's free tier has rate limits (5 requests/minute)
- Market data is delayed by 15 minutes on free tier

## Future Enhancements

- Multi-user support with database
- Configurable stock lists per user
- Real-time price updates (requires paid Polygon plan)
- Price alerts and custom notifications
- Historical price charts
- Weekly/monthly summaries
