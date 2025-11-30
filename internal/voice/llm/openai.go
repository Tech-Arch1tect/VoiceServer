package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/tech-arch1tect/brx/services/logging"
	"go.uber.org/zap"
)

type OpenAIConfig struct {
	BaseURL     string            `json:"base_url"`
	APIKey      string            `json:"api_key,omitempty"`
	Model       string            `json:"model"`
	Temperature float64           `json:"temperature"`
	MaxTokens   int               `json:"max_tokens"`
	Timeout     time.Duration     `json:"timeout"`
	MaxRetries  int               `json:"max_retries"`
	RetryDelay  time.Duration     `json:"retry_delay"`
	Headers     map[string]string `json:"headers,omitempty"`
	Logger      *logging.Service
}

func DefaultOpenAIConfig() OpenAIConfig {
	return OpenAIConfig{
		BaseURL:     "http://localhost:1234",
		Model:       "default",
		Temperature: 0.7,
		MaxTokens:   500,
		Timeout:     60 * time.Second,
		MaxRetries:  0,
		RetryDelay:  1 * time.Second,
	}
}

func (c OpenAIConfig) Validate() error {
	if c.BaseURL == "" {
		return errors.New("llm: base_url is required")
	}
	if c.Temperature < 0 || c.Temperature > 2.0 {
		return errors.New("llm: temperature must be between 0.0 and 2.0")
	}
	if c.MaxTokens < 0 {
		return errors.New("llm: max_tokens cannot be negative")
	}
	if c.Timeout < 0 {
		return errors.New("llm: timeout cannot be negative")
	}
	if c.MaxRetries < 0 {
		return errors.New("llm: max_retries cannot be negative")
	}
	return nil
}

func (c OpenAIConfig) WithDefaults() OpenAIConfig {
	if c.BaseURL == "" {
		c.BaseURL = "http://localhost:1234"
	}
	if c.Model == "" {
		c.Model = "default"
	}
	if c.Temperature == 0 {
		c.Temperature = 0.7
	}
	if c.MaxTokens == 0 {
		c.MaxTokens = 500
	}
	if c.Timeout == 0 {
		c.Timeout = 60 * time.Second
	}
	if c.RetryDelay == 0 {
		c.RetryDelay = 1 * time.Second
	}
	return c
}

type OpenAIProvider struct {
	config OpenAIConfig
	client *http.Client
}

func NewOpenAIProvider(config OpenAIConfig) (*OpenAIProvider, error) {
	config = config.WithDefaults()
	if err := config.Validate(); err != nil {
		return nil, err
	}
	return &OpenAIProvider{
		config: config,
		client: &http.Client{Timeout: config.Timeout},
	}, nil
}

func (p *OpenAIProvider) Name() string {
	return "openai-llm"
}

func (p *OpenAIProvider) Generate(ctx context.Context, messages []Message, opts Options) (*Response, error) {
	apiMessages := make([]openaiMessage, 0, len(messages)+1)

	if opts.SystemPrompt != "" {
		apiMessages = append(apiMessages, openaiMessage{
			Role:    "system",
			Content: opts.SystemPrompt,
		})
	}

	for _, msg := range messages {
		apiMsg := openaiMessage{
			Role:       msg.Role,
			Content:    msg.Content,
			ToolCallID: msg.ToolCallID,
		}

		if len(msg.ToolCalls) > 0 {
			apiMsg.ToolCalls = make([]openaiToolCall, len(msg.ToolCalls))
			for i, tc := range msg.ToolCalls {
				apiMsg.ToolCalls[i] = openaiToolCall{
					ID:   tc.ID,
					Type: "function",
					Function: openaiFunction{
						Name:      tc.Name,
						Arguments: tc.Arguments,
					},
				}
			}
		}

		apiMessages = append(apiMessages, apiMsg)
	}

	temperature := opts.Temperature
	if temperature == 0 {
		temperature = p.config.Temperature
	}
	maxTokens := opts.MaxTokens
	if maxTokens == 0 {
		maxTokens = p.config.MaxTokens
	}

	reqBody := openaiRequest{
		Model:       p.config.Model,
		Messages:    apiMessages,
		Temperature: temperature,
		MaxTokens:   maxTokens,
	}

	if len(opts.Tools) > 0 {
		reqBody.Tools = make([]openaiTool, len(opts.Tools))
		for i, tool := range opts.Tools {
			reqBody.Tools[i] = openaiTool{
				Type:     "function",
				Function: openaiToolDef(tool),
			}
		}
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("llm: failed to marshal request: %w", err)
	}

	if p.config.Logger != nil {
		p.config.Logger.Debug("LLM request", zap.String("body", string(bodyBytes)))
	}

	var resp *http.Response
	var lastErr error

	for attempt := 0; attempt <= p.config.MaxRetries; attempt++ {
		if attempt > 0 {
			delay := p.config.RetryDelay * time.Duration(1<<(attempt-1))
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(delay):
			}
		}

		resp, lastErr = p.doRequest(ctx, bodyBytes)
		if lastErr == nil {
			break
		}
	}

	if lastErr != nil {
		return nil, fmt.Errorf("llm: request failed after %d retries: %w", p.config.MaxRetries, lastErr)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("llm: failed to read response: %w", err)
	}

	if p.config.Logger != nil {
		p.config.Logger.Debug("LLM response",
			zap.Int("statusCode", resp.StatusCode),
			zap.String("body", string(respBody)))
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("llm: API error (status %d): %s", resp.StatusCode, string(respBody))
	}

	var apiResp openaiResponse
	if err := json.Unmarshal(respBody, &apiResp); err != nil {
		return nil, fmt.Errorf("llm: failed to parse response: %w", err)
	}

	if len(apiResp.Choices) == 0 {
		return nil, ErrGenerationFailed
	}

	result := &Response{
		Content:      apiResp.Choices[0].Message.Content,
		FinishReason: apiResp.Choices[0].FinishReason,
	}

	if len(apiResp.Choices[0].Message.ToolCalls) > 0 {
		result.ToolCalls = make([]ToolCall, len(apiResp.Choices[0].Message.ToolCalls))
		for i, tc := range apiResp.Choices[0].Message.ToolCalls {
			result.ToolCalls[i] = ToolCall{
				ID:        tc.ID,
				Name:      tc.Function.Name,
				Arguments: tc.Function.Arguments,
			}
		}
	}

	if apiResp.Usage != nil {
		result.Usage = &Usage{
			PromptTokens:     apiResp.Usage.PromptTokens,
			CompletionTokens: apiResp.Usage.CompletionTokens,
			TotalTokens:      apiResp.Usage.TotalTokens,
		}
	}

	return result, nil
}

func (p *OpenAIProvider) doRequest(ctx context.Context, body []byte) (*http.Response, error) {
	url := fmt.Sprintf("%s/v1/chat/completions", p.config.BaseURL)
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if p.config.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+p.config.APIKey)
	}

	for k, v := range p.config.Headers {
		req.Header.Set(k, v)
	}

	return p.client.Do(req)
}

func (p *OpenAIProvider) GenerateSimple(ctx context.Context, prompt string, opts Options) (*Response, error) {
	messages := []Message{
		{Role: "user", Content: prompt},
	}
	return p.Generate(ctx, messages, opts)
}

func (p *OpenAIProvider) Close() error {
	p.client.CloseIdleConnections()
	return nil
}

type openaiMessage struct {
	Role       string           `json:"role"`
	Content    string           `json:"content,omitempty"`
	ToolCalls  []openaiToolCall `json:"tool_calls,omitempty"`
	ToolCallID string           `json:"tool_call_id,omitempty"`
}

type openaiToolCall struct {
	ID       string         `json:"id"`
	Type     string         `json:"type"`
	Function openaiFunction `json:"function"`
}

type openaiFunction struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

type openaiTool struct {
	Type     string        `json:"type"`
	Function openaiToolDef `json:"function"`
}

type openaiToolDef struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters,omitempty"`
}

type openaiRequest struct {
	Model       string          `json:"model"`
	Messages    []openaiMessage `json:"messages"`
	Temperature float64         `json:"temperature,omitempty"`
	MaxTokens   int             `json:"max_tokens,omitempty"`
	Tools       []openaiTool    `json:"tools,omitempty"`
}

type openaiResponse struct {
	Choices []openaiChoice `json:"choices"`
	Usage   *openaiUsage   `json:"usage,omitempty"`
}

type openaiChoice struct {
	Message      openaiMessage `json:"message"`
	FinishReason string        `json:"finish_reason"`
}

type openaiUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}
