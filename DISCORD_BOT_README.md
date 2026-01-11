# Church Talk Generator Discord Bot

This Cloudflare Workers Container application hosts a Discord bot that generates inspiring church talks using Cloudflare's AutoRAG AI Search API, which combines vector search and AI generation in a single API call.

## Features

- **Discord Integration**: Bot responds to mentions and direct messages
- **AutoRAG-Powered Responses**: Uses Cloudflare's AutoRAG to search through thousands of church talks and generate contextual responses
- **Integrated AI Search**: Combines vector search and AI generation in a single API call
- **Source Attribution**: Provides references to the church talks used in generating responses
- **Auto-scaling**: Runs in Cloudflare Containers with automatic scaling

## Setup Instructions

### 1. Create Discord Bot

1. Go to [Discord Developer Portal](https://discord.com/developers/applications)
2. Click "New Application" and give it a name (e.g., "Brother Johnson")
3. Go to the "Bot" section
4. Click "Add Bot"
5. Copy the bot token (you'll need this for `DISCORD_TOKEN`)
6. Under "Privileged Gateway Intents", enable:
   - Message Content Intent
7. Under OAuth2 > URL Generator:
   - Select "bot" scope
   - Select permissions: "Send Messages", "Read Message History"
   - Copy the generated URL and use it to invite the bot to your server

### 2. Set up Cloudflare AutoRAG

1. Create an AutoRAG instance in your Cloudflare dashboard
2. Upload your church talk documents to the RAG
3. Note the RAG name (e.g., "young-waterfall-0b91") for `CF_RAG_NAME`

### 3. Configure Environment Variables

Create a `.dev.vars` file (copy from `.dev.vars.example`):

```bash
cp .dev.vars.example .dev.vars
```

Fill in your credentials:
```
DISCORD_TOKEN=your_discord_bot_token
CF_ACCOUNT_ID=your_cloudflare_account_id
CF_API_TOKEN=your_cloudflare_api_token
CF_RAG_NAME=your_rag_name_here
```

### 4. Deploy the Bot

```bash
# Install dependencies
npm install

# Run locally for testing
npm run dev

# Deploy to Cloudflare
npm run deploy
```

### 5. Set Production Secrets

After deployment, set your secrets in Cloudflare:

```bash
wrangler secret put DISCORD_TOKEN
wrangler secret put CF_API_TOKEN
```

## Usage

### Starting the Bot

Once deployed, the bot will start automatically when you access:
```
GET https://your-worker.workers.dev/bot/start
```

### Interacting with the Bot

1. **Direct Message**: Send a DM to the bot
2. **Server Mention**: @BrotherJohnson [your message]

Example queries:
- "@BrotherJohnson create a talk about faith"
- "@BrotherJohnson what does the scripture say about patience?"
- "@BrotherJohnson help me understand forgiveness"

### Bot Management Endpoints

- `/bot/start` - Start the Discord bot container
- `/bot/health` - Check if the bot is running
- `/bot/stop` - Information about stopping the bot

## Architecture

The bot runs in a Cloudflare Container with:
- **Go Discord Bot**: Uses discordgo library for Discord integration
- **Cloudflare AutoRAG**: Single API call for both search and generation
- **Integrated Pipeline**: AutoRAG handles vector search, context retrieval, and AI generation
- **Source Tracking**: Returns sources used in generating responses

## Customization

### Changing the AutoRAG Instance

Update the `CF_RAG_NAME` environment variable to use a different RAG:
```
CF_RAG_NAME=your-other-rag-name
```

### Customizing the Bot Responses

The AutoRAG API handles prompt engineering internally. To customize responses, you'll need to configure the RAG's system prompt in the Cloudflare dashboard.

## Troubleshooting

1. **Bot not responding**: Check `/bot/health` endpoint
2. **Authentication errors**: Verify your Discord token and Cloudflare credentials
3. **AutoRAG failing**: Ensure your RAG name is correct and the RAG is properly configured
4. **Container timeout**: The container stays active for 30 minutes after last activity

## AutoRAG Document Schema

When uploading documents to your AutoRAG, include metadata fields:
- `speaker`: The person who gave the talk
- `title`: The title of the talk
- `date`: When the talk was given (optional)

The AutoRAG will automatically handle text extraction and embedding.

## Security Notes

- Never commit `.dev.vars` or expose your tokens
- Use Cloudflare secrets for production deployments
- The bot only responds to mentions and DMs to prevent spam