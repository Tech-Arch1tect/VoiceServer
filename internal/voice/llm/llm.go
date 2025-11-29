package llm

import (
	"context"
	"errors"
)

var (
	ErrGenerationFailed = errors.New("text generation failed")
	ErrContextTooLong   = errors.New("context too long for model")
)

type Message struct {
	Role       string
	Content    string
	ToolCalls  []ToolCall
	ToolCallID string
}

type ToolCall struct {
	ID        string
	Name      string
	Arguments string
}

type Tool struct {
	Name        string
	Description string
	Parameters  map[string]any
}

type Response struct {
	Content      string
	ToolCalls    []ToolCall
	FinishReason string
	Usage        *Usage
}

func (r *Response) HasToolCalls() bool {
	return len(r.ToolCalls) > 0
}

type Usage struct {
	PromptTokens     int
	CompletionTokens int
	TotalTokens      int
}

type Options struct {
	Temperature  float64
	MaxTokens    int
	SystemPrompt string
	Tools        []Tool
}

func DefaultOptions() Options {
	return Options{
		Temperature: 0.7,
		MaxTokens:   500,
	}
}

type Provider interface {
	Name() string
	Generate(ctx context.Context, messages []Message, opts Options) (*Response, error)
	GenerateSimple(ctx context.Context, prompt string, opts Options) (*Response, error)
	Close() error
}
