# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a Cloudflare Workers Container Application that hosts a Discord bot (Brother Johnson) for generating church talks. The bot uses Cloudflare's AutoRAG AI Search API, which combines vector search and AI generation in a single API call, to create inspiring scriptural responses based on thousands of Christian church talks.

## Key Commands

### Development
```bash
npm run dev      # Start development server on http://localhost:8787
```

### Build & Deploy
```bash
npm run deploy   # Deploy to Cloudflare Workers
```

### Type Generation
```bash
npm run cf-typegen  # Generate TypeScript types for Worker environment
```

### Production Secrets
```bash
npx wrangler secret put DISCORD_TOKEN
npx wrangler secret put CF_API_TOKEN
```

## Architecture

### Core Components

1. **Worker Application** (`src/index.ts`)
   - Uses Hono framework for routing
   - Orchestrates container instances
   - Passes environment variables to containers via constructor
   - Container auto-starts on deployment (manualStart = false)

2. **Container Application** (`container_src/main.go`)
   - Discord bot written in Go using discordgo library
   - Integrates with Cloudflare AutoRAG AI Search API
   - Built using multi-stage Dockerfile (golang:1.24-alpine → scratch)
   - Auto-starts Discord bot when environment variables are available
   - Supports multiple response modes: brief, detailed, sermon, study

### Key Routes

- `/` - Main entry point with available endpoints
- `/bot/start` - Check if Discord bot is running (auto-starts on first access)
- `/bot/health` - Check bot health status
- `/bot/info` - Get detailed container information
- `/bot/restart` - Force restart with new container instance
- `/test/rag` - Test AutoRAG API directly
- `/debug/env` - Check environment variables (development)
- `/container/:id` - Routes to specific container instance
- `/lb` - Load balances across 3 container instances
- `/singleton` - Single container instance pattern

### Container Configuration

The container setup in `wrangler.jsonc`:
- Class name: `MyContainer`
- Max instances: 10
- Uses Durable Objects for state management
- SQLite-backed storage
- Sleep timeout: 30 minutes (extended for Discord connection)
- Auto-start enabled (manualStart = false)

## Development Notes

1. **Discord Bot Development**: Edit `container_src/main.go` for bot logic
2. **Worker Development**: Edit `src/index.ts` for Worker routing and orchestration
3. **Environment Variables**: Copy `.dev.vars.example` to `.dev.vars` and fill in credentials
4. **Container Class**: Uses `@cloudflare/containers` helper library
5. **TypeScript**: Strict mode enabled, targets ES2021
6. **Go Dependencies**: Run `cd container_src && go mod tidy` after adding new packages

## Bot Response Modes

The Discord bot supports multiple response modes:
- **Default**: Detailed, comprehensive responses (3-4 paragraphs)
- **brief:** Concise answers (prefix message with "brief:")
- **sermon:** Full sermon outline (prefix with "sermon:")
- **study:** In-depth Bible study guide (prefix with "study:")

## Environment Variables

Required environment variables:
- `DISCORD_TOKEN`: Discord bot token
- `CF_API_TOKEN`: Cloudflare API token with AutoRAG access
- `CF_ACCOUNT_ID`: Cloudflare account ID
- `CF_RAG_NAME`: Name of your AutoRAG instance

## Important Files

- `wrangler.jsonc` - Cloudflare Workers and Container configuration
- `Dockerfile` - Container build configuration
- `src/index.ts` - Main Worker entry point with bot management routes
- `container_src/main.go` - Discord bot implementation with AutoRAG integration
- `.dev.vars.example` - Example environment variables
- `DISCORD_BOT_README.md` - Detailed bot setup and usage instructions

## AutoRAG API Integration

The bot uses Cloudflare's AutoRAG AI Search API:
- Endpoint: `https://api.cloudflare.com/client/v4/accounts/{account_id}/autorag/rags/{rag_name}/ai-search`
- Combines vector search and AI generation in a single API call
- Returns both generated response and source documents
- Supports query rewriting for better results

## Troubleshooting

1. **Bot not responding**: Check `/bot/health` endpoint and container logs
2. **Bot offline after deployment**: Container should auto-start; check environment variables
3. **AutoRAG errors**: Verify CF_RAG_NAME and API token permissions
4. **Response errors**: Check Discord message length limits (2000 chars)