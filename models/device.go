package models

import (
	"gorm.io/gorm"
)

type Device struct {
	gorm.Model
	Name          string `json:"name" gorm:"not null"`
	Host          string `json:"host" gorm:"not null"`
	Port          string `json:"port" gorm:"default:6053"`
	EncryptionKey string `json:"-" gorm:"not null"`
	Enabled       bool   `json:"enabled" gorm:"default:true"`

	STTProviderType string `json:"stt_provider_type"`
	STTConfigID     *uint  `json:"stt_config_id"`

	TTSProviderType string `json:"tts_provider_type"`
	TTSConfigID     *uint  `json:"tts_config_id"`

	LLMProviderType string `json:"llm_provider_type"`
	LLMConfigID     *uint  `json:"llm_config_id"`

	VADProviderType string `json:"vad_provider_type"`
	VADConfigID     *uint  `json:"vad_config_id"`

	MCPServers []MCPServerConfig `json:"mcp_servers,omitempty" gorm:"many2many:device_mcp_servers;"`
}
