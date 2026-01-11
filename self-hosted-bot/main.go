package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/joho/godotenv"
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
		Object      string `json:"object"`
		SearchQuery string `json:"search_query"`
		Response    string `json:"response"`
		Data        []struct {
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
	discordToken string
	cfAccountID  string
	cfAPIToken   string
	cfRAGName    string
	httpClient   *http.Client
)

func init() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Get environment variables
	discordToken = os.Getenv("DISCORD_TOKEN")
	cfAccountID = os.Getenv("CF_ACCOUNT_ID")
	cfAPIToken = os.Getenv("CF_API_TOKEN")
	cfRAGName = os.Getenv("CF_RAG_NAME")

	// Validate required environment variables
	if discordToken == "" {
		log.Fatal("DISCORD_TOKEN is required")
	}
	if cfAPIToken == "" {
		log.Fatal("CF_API_TOKEN is required")
	}
	if cfAccountID == "" {
		log.Fatal("CF_ACCOUNT_ID is required")
	}
	if cfRAGName == "" {
		log.Fatal("CF_RAG_NAME is required")
	}

	// Initialize HTTP client with timeout
	httpClient = &http.Client{
		Timeout: 30 * time.Second,
	}
}

func main() {
	// Create Discord session
	dg, err := discordgo.New("Bot " + discordToken)
	if err != nil {
		log.Fatal("Error creating Discord session:", err)
	}

	// Register message handler
	dg.AddHandler(messageHandler)

	// Set intents
	dg.Identify.Intents = discordgo.IntentsGuildMessages | discordgo.IntentsDirectMessages

	// Open Discord websocket connection
	err = dg.Open()
	if err != nil {
		log.Fatal("Error opening Discord connection:", err)
	}
	defer dg.Close()

	// Log bot info
	log.Printf("Bot is now running as %s#%s. Press CTRL-C to exit.", dg.State.User.Username, dg.State.User.Discriminator)

	// Wait for interrupt signal to gracefully shutdown
	sc := make(chan os.Signal, 1)
	signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-sc

	log.Println("Bot shutting down...")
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

	// Send response
	log.Printf("Sending response to %s, length: %d", m.Author.Username, len(response))
	if err := sendLongMessage(s, m.ChannelID, response); err != nil {
		log.Printf("Error sending response to Discord: %v", err)
		s.ChannelMessageSend(m.ChannelID, "I generated a response but encountered an error while sending it. The response may have been partially sent.")
	}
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

	// Read the response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Failed to read response body: %v", err)
		return "", err
	}

	log.Printf("AutoRAG response status: %d", resp.StatusCode)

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