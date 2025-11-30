package runtime

import (
	"context"
	"fmt"
	"strconv"
	"sync"

	"brx-starter-kit/internal/voice/factory"
	"brx-starter-kit/internal/voice/manager"
	"brx-starter-kit/models"

	"gorm.io/gorm"
)

type Service struct {
	db      *gorm.DB
	manager *manager.Manager
	factory *factory.Factory
	mu      sync.RWMutex
	debug   bool
}

func NewService(db *gorm.DB, debug bool) *Service {
	return &Service{
		db:      db,
		manager: manager.New(debug),
		factory: factory.New(db, debug),
		debug:   debug,
	}
}

func (s *Service) Manager() *manager.Manager {
	return s.manager
}

func (s *Service) LoadDevice(ctx context.Context, deviceID uint) error {
	var device models.Device
	if err := s.db.First(&device, deviceID).Error; err != nil {
		return fmt.Errorf("device not found: %w", err)
	}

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
		Debug:         s.debug,
	}

	return s.manager.AddDevice(config)
}

func (s *Service) UnloadDevice(deviceID uint) error {
	return s.manager.RemoveDevice(fmt.Sprintf("%d", deviceID))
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
		if err := s.LoadDevice(ctx, deviceID); err != nil {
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

func (s *Service) Disconnect(deviceID uint) error {
	return s.manager.Disconnect(fmt.Sprintf("%d", deviceID))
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

func (s *Service) ConnectEnabled(ctx context.Context) error {
	var devices []models.Device
	if err := s.db.Where("enabled = ?", true).Find(&devices).Error; err != nil {
		return err
	}

	var lastErr error
	for _, device := range devices {
		if err := s.Connect(ctx, device.ID); err != nil {
			lastErr = err
		}
	}
	return lastErr
}

func (s *Service) Close() {
	s.manager.Close()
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
