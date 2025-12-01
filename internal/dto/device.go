package dto

import (
	"brx-starter-kit/models"
	"time"
)

type DeviceInfo struct {
	ID        uint   `json:"id"`
	Name      string `json:"name"`
	Host      string `json:"host"`
	Port      string `json:"port"`
	Enabled   bool   `json:"enabled"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`

	STTProviderType string `json:"stt_provider_type"`
	STTConfigID     *uint  `json:"stt_config_id"`
	STTConfigName   string `json:"stt_config_name"`

	TTSProviderType string `json:"tts_provider_type"`
	TTSConfigID     *uint  `json:"tts_config_id"`
	TTSConfigName   string `json:"tts_config_name"`

	LLMProviderType string `json:"llm_provider_type"`
	LLMConfigID     *uint  `json:"llm_config_id"`
	LLMConfigName   string `json:"llm_config_name"`

	VADProviderType string `json:"vad_provider_type"`
	VADConfigID     *uint  `json:"vad_config_id"`
	VADConfigName   string `json:"vad_config_name"`
}

type DeviceCreateRequest struct {
	Name          string `json:"name"`
	Host          string `json:"host"`
	Port          string `json:"port"`
	EncryptionKey string `json:"encryption_key"`
	Enabled       bool   `json:"enabled"`

	STTProviderType string `json:"stt_provider_type"`
	STTConfigID     *uint  `json:"stt_config_id"`

	TTSProviderType string `json:"tts_provider_type"`
	TTSConfigID     *uint  `json:"tts_config_id"`

	LLMProviderType string `json:"llm_provider_type"`
	LLMConfigID     *uint  `json:"llm_config_id"`

	VADProviderType string `json:"vad_provider_type"`
	VADConfigID     *uint  `json:"vad_config_id"`

	MCPServerIDs []uint `json:"mcp_server_ids"`
}

type DeviceUpdateRequest struct {
	Name    string `json:"name"`
	Host    string `json:"host"`
	Port    string `json:"port"`
	Enabled bool   `json:"enabled"`

	STTProviderType string `json:"stt_provider_type"`
	STTConfigID     *uint  `json:"stt_config_id"`

	TTSProviderType string `json:"tts_provider_type"`
	TTSConfigID     *uint  `json:"tts_config_id"`

	LLMProviderType string `json:"llm_provider_type"`
	LLMConfigID     *uint  `json:"llm_config_id"`

	VADProviderType string `json:"vad_provider_type"`
	VADConfigID     *uint  `json:"vad_config_id"`

	MCPServerIDs []uint `json:"mcp_server_ids"`
}

type ProviderOption struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

func ConvertDeviceToDeviceInfo(device models.Device) DeviceInfo {
	return DeviceInfo{
		ID:              device.ID,
		Name:            device.Name,
		Host:            device.Host,
		Port:            device.Port,
		Enabled:         device.Enabled,
		CreatedAt:       device.CreatedAt.Format(time.RFC3339),
		UpdatedAt:       device.UpdatedAt.Format(time.RFC3339),
		STTProviderType: device.STTProviderType,
		STTConfigID:     device.STTConfigID,
		TTSProviderType: device.TTSProviderType,
		TTSConfigID:     device.TTSConfigID,
		LLMProviderType: device.LLMProviderType,
		LLMConfigID:     device.LLMConfigID,
		VADProviderType: device.VADProviderType,
		VADConfigID:     device.VADConfigID,
	}
}
