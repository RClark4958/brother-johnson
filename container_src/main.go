package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
)

// AutoRAGRequest represents the request structure for Cloudflare AutoRAG AI Search
type AutoRAGRequest struct {
	Query         string `json:"query"`
	MaxNumResults int    `json:"max_num_results,omitempty"`
	RewriteQuery  bool   `json:"rewrite_query,omitempty"`
}

// AutoRAGResponse represents the response from Cloudflare AutoRAG
type AutoRAGResponse struct {
	Success bool `json:"success"`
	Result  struct {
		Object       string `json:"object"`
		SearchQuery  string `json:"search_query"`
		Response     string `json:"response"`
		Data         []struct {
			FileID     string                 `json:"file_id"`
			Filename   string                 `json:"filename"`
			Score      float64                `json:"score"`
			Attributes map[string]interface{} `json:"attributes"`
			Content    []struct {
				ID   string `json:"id"`
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
		} `json:"data"`
		HasMore  bool    `json:"has_more"`
		NextPage *string `json:"next_page"`
	} `json:"result"`
	Errors   []interface{} `json:"errors"`
	Messages []interface{} `json:"messages"`
}

var (
	discordToken    string
	cfAccountID     string
	cfAPIToken      string
	cfRAGName       string
	httpClient      *http.Client
	discordSession  *discordgo.Session
)

func init() {
	// Get environment variables
	discordToken = os.Getenv("DISCORD_TOKEN")
	cfAccountID = os.Getenv("CF_ACCOUNT_ID")
	cfAPIToken = os.Getenv("CF_API_TOKEN")
	cfRAGName = os.Getenv("CF_RAG_NAME")

	// RAG name must be provided via environment variable
	if cfRAGName == "" {
		log.Println("Warning: CF_RAG_NAME environment variable not set")
	}

	// Initialize HTTP client with timeout
	httpClient = &http.Client{
		Timeout: 30 * time.Second,
	}
}

func main() {
	// Start HTTP server for health checks
	go startHTTPServer()

	// Wait a moment for environment variables to be available
	time.Sleep(2 * time.Second)

	// Log environment status
	log.Printf("Environment check - Discord Token: %v, CF API Token: %v, CF Account ID: %s", 
		discordToken != "", cfAPIToken != "", cfAccountID)

	// Automatically start the Discord bot if credentials are available
	if discordToken != "" && cfAPIToken != "" {
		startError = startDiscordBot()
		if startError != nil {
			log.Printf("Failed to start Discord bot on container startup: %v", startError)
		} else {
			log.Println("Discord bot started automatically")
		}
	} else {
		log.Println("Discord bot not started - missing credentials")
		if discordToken == "" {
			log.Println("Missing DISCORD_TOKEN")
		}
		if cfAPIToken == "" {
			log.Println("Missing CF_API_TOKEN")
		}
	}

	// Keep the main goroutine running
	select {}
}

var botStarted bool
var startError error

func startDiscordBot() error {
	if botStarted {
		return nil
	}

	// Check if we have required environment variables
	if discordToken == "" {
		return fmt.Errorf("DISCORD_TOKEN is not set")
	}
	if cfAPIToken == "" {
		return fmt.Errorf("CF_API_TOKEN is not set")
	}

	// Create Discord session
	var err error
	discordSession, err = discordgo.New("Bot " + discordToken)
	if err != nil {
		return fmt.Errorf("error creating Discord session: %w", err)
	}

	// Register message handler
	discordSession.AddHandler(messageHandler)

	// Set intents
	discordSession.Identify.Intents = discordgo.IntentsGuildMessages | discordgo.IntentsDirectMessages

	// Open Discord websocket connection
	err = discordSession.Open()
	if err != nil {
		return fmt.Errorf("error opening Discord connection: %w", err)
	}

	botStarted = true
	log.Println("Discord bot successfully started")
	return nil
}

func startHTTPServer() {
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		if botStarted && discordSession != nil {
			// Check if Discord session is still connected
			if discordSession.State != nil && discordSession.State.User != nil {
				w.WriteHeader(http.StatusOK)
				w.Write([]byte(fmt.Sprintf("OK - Bot is running as %s#%s", discordSession.State.User.Username, discordSession.State.User.Discriminator)))
			} else {
				w.WriteHeader(http.StatusOK)
				w.Write([]byte("OK - Bot is starting up"))
			}
		} else if startError != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			w.Write([]byte(fmt.Sprintf("Error: %v", startError)))
		} else {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("OK - Bot not started yet"))
		}
	})

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		info := fmt.Sprintf("Church Talk Generator Bot Container\nStatus: %s\nDiscord Token Set: %v\nCF API Token Set: %v\nCF Account ID: %s\nCF RAG Name: %s",
			func() string {
				if botStarted {
					return "Running"
				} else if startError != nil {
					return "Error: " + startError.Error()
				} else {
					return "Ready"
				}
			}(),
			discordToken != "",
			cfAPIToken != "",
			cfAccountID,
			cfRAGName,
		)
		w.Write([]byte(info))
	})

	http.HandleFunc("/start", func(w http.ResponseWriter, r *http.Request) {
		if botStarted {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("Bot is already running"))
			return
		}

		// If no tokens in environment, check if they're passed via headers
		if discordToken == "" {
			if token := r.Header.Get("X-Discord-Token"); token != "" {
				discordToken = token
				log.Println("Discord token received via header")
			}
		}
		if cfAPIToken == "" {
			if token := r.Header.Get("X-CF-API-Token"); token != "" {
				cfAPIToken = token
				log.Println("CF API token received via header")
			}
		}

		startError = startDiscordBot()
		if startError != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(fmt.Sprintf("Failed to start bot: %v", startError)))
		} else {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("Bot started successfully"))
		}
	})

	http.HandleFunc("/test-rag", func(w http.ResponseWriter, r *http.Request) {
		// Test endpoint for AutoRAG
		query := r.URL.Query().Get("q")
		if query == "" {
			query = "What does the scripture say about faith?"
		}

		log.Printf("Test RAG endpoint called with query: %s", query)
		response, err := processQuery(query)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(fmt.Sprintf("Error: %v", err)))
		} else {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(response))
		}
	})

	log.Println("HTTP server listening on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("HTTP server error:", err)
	}
}

func messageHandler(s *discordgo.Session, m *discordgo.MessageCreate) {
	// Ignore messages from the bot itself
	if m.Author.ID == s.State.User.ID {
		return
	}

	// Check if bot is mentioned or in DM
	mentioned := false
	for _, mention := range m.Mentions {
		if mention.ID == s.State.User.ID {
			mentioned = true
			break
		}
	}

	isDM := m.GuildID == ""
	if !mentioned && !isDM {
		return
	}

	// Clean the message content
	content := strings.TrimSpace(m.Content)
	if mentioned {
		// Remove bot mention from message
		content = strings.Replace(content, "<@"+s.State.User.ID+">", "", -1)
		content = strings.Replace(content, "<@!"+s.State.User.ID+">", "", -1)
		content = strings.TrimSpace(content)
	}

	// Check for help command
	if strings.ToLower(content) == "help" || strings.ToLower(content) == "?" {
		helpMsg := `**Brother Johnson - Church Talk Generator** 🙏

I can help you explore scripture and generate church talks in different styles:

**Response Modes:**
• **Default**: Ask any question for a detailed response
• **brief:** Get a concise answer (e.g., "brief: What is faith?")
• **sermon:** Generate a full sermon outline (e.g., "sermon: The power of prayer")
• **study:** Create an in-depth Bible study guide (e.g., "study: Book of James")

**Examples:**
• "What does the Bible say about love?"
• "brief: Who was King David?"
• "sermon: Overcoming fear through faith"
• "study: The fruits of the Spirit"

I draw from thousands of church talks to provide scriptural, inspiring responses. How may I help you today?`
		s.ChannelMessageSend(m.ChannelID, helpMsg)
		return
	}

	// Check for special commands
	responseMode := "detailed" // default mode
	if strings.HasPrefix(strings.ToLower(content), "brief:") {
		responseMode = "brief"
		content = strings.TrimSpace(content[6:])
	} else if strings.HasPrefix(strings.ToLower(content), "sermon:") {
		responseMode = "sermon"
		content = strings.TrimSpace(content[7:])
	} else if strings.HasPrefix(strings.ToLower(content), "study:") {
		responseMode = "study"
		content = strings.TrimSpace(content[6:])
	}

	// Send typing indicator
	s.ChannelTyping(m.ChannelID)

	// Process the query
	log.Printf("Processing Discord message from %s (mode: %s): %s", m.Author.Username, responseMode, content)
	response, err := processQueryWithMode(content, responseMode)
	if err != nil {
		log.Printf("Error processing query from %s: %v", m.Author.Username, err)
		errorMsg := fmt.Sprintf("I encountered an error while processing your request: %v\n\nPlease try again or contact an administrator if the issue persists.", err)
		s.ChannelMessageSend(m.ChannelID, errorMsg)
		return
	}

	// Send response (Discord has 2000 char limit, so we might need to split)
	log.Printf("Sending response to %s, length: %d", m.Author.Username, len(response))
	if err := sendLongMessage(s, m.ChannelID, response); err != nil {
		log.Printf("Error sending response to Discord: %v", err)
		s.ChannelMessageSend(m.ChannelID, "I generated a response but encountered an error while sending it. The response may have been partially sent.")
	}
}

func processQuery(query string) (string, error) {
	return processQueryWithMode(query, "detailed")
}

func processQueryWithMode(query string, mode string) (string, error) {
	log.Printf("Processing query (mode: %s): %s", mode, query)
	
	// Use Cloudflare AutoRAG AI Search to generate response
	response, err := callAutoRAGWithMode(query, mode)
	if err != nil {
		log.Printf("AutoRAG query failed: %v", err)
		return "", fmt.Errorf("AutoRAG query failed: %w", err)
	}

	log.Printf("AutoRAG response received, length: %d", len(response))
	return response, nil
}

func callAutoRAG(query string) (string, error) {
	return callAutoRAGWithMode(query, "detailed")
}

func callAutoRAGWithMode(query string, mode string) (string, error) {
	var enhancedQuery string
	var maxResults int

	switch mode {
	case "brief":
		enhancedQuery = fmt.Sprintf("Please provide a brief, concise answer to: %s", query)
		maxResults = 3
	case "sermon":
		enhancedQuery = fmt.Sprintf(`Please create a complete sermon outline based on the following topic. Include:
1. An engaging introduction with a relevant story or illustration
2. 3-4 main points with supporting scriptures for each
3. Practical applications for each point
4. Personal examples or testimonies where appropriate
5. A powerful conclusion with a call to action

Topic: %s

Make this a full, detailed sermon that could be delivered in 20-30 minutes.`, query)
		maxResults = 15
	case "study":
		enhancedQuery = fmt.Sprintf(`Please provide an in-depth Bible study guide on the following topic. Include:
1. Historical and cultural context
2. Key scripture passages with verse-by-verse analysis
3. Original language insights (Greek/Hebrew) where relevant
4. Cross-references to related scriptures
5. Discussion questions for group study
6. Personal application points
7. Additional resources for further study

Topic: %s

Make this comprehensive and suitable for serious Bible students.`, query)
		maxResults = 20
	default: // "detailed"
		enhancedQuery = fmt.Sprintf(`Please provide a comprehensive and detailed response to the following question. Include relevant scriptures, examples, and practical applications where appropriate. Be thorough in your explanation.

Question: %s

Please make your response detailed, insightful, and at least 3-4 paragraphs long.`, query)
		maxResults = 10
	}

	// Prepare AutoRAG request
	ragReq := AutoRAGRequest{
		Query:         enhancedQuery,
		MaxNumResults: maxResults,
		RewriteQuery:  true,
	}

	jsonData, err := json.Marshal(ragReq)
	if err != nil {
		return "", err
	}

	// Create request
	url := fmt.Sprintf("https://api.cloudflare.com/client/v4/accounts/%s/autorag/rags/%s/ai-search", cfAccountID, cfRAGName)
	log.Printf("Calling AutoRAG API: %s", url)
	
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}

	req.Header.Set("Authorization", "Bearer "+cfAPIToken)
	req.Header.Set("Content-Type", "application/json")

	// Make request
	resp, err := httpClient.Do(req)
	if err != nil {
		log.Printf("HTTP request failed: %v", err)
		return "", err
	}
	defer resp.Body.Close()

	// Read the response body for debugging
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Failed to read response body: %v", err)
		return "", err
	}

	log.Printf("AutoRAG response status: %d", resp.StatusCode)
	log.Printf("AutoRAG response body: %s", string(body))

	// Parse response
	var ragResp AutoRAGResponse
	if err := json.Unmarshal(body, &ragResp); err != nil {
		log.Printf("Failed to parse AutoRAG response: %v", err)
		return "", fmt.Errorf("failed to parse response: %w", err)
	}

	if !ragResp.Success {
		log.Printf("AutoRAG request unsuccessful. Errors: %v, Messages: %v", ragResp.Errors, ragResp.Messages)
		return "", fmt.Errorf("AutoRAG request unsuccessful")
	}

	// Check if response is empty
	if ragResp.Result.Response == "" {
		log.Printf("AutoRAG returned empty response")
		return "", fmt.Errorf("AutoRAG returned empty response")
	}

	// Format response with sources if available
	response := ragResp.Result.Response
	if len(ragResp.Result.Data) > 0 {
		response += "\n\n📚 Sources:"
		for i, source := range ragResp.Result.Data {
			if i >= 3 { // Limit to top 3 sources
				break
			}
			// Extract filename and any relevant metadata
			response += fmt.Sprintf("\n• %s (score: %.2f)", source.Filename, source.Score)
			
			// Add preview text if available
			if len(source.Content) > 0 && source.Content[0].Text != "" {
				preview := source.Content[0].Text
				if len(preview) > 100 {
					preview = preview[:100] + "..."
				}
				response += fmt.Sprintf("\n  Preview: %s", preview)
			}
		}
	}

	return response, nil
}

func sendLongMessage(s *discordgo.Session, channelID string, message string) error {
	// Discord has a 2000 character limit per message
	const maxLength = 1900 // Leave some buffer
	
	if len(message) <= maxLength {
		_, err := s.ChannelMessageSend(channelID, message)
		return err
	}
	
	// Split message into chunks
	chunks := splitMessage(message, maxLength)
	for i, chunk := range chunks {
		_, err := s.ChannelMessageSend(channelID, chunk)
		if err != nil {
			return fmt.Errorf("failed to send chunk %d/%d: %w", i+1, len(chunks), err)
		}
		time.Sleep(500 * time.Millisecond) // Small delay between messages
	}
	
	return nil
}

func splitMessage(message string, maxLength int) []string {
	var chunks []string
	
	// Try to split on paragraph boundaries first
	paragraphs := strings.Split(message, "\n\n")
	currentChunk := ""
	
	for _, para := range paragraphs {
		if len(currentChunk)+len(para)+2 > maxLength {
			if currentChunk != "" {
				chunks = append(chunks, strings.TrimSpace(currentChunk))
				currentChunk = para
			} else {
				// Single paragraph too long, split it
				words := strings.Fields(para)
				for _, word := range words {
					if len(currentChunk)+len(word)+1 > maxLength {
						chunks = append(chunks, strings.TrimSpace(currentChunk))
						currentChunk = word
					} else {
						if currentChunk != "" {
							currentChunk += " "
						}
						currentChunk += word
					}
				}
			}
		} else {
			if currentChunk != "" {
				currentChunk += "\n\n"
			}
			currentChunk += para
		}
	}
	
	if currentChunk != "" {
		chunks = append(chunks, strings.TrimSpace(currentChunk))
	}
	
	return chunks
}