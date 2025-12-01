package mcp

import (
	"context"
	"fmt"
	"os/exec"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/tech-arch1tect/brx/services/logging"
	"go.uber.org/zap"
)

type Server struct {
	config  ServerConfig
	logger  *logging.Service
	client  *mcp.Client
	session *mcp.ClientSession
	cmd     *exec.Cmd

	mu        sync.RWMutex
	connected bool
	tools     []*mcp.Tool
}

func NewServer(config ServerConfig, logger *logging.Service) *Server {
	config = config.WithDefaults()
	return &Server{
		config: config,
		logger: logger,
	}
}

func (s *Server) Name() string {
	return s.config.Name
}

func (s *Server) Connected() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.connected
}

func (s *Server) Connect(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.connected {
		return ErrAlreadyConnected
	}

	if err := s.config.Validate(); err != nil {
		return err
	}

	s.client = mcp.NewClient(
		&mcp.Implementation{
			Name:    "voice-assistant",
			Version: "1.0.0",
		},
		nil,
	)

	var transport mcp.Transport
	var err error

	switch s.config.Transport {
	case TransportStdio:
		transport, err = s.createStdioTransport()
	case TransportHTTP:
		transport, err = s.createHTTPTransport()
	default:
		return ErrInvalidConfig("unsupported transport type")
	}

	if err != nil {
		return fmt.Errorf("failed to create transport: %w", err)
	}

	connectCtx, cancel := context.WithTimeout(ctx, s.config.ConnectTimeout)
	defer cancel()

	if s.logger != nil {
		s.logger.Info("Connecting to MCP server",
			zap.String("name", s.config.Name),
			zap.String("transport", string(s.config.Transport)))
	}

	session, err := s.client.Connect(connectCtx, transport, nil)
	if err != nil {
		return fmt.Errorf("failed to connect: %w", err)
	}

	s.session = session
	s.connected = true

	if err := s.discoverTools(ctx); err != nil {
		s.logger.Warn("Failed to discover tools",
			zap.String("server", s.config.Name),
			zap.Error(err))
	}

	if s.logger != nil {
		s.logger.Info("Connected to MCP server",
			zap.String("name", s.config.Name),
			zap.Int("toolCount", len(s.tools)))
	}

	return nil
}

func (s *Server) createStdioTransport() (mcp.Transport, error) {
	s.cmd = exec.Command(s.config.Command, s.config.Args...)

	if len(s.config.Env) > 0 {
		env := s.cmd.Environ()
		for k, v := range s.config.Env {
			env = append(env, fmt.Sprintf("%s=%s", k, v))
		}
		s.cmd.Env = env
	}

	return &mcp.CommandTransport{
		Command: s.cmd,
	}, nil
}

func (s *Server) createHTTPTransport() (mcp.Transport, error) {
	transport := &mcp.SSEClientTransport{
		Endpoint: s.config.URL,
	}

	return transport, nil
}

func (s *Server) discoverTools(ctx context.Context) error {
	if s.session == nil {
		return ErrNotConnected
	}

	result, err := s.session.ListTools(ctx, nil)
	if err != nil {
		return err
	}

	s.tools = result.Tools

	if s.logger != nil {
		for _, tool := range s.tools {
			s.logger.Debug("Discovered MCP tool",
				zap.String("server", s.config.Name),
				zap.String("tool", tool.Name),
				zap.String("description", tool.Description))
		}
	}

	return nil
}

func (s *Server) Tools() []*mcp.Tool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.tools
}

func (s *Server) CallTool(ctx context.Context, name string, args map[string]any) (*mcp.CallToolResult, error) {
	s.mu.RLock()
	session := s.session
	connected := s.connected
	s.mu.RUnlock()

	if !connected || session == nil {
		return nil, ErrNotConnected
	}

	if s.logger != nil {
		s.logger.Debug("Calling MCP tool",
			zap.String("server", s.config.Name),
			zap.String("tool", name),
			zap.Any("args", args))
	}

	result, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      name,
		Arguments: args,
	})

	if err != nil {
		if s.logger != nil {
			s.logger.Error("MCP tool call failed",
				zap.String("server", s.config.Name),
				zap.String("tool", name),
				zap.Error(err))
		}
		return nil, err
	}

	if s.logger != nil {
		s.logger.Debug("MCP tool call completed",
			zap.String("server", s.config.Name),
			zap.String("tool", name))
	}

	return result, nil
}

func (s *Server) Disconnect() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.connected {
		return nil
	}

	if s.logger != nil {
		s.logger.Info("Disconnecting from MCP server",
			zap.String("name", s.config.Name))
	}

	var err error
	if s.session != nil {
		err = s.session.Close()
		s.session = nil
	}

	if s.cmd != nil && s.cmd.Process != nil {
		s.cmd.Process.Kill()
		s.cmd = nil
	}

	s.connected = false
	s.tools = nil

	return err
}
