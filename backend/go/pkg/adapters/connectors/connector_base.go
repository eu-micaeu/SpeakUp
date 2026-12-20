package connectors

import "context"

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type AIConnector interface {
	GenerateResponse(ctx context.Context, message string) (string, error)
}

type OptionableConnector interface {
	AIConnector
	GenerateResponseWithOptions(ctx context.Context, message string, system string, options map[string]any) (string, error)
}

type ChatConnector interface {
	AIConnector
	GenerateChatWithOptions(ctx context.Context, messages []ChatMessage, options map[string]any) (string, error)
}

