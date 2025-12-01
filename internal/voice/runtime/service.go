package runtime

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"sync"
	"time"

	"brx-starter-kit/internal/voice/factory"
	"brx-starter-kit/internal/voice/manager"
	"brx-starter-kit/internal/voice/mcp"
	"brx-starter-kit/models"

	"github.com/tech-arch1tect/brx/services/logging"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type Config struct {
	Debug             bool
	AutoConnect       bool
	ReconnectInterval time.Duration
	MaxReconnectTries int
	MCPServers        []mcp.ServerConfig
}

func DefaultConfig() Config {
	return Config{
		Debug:             false,
		AutoConnect:       true,
		ReconnectInterval: 30 * time.Second,
		MaxReconnectTries: 0,
		MCPServers:        nil,
	}
}

type Service struct {
	db         *gorm.DB
	manager    *manager.Manager
	factory    *factory.Factory
	mcpManager *mcp.Manager
	config     Config
	logger     *logging.Service

	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup

	mu              sync.RWMutex
	reconnectInfo   map[uint]*reconnectState
	reconnectSignal chan uint
}

type reconnectState struct {
	tries    int
	lastTry  time.Time
	disabled bool
}

func NewService(db *gorm.DB, config Config, logger *logging.Service) *Service {
	mgr := manager.New(logger)
	mcpMgr := mcp.NewManager(logger)
	f := factory.New(db, logger)
	f.SetMCPManager(mcpMgr)

	s := &Service{
		db:              db,
		manager:         mgr,
		factory:         f,
		mcpManager:      mcpMgr,
		config:          config,
		logger:          logger,
		reconnectInfo:   make(map[uint]*reconnectState),
		reconnectSignal: make(chan uint, 10),
	}

	mgr.OnDisconnect(func(deviceID string, err error) {
		s.handleDisconnect(deviceID, err)
	})

	return s
}

func (s *Service) Start(ctx context.Context) error {
	s.ctx, s.cancel = context.WithCancel(ctx)

	s.logger.Info("Starting voice runtime service",
		zap.Bool("debug", s.config.Debug),
		zap.Bool("autoConnect", s.config.AutoConnect),
		zap.Duration("reconnectInterval", s.config.ReconnectInterval))

	if err := s.connectEnabledMCPServers(); err != nil {
		s.logger.Error("Error connecting MCP servers", zap.Error(err))
	}

	if s.config.AutoConnect {
		s.logger.Info("Auto-connect enabled, connecting to enabled devices...")
		if err := s.connectEnabledDevices(); err != nil {
			s.logger.Error("Error during initial connect", zap.Error(err))
		}
	}

	s.wg.Add(1)
	go s.reconnectLoop()

	s.logger.Info("Voice runtime service started")
	return nil
}

func (s *Service) connectEnabledMCPServers() error {
	var mcpConfigs []models.MCPServerConfig
	if err := s.db.Where("enabled = ?", true).Find(&mcpConfigs).Error; err != nil {
		return fmt.Errorf("failed to load MCP servers: %w", err)
	}

	if len(mcpConfigs) == 0 {
		s.logger.Info("No enabled MCP servers found")
		return nil
	}

	s.logger.Info("Found enabled MCP servers", zap.Int("count", len(mcpConfigs)))

	configs := make([]mcp.ServerConfig, len(mcpConfigs))
	for i, cfg := range mcpConfigs {
		configs[i] = s.convertDBMCPConfig(cfg)
	}

	if err := s.mcpManager.ConnectAll(s.ctx, configs); err != nil {
		return err
	}

	s.logger.Info("MCP servers connected",
		zap.Int("connectedCount", len(s.mcpManager.Servers())))
	return nil
}

func (s *Service) convertDBMCPConfig(cfg models.MCPServerConfig) mcp.ServerConfig {
	config := mcp.ServerConfig{
		Name:           cfg.Name,
		Enabled:        cfg.Enabled,
		ConnectTimeout: time.Duration(cfg.ConnectTimeout) * time.Second,
	}

	if cfg.Transport == models.MCPTransportHTTP {
		config.Transport = mcp.TransportHTTP
		config.URL = cfg.URL
	} else {
		config.Transport = mcp.TransportStdio
		config.Command = cfg.Command
	}

	if cfg.Args != "" {

		if len(cfg.Args) > 0 && cfg.Args[0] == '[' {

			var args []string
			if err := parseJSONArray(cfg.Args, &args); err == nil {
				config.Args = args
			}
		}
	}

	if cfg.Env != "" {
		var env map[string]string
		if err := parseJSONObject(cfg.Env, &env); err == nil {
			config.Env = env
		}
	}

	if cfg.Headers != "" {
		var headers map[string]string
		if err := parseJSONObject(cfg.Headers, &headers); err == nil {
			config.Headers = headers
		}
	}

	return config
}

func (s *Service) Stop() {
	s.logger.Info("Stopping voice runtime service...")
	if s.cancel != nil {
		s.cancel()
	}
	s.wg.Wait()
	s.manager.Close()

	if s.mcpManager != nil {
		if err := s.mcpManager.Close(); err != nil {
			s.logger.Error("Error closing MCP manager", zap.Error(err))
		}
	}

	s.logger.Info("Voice runtime service stopped")
}

func (s *Service) connectEnabledDevices() error {
	var devices []models.Device
	if err := s.db.Where("enabled = ?", true).Find(&devices).Error; err != nil {
		s.logger.Error("Failed to query enabled devices", zap.Error(err))
		return err
	}

	s.logger.Info("Found enabled devices", zap.Int("count", len(devices)))

	for _, device := range devices {
		s.logger.Info("Connecting to device",
			zap.Uint("deviceID", device.ID),
			zap.String("name", device.Name),
			zap.String("host", device.Host),
			zap.String("port", device.Port))
		if err := s.Connect(s.ctx, device.ID); err != nil {
			s.logger.Error("Failed to connect device",
				zap.Uint("deviceID", device.ID),
				zap.String("name", device.Name),
				zap.Error(err))
		} else {
			s.logger.Info("Successfully connected to device",
				zap.Uint("deviceID", device.ID),
				zap.String("name", device.Name))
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
		case deviceID := <-s.reconnectSignal:
			s.logger.Info("Immediate reconnect triggered",
				zap.Uint("deviceID", deviceID))
			s.reconnectByID(deviceID)
		}
	}
}

func (s *Service) handleDisconnect(deviceID string, err error) {
	s.logger.Warn("Device disconnect detected, scheduling reconnect",
		zap.String("deviceID", deviceID),
		zap.Error(err))

	var id uint
	if _, parseErr := fmt.Sscanf(deviceID, "%d", &id); parseErr == nil {
		s.mu.Lock()
		if state, exists := s.reconnectInfo[id]; exists {
			state.tries = 0
			state.disabled = false
		}
		s.mu.Unlock()

		select {
		case s.reconnectSignal <- id:
		default:
			s.logger.Warn("Reconnect signal channel full, will retry on next tick",
				zap.Uint("deviceID", id))
		}
	}
}

func (s *Service) reconnectByID(deviceID uint) {
	var device models.Device
	if err := s.db.First(&device, deviceID).Error; err != nil {
		s.logger.Error("Device not found for reconnect",
			zap.Uint("deviceID", deviceID),
			zap.Error(err))
		return
	}

	if !device.Enabled {
		s.logger.Info("Device disabled, skipping reconnect",
			zap.Uint("deviceID", deviceID))
		return
	}

	time.Sleep(2 * time.Second)

	s.tryReconnect(device)
}

func (s *Service) checkAndReconnect() {
	var devices []models.Device
	if err := s.db.Where("enabled = ?", true).Find(&devices).Error; err != nil {
		s.logger.Error("Failed to fetch enabled devices for reconnect", zap.Error(err))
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
			s.logger.Debug("Device needs reconnect",
				zap.String("deviceID", id),
				zap.String("state", dev.State.String()))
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
		s.logger.Warn("Device exceeded max reconnect tries",
			zap.Uint("deviceID", device.ID),
			zap.String("name", device.Name),
			zap.Int("maxTries", s.config.MaxReconnectTries))
		state.disabled = true
		s.mu.Unlock()
		return
	}

	state.tries++
	state.lastTry = time.Now()
	s.mu.Unlock()

	s.logger.Info("Attempting reconnect",
		zap.Uint("deviceID", device.ID),
		zap.String("name", device.Name),
		zap.Int("attempt", state.tries))

	if err := s.Connect(s.ctx, device.ID); err != nil {
		s.logger.Error("Reconnect failed",
			zap.Uint("deviceID", device.ID),
			zap.Error(err))
	} else {
		s.mu.Lock()
		state.tries = 0
		state.disabled = false
		s.mu.Unlock()
		s.logger.Info("Reconnect successful",
			zap.Uint("deviceID", device.ID),
			zap.String("name", device.Name))
	}
}

func (s *Service) Connect(ctx context.Context, deviceID uint) error {
	s.logger.Info("Connect() called", zap.Uint("deviceID", deviceID))

	var device models.Device
	if err := s.db.First(&device, deviceID).Error; err != nil {
		s.logger.Error("Device not found in database",
			zap.Uint("deviceID", deviceID),
			zap.Error(err))
		return fmt.Errorf("device not found: %w", err)
	}

	s.logger.Info("Device config loaded",
		zap.Uint("deviceID", deviceID),
		zap.String("name", device.Name),
		zap.String("host", device.Host),
		zap.String("port", device.Port),
		zap.String("vadType", device.VADProviderType),
		zap.Any("vadConfigID", device.VADConfigID),
		zap.String("sttType", device.STTProviderType),
		zap.Any("sttConfigID", device.STTConfigID),
		zap.String("ttsType", device.TTSProviderType),
		zap.Any("ttsConfigID", device.TTSConfigID),
		zap.String("llmType", device.LLMProviderType),
		zap.Any("llmConfigID", device.LLMConfigID))

	s.logger.Info("Creating providers", zap.Uint("deviceID", deviceID))
	providers, err := s.factory.CreateFromDevice(&device)
	if err != nil {
		s.logger.Error("Failed to create providers",
			zap.Uint("deviceID", deviceID),
			zap.Error(err))
		return fmt.Errorf("failed to create providers: %w", err)
	}

	s.logger.Info("Providers created",
		zap.Bool("hasVAD", providers.VAD != nil),
		zap.Bool("hasSTT", providers.STT != nil),
		zap.Bool("hasTTS", providers.TTS != nil),
		zap.Bool("hasLLM", providers.LLM != nil))

	id := fmt.Sprintf("%d", deviceID)

	if _, err := s.manager.GetDevice(id); err != nil {
		s.logger.Info("Device not in manager, loading", zap.String("deviceID", id))
		if err := s.loadDevice(&device); err != nil {
			s.logger.Error("Failed to load device",
				zap.String("deviceID", id),
				zap.Error(err))
			providers.Close()
			return err
		}
	}

	if providers.SystemPrompt != "" {
		s.logger.Info("Setting system prompt",
			zap.String("deviceID", id),
			zap.Int("promptLength", len(providers.SystemPrompt)))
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

	s.logger.Info("Calling manager.Connect", zap.String("deviceID", id))
	if err := s.manager.Connect(ctx, id, providerConfig); err != nil {
		s.logger.Error("Manager connect failed",
			zap.String("deviceID", id),
			zap.Error(err))
		providers.Close()
		return err
	}

	s.logger.Info("Device connected successfully", zap.String("deviceID", id))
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

func parseJSONArray(s string, v *[]string) error {
	return json.Unmarshal([]byte(s), v)
}

func parseJSONObject(s string, v *map[string]string) error {
	return json.Unmarshal([]byte(s), v)
}
