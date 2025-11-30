package factory

import (
	"fmt"
	"time"

	"brx-starter-kit/internal/voice/llm"
	"brx-starter-kit/internal/voice/stt"
	"brx-starter-kit/internal/voice/tools"
	"brx-starter-kit/internal/voice/tts"
	"brx-starter-kit/internal/voice/vad"
	"brx-starter-kit/models"

	"gorm.io/gorm"
)

type Factory struct {
	db    *gorm.DB
	debug bool
}

func New(db *gorm.DB, debug bool) *Factory {
	return &Factory{
		db:    db,
		debug: debug,
	}
}

func (f *Factory) CreateVAD(providerType string, configID *uint) (vad.Detector, error) {
	if configID == nil {
		return nil, nil
	}

	switch providerType {
	case models.VADProviderWebRTC, "":
		return f.createWebRTCVAD(*configID)
	default:
		return nil, fmt.Errorf("unknown VAD provider type: %s", providerType)
	}
}

func (f *Factory) createWebRTCVAD(configID uint) (vad.Detector, error) {
	var config models.WebRTCVADConfig
	if err := f.db.First(&config, configID).Error; err != nil {
		return nil, fmt.Errorf("VAD config not found: %w", err)
	}

	vadConfig := vad.WebRTCConfig{
		Config: vad.Config{
			SilenceDuration:   time.Duration(config.SilenceDurationMS) * time.Millisecond,
			MinSpeechDuration: time.Duration(config.MinSpeechDurationMS) * time.Millisecond,
			MaxSpeechDuration: time.Duration(config.MaxSpeechDurationMS) * time.Millisecond,
			SampleRate:        16000,
			Debug:             f.debug,
		},
		Mode: config.Mode,
	}

	return vad.NewWebRTCDetector(vadConfig)
}

func (f *Factory) CreateSTT(providerType string, configID *uint) (stt.Provider, error) {
	if configID == nil {
		return nil, nil
	}

	switch providerType {
	case models.STTProviderOpenAI, "":
		return f.createOpenAISTT(*configID)
	default:
		return nil, fmt.Errorf("unknown STT provider type: %s", providerType)
	}
}

func (f *Factory) createOpenAISTT(configID uint) (stt.Provider, error) {
	var config models.OpenAISTTConfig
	if err := f.db.First(&config, configID).Error; err != nil {
		return nil, fmt.Errorf("STT config not found: %w", err)
	}

	sttConfig := stt.OpenAIConfig{
		BaseURL:  config.BaseURL,
		APIKey:   config.APIKey,
		Model:    config.ModelName,
		Language: config.Language,
		Timeout:  time.Duration(config.Timeout) * time.Second,
	}

	return stt.NewOpenAIProvider(sttConfig)
}

func (f *Factory) CreateTTS(providerType string, configID *uint) (tts.Provider, error) {
	if configID == nil {
		return nil, nil
	}

	switch providerType {
	case models.TTSProviderOpenAI, "":
		return f.createOpenAITTS(*configID)
	default:
		return nil, fmt.Errorf("unknown TTS provider type: %s", providerType)
	}
}

func (f *Factory) createOpenAITTS(configID uint) (tts.Provider, error) {
	var config models.OpenAITTSConfig
	if err := f.db.First(&config, configID).Error; err != nil {
		return nil, fmt.Errorf("TTS config not found: %w", err)
	}

	ttsConfig := tts.OpenAIConfig{
		BaseURL: config.BaseURL,
		APIKey:  config.APIKey,
		Model:   config.ModelName,
		Voice:   config.Voice,
		Speed:   config.Speed,
		Timeout: time.Duration(config.Timeout) * time.Second,
	}

	return tts.NewOpenAIProvider(ttsConfig)
}

func (f *Factory) CreateLLM(providerType string, configID *uint) (llm.Provider, string, error) {
	if configID == nil {
		return nil, "", nil
	}

	switch providerType {
	case models.LLMProviderOpenAI, "":
		return f.createOpenAILLM(*configID)
	default:
		return nil, "", fmt.Errorf("unknown LLM provider type: %s", providerType)
	}
}

func (f *Factory) createOpenAILLM(configID uint) (llm.Provider, string, error) {
	var config models.OpenAILLMConfig
	if err := f.db.First(&config, configID).Error; err != nil {
		return nil, "", fmt.Errorf("LLM config not found: %w", err)
	}

	llmConfig := llm.OpenAIConfig{
		BaseURL:     config.BaseURL,
		APIKey:      config.APIKey,
		Model:       config.ModelName,
		Temperature: config.Temperature,
		MaxTokens:   config.MaxTokens,
		Timeout:     time.Duration(config.Timeout) * time.Second,
		Debug:       f.debug,
	}

	provider, err := llm.NewOpenAIProvider(llmConfig)
	return provider, config.SystemPrompt, err
}

func (f *Factory) CreateToolRegistry(deviceTools []string) *tools.Registry {
	registry := tools.NewRegistry()
	return registry
}

type ProvidersFromDevice struct {
	VAD          vad.Detector
	STT          stt.Provider
	TTS          tts.Provider
	LLM          llm.Provider
	SystemPrompt string
	ToolRegistry *tools.Registry
}

func (f *Factory) CreateFromDevice(device *models.Device) (*ProvidersFromDevice, error) {
	result := &ProvidersFromDevice{}
	var err error

	result.VAD, err = f.CreateVAD(device.VADProviderType, device.VADConfigID)
	if err != nil {
		return nil, fmt.Errorf("failed to create VAD: %w", err)
	}

	result.STT, err = f.CreateSTT(device.STTProviderType, device.STTConfigID)
	if err != nil {
		return nil, fmt.Errorf("failed to create STT: %w", err)
	}

	result.TTS, err = f.CreateTTS(device.TTSProviderType, device.TTSConfigID)
	if err != nil {
		return nil, fmt.Errorf("failed to create TTS: %w", err)
	}

	result.LLM, result.SystemPrompt, err = f.CreateLLM(device.LLMProviderType, device.LLMConfigID)
	if err != nil {
		return nil, fmt.Errorf("failed to create LLM: %w", err)
	}

	result.ToolRegistry = f.CreateToolRegistry(nil)

	return result, nil
}

func (p *ProvidersFromDevice) Close() {
	if p.STT != nil {
		p.STT.Close()
	}
	if p.TTS != nil {
		p.TTS.Close()
	}
	if p.LLM != nil {
		p.LLM.Close()
	}
}
