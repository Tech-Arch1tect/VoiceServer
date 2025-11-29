package models

import (
	"gorm.io/gorm"
)

const LLMProviderOpenAI = "openai"

type OpenAILLMConfig struct {
	gorm.Model
	Name         string  `json:"name" gorm:"not null"`
	BaseURL      string  `json:"base_url" gorm:"not null"`
	APIKey       string  `json:"-"`
	ModelName    string  `json:"model_name" gorm:"not null"`
	SystemPrompt string  `json:"system_prompt" gorm:"type:text"`
	Temperature  float64 `json:"temperature" gorm:"default:0.7"`
	MaxTokens    int     `json:"max_tokens" gorm:"default:1024"`
	Timeout      int     `json:"timeout" gorm:"default:60"`
}
