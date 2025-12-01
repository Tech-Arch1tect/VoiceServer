package manager

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"sync"
	"time"

	"brx-starter-kit/internal/voice/audio"
	"brx-starter-kit/internal/voice/esphome"
	"brx-starter-kit/internal/voice/llm"
	"brx-starter-kit/internal/voice/pipeline"
	"brx-starter-kit/internal/voice/stt"
	"brx-starter-kit/internal/voice/tools"
	"brx-starter-kit/internal/voice/tts"
	"brx-starter-kit/internal/voice/vad"

	"github.com/tech-arch1tect/brx/services/logging"
	"go.uber.org/zap"
)

var (
	ErrDeviceNotFound     = errors.New("device not found")
	ErrDeviceNotConnected = errors.New("device not connected")
	ErrAlreadyConnected   = errors.New("device already connected")
)

type DeviceState int

const (
	DeviceStateDisconnected DeviceState = iota
	DeviceStateConnecting
	DeviceStateConnected
	DeviceStateError
)

func (s DeviceState) String() string {
	switch s {
	case DeviceStateDisconnected:
		return "disconnected"
	case DeviceStateConnecting:
		return "connecting"
	case DeviceStateConnected:
		return "connected"
	case DeviceStateError:
		return "error"
	default:
		return "unknown"
	}
}

type DeviceConfig struct {
	ID            string
	Name          string
	Host          string
	Port          int
	EncryptionKey string
	SystemPrompt  string
	Debug         bool
}

type ProviderConfig struct {
	VADDetector  vad.Detector
	STTProvider  stt.Provider
	LLMProvider  llm.Provider
	TTSProvider  tts.Provider
	ToolRegistry *tools.Registry
}

type DeviceInstance struct {
	Config      DeviceConfig
	State       DeviceState
	Error       error
	Client      *esphome.Client
	Pipeline    *pipeline.Pipeline
	ttsProvider tts.Provider
	audioServer *audio.Server

	mu            sync.Mutex
	ctx           context.Context
	cancel        context.CancelFunc
	lastConnected time.Time
	wg            sync.WaitGroup
}

func (d *DeviceInstance) Address() string {
	return fmt.Sprintf("%s:%d", d.Config.Host, d.Config.Port)
}

type DisconnectCallback func(deviceID string, err error)

type Manager struct {
	devices            map[string]*DeviceInstance
	mu                 sync.RWMutex
	logger             *logging.Service
	audioServerPort    int
	disconnectCallback DisconnectCallback
}

func New(logger *logging.Service) *Manager {
	return &Manager{
		devices:         make(map[string]*DeviceInstance),
		logger:          logger,
		audioServerPort: 8765,
	}
}

func (m *Manager) OnDisconnect(callback DisconnectCallback) {
	m.disconnectCallback = callback
}

func (m *Manager) AddDevice(config DeviceConfig) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.devices[config.ID]; exists {
		return fmt.Errorf("device %s already exists", config.ID)
	}

	m.devices[config.ID] = &DeviceInstance{
		Config: config,
		State:  DeviceStateDisconnected,
	}

	m.logger.Info("Added device",
		zap.String("deviceID", config.ID),
		zap.String("name", config.Name),
		zap.String("host", config.Host),
		zap.Int("port", config.Port))
	return nil
}

func (m *Manager) UpdateDevice(config DeviceConfig) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	device, exists := m.devices[config.ID]
	if !exists {
		return ErrDeviceNotFound
	}

	if device.State == DeviceStateConnected {
		device.Config = config
		if device.Pipeline != nil && config.SystemPrompt != "" {
			device.Pipeline.ClearConversation()
		}
	} else {
		device.Config = config
	}

	m.logger.Info("Updated device", zap.String("deviceID", config.ID))
	return nil
}

func (m *Manager) RemoveDevice(id string) error {
	m.mu.Lock()
	device, exists := m.devices[id]
	if !exists {
		m.mu.Unlock()
		return ErrDeviceNotFound
	}
	delete(m.devices, id)
	m.mu.Unlock()

	if device.State == DeviceStateConnected {
		m.disconnectDevice(device)
	}

	m.logger.Info("Removed device", zap.String("deviceID", id))
	return nil
}

func (m *Manager) GetDevice(id string) (*DeviceInstance, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	device, exists := m.devices[id]
	if !exists {
		return nil, ErrDeviceNotFound
	}
	return device, nil
}

func (m *Manager) ListDevices() []*DeviceInstance {
	m.mu.RLock()
	defer m.mu.RUnlock()

	devices := make([]*DeviceInstance, 0, len(m.devices))
	for _, d := range m.devices {
		devices = append(devices, d)
	}
	return devices
}

func (m *Manager) Connect(ctx context.Context, id string, providers ProviderConfig) error {
	m.logger.Info("Manager.Connect called", zap.String("deviceID", id))

	m.mu.RLock()
	device, exists := m.devices[id]
	m.mu.RUnlock()

	if !exists {
		m.logger.Error("Device not found in manager", zap.String("deviceID", id))
		return ErrDeviceNotFound
	}

	device.mu.Lock()
	if device.State == DeviceStateConnected {
		device.mu.Unlock()
		m.logger.Warn("Device already connected", zap.String("deviceID", id))
		return ErrAlreadyConnected
	}
	device.State = DeviceStateConnecting
	device.ctx, device.cancel = context.WithCancel(ctx)
	device.mu.Unlock()

	m.logger.Info("Decoding encryption key", zap.String("deviceID", id))
	psk, err := m.decodeEncryptionKey(device.Config.EncryptionKey)
	if err != nil {
		m.logger.Error("Invalid encryption key",
			zap.String("deviceID", id),
			zap.Error(err))
		device.mu.Lock()
		device.State = DeviceStateError
		device.Error = err
		device.mu.Unlock()
		return fmt.Errorf("invalid encryption key: %w", err)
	}

	m.logger.Info("Starting audio server",
		zap.String("deviceID", id),
		zap.Int("port", m.audioServerPort))
	audioServer := audio.NewServer(m.audioServerPort, "", m.logger)
	if err := audioServer.Start(); err != nil {
		m.logger.Error("Failed to start audio server",
			zap.String("deviceID", id),
			zap.Error(err))
		device.mu.Lock()
		device.State = DeviceStateError
		device.Error = err
		device.mu.Unlock()
		return fmt.Errorf("failed to start audio server: %w", err)
	}
	m.audioServerPort++

	m.logger.Info("Audio server started",
		zap.String("deviceID", id),
		zap.String("url", audioServer.URL()))

	m.logger.Info("Creating ESPHome client",
		zap.String("deviceID", id),
		zap.String("address", device.Address()))
	clientConfig := esphome.ClientConfig{
		Address: device.Address(),
		PSK:     psk,
		Logger:  m.logger,
	}

	client, err := esphome.NewClient(clientConfig)
	if err != nil {
		m.logger.Error("Failed to connect to ESPHome",
			zap.String("deviceID", id),
			zap.Error(err))
		audioServer.Stop()
		device.mu.Lock()
		device.State = DeviceStateError
		device.Error = err
		device.mu.Unlock()
		return fmt.Errorf("failed to connect: %w", err)
	}

	m.logger.Info("Creating pipeline",
		zap.String("deviceID", id),
		zap.Int("systemPromptLength", len(device.Config.SystemPrompt)))
	pipe := pipeline.New(pipeline.Config{
		SystemPrompt:     device.Config.SystemPrompt,
		MaxToolCalls:     5,
		SampleRate:       16000,
		AudioChannels:    1,
		AudioBitDepth:    16,
		MaxConversations: 10,
		Logger:           m.logger,
	})

	if providers.VADDetector != nil {
		pipe.SetVAD(providers.VADDetector)
	}
	if providers.STTProvider != nil {
		pipe.SetSTT(providers.STTProvider)
	}
	if providers.LLMProvider != nil {
		pipe.SetLLM(providers.LLMProvider)
	}
	if providers.TTSProvider != nil {
		pipe.SetTTS(providers.TTSProvider)
	}
	if providers.ToolRegistry != nil {
		pipe.SetTools(providers.ToolRegistry)
	}

	device.mu.Lock()
	device.Client = client
	device.Pipeline = pipe
	device.ttsProvider = providers.TTSProvider
	device.audioServer = audioServer
	device.mu.Unlock()

	pipe.SetEventHandler(func(event pipeline.Event) {
		m.handlePipelineEvent(device, event)
	})

	pipe.SetSpeakFunc(func(text string, startListening bool) error {
		return m.speak(device, text, startListening)
	})

	m.logger.Info("Subscribing to voice assistant", zap.String("deviceID", id))
	err = client.SubscribeVoiceAssistant(
		func(c *esphome.Client, conversationID string, flags uint32, wakeWordPhrase string) int {
			m.logger.Info("Voice assistant start",
				zap.String("deviceID", id),
				zap.String("conversationID", conversationID),
				zap.String("wakeWord", wakeWordPhrase),
				zap.Uint32("flags", flags))
			pipe.StartSession(conversationID, wakeWordPhrase)
			return 0
		},
		func(c *esphome.Client, abort bool) {
			m.logger.Info("Voice assistant stop",
				zap.String("deviceID", id),
				zap.Bool("abort", abort))
			pipe.StopSession(abort)
		},
		func(c *esphome.Client, data []byte) {
			if pipe.ProcessAudio(data) {
				m.logger.Info("Speech ended, processing pipeline",
					zap.String("deviceID", id),
					zap.Int("audioBytes", len(data)))
				device.wg.Add(1)
				go func() {
					defer device.wg.Done()
					pipelineCtx, pipelineCancel := context.WithTimeout(device.ctx, 2*time.Minute)
					defer pipelineCancel()

					_, err := pipe.ProcessPipeline(pipelineCtx)
					if err != nil {
						m.logger.Error("Pipeline processing error",
							zap.String("deviceID", id),
							zap.Error(err))
					}
				}()
			}
		},
	)
	if err != nil {
		m.logger.Error("Failed to subscribe to voice assistant",
			zap.String("deviceID", id),
			zap.Error(err))
		client.Close()
		audioServer.Stop()
		device.mu.Lock()
		device.State = DeviceStateError
		device.Error = err
		device.mu.Unlock()
		return fmt.Errorf("failed to subscribe: %w", err)
	}

	client.OnDisconnect(func(c *esphome.Client, disconnectErr error) {
		m.handleDeviceDisconnect(device, disconnectErr)
	})

	device.mu.Lock()
	device.State = DeviceStateConnected
	device.Error = nil
	device.lastConnected = time.Now()
	device.mu.Unlock()

	m.logger.Info("Device connected successfully",
		zap.String("deviceID", id),
		zap.String("address", device.Address()))
	return nil
}

func (m *Manager) handleDeviceDisconnect(device *DeviceInstance, err error) {
	device.mu.Lock()
	if device.State != DeviceStateConnected {
		device.mu.Unlock()
		return
	}

	deviceID := device.Config.ID
	device.State = DeviceStateDisconnected
	device.Error = err
	device.mu.Unlock()

	m.logger.Warn("Device disconnected",
		zap.String("deviceID", deviceID),
		zap.String("name", device.Config.Name),
		zap.Error(err))

	if device.Pipeline != nil {
		device.Pipeline.StopSession(true)
	}

	if device.audioServer != nil {
		device.audioServer.Stop()
	}

	if m.disconnectCallback != nil {
		m.disconnectCallback(deviceID, err)
	}
}

func (m *Manager) handlePipelineEvent(device *DeviceInstance, event pipeline.Event) {
	device.mu.Lock()
	client := device.Client
	device.mu.Unlock()

	if client == nil {
		return
	}

	m.logger.Debug("Pipeline event",
		zap.String("deviceID", device.Config.ID),
		zap.String("stage", string(event.Stage)),
		zap.Any("data", event.Data))

	switch event.Stage {
	case pipeline.StageListening:
		if event.Data != nil {
			if _, ok := event.Data["session_id"]; ok {
				m.logger.Info("Sending VoiceAssistantRunStart and STTStart",
					zap.String("deviceID", device.Config.ID))
				client.SendVoiceAssistantEvent(esphome.VoiceAssistantRunStart, nil)
				client.SendVoiceAssistantEvent(esphome.VoiceAssistantSTTStart, nil)
			}
		}

	case pipeline.StageThinking:
		if event.Data != nil {
			if text, ok := event.Data["text"]; ok {
				m.logger.Info("Sending VoiceAssistantSTTEnd",
					zap.String("deviceID", device.Config.ID),
					zap.String("text", text))
				client.SendVoiceAssistantEvent(esphome.VoiceAssistantSTTEnd, map[string]string{
					"text": text,
				})
			}
		}
		m.logger.Info("Sending VoiceAssistantIntentStart",
			zap.String("deviceID", device.Config.ID))
		client.SendVoiceAssistantEvent(esphome.VoiceAssistantIntentStart, nil)

	case pipeline.StageSpeaking:
		if event.Data != nil {
			if response, ok := event.Data["response"]; ok {
				m.logger.Info("Sending VoiceAssistantIntentEnd",
					zap.String("deviceID", device.Config.ID),
					zap.String("response", response))
				client.SendVoiceAssistantEvent(esphome.VoiceAssistantIntentEnd, map[string]string{
					"response": response,
				})
			}
		}

	case pipeline.StageError:
		errMsg := ""
		if event.Data != nil {
			errMsg = event.Data["error"]
		}
		m.logger.Error("Pipeline error, sending VoiceAssistantError",
			zap.String("deviceID", device.Config.ID),
			zap.String("error", errMsg))
		client.SendVoiceAssistantEvent(esphome.VoiceAssistantError, map[string]string{
			"code":    "pipeline_error",
			"message": errMsg,
		})

	case pipeline.StageIdle:
		m.logger.Info("Sending VoiceAssistantRunEnd",
			zap.String("deviceID", device.Config.ID),
			zap.Any("data", event.Data))
		client.SendVoiceAssistantEvent(esphome.VoiceAssistantRunEnd, nil)
	}
}

func (m *Manager) speak(device *DeviceInstance, text string, startConversation bool) error {
	device.mu.Lock()
	ttsProvider := device.ttsProvider
	audioServer := device.audioServer
	client := device.Client
	device.mu.Unlock()

	if ttsProvider == nil || audioServer == nil || client == nil {
		m.logger.Error("Device not properly configured for speech",
			zap.String("deviceID", device.Config.ID),
			zap.Bool("hasTTS", ttsProvider != nil),
			zap.Bool("hasAudioServer", audioServer != nil),
			zap.Bool("hasClient", client != nil))
		return errors.New("device not properly configured for speech")
	}

	m.logger.Info("Synthesizing speech",
		zap.String("deviceID", device.Config.ID),
		zap.Int("textLength", len(text)))

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	ttsResult, err := ttsProvider.Synthesize(ctx, text, tts.Options{
		Format: "wav",
	})
	if err != nil {
		m.logger.Error("TTS synthesis failed",
			zap.String("deviceID", device.Config.ID),
			zap.Error(err))
		return fmt.Errorf("TTS synthesis failed: %w", err)
	}

	m.logger.Info("TTS generated audio",
		zap.String("deviceID", device.Config.ID),
		zap.Int("wavBytes", len(ttsResult.Audio)))

	flacData, err := audio.EncodeToFLAC(ttsResult.Audio)
	if err != nil {
		m.logger.Error("FLAC encoding failed",
			zap.String("deviceID", device.Config.ID),
			zap.Error(err))
		return fmt.Errorf("FLAC encoding failed: %w", err)
	}

	m.logger.Info("Encoded to FLAC",
		zap.String("deviceID", device.Config.ID),
		zap.Int("flacBytes", len(flacData)))

	audioServer.SetAudio(flacData)

	m.logger.Info("Sending announce",
		zap.String("deviceID", device.Config.ID),
		zap.String("url", audioServer.URL()),
		zap.Bool("startConversation", startConversation))

	return client.SendAnnounce(audioServer.URL(), "", startConversation)
}

func (m *Manager) Disconnect(id string) error {
	m.mu.RLock()
	device, exists := m.devices[id]
	m.mu.RUnlock()

	if !exists {
		return ErrDeviceNotFound
	}

	m.disconnectDevice(device)
	return nil
}

func (m *Manager) disconnectDevice(device *DeviceInstance) {
	m.logger.Info("Disconnecting device", zap.String("deviceID", device.Config.ID))

	device.mu.Lock()
	cancel := device.cancel
	client := device.Client
	pipe := device.Pipeline
	audioSrv := device.audioServer
	device.Client = nil
	device.Pipeline = nil
	device.audioServer = nil
	device.mu.Unlock()

	if cancel != nil {
		cancel()
	}

	device.wg.Wait()

	if client != nil {
		client.Close()
	}

	if pipe != nil {
		pipe.StopSession(true)
	}

	if audioSrv != nil {
		audioSrv.Stop()
	}

	device.mu.Lock()
	device.State = DeviceStateDisconnected
	device.Error = nil
	device.mu.Unlock()

	m.logger.Info("Device disconnected", zap.String("deviceID", device.Config.ID))
}

func (m *Manager) Speak(id string, text string) error {
	m.mu.RLock()
	device, exists := m.devices[id]
	m.mu.RUnlock()

	if !exists {
		return ErrDeviceNotFound
	}

	device.mu.Lock()
	if device.State != DeviceStateConnected {
		device.mu.Unlock()
		return ErrDeviceNotConnected
	}
	device.mu.Unlock()

	return m.speak(device, text, false)
}

func (m *Manager) Announce(id string, text string, startConversation bool) error {
	m.mu.RLock()
	device, exists := m.devices[id]
	m.mu.RUnlock()

	if !exists {
		return ErrDeviceNotFound
	}

	device.mu.Lock()
	if device.State != DeviceStateConnected {
		device.mu.Unlock()
		return ErrDeviceNotConnected
	}
	device.mu.Unlock()

	return m.speak(device, text, startConversation)
}

func (m *Manager) Close() {
	m.logger.Info("Closing manager")
	m.mu.Lock()
	devices := make([]*DeviceInstance, 0, len(m.devices))
	for _, d := range m.devices {
		devices = append(devices, d)
	}
	m.mu.Unlock()

	for _, device := range devices {
		m.disconnectDevice(device)
	}

	m.logger.Info("Manager closed")
}

func (m *Manager) decodeEncryptionKey(key string) ([]byte, error) {
	if key == "" {
		return nil, errors.New("encryption key is required")
	}
	return base64.StdEncoding.DecodeString(key)
}
