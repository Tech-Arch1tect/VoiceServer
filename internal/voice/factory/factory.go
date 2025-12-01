package factory

import (
	"fmt"
	"time"

	"brx-starter-kit/internal/voice/llm"
	"brx-starter-kit/internal/voice/mcp"
	"brx-starter-kit/internal/voice/stt"
	"brx-starter-kit/internal/voice/tools"
	"brx-starter-kit/internal/voice/tools/builtin"
	"brx-starter-kit/internal/voice/tts"
	"brx-starter-kit/internal/voice/vad"
	"brx-starter-kit/models"

	"github.com/tech-arch1tect/brx/services/logging"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type Factory struct {
	db         *gorm.DB
	logger     *logging.Service
	mcpManager *mcp.Manager
}

func New(db *gorm.DB, logger *logging.Service) *Factory {
	return &Factory{
		db:     db,
		logger: logger,
	}
}

func (f *Factory) SetMCPManager(manager *mcp.Manager) {
	f.mcpManager = manager
}

func (f *Factory) MCPManager() *mcp.Manager {
	return f.mcpManager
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

	f.logger.Debug("Creating WebRTC VAD",
		zap.Uint("configID", configID),
		zap.Int("silenceDurationMS", config.SilenceDurationMS),
		zap.Int("minSpeechDurationMS", config.MinSpeechDurationMS),
		zap.Int("maxSpeechDurationMS", config.MaxSpeechDurationMS),
		zap.Int("mode", config.Mode))

	vadConfig := vad.WebRTCConfig{
		Config: vad.Config{
			SilenceDuration:   time.Duration(config.SilenceDurationMS) * time.Millisecond,
			MinSpeechDuration: time.Duration(config.MinSpeechDurationMS) * time.Millisecond,
			MaxSpeechDuration: time.Duration(config.MaxSpeechDurationMS) * time.Millisecond,
			SampleRate:        16000,
			Logger:            f.logger,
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
		Logger:      f.logger,
	}

	provider, err := llm.NewOpenAIProvider(llmConfig)
	return provider, config.SystemPrompt, err
}

func (f *Factory) CreateToolRegistry(mcpServerNames []string) *tools.Registry {
	registry := tools.NewRegistry()

	builtin.RegisterAll(registry)
	builtinCount := len(registry.Definitions())

	mcpCount := 0
	if f.mcpManager != nil {
		if len(mcpServerNames) > 0 {
			mcpCount = f.mcpManager.RegisterToolsFromServers(registry, mcpServerNames)
		}

	}

	if f.logger != nil {
		f.logger.Info("Tool registry created",
			zap.Int("builtinCount", builtinCount),
			zap.Int("mcpCount", mcpCount),
			zap.Strings("mcpServers", mcpServerNames),
			zap.Int("totalCount", len(registry.Definitions())))
	}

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
	f.logger.Info("CreateFromDevice called",
		zap.Uint("deviceID", device.ID),
		zap.String("name", device.Name))
	result := &ProvidersFromDevice{}
	var err error

	f.logger.Info("Creating VAD provider",
		zap.String("type", device.VADProviderType),
		zap.Any("configID", device.VADConfigID))
	result.VAD, err = f.CreateVAD(device.VADProviderType, device.VADConfigID)
	if err != nil {
		f.logger.Error("Failed to create VAD", zap.Error(err))
		return nil, fmt.Errorf("failed to create VAD: %w", err)
	}
	f.logger.Info("VAD created", zap.Bool("hasVAD", result.VAD != nil))

	f.logger.Info("Creating STT provider",
		zap.String("type", device.STTProviderType),
		zap.Any("configID", device.STTConfigID))
	result.STT, err = f.CreateSTT(device.STTProviderType, device.STTConfigID)
	if err != nil {
		f.logger.Error("Failed to create STT", zap.Error(err))
		return nil, fmt.Errorf("failed to create STT: %w", err)
	}
	f.logger.Info("STT created", zap.Bool("hasSTT", result.STT != nil))

	f.logger.Info("Creating TTS provider",
		zap.String("type", device.TTSProviderType),
		zap.Any("configID", device.TTSConfigID))
	result.TTS, err = f.CreateTTS(device.TTSProviderType, device.TTSConfigID)
	if err != nil {
		f.logger.Error("Failed to create TTS", zap.Error(err))
		return nil, fmt.Errorf("failed to create TTS: %w", err)
	}
	f.logger.Info("TTS created", zap.Bool("hasTTS", result.TTS != nil))

	f.logger.Info("Creating LLM provider",
		zap.String("type", device.LLMProviderType),
		zap.Any("configID", device.LLMConfigID))
	result.LLM, result.SystemPrompt, err = f.CreateLLM(device.LLMProviderType, device.LLMConfigID)
	if err != nil {
		f.logger.Error("Failed to create LLM", zap.Error(err))
		return nil, fmt.Errorf("failed to create LLM: %w", err)
	}
	f.logger.Info("LLM created",
		zap.Bool("hasLLM", result.LLM != nil),
		zap.Int("systemPromptLength", len(result.SystemPrompt)))

	mcpServerNames := f.getMCPServerNamesForDevice(device)
	result.ToolRegistry = f.CreateToolRegistry(mcpServerNames)
	f.logger.Info("All providers created successfully",
		zap.Int("mcpServerCount", len(mcpServerNames)))

	return result, nil
}

func (f *Factory) getMCPServerNamesForDevice(device *models.Device) []string {

	if len(device.MCPServers) > 0 {
		names := make([]string, len(device.MCPServers))
		for i, server := range device.MCPServers {
			names[i] = server.Name
		}
		return names
	}

	var deviceWithMCP models.Device
	if err := f.db.Preload("MCPServers").First(&deviceWithMCP, device.ID).Error; err != nil {
		f.logger.Warn("Failed to load MCP servers for device",
			zap.Uint("deviceID", device.ID),
			zap.Error(err))
		return nil
	}

	names := make([]string, len(deviceWithMCP.MCPServers))
	for i, server := range deviceWithMCP.MCPServers {
		names[i] = server.Name
	}
	return names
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
