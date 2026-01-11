# Brother Johnson - Self-Hosted Discord Bot

A Discord bot that generates inspiring church talks using Cloudflare's AutoRAG AI Search API. This self-hosted version runs on macOS, Linux, or any Docker-compatible system.

## Features

- **Discord Integration**: Responds to mentions and direct messages
- **Multiple Response Modes**:
  - **Default**: Detailed, comprehensive responses
  - **brief:** Concise answers
  - **sermon:** Full sermon outlines
  - **study:** In-depth Bible study guides
- **AutoRAG-Powered**: Uses Cloudflare's AutoRAG to search through church talks and generate contextual responses
- **Source Attribution**: Provides references to source materials

## Prerequisites

- Docker and Docker Compose (for Docker setup)
- OR Go 1.21+ (for direct execution)
- Discord Bot Token
- Cloudflare AutoRAG API credentials

## Setup Instructions

### 1. Clone or Download the Bot

```bash
# If using Git
git clone [your-repo-url]
cd brother-johnson-bot

# Or download and extract the files
```

### 2. Create Discord Bot

1. Go to [Discord Developer Portal](https://discord.com/developers/applications)
2. Click "New Application" and name it (e.g., "Brother Johnson")
3. Go to the "Bot" section
4. Click "Add Bot"
5. Copy the bot token
6. Under "Privileged Gateway Intents", enable:
   - Message Content Intent
7. Under OAuth2 > URL Generator:
   - Select "bot" scope
   - Select permissions: "Send Messages", "Read Message History"
   - Use the generated URL to invite the bot to your server

### 3. Configure Environment Variables

Copy the example environment file:

```bash
cp .env.example .env
```

Edit `.env` with your credentials:

```env
# Discord Bot Configuration
DISCORD_TOKEN=your_discord_bot_token_here

# Cloudflare API Configuration
CF_ACCOUNT_ID=your_cloudflare_account_id_here
CF_API_TOKEN=your_cloudflare_api_token_here

# Cloudflare AutoRAG Configuration
CF_RAG_NAME=your_rag_name_here
```

## Running the Bot

### Option 1: Using Docker (Recommended)

```bash
# Build and start the bot
docker-compose up -d

# View logs
docker-compose logs -f

# Stop the bot
docker-compose down
```

### Option 2: Direct Execution

```bash
# Install dependencies
go mod download

# Run the bot
go run main.go

# Or build and run
go build -o brother-johnson
./brother-johnson
```

### Option 3: Running on macOS as a Service

Create a LaunchAgent plist file:

```bash
# Create the plist file
cat > ~/Library/LaunchAgents/com.brotherjohnson.bot.plist << EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>com.brotherjohnson.bot</string>
    <key>ProgramArguments</key>
    <array>
        <string>$HOME/brother-johnson-bot/brother-johnson</string>
    </array>
    <key>WorkingDirectory</key>
    <string>$HOME/brother-johnson-bot</string>
    <key>RunAtLoad</key>
    <true/>
    <key>KeepAlive</key>
    <true/>
    <key>StandardOutPath</key>
    <string>$HOME/brother-johnson-bot/bot.log</string>
    <key>StandardErrorPath</key>
    <string>$HOME/brother-johnson-bot/bot-error.log</string>
</dict>
</plist>
EOF

# Load the service
launchctl load ~/Library/LaunchAgents/com.brotherjohnson.bot.plist

# Start the service
launchctl start com.brotherjohnson.bot

# Stop the service
launchctl stop com.brotherjohnson.bot

# Unload the service
launchctl unload ~/Library/LaunchAgents/com.brotherjohnson.bot.plist
```

## Usage

### Interacting with the Bot

1. **Direct Message**: Send a DM to the bot
2. **Server Mention**: @BrotherJohnson [your message]

### Commands

- `help` or `?` - Show help message
- `brief: [question]` - Get a concise answer
- `sermon: [topic]` - Generate a sermon outline
- `study: [topic]` - Create a Bible study guide

### Examples

- "@BrotherJohnson What does the Bible say about faith?"
- "brief: Who was King David?"
- "sermon: The power of prayer"
- "study: The fruits of the Spirit"

## Transferring to Another Machine

### Using GitHub (Recommended)

1. Create a new repository on GitHub
2. Initialize git and push the code:

```bash
cd brother-johnson-bot
git init
git add .
git commit -m "Initial commit"
git remote add origin https://github.com/yourusername/brother-johnson-bot.git
git push -u origin main
```

3. On the new machine:

```bash
git clone https://github.com/yourusername/brother-johnson-bot.git
cd brother-johnson-bot
cp .env.example .env
# Edit .env with your credentials
docker-compose up -d
```

### Manual Transfer

1. Copy all files except `.env` to the new machine
2. On the new machine:
   - Copy `.env.example` to `.env`
   - Edit `.env` with your credentials
   - Run the bot using Docker or Go

## Security Notes

- **Never commit `.env` to version control**
- Keep your Discord token and API credentials secure
- Use environment variables or Docker secrets in production
- Regularly update dependencies for security patches

## Troubleshooting

### Bot Not Responding
- Check if the bot is running: `docker-compose ps` or check process
- Verify bot has proper permissions in Discord
- Check logs for errors: `docker-compose logs`

### Authentication Errors
- Verify all tokens and credentials in `.env`
- Ensure Cloudflare API token has AutoRAG access
- Check Discord bot token is correct

### Connection Issues
- Ensure stable internet connection
- Check firewall settings
- Verify Discord API is accessible

## Development

### Project Structure
```
brother-johnson-bot/
├── main.go              # Main bot application
├── go.mod              # Go module file
├── go.sum              # Go dependencies
├── Dockerfile          # Docker build configuration
├── docker-compose.yml  # Docker Compose configuration
├── .env.example        # Example environment variables
├── .env               # Your environment variables (not in Git)
├── .gitignore         # Git ignore file
└── README.md          # This file
```

### Adding Features

The bot code is in `main.go`. To add new features:

1. Add new response modes in the `messageHandler` function
2. Modify the `callAutoRAGWithMode` function for different query types
3. Update the help message with new commands

## License

This project is provided as-is for personal and educational use.

## Support

For issues or questions:
1. Check the troubleshooting section
2. Review logs for error messages
3. Ensure all prerequisites are met