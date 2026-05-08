// Package ai defines the common interface for AI providers and message types.
package ai

import "context"

// Role represents the speaker role in a conversation.
type Role string

const (
	RoleSystem    Role = "system"
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
)

// Message is a single turn in the conversation history.
type Message struct {
	Role    Role   `json:"role"`
	Content string `json:"content"`
}

// StreamFunc is called incrementally as the AI streams a response.
// chunk contains the latest token(s); done signals end of stream.
type StreamFunc func(chunk string, done bool)

// Client is the common interface every AI backend must implement.
type Client interface {
	// Chat sends the conversation history to the AI and streams the response.
	// StreamFunc is called for each chunk; final call has done=true.
	Chat(ctx context.Context, messages []Message, fn StreamFunc) error

	// ListModels returns the available model names for this provider.
	ListModels(ctx context.Context) ([]string, error)

	// ProviderName returns a human-readable name for the provider.
	ProviderName() string
}
