package tools

import (
	"context"
	"encoding/json"
	"errors"

	"brx-starter-kit/internal/voice/llm"
)

var (
	ErrToolNotFound        = errors.New("tool not found")
	ErrToolExecutionFailed = errors.New("tool execution failed")
)

type Context struct {
	ctx                 context.Context
	Speak               func(text string, startListening bool) error
	WaitForUserInput    func() (string, error)
	DeviceID            string
	SessionID           string
	ConversationHistory []llm.Message
	Custom              map[string]any
}

func (c *Context) Context() context.Context {
	return c.ctx
}

func NewContext(ctx context.Context) *Context {
	return &Context{
		ctx:    ctx,
		Custom: make(map[string]any),
	}
}

type Tool interface {
	Name() string
	Description() string
	Parameters() map[string]any
	Execute(ctx *Context, args string) (string, error)
}

func Definition(t Tool) llm.Tool {
	return llm.Tool{
		Name:        t.Name(),
		Description: t.Description(),
		Parameters:  t.Parameters(),
	}
}

func ParseArgs[T any](args string) (T, error) {
	var result T
	if err := json.Unmarshal([]byte(args), &result); err != nil {
		return result, err
	}
	return result, nil
}

type SimpleHandler func(ctx *Context, args string) (string, error)

type simpleToolWrapper struct {
	name        string
	description string
	parameters  map[string]any
	handler     SimpleHandler
}

func (w *simpleToolWrapper) Name() string               { return w.name }
func (w *simpleToolWrapper) Description() string        { return w.description }
func (w *simpleToolWrapper) Parameters() map[string]any { return w.parameters }
func (w *simpleToolWrapper) Execute(ctx *Context, args string) (string, error) {
	return w.handler(ctx, args)
}

func NewSimpleTool(name, description string, parameters map[string]any, handler SimpleHandler) Tool {
	return &simpleToolWrapper{
		name:        name,
		description: description,
		parameters:  parameters,
		handler:     handler,
	}
}
