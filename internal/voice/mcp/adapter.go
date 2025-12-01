package mcp

import (
	"encoding/json"
	"fmt"
	"strings"

	"brx-starter-kit/internal/voice/tools"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type mcpToolAdapter struct {
	server   *Server
	mcpTool  *mcp.Tool
	toolName string
}

func NewToolAdapter(server *Server, mcpTool *mcp.Tool) tools.Tool {
	return &mcpToolAdapter{
		server:   server,
		mcpTool:  mcpTool,
		toolName: fmt.Sprintf("mcp_%s_%s", server.Name(), mcpTool.Name),
	}
}

func (a *mcpToolAdapter) Name() string {
	return a.toolName
}

func (a *mcpToolAdapter) Description() string {
	return fmt.Sprintf("[MCP:%s] %s", a.server.Name(), a.mcpTool.Description)
}

func (a *mcpToolAdapter) Parameters() map[string]any {
	if a.mcpTool.InputSchema == nil {
		return map[string]any{
			"type":       "object",
			"properties": map[string]any{},
		}
	}

	if schema, ok := a.mcpTool.InputSchema.(map[string]any); ok {
		return schema
	}
	return map[string]any{
		"type":       "object",
		"properties": map[string]any{},
	}
}

func (a *mcpToolAdapter) Execute(ctx *tools.Context, argsJSON string) (string, error) {

	var args map[string]any
	if argsJSON != "" && argsJSON != "{}" {
		if err := json.Unmarshal([]byte(argsJSON), &args); err != nil {
			return "", fmt.Errorf("failed to parse arguments: %w", err)
		}
	}

	result, err := a.server.CallTool(ctx.Context(), a.mcpTool.Name, args)
	if err != nil {
		return "", err
	}

	return formatToolResult(result), nil
}

func formatToolResult(result *mcp.CallToolResult) string {
	if result == nil || len(result.Content) == 0 {
		return ""
	}

	var parts []string
	for _, content := range result.Content {
		switch c := content.(type) {
		case *mcp.TextContent:
			parts = append(parts, c.Text)
		case *mcp.ImageContent:
			parts = append(parts, fmt.Sprintf("[Image: %s]", c.MIMEType))
		case *mcp.EmbeddedResource:
			if c.Resource != nil {

				if c.Resource.Text != "" {
					parts = append(parts, c.Resource.Text)
				} else {
					parts = append(parts, fmt.Sprintf("[Resource: %s]", c.Resource.URI))
				}
			}
		default:

			if b, err := json.Marshal(content); err == nil {
				parts = append(parts, string(b))
			}
		}
	}

	return strings.Join(parts, "\n")
}

func RegisterServerTools(server *Server, registry *tools.Registry) int {
	count := 0
	for _, mcpTool := range server.Tools() {
		adapter := NewToolAdapter(server, mcpTool)
		if err := registry.Register(adapter); err == nil {
			count++
		}
	}
	return count
}
