package device

import (
	"brx-starter-kit/internal/dto"
	"brx-starter-kit/models"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/tech-arch1tect/brx/services/inertia"
	"github.com/tech-arch1tect/brx/session"
)

type Handler struct {
	svc        *Service
	inertiaSvc *inertia.Service
}

func NewHandler(svc *Service, inertiaSvc *inertia.Service) *Handler {
	return &Handler{svc: svc, inertiaSvc: inertiaSvc}
}

func (h *Handler) ListDevices(c echo.Context) error {
	devices, err := h.svc.GetAll()
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to fetch devices")
	}

	deviceInfos := make([]dto.DeviceInfo, len(devices))
	for i, device := range devices {
		info := dto.ConvertDeviceToDeviceInfo(device)
		info.STTConfigName = h.svc.GetSTTConfigName(device.STTProviderType, device.STTConfigID)
		info.TTSConfigName = h.svc.GetTTSConfigName(device.TTSProviderType, device.TTSConfigID)
		info.LLMConfigName = h.svc.GetLLMConfigName(device.LLMProviderType, device.LLMConfigID)
		info.VADConfigName = h.svc.GetVADConfigName(device.VADProviderType, device.VADConfigID)
		deviceInfos[i] = info
	}

	return h.inertiaSvc.Render(c, "Admin/Devices", map[string]any{
		"title":   "Device Management",
		"devices": deviceInfos,
	})
}

func (h *Handler) ShowCreateDevice(c echo.Context) error {
	sttConfigs, _ := h.svc.GetAllSTTConfigs()
	ttsConfigs, _ := h.svc.GetAllTTSConfigs()
	llmConfigs, _ := h.svc.GetAllLLMConfigs()
	vadConfigs, _ := h.svc.GetAllVADConfigs()
	mcpServers, _ := h.svc.GetAllMCPServers()

	return h.inertiaSvc.Render(c, "Admin/DeviceForm", map[string]any{
		"title":          "Create Device",
		"device":         nil,
		"sttConfigs":     convertSTTConfigs(sttConfigs),
		"ttsConfigs":     convertTTSConfigs(ttsConfigs),
		"llmConfigs":     convertLLMConfigs(llmConfigs),
		"vadConfigs":     convertVADConfigs(vadConfigs),
		"mcpServers":     convertMCPServers(mcpServers),
		"selectedMcpIds": []uint{},
	})
}

func (h *Handler) CreateDevice(c echo.Context) error {
	var req dto.DeviceCreateRequest
	if err := c.Bind(&req); err != nil {
		session.AddFlashError(c, "Invalid request")
		return c.Redirect(http.StatusFound, "/admin/devices/create")
	}

	device := &models.Device{
		Name:            req.Name,
		Host:            req.Host,
		Port:            req.Port,
		EncryptionKey:   req.EncryptionKey,
		Enabled:         req.Enabled,
		STTProviderType: req.STTProviderType,
		STTConfigID:     req.STTConfigID,
		TTSProviderType: req.TTSProviderType,
		TTSConfigID:     req.TTSConfigID,
		LLMProviderType: req.LLMProviderType,
		LLMConfigID:     req.LLMConfigID,
		VADProviderType: req.VADProviderType,
		VADConfigID:     req.VADConfigID,
	}

	if device.Port == "" {
		device.Port = "6053"
	}

	if err := h.svc.Create(device); err != nil {
		session.AddFlashError(c, "Failed to create device")
		return c.Redirect(http.StatusFound, "/admin/devices/create")
	}

	if len(req.MCPServerIDs) > 0 {
		if err := h.svc.SetDeviceMCPServers(device.ID, req.MCPServerIDs); err != nil {
			session.AddFlashError(c, "Device created but failed to set MCP servers")
			return c.Redirect(http.StatusFound, "/admin/devices")
		}
	}

	session.AddFlashSuccess(c, "Device created successfully")
	return c.Redirect(http.StatusFound, "/admin/devices")
}

func (h *Handler) ShowEditDevice(c echo.Context) error {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid device ID")
	}

	device, err := h.svc.GetByIDWithMCPServers(uint(id))
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "device not found")
	}

	sttConfigs, _ := h.svc.GetAllSTTConfigs()
	ttsConfigs, _ := h.svc.GetAllTTSConfigs()
	llmConfigs, _ := h.svc.GetAllLLMConfigs()
	vadConfigs, _ := h.svc.GetAllVADConfigs()
	mcpServers, _ := h.svc.GetAllMCPServers()

	selectedMcpIds := make([]uint, len(device.MCPServers))
	for i, server := range device.MCPServers {
		selectedMcpIds[i] = server.ID
	}

	return h.inertiaSvc.Render(c, "Admin/DeviceForm", map[string]any{
		"title":          "Edit Device",
		"device":         dto.ConvertDeviceToDeviceInfo(*device),
		"sttConfigs":     convertSTTConfigs(sttConfigs),
		"ttsConfigs":     convertTTSConfigs(ttsConfigs),
		"llmConfigs":     convertLLMConfigs(llmConfigs),
		"vadConfigs":     convertVADConfigs(vadConfigs),
		"mcpServers":     convertMCPServers(mcpServers),
		"selectedMcpIds": selectedMcpIds,
	})
}

func (h *Handler) UpdateDevice(c echo.Context) error {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid device ID")
	}

	device, err := h.svc.GetByID(uint(id))
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "device not found")
	}

	var req dto.DeviceUpdateRequest
	if err := c.Bind(&req); err != nil {
		session.AddFlashError(c, "Invalid request")
		return c.Redirect(http.StatusFound, "/admin/devices/"+c.Param("id")+"/edit")
	}

	device.Name = req.Name
	device.Host = req.Host
	device.Port = req.Port
	device.Enabled = req.Enabled
	device.STTProviderType = req.STTProviderType
	device.STTConfigID = req.STTConfigID
	device.TTSProviderType = req.TTSProviderType
	device.TTSConfigID = req.TTSConfigID
	device.LLMProviderType = req.LLMProviderType
	device.LLMConfigID = req.LLMConfigID
	device.VADProviderType = req.VADProviderType
	device.VADConfigID = req.VADConfigID

	if err := h.svc.Update(device); err != nil {
		session.AddFlashError(c, "Failed to update device")
		return c.Redirect(http.StatusFound, "/admin/devices/"+c.Param("id")+"/edit")
	}

	if err := h.svc.SetDeviceMCPServers(device.ID, req.MCPServerIDs); err != nil {
		session.AddFlashError(c, "Device updated but failed to set MCP servers")
		return c.Redirect(http.StatusFound, "/admin/devices")
	}

	session.AddFlashSuccess(c, "Device updated successfully")
	return c.Redirect(http.StatusFound, "/admin/devices")
}

func (h *Handler) DeleteDevice(c echo.Context) error {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		session.AddFlashError(c, "Invalid device ID")
		return c.Redirect(http.StatusFound, "/admin/devices")
	}

	if err := h.svc.Delete(uint(id)); err != nil {
		session.AddFlashError(c, "Failed to delete device")
		return c.Redirect(http.StatusFound, "/admin/devices")
	}

	session.AddFlashSuccess(c, "Device deleted successfully")
	return c.Redirect(http.StatusFound, "/admin/devices")
}

func convertSTTConfigs(configs []models.OpenAISTTConfig) []dto.ProviderOption {
	options := make([]dto.ProviderOption, len(configs))
	for i, c := range configs {
		options[i] = dto.ProviderOption{ID: c.ID, Name: c.Name, Type: models.STTProviderOpenAI}
	}
	return options
}

func convertTTSConfigs(configs []models.OpenAITTSConfig) []dto.ProviderOption {
	options := make([]dto.ProviderOption, len(configs))
	for i, c := range configs {
		options[i] = dto.ProviderOption{ID: c.ID, Name: c.Name, Type: models.TTSProviderOpenAI}
	}
	return options
}

func convertLLMConfigs(configs []models.OpenAILLMConfig) []dto.ProviderOption {
	options := make([]dto.ProviderOption, len(configs))
	for i, c := range configs {
		options[i] = dto.ProviderOption{ID: c.ID, Name: c.Name, Type: models.LLMProviderOpenAI}
	}
	return options
}

func convertVADConfigs(configs []models.WebRTCVADConfig) []dto.ProviderOption {
	options := make([]dto.ProviderOption, len(configs))
	for i, c := range configs {
		options[i] = dto.ProviderOption{ID: c.ID, Name: c.Name, Type: models.VADProviderWebRTC}
	}
	return options
}

type MCPServerOption struct {
	ID        uint   `json:"id"`
	Name      string `json:"name"`
	Transport string `json:"transport"`
	Enabled   bool   `json:"enabled"`
}

func convertMCPServers(configs []models.MCPServerConfig) []MCPServerOption {
	options := make([]MCPServerOption, len(configs))
	for i, c := range configs {
		options[i] = MCPServerOption{
			ID:        c.ID,
			Name:      c.Name,
			Transport: c.Transport,
			Enabled:   c.Enabled,
		}
	}
	return options
}
