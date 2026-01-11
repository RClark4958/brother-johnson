# Brother Johnson

Discord bot for generating church talks using Cloudflare AutoRAG. Built with Cloudflare Workers Containers and Go.

## Stack

- **Runtime**: Cloudflare Workers + Containers
- **Bot**: Go (discordgo library)
- **AI**: Cloudflare AutoRAG AI Search API
- **Framework**: Hono (TypeScript)

## Architecture

```
Discord API <-> Cloudflare Worker <-> Go Container <-> AutoRAG API
                (Orchestrator)       (Discord Bot)    (Vector Search + LLM)
```

The Worker manages container lifecycle. The Go container maintains the Discord websocket connection and calls AutoRAG for responses.

## Requirements

- Cloudflare account with Workers and Containers
- Discord bot credentials
- Cloudflare AutoRAG instance with indexed documents

## Setup

```bash
npm install
cp .dev.vars.example .dev.vars
# Edit .dev.vars with credentials
```

### Environment Variables

| Variable | Description |
|----------|-------------|
| `DISCORD_TOKEN` | Discord bot token |
| `CF_ACCOUNT_ID` | Cloudflare account ID |
| `CF_API_TOKEN` | Cloudflare API token |
| `CF_RAG_NAME` | AutoRAG instance name |

### Deploy

```bash
npx wrangler secret put DISCORD_TOKEN
npx wrangler secret put CF_API_TOKEN
npm run deploy
```

## Usage

Mention the bot or DM it:

```
@BrotherJohnson What does scripture say about faith?
@BrotherJohnson brief: Who was Moses?
@BrotherJohnson sermon: The power of prayer
@BrotherJohnson study: Book of James
```

## Response Modes

| Mode | Prefix | Output |
|------|--------|--------|
| Default | (none) | 3-4 paragraph detailed response |
| Brief | `brief:` | Concise answer |
| Sermon | `sermon:` | Full sermon outline |
| Study | `study:` | Bible study guide with discussion questions |

## Endpoints

| Path | Description |
|------|-------------|
| `/` | API info |
| `/bot/health` | Health check |
| `/bot/restart` | Force restart |
| `/test/rag?q=` | Test AutoRAG directly |

## Project Structure

```
brother-johnson/
├── src/index.ts         # Worker orchestrator (TypeScript)
├── container_src/
│   └── main.go          # Discord bot (Go)
├── Dockerfile           # Multi-stage build
├── wrangler.jsonc       # Cloudflare config
└── .dev.vars.example    # Environment template
```

## Container Config

- Max instances: 10
- Sleep timeout: 30 minutes
- Auto-start enabled
- Durable Objects for state

## Development

```bash
npm run dev              # Local development
npm run cf-typegen       # Generate types
cd container_src && go mod tidy  # Update Go deps
```

## License

MIT
