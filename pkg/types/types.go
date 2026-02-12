package types

import "context"

type Model interface {
	Generate(ctx context.Context, prompt string) (string, error)
}

type Tool func(ctx context.Context, input interface{}) (interface{}, error)

type Message struct {
	Role    string
	Content string
}

type AgentConfig struct {
	Name        string
	Model       Model
	MaxTokens   int
	Temperature float32
}
