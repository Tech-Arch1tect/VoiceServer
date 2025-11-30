package runtime

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"sync"
	"time"

	"brx-starter-kit/internal/voice/factory"
	"brx-starter-kit/internal/voice/manager"
	"brx-starter-kit/models"

	"gorm.io/gorm"
)

type Config struct {
	Debug             bool
	AutoConnect       bool
	ReconnectInterval time.Duration
	MaxReconnectTries int
}

func DefaultConfig() Config {
	return Config{
		Debug:             false,
		AutoConnect:       true,
		ReconnectInterval: 30 * time.Second,
		MaxReconnectTries: 0,
	}
}

type Service struct {
	db      *gorm.DB
	manager *manager.Manager
	factory *factory.Factory
	config  Config

	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup

	mu            sync.RWMutex
	reconnectInfo map[uint]*reconnectState
}

type reconnectState struct {
	tries    int
	lastTry  time.Time
	disabled bool
}

func NewService(db *gorm.DB, config Config) *Service {
	return &Service{
		db:            db,
		manager:       manager.New(config.Debug),
		factory:       factory.New(db, config.Debug),
		config:        config,
		reconnectInfo: make(map[uint]*reconnectState),
	}
}

func (s *Service) Start(ctx context.Context) error {
	s.ctx, s.cancel = context.WithCancel(ctx)

	if s.config.AutoConnect {
		if err := s.connectEnabledDevices(); err != nil {
			s.debugLog("Error during initial connect: %v", err)
		}
	}

	s.wg.Add(1)
	go s.reconnectLoop()

	s.debugLog("Voice runtime service started")
	return nil
}

func (s *Service) Stop() {
	if s.cancel != nil {
		s.cancel()
	}
	s.wg.Wait()
	s.manager.Close()
	s.debugLog("Voice runtime service stopped")
}

func (s *Service) connectEnabledDevices() error {
	var devices []models.Device
	if err := s.db.Where("enabled = ?", true).Find(&devices).Error; err != nil {
		return err
	}

	for _, device := range devices {
		if err := s.Connect(s.ctx, device.ID); err != nil {
			s.debugLog("Failed to connect device %d (%s): %v", device.ID, device.Name, err)
		}
	}
	return nil
}

func (s *Service) reconnectLoop() {
	defer s.wg.Done()

	ticker := time.NewTicker(s.config.ReconnectInterval)
	defer ticker.Stop()

	for {
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
			s.checkAndReconnect()
		}
	}
}

func (s *Service) checkAndReconnect() {
	var devices []models.Device
	if err := s.db.Where("enabled = ?", true).Find(&devices).Error; err != nil {
		s.debugLog("Failed to fetch enabled devices: %v", err)
		return
	}

	for _, device := range devices {
		id := fmt.Sprintf("%d", device.ID)

		dev, err := s.manager.GetDevice(id)
		if err != nil {
			s.tryReconnect(device)
			continue
		}

		if dev.State == manager.DeviceStateError || dev.State == manager.DeviceStateDisconnected {
			s.tryReconnect(device)
		}
	}
}

func (s *Service) tryReconnect(device models.Device) {
	s.mu.Lock()
	state, exists := s.reconnectInfo[device.ID]
	if !exists {
		state = &reconnectState{}
		s.reconnectInfo[device.ID] = state
	}

	if state.disabled {
		s.mu.Unlock()
		return
	}

	if s.config.MaxReconnectTries > 0 && state.tries >= s.config.MaxReconnectTries {
		s.debugLog("Device %d (%s) exceeded max reconnect tries", device.ID, device.Name)
		state.disabled = true
		s.mu.Unlock()
		return
	}

	state.tries++
	state.lastTry = time.Now()
	s.mu.Unlock()

	s.debugLog("Attempting reconnect for device %d (%s), attempt %d", device.ID, device.Name, state.tries)

	if err := s.Connect(s.ctx, device.ID); err != nil {
		s.debugLog("Reconnect failed for device %d: %v", device.ID, err)
	} else {
		s.mu.Lock()
		state.tries = 0
		state.disabled = false
		s.mu.Unlock()
		s.debugLog("Reconnect successful for device %d (%s)", device.ID, device.Name)
	}
}

func (s *Service) Connect(ctx context.Context, deviceID uint) error {
	var device models.Device
	if err := s.db.First(&device, deviceID).Error; err != nil {
		return fmt.Errorf("device not found: %w", err)
	}

	providers, err := s.factory.CreateFromDevice(&device)
	if err != nil {
		return fmt.Errorf("failed to create providers: %w", err)
	}

	id := fmt.Sprintf("%d", deviceID)

	if _, err := s.manager.GetDevice(id); err != nil {
		if err := s.loadDevice(&device); err != nil {
			providers.Close()
			return err
		}
	}

	if providers.SystemPrompt != "" {
		if dev, err := s.manager.GetDevice(id); err == nil {
			dev.Config.SystemPrompt = providers.SystemPrompt
		}
	}

	providerConfig := manager.ProviderConfig{
		VADDetector:  providers.VAD,
		STTProvider:  providers.STT,
		LLMProvider:  providers.LLM,
		TTSProvider:  providers.TTS,
		ToolRegistry: providers.ToolRegistry,
	}

	if err := s.manager.Connect(ctx, id, providerConfig); err != nil {
		providers.Close()
		return err
	}

	return nil
}

func (s *Service) loadDevice(device *models.Device) error {
	port, _ := strconv.Atoi(device.Port)
	if port == 0 {
		port = 6053
	}

	config := manager.DeviceConfig{
		ID:            fmt.Sprintf("%d", device.ID),
		Name:          device.Name,
		Host:          device.Host,
		Port:          port,
		EncryptionKey: device.EncryptionKey,
		Debug:         s.config.Debug,
	}

	return s.manager.AddDevice(config)
}

func (s *Service) Disconnect(deviceID uint) error {
	s.mu.Lock()
	if state, exists := s.reconnectInfo[deviceID]; exists {
		state.disabled = true
	}
	s.mu.Unlock()

	return s.manager.Disconnect(fmt.Sprintf("%d", deviceID))
}

func (s *Service) EnableReconnect(deviceID uint) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if state, exists := s.reconnectInfo[deviceID]; exists {
		state.disabled = false
		state.tries = 0
	}
}

func (s *Service) GetStatus(deviceID uint) *DeviceStatus {
	device, err := s.manager.GetDevice(fmt.Sprintf("%d", deviceID))
	if err != nil {
		return &DeviceStatus{
			ID:    deviceID,
			State: "unloaded",
		}
	}

	return &DeviceStatus{
		ID:    deviceID,
		Name:  device.Config.Name,
		Host:  device.Config.Host,
		Port:  device.Config.Port,
		State: device.State.String(),
		Error: errorString(device.Error),
	}
}

func (s *Service) ListStatus() []DeviceStatus {
	devices := s.manager.ListDevices()
	statuses := make([]DeviceStatus, len(devices))

	for i, d := range devices {
		id, _ := strconv.ParseUint(d.Config.ID, 10, 32)
		statuses[i] = DeviceStatus{
			ID:    uint(id),
			Name:  d.Config.Name,
			Host:  d.Config.Host,
			Port:  d.Config.Port,
			State: d.State.String(),
			Error: errorString(d.Error),
		}
	}

	return statuses
}

func (s *Service) Speak(deviceID uint, text string) error {
	return s.manager.Speak(fmt.Sprintf("%d", deviceID), text)
}

func (s *Service) Announce(deviceID uint, text string, startConversation bool) error {
	return s.manager.Announce(fmt.Sprintf("%d", deviceID), text, startConversation)
}

func (s *Service) debugLog(format string, args ...any) {
	if s.config.Debug {
		log.Printf("[VoiceRuntime] "+format, args...)
	}
}

type DeviceStatus struct {
	ID    uint   `json:"id"`
	Name  string `json:"name"`
	Host  string `json:"host"`
	Port  int    `json:"port"`
	State string `json:"state"`
	Error string `json:"error,omitempty"`
}

func errorString(err error) string {
	if err != nil {
		return err.Error()
	}
	return ""
}
