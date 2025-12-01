package mcp

import "fmt"

type ErrInvalidConfig string

func (e ErrInvalidConfig) Error() string {
	return fmt.Sprintf("mcp: invalid config: %s", string(e))
}

var (
	ErrNotConnected     = fmt.Errorf("mcp: server not connected")
	ErrAlreadyConnected = fmt.Errorf("mcp: server already connected")
	ErrToolNotFound     = fmt.Errorf("mcp: tool not found")
)
