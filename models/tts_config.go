package models

import (
	"gorm.io/gorm"
)

const TTSProviderOpenAI = "openai"

type OpenAITTSConfig struct {
	gorm.Model
	Name      string  `json:"name" gorm:"not null"`
	BaseURL   string  `json:"base_url" gorm:"not null"`
	APIKey    string  `json:"-"`
	ModelName string  `json:"model_name" gorm:"default:tts-1"`
	Voice     string  `json:"voice" gorm:"default:alloy"`
	Speed     float64 `json:"speed" gorm:"default:1.0"`
	Timeout   int     `json:"timeout" gorm:"default:30"`
}
