package dto

import (
	"brx-starter-kit/models"
	"time"
)

type LLMConfigInfo struct {
	ID           uint    `json:"id"`
	Name         string  `json:"name"`
	BaseURL      string  `json:"base_url"`
	ModelName    string  `json:"model_name"`
	SystemPrompt string  `json:"system_prompt"`
	Temperature  float64 `json:"temperature"`
	MaxTokens    int     `json:"max_tokens"`
	Timeout      int     `json:"timeout"`
	CreatedAt    string  `json:"created_at"`
}

type LLMConfigRequest struct {
	Name         string  `json:"name" form:"name"`
	BaseURL      string  `json:"base_url" form:"base_url"`
	APIKey       string  `json:"api_key" form:"api_key"`
	ModelName    string  `json:"model_name" form:"model_name"`
	SystemPrompt string  `json:"system_prompt" form:"system_prompt"`
	Temperature  float64 `json:"temperature" form:"temperature"`
	MaxTokens    int     `json:"max_tokens" form:"max_tokens"`
	Timeout      int     `json:"timeout" form:"timeout"`
}

func ConvertLLMConfigToInfo(c models.OpenAILLMConfig) LLMConfigInfo {
	return LLMConfigInfo{
		ID:           c.ID,
		Name:         c.Name,
		BaseURL:      c.BaseURL,
		ModelName:    c.ModelName,
		SystemPrompt: c.SystemPrompt,
		Temperature:  c.Temperature,
		MaxTokens:    c.MaxTokens,
		Timeout:      c.Timeout,
		CreatedAt:    c.CreatedAt.Format(time.RFC3339),
	}
}

type STTConfigInfo struct {
	ID        uint   `json:"id"`
	Name      string `json:"name"`
	BaseURL   string `json:"base_url"`
	ModelName string `json:"model_name"`
	Language  string `json:"language"`
	Timeout   int    `json:"timeout"`
	CreatedAt string `json:"created_at"`
}

type STTConfigRequest struct {
	Name      string `json:"name" form:"name"`
	BaseURL   string `json:"base_url" form:"base_url"`
	APIKey    string `json:"api_key" form:"api_key"`
	ModelName string `json:"model_name" form:"model_name"`
	Language  string `json:"language" form:"language"`
	Timeout   int    `json:"timeout" form:"timeout"`
}

func ConvertSTTConfigToInfo(c models.OpenAISTTConfig) STTConfigInfo {
	return STTConfigInfo{
		ID:        c.ID,
		Name:      c.Name,
		BaseURL:   c.BaseURL,
		ModelName: c.ModelName,
		Language:  c.Language,
		Timeout:   c.Timeout,
		CreatedAt: c.CreatedAt.Format(time.RFC3339),
	}
}

type TTSConfigInfo struct {
	ID        uint    `json:"id"`
	Name      string  `json:"name"`
	BaseURL   string  `json:"base_url"`
	ModelName string  `json:"model_name"`
	Voice     string  `json:"voice"`
	Speed     float64 `json:"speed"`
	Timeout   int     `json:"timeout"`
	CreatedAt string  `json:"created_at"`
}

type TTSConfigRequest struct {
	Name      string  `json:"name" form:"name"`
	BaseURL   string  `json:"base_url" form:"base_url"`
	APIKey    string  `json:"api_key" form:"api_key"`
	ModelName string  `json:"model_name" form:"model_name"`
	Voice     string  `json:"voice" form:"voice"`
	Speed     float64 `json:"speed" form:"speed"`
	Timeout   int     `json:"timeout" form:"timeout"`
}

func ConvertTTSConfigToInfo(c models.OpenAITTSConfig) TTSConfigInfo {
	return TTSConfigInfo{
		ID:        c.ID,
		Name:      c.Name,
		BaseURL:   c.BaseURL,
		ModelName: c.ModelName,
		Voice:     c.Voice,
		Speed:     c.Speed,
		Timeout:   c.Timeout,
		CreatedAt: c.CreatedAt.Format(time.RFC3339),
	}
}

type VADConfigInfo struct {
	ID                  uint   `json:"id"`
	Name                string `json:"name"`
	Mode                int    `json:"mode"`
	SilenceDurationMS   int    `json:"silence_duration_ms"`
	MinSpeechDurationMS int    `json:"min_speech_duration_ms"`
	MaxSpeechDurationMS int    `json:"max_speech_duration_ms"`
	CreatedAt           string `json:"created_at"`
}

type VADConfigRequest struct {
	Name                string `json:"name" form:"name"`
	Mode                int    `json:"mode" form:"mode"`
	SilenceDurationMS   int    `json:"silence_duration_ms" form:"silence_duration_ms"`
	MinSpeechDurationMS int    `json:"min_speech_duration_ms" form:"min_speech_duration_ms"`
	MaxSpeechDurationMS int    `json:"max_speech_duration_ms" form:"max_speech_duration_ms"`
}

func ConvertVADConfigToInfo(c models.WebRTCVADConfig) VADConfigInfo {
	return VADConfigInfo{
		ID:                  c.ID,
		Name:                c.Name,
		Mode:                c.Mode,
		SilenceDurationMS:   c.SilenceDurationMS,
		MinSpeechDurationMS: c.MinSpeechDurationMS,
		MaxSpeechDurationMS: c.MaxSpeechDurationMS,
		CreatedAt:           c.CreatedAt.Format(time.RFC3339),
	}
}

type MCPServerInfo struct {
	ID             uint   `json:"id"`
	Name           string `json:"name"`
	Transport      string `json:"transport"`
	Command        string `json:"command,omitempty"`
	Args           string `json:"args,omitempty"`
	URL            string `json:"url,omitempty"`
	ConnectTimeout int    `json:"connect_timeout"`
	Enabled        bool   `json:"enabled"`
	CreatedAt      string `json:"created_at"`
}

type MCPServerRequest struct {
	Name           string `json:"name" form:"name"`
	Transport      string `json:"transport" form:"transport"`
	Command        string `json:"command" form:"command"`
	Args           string `json:"args" form:"args"`
	Env            string `json:"env" form:"env"`
	URL            string `json:"url" form:"url"`
	Headers        string `json:"headers" form:"headers"`
	ConnectTimeout int    `json:"connect_timeout" form:"connect_timeout"`
	Enabled        bool   `json:"enabled" form:"enabled"`
}

func ConvertMCPServerToInfo(c models.MCPServerConfig) MCPServerInfo {
	return MCPServerInfo{
		ID:             c.ID,
		Name:           c.Name,
		Transport:      c.Transport,
		Command:        c.Command,
		Args:           c.Args,
		URL:            c.URL,
		ConnectTimeout: c.ConnectTimeout,
		Enabled:        c.Enabled,
		CreatedAt:      c.CreatedAt.Format(time.RFC3339),
	}
}
