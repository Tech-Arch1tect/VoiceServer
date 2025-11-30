package builtin

import (
	"brx-starter-kit/internal/voice/tools"
)

func RegisterAll(registry *tools.Registry) {
	registry.Register(NewRequestUserInput())
}
