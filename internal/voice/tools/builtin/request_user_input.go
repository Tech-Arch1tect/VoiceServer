package builtin

import (
	"fmt"

	"brx-starter-kit/internal/voice/tools"
)

type RequestUserInputConfig struct {
	Name        string
	Description string
}

func DefaultRequestUserInputConfig() RequestUserInputConfig {
	return RequestUserInputConfig{
		Name:        "request_user_input",
		Description: "Ask the user a clarifying question and wait for their response. Use this when you need more information to properly answer the user's request.",
	}
}

type requestUserInputTool struct {
	config RequestUserInputConfig
}

func NewRequestUserInput() tools.Tool {
	return NewRequestUserInputWithConfig(DefaultRequestUserInputConfig())
}

func NewRequestUserInputWithConfig(config RequestUserInputConfig) tools.Tool {
	if config.Name == "" {
		config.Name = "request_user_input"
	}
	if config.Description == "" {
		config.Description = DefaultRequestUserInputConfig().Description
	}
	return &requestUserInputTool{config: config}
}

func (t *requestUserInputTool) Name() string {
	return t.config.Name
}

func (t *requestUserInputTool) Description() string {
	return t.config.Description
}

func (t *requestUserInputTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"question": map[string]any{
				"type":        "string",
				"description": "The question to ask the user",
			},
		},
		"required": []string{"question"},
	}
}

func (t *requestUserInputTool) Execute(ctx *tools.Context, argsJSON string) (string, error) {
	args, err := tools.ParseArgs[requestUserInputArgs](argsJSON)
	if err != nil {
		return "", fmt.Errorf("failed to parse arguments: %w", err)
	}

	if args.Question == "" {
		return "", fmt.Errorf("question is required")
	}

	if ctx.Speak == nil {
		return "", fmt.Errorf("speak function not available in context")
	}
	if err := ctx.Speak(args.Question, true); err != nil {
		return "", fmt.Errorf("failed to speak question: %w", err)
	}

	if ctx.WaitForUserInput == nil {
		return "", fmt.Errorf("waitForUserInput function not available in context")
	}

	response, err := ctx.WaitForUserInput()
	if err != nil {
		return "", fmt.Errorf("failed to get user response: %w", err)
	}

	return response, nil
}

type requestUserInputArgs struct {
	Question string `json:"question"`
}
