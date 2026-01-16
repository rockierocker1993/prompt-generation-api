package models

// PromptRequest represents the request structure for prompt generation
type PromptRequest struct {
	Topic     string   `json:"topic"`
	Context   string   `json:"context"`
	Style     string   `json:"style"`
	Keywords  []string `json:"keywords"`
	MaxLength int      `json:"max_length"`
}

// PromptResponse represents the response structure
type PromptResponse struct {
	Prompt string `json:"prompt"`
	Status string `json:"status"`
}
