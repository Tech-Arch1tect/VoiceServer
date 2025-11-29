package models

import (
	"gorm.io/gorm"
)

const STTProviderOpenAI = "openai"

type OpenAISTTConfig struct {
	gorm.Model
	Name      string `json:"name" gorm:"not null"`
	BaseURL   string `json:"base_url" gorm:"not null"`
	APIKey    string `json:"-"`
	ModelName string `json:"model_name" gorm:"default:whisper-1"`
	Language  string `json:"language" gorm:"default:en"`
	Timeout   int    `json:"timeout" gorm:"default:30"`
}
