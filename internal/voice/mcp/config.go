package mcp

import "time"

type TransportType string

const (
	TransportStdio TransportType = "stdio"
	TransportHTTP  TransportType = "http"
)

type ServerConfig struct {
	Name string `json:"name"`

	Transport TransportType `json:"transport"`

	Command string `json:"command,omitempty"`

	Args []string `json:"args,omitempty"`

	Env map[string]string `json:"env,omitempty"`

	URL string `json:"url,omitempty"`

	Headers map[string]string `json:"headers,omitempty"`

	ConnectTimeout time.Duration `json:"connect_timeout,omitempty"`

	Enabled bool `json:"enabled"`
}

func (c *ServerConfig) Validate() error {
	if c.Name == "" {
		return ErrInvalidConfig("name is required")
	}

	switch c.Transport {
	case TransportStdio:
		if c.Command == "" {
			return ErrInvalidConfig("command is required for stdio transport")
		}
	case TransportHTTP:
		if c.URL == "" {
			return ErrInvalidConfig("url is required for http transport")
		}
	default:
		return ErrInvalidConfig("transport must be 'stdio' or 'http'")
	}

	return nil
}

func (c ServerConfig) WithDefaults() ServerConfig {
	if c.ConnectTimeout == 0 {
		c.ConnectTimeout = 30 * time.Second
	}
	return c
}
