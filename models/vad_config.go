package models

import (
	"gorm.io/gorm"
)

const VADProviderWebRTC = "webrtc"

type WebRTCVADConfig struct {
	gorm.Model
	Name                string `json:"name" gorm:"not null"`
	Mode                int    `json:"mode" gorm:"default:3"`
	SilenceDurationMS   int    `json:"silence_duration_ms" gorm:"default:1200"`
	MinSpeechDurationMS int    `json:"min_speech_duration_ms" gorm:"default:300"`
	MaxSpeechDurationMS int    `json:"max_speech_duration_ms" gorm:"default:30000"`
}
