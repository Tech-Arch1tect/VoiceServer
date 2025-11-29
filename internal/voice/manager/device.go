package manager

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"brx-starter-kit/internal/voice/esphome"
	"brx-starter-kit/internal/voice/llm"
	"brx-starter-kit/internal/voice/pipeline"
	"brx-starter-kit/internal/voice/stt"
	"brx-starter-kit/internal/voice/tools"
	"brx-starter-kit/internal/voice/tts"
	"brx-starter-kit/internal/voice/vad"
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
	ID             string
	Name           string
	Host           string
	Port           int
	EncryptionKey  string
	SystemPrompt   string
	Debug          bool
}

type ProviderConfig struct {
	VADDetector  vad.Detector
	STTProvider  stt.Provider
	LLMProvider  llm.Provider
	TTSProvider  tts.Provider
	ToolRegistry *tools.Registry
}

type DeviceInstance struct {
	Config   DeviceConfig
	State    DeviceState
	Error    error
	Client   *esphome.Client
	Pipeline *pipeline.Pipeline

	mu            sync.Mutex
	ctx           context.Context
	cancel        context.CancelFunc
	lastConnected time.Time
}

func (d *DeviceInstance) Address() string {
	return fmt.Sprintf("%s:%d", d.Config.Host, d.Config.Port)
}

type Manager struct {
	devices map[string]*DeviceInstance
	mu      sync.RWMutex
	debug   bool
}

func New(debug bool) *Manager {
	return &Manager{
		devices: make(map[string]*DeviceInstance),
		debug:   debug,
	}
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

	m.debugLog("Added device %s (%s)", config.ID, config.Name)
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

	m.debugLog("Updated device %s", config.ID)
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

	m.debugLog("Removed device %s", id)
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
	m.mu.RLock()
	device, exists := m.devices[id]
	m.mu.RUnlock()

	if !exists {
		return ErrDeviceNotFound
	}

	device.mu.Lock()
	if device.State == DeviceStateConnected {
		device.mu.Unlock()
		return ErrAlreadyConnected
	}
	device.State = DeviceStateConnecting
	device.ctx, device.cancel = context.WithCancel(ctx)
	device.mu.Unlock()

	psk, err := m.decodeEncryptionKey(device.Config.EncryptionKey)
	if err != nil {
		device.mu.Lock()
		device.State = DeviceStateError
		device.Error = err
		device.mu.Unlock()
		return fmt.Errorf("invalid encryption key: %w", err)
	}

	clientConfig := esphome.ClientConfig{
		Address: device.Address(),
		PSK:     psk,
		Debug:   device.Config.Debug || m.debug,
	}

	client, err := esphome.NewClient(clientConfig)
	if err != nil {
		device.mu.Lock()
		device.State = DeviceStateError
		device.Error = err
		device.mu.Unlock()
		return fmt.Errorf("failed to connect: %w", err)
	}

	pipe := pipeline.New(pipeline.Config{
		SystemPrompt:     device.Config.SystemPrompt,
		MaxToolCalls:     5,
		SampleRate:       16000,
		AudioChannels:    1,
		AudioBitDepth:    16,
		MaxConversations: 10,
		Debug:            device.Config.Debug || m.debug,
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

	pipe.SetAudioHandler(func(data []byte, end bool) error {
		return client.SendVoiceAssistantAudio(data, end)
	})

	err = client.SubscribeVoiceAssistant(
		func(c *esphome.Client, conversationID string, flags uint32, wakeWordPhrase string) int {
			m.debugLog("Device %s: Voice start (conversation=%s, wake=%s)", id, conversationID, wakeWordPhrase)
			if err := pipe.Start(device.ctx); err != nil {
				log.Printf("[Manager] Failed to start pipeline for %s: %v", id, err)
				return 0
			}
			c.SendVoiceAssistantEvent(esphome.VoiceAssistantSTTStart, nil)
			return 0
		},
		func(c *esphome.Client, abort bool) {
			m.debugLog("Device %s: Voice stop (abort=%v)", id, abort)
			pipe.Stop()
		},
		func(c *esphome.Client, data []byte) {
			pipe.ProcessAudio(data)
		},
	)
	if err != nil {
		client.Close()
		device.mu.Lock()
		device.State = DeviceStateError
		device.Error = err
		device.mu.Unlock()
		return fmt.Errorf("failed to subscribe: %w", err)
	}

	device.mu.Lock()
	device.Client = client
	device.Pipeline = pipe
	device.State = DeviceStateConnected
	device.Error = nil
	device.lastConnected = time.Now()
	device.mu.Unlock()

	m.debugLog("Connected to device %s at %s", id, device.Address())
	return nil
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
	device.mu.Lock()
	defer device.mu.Unlock()

	if device.cancel != nil {
		device.cancel()
	}

	if device.Pipeline != nil {
		device.Pipeline.Stop()
		device.Pipeline = nil
	}

	if device.Client != nil {
		device.Client.Close()
		device.Client = nil
	}

	device.State = DeviceStateDisconnected
	device.Error = nil

	m.debugLog("Disconnected device %s", device.Config.ID)
}

func (m *Manager) Speak(id string, text string) error {
	m.mu.RLock()
	device, exists := m.devices[id]
	m.mu.RUnlock()

	if !exists {
		return ErrDeviceNotFound
	}

	device.mu.Lock()
	if device.State != DeviceStateConnected || device.Pipeline == nil {
		device.mu.Unlock()
		return ErrDeviceNotConnected
	}
	pipe := device.Pipeline
	device.mu.Unlock()

	return pipe.Speak(text)
}

func (m *Manager) Announce(id string, text string, startConversation bool) error {
	m.mu.RLock()
	device, exists := m.devices[id]
	m.mu.RUnlock()

	if !exists {
		return ErrDeviceNotFound
	}

	device.mu.Lock()
	if device.State != DeviceStateConnected || device.Client == nil {
		device.mu.Unlock()
		return ErrDeviceNotConnected
	}
	client := device.Client
	device.mu.Unlock()

	return client.SendAnnounce("", text, startConversation)
}

func (m *Manager) Close() {
	m.mu.Lock()
	devices := make([]*DeviceInstance, 0, len(m.devices))
	for _, d := range m.devices {
		devices = append(devices, d)
	}
	m.mu.Unlock()

	for _, device := range devices {
		m.disconnectDevice(device)
	}

	m.debugLog("Manager closed")
}

func (m *Manager) decodeEncryptionKey(key string) ([]byte, error) {
	if key == "" {
		return nil, errors.New("encryption key is required")
	}
	return base64.StdEncoding.DecodeString(key)
}

func (m *Manager) debugLog(format string, args ...any) {
	if m.debug {
		log.Printf("[Manager] "+format, args...)
	}
}
