package mcp

import (
	"context"
	"sync"

	"brx-starter-kit/internal/voice/tools"

	"github.com/tech-arch1tect/brx/services/logging"
	"go.uber.org/zap"
)

type Manager struct {
	servers map[string]*Server
	logger  *logging.Service
	mu      sync.RWMutex
}

func NewManager(logger *logging.Service) *Manager {
	return &Manager{
		servers: make(map[string]*Server),
		logger:  logger,
	}
}

func (m *Manager) AddServer(ctx context.Context, config ServerConfig) error {
	if !config.Enabled {
		if m.logger != nil {
			m.logger.Info("MCP server disabled, skipping",
				zap.String("name", config.Name))
		}
		return nil
	}

	server := NewServer(config, m.logger)

	if err := server.Connect(ctx); err != nil {
		return err
	}

	m.mu.Lock()
	m.servers[config.Name] = server
	m.mu.Unlock()

	return nil
}

func (m *Manager) RemoveServer(name string) error {
	m.mu.Lock()
	server, exists := m.servers[name]
	if !exists {
		m.mu.Unlock()
		return ErrNotConnected
	}
	delete(m.servers, name)
	m.mu.Unlock()

	return server.Disconnect()
}

func (m *Manager) GetServer(name string) (*Server, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	server, exists := m.servers[name]
	return server, exists
}

func (m *Manager) Servers() []*Server {
	m.mu.RLock()
	defer m.mu.RUnlock()

	servers := make([]*Server, 0, len(m.servers))
	for _, s := range m.servers {
		servers = append(servers, s)
	}
	return servers
}

func (m *Manager) RegisterAllTools(registry *tools.Registry) int {
	m.mu.RLock()
	defer m.mu.RUnlock()

	totalCount := 0
	for _, server := range m.servers {
		count := RegisterServerTools(server, registry)
		totalCount += count

		if m.logger != nil {
			m.logger.Info("Registered MCP tools",
				zap.String("server", server.Name()),
				zap.Int("count", count))
		}
	}

	return totalCount
}

func (m *Manager) RegisterToolsFromServers(registry *tools.Registry, serverNames []string) int {
	m.mu.RLock()
	defer m.mu.RUnlock()

	totalCount := 0
	for _, name := range serverNames {
		server, exists := m.servers[name]
		if !exists {
			if m.logger != nil {
				m.logger.Warn("MCP server not connected, skipping tool registration",
					zap.String("server", name))
			}
			continue
		}

		count := RegisterServerTools(server, registry)
		totalCount += count

		if m.logger != nil {
			m.logger.Info("Registered MCP tools for device",
				zap.String("server", name),
				zap.Int("count", count))
		}
	}

	return totalCount
}

func (m *Manager) Close() error {
	m.mu.Lock()
	servers := make([]*Server, 0, len(m.servers))
	for _, s := range m.servers {
		servers = append(servers, s)
	}
	m.servers = make(map[string]*Server)
	m.mu.Unlock()

	var lastErr error
	for _, server := range servers {
		if err := server.Disconnect(); err != nil {
			lastErr = err
			if m.logger != nil {
				m.logger.Error("Failed to disconnect MCP server",
					zap.String("name", server.Name()),
					zap.Error(err))
			}
		}
	}

	return lastErr
}

func (m *Manager) ConnectAll(ctx context.Context, configs []ServerConfig) error {
	for _, config := range configs {
		if err := m.AddServer(ctx, config); err != nil {
			if m.logger != nil {
				m.logger.Error("Failed to connect MCP server",
					zap.String("name", config.Name),
					zap.Error(err))
			}

		}
	}
	return nil
}
