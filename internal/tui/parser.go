package tui

import (
	"encoding/json"
	"strings"
	"time"
)

// ParsedMessage represents a human-readable message extracted from Claude output
type ParsedMessage struct {
	Text      string
	Timestamp time.Time
	IsResult  bool // True if this is a final result message
}

// StreamEvent types from --output-format stream-json
type StreamMessage struct {
	Type       string          `json:"type"`
	Subtype    string          `json:"subtype,omitempty"`
	Message    *AssistantMsg   `json:"message,omitempty"`
	Result     *ResultData     `json:"result,omitempty"`
	ContentBlock *ContentBlock `json:"content_block,omitempty"`
}

// AssistantMsg represents an assistant message
type AssistantMsg struct {
	Role    string         `json:"role"`
	Content []ContentBlock `json:"content"`
}

// ContentBlock represents a content block in the message
type ContentBlock struct {
	Type  string `json:"type"`
	Text  string `json:"text,omitempty"`
	Name  string `json:"name,omitempty"`  // For tool_use
	Input any    `json:"input,omitempty"` // For tool_use
}

// ResultData contains the final result
type ResultData struct {
	Type    string `json:"type"`
	Subtype string `json:"subtype,omitempty"`
}

// UsageInfo contains token usage information from Claude's output
type UsageInfo struct {
	InputTokens              int64 `json:"input_tokens"`
	OutputTokens             int64 `json:"output_tokens"`
	CacheCreationInputTokens int64 `json:"cache_creation_input_tokens"`
	CacheReadInputTokens     int64 `json:"cache_read_input_tokens"`
}

// ParseClaudeOutput parses a line of Claude's stream-json output
// Returns the extracted text and whether it's a human-readable message
func ParseClaudeOutput(line string) (string, bool) {
	line = strings.TrimSpace(line)
	if line == "" {
		return "", false
	}

	var msg StreamMessage
	if err := json.Unmarshal([]byte(line), &msg); err != nil {
		// Not JSON - might be plain text output
		return "", false
	}

	// Handle different message types
	switch msg.Type {
	case "assistant":
		// This is a complete assistant message (less common in streaming)
		if msg.Message != nil {
			return extractTextFromContent(msg.Message.Content), true
		}

	case "content_block_start":
		// Start of a content block - check if it's text
		if msg.ContentBlock != nil && msg.ContentBlock.Type == "text" && msg.ContentBlock.Text != "" {
			return msg.ContentBlock.Text, true
		}

	case "content_block_delta":
		// Delta update to content (streaming text)
		// The structure is slightly different - text is in delta field
		// Try to extract from raw JSON
		var rawMsg map[string]any
		if err := json.Unmarshal([]byte(line), &rawMsg); err == nil {
			if delta, ok := rawMsg["delta"].(map[string]any); ok {
				if text, ok := delta["text"].(string); ok && text != "" {
					return text, true
				}
			}
		}

	case "result":
		// Final result - could indicate completion
		if msg.Result != nil && msg.Result.Subtype == "success" {
			return "", false // Don't show success as a message
		}

	case "message":
		// Sometimes the full message comes through
		var rawMsg map[string]any
		if err := json.Unmarshal([]byte(line), &rawMsg); err == nil {
			if content, ok := rawMsg["content"].([]any); ok {
				var texts []string
				for _, block := range content {
					if b, ok := block.(map[string]any); ok {
						if b["type"] == "text" {
							if text, ok := b["text"].(string); ok && text != "" {
								texts = append(texts, text)
							}
						}
					}
				}
				if len(texts) > 0 {
					return strings.Join(texts, "\n"), true
				}
			}
		}
	}

	return "", false
}

// extractTextFromContent extracts text from content blocks
func extractTextFromContent(content []ContentBlock) string {
	var texts []string
	for _, block := range content {
		if block.Type == "text" && block.Text != "" {
			texts = append(texts, block.Text)
		}
	}
	return strings.Join(texts, "\n")
}

// IsToolUseMessage checks if the line indicates tool use
func IsToolUseMessage(line string) (string, bool) {
	var msg StreamMessage
	if err := json.Unmarshal([]byte(line), &msg); err != nil {
		return "", false
	}

	// Check for content_block_start format (streaming mode)
	if msg.Type == "content_block_start" && msg.ContentBlock != nil && msg.ContentBlock.Type == "tool_use" {
		return msg.ContentBlock.Name, true
	}

	// Check for assistant message format with tool_use in content array
	if msg.Type == "assistant" && msg.Message != nil {
		for _, block := range msg.Message.Content {
			if block.Type == "tool_use" && block.Name != "" {
				return block.Name, true
			}
		}
	}

	// Also check raw JSON for nested message.content format
	var rawMsg map[string]any
	if err := json.Unmarshal([]byte(line), &rawMsg); err == nil {
		if msgObj, ok := rawMsg["message"].(map[string]any); ok {
			if content, ok := msgObj["content"].([]any); ok {
				for _, block := range content {
					if b, ok := block.(map[string]any); ok {
						if b["type"] == "tool_use" {
							if name, ok := b["name"].(string); ok && name != "" {
								return name, true
							}
						}
					}
				}
			}
		}
	}

	return "", false
}

// IsToolEndMessage checks if the line indicates a tool use block has ended
// This detects {"type": "content_block_stop", ...} messages in stream output
func IsToolEndMessage(line string) bool {
	var msg map[string]any
	if err := json.Unmarshal([]byte(line), &msg); err != nil {
		return false
	}

	if msgType, ok := msg["type"].(string); ok {
		return msgType == "content_block_stop"
	}

	return false
}

// IsErrorMessage checks if the line is an error message
func IsErrorMessage(line string) bool {
	var msg map[string]any
	if err := json.Unmarshal([]byte(line), &msg); err != nil {
		return false
	}

	if msgType, ok := msg["type"].(string); ok {
		return msgType == "error"
	}

	return false
}

// ParseResultMessage extracts result information
func ParseResultMessage(line string) (isComplete bool, isSuccess bool) {
	var msg StreamMessage
	if err := json.Unmarshal([]byte(line), &msg); err != nil {
		return false, false
	}

	if msg.Type == "result" && msg.Result != nil {
		return true, msg.Result.Subtype == "success"
	}

	return false, false
}

// ParseUsageInfo extracts token usage information from Claude's output
// Returns usage info and whether it was found
func ParseUsageInfo(line string) (*UsageInfo, bool) {
	line = strings.TrimSpace(line)
	if line == "" {
		return nil, false
	}

	var rawMsg map[string]any
	if err := json.Unmarshal([]byte(line), &rawMsg); err != nil {
		return nil, false
	}

	// Look for usage in different message structures
	// Type "message" with usage field
	if usage, ok := rawMsg["usage"].(map[string]any); ok {
		return extractUsage(usage), true
	}

	// Type "message" with message.usage
	if msg, ok := rawMsg["message"].(map[string]any); ok {
		if usage, ok := msg["usage"].(map[string]any); ok {
			return extractUsage(usage), true
		}
	}

	// Result type may have usage
	if rawMsg["type"] == "result" {
		if usage, ok := rawMsg["usage"].(map[string]any); ok {
			return extractUsage(usage), true
		}
	}

	return nil, false
}

// extractUsage extracts UsageInfo from a map
func extractUsage(usage map[string]any) *UsageInfo {
	info := &UsageInfo{}

	if v, ok := usage["input_tokens"].(float64); ok {
		info.InputTokens = int64(v)
	}
	if v, ok := usage["output_tokens"].(float64); ok {
		info.OutputTokens = int64(v)
	}
	if v, ok := usage["cache_creation_input_tokens"].(float64); ok {
		info.CacheCreationInputTokens = int64(v)
	}
	if v, ok := usage["cache_read_input_tokens"].(float64); ok {
		info.CacheReadInputTokens = int64(v)
	}

	return info
}
