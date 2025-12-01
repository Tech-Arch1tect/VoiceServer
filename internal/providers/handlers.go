package providers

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

func (h *Handler) ListLLMConfigs(c echo.Context) error {
	configs, err := h.svc.GetAllLLMConfigs()
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to fetch configs")
	}

	infos := make([]dto.LLMConfigInfo, len(configs))
	for i, cfg := range configs {
		infos[i] = dto.ConvertLLMConfigToInfo(cfg)
	}

	return h.inertiaSvc.Render(c, "Admin/LLMConfigs", map[string]any{
		"title":   "LLM Configurations",
		"configs": infos,
	})
}

func (h *Handler) ShowCreateLLMConfig(c echo.Context) error {
	return h.inertiaSvc.Render(c, "Admin/LLMConfigForm", map[string]any{
		"title":  "Create LLM Configuration",
		"config": nil,
	})
}

func (h *Handler) CreateLLMConfig(c echo.Context) error {
	var req dto.LLMConfigRequest
	if err := c.Bind(&req); err != nil {
		session.AddFlashError(c, "Invalid request")
		return c.Redirect(http.StatusFound, "/admin/llm-configs/create")
	}

	config := &models.OpenAILLMConfig{
		Name:         req.Name,
		BaseURL:      req.BaseURL,
		APIKey:       req.APIKey,
		ModelName:    req.ModelName,
		SystemPrompt: req.SystemPrompt,
		Temperature:  req.Temperature,
		MaxTokens:    req.MaxTokens,
		Timeout:      req.Timeout,
	}

	if config.Temperature == 0 {
		config.Temperature = 0.7
	}
	if config.MaxTokens == 0 {
		config.MaxTokens = 1024
	}
	if config.Timeout == 0 {
		config.Timeout = 60
	}

	if err := h.svc.CreateLLMConfig(config); err != nil {
		session.AddFlashError(c, "Failed to create configuration")
		return c.Redirect(http.StatusFound, "/admin/llm-configs/create")
	}

	session.AddFlashSuccess(c, "Configuration created successfully")
	return c.Redirect(http.StatusFound, "/admin/llm-configs")
}

func (h *Handler) ShowEditLLMConfig(c echo.Context) error {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid ID")
	}

	config, err := h.svc.GetLLMConfig(uint(id))
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "configuration not found")
	}

	return h.inertiaSvc.Render(c, "Admin/LLMConfigForm", map[string]any{
		"title":  "Edit LLM Configuration",
		"config": dto.ConvertLLMConfigToInfo(*config),
	})
}

func (h *Handler) UpdateLLMConfig(c echo.Context) error {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid ID")
	}

	config, err := h.svc.GetLLMConfig(uint(id))
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "configuration not found")
	}

	var req dto.LLMConfigRequest
	if err := c.Bind(&req); err != nil {
		session.AddFlashError(c, "Invalid request")
		return c.Redirect(http.StatusFound, "/admin/llm-configs/"+c.Param("id")+"/edit")
	}

	config.Name = req.Name
	config.BaseURL = req.BaseURL
	if req.APIKey != "" {
		config.APIKey = req.APIKey
	}
	config.ModelName = req.ModelName
	config.SystemPrompt = req.SystemPrompt
	config.Temperature = req.Temperature
	config.MaxTokens = req.MaxTokens
	config.Timeout = req.Timeout

	if err := h.svc.UpdateLLMConfig(config); err != nil {
		session.AddFlashError(c, "Failed to update configuration")
		return c.Redirect(http.StatusFound, "/admin/llm-configs/"+c.Param("id")+"/edit")
	}

	session.AddFlashSuccess(c, "Configuration updated successfully")
	return c.Redirect(http.StatusFound, "/admin/llm-configs")
}

func (h *Handler) DeleteLLMConfig(c echo.Context) error {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		session.AddFlashError(c, "Invalid ID")
		return c.Redirect(http.StatusFound, "/admin/llm-configs")
	}

	if err := h.svc.DeleteLLMConfig(uint(id)); err != nil {
		session.AddFlashError(c, "Failed to delete configuration")
		return c.Redirect(http.StatusFound, "/admin/llm-configs")
	}

	session.AddFlashSuccess(c, "Configuration deleted successfully")
	return c.Redirect(http.StatusFound, "/admin/llm-configs")
}

func (h *Handler) ListSTTConfigs(c echo.Context) error {
	configs, err := h.svc.GetAllSTTConfigs()
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to fetch configs")
	}

	infos := make([]dto.STTConfigInfo, len(configs))
	for i, cfg := range configs {
		infos[i] = dto.ConvertSTTConfigToInfo(cfg)
	}

	return h.inertiaSvc.Render(c, "Admin/STTConfigs", map[string]any{
		"title":   "STT Configurations",
		"configs": infos,
	})
}

func (h *Handler) ShowCreateSTTConfig(c echo.Context) error {
	return h.inertiaSvc.Render(c, "Admin/STTConfigForm", map[string]any{
		"title":  "Create STT Configuration",
		"config": nil,
	})
}

func (h *Handler) CreateSTTConfig(c echo.Context) error {
	var req dto.STTConfigRequest
	if err := c.Bind(&req); err != nil {
		session.AddFlashError(c, "Invalid request")
		return c.Redirect(http.StatusFound, "/admin/stt-configs/create")
	}

	config := &models.OpenAISTTConfig{
		Name:      req.Name,
		BaseURL:   req.BaseURL,
		APIKey:    req.APIKey,
		ModelName: req.ModelName,
		Language:  req.Language,
		Timeout:   req.Timeout,
	}

	if config.ModelName == "" {
		config.ModelName = "whisper-1"
	}
	if config.Language == "" {
		config.Language = "en"
	}
	if config.Timeout == 0 {
		config.Timeout = 30
	}

	if err := h.svc.CreateSTTConfig(config); err != nil {
		session.AddFlashError(c, "Failed to create configuration")
		return c.Redirect(http.StatusFound, "/admin/stt-configs/create")
	}

	session.AddFlashSuccess(c, "Configuration created successfully")
	return c.Redirect(http.StatusFound, "/admin/stt-configs")
}

func (h *Handler) ShowEditSTTConfig(c echo.Context) error {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid ID")
	}

	config, err := h.svc.GetSTTConfig(uint(id))
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "configuration not found")
	}

	return h.inertiaSvc.Render(c, "Admin/STTConfigForm", map[string]any{
		"title":  "Edit STT Configuration",
		"config": dto.ConvertSTTConfigToInfo(*config),
	})
}

func (h *Handler) UpdateSTTConfig(c echo.Context) error {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid ID")
	}

	config, err := h.svc.GetSTTConfig(uint(id))
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "configuration not found")
	}

	var req dto.STTConfigRequest
	if err := c.Bind(&req); err != nil {
		session.AddFlashError(c, "Invalid request")
		return c.Redirect(http.StatusFound, "/admin/stt-configs/"+c.Param("id")+"/edit")
	}

	config.Name = req.Name
	config.BaseURL = req.BaseURL
	if req.APIKey != "" {
		config.APIKey = req.APIKey
	}
	config.ModelName = req.ModelName
	config.Language = req.Language
	config.Timeout = req.Timeout

	if err := h.svc.UpdateSTTConfig(config); err != nil {
		session.AddFlashError(c, "Failed to update configuration")
		return c.Redirect(http.StatusFound, "/admin/stt-configs/"+c.Param("id")+"/edit")
	}

	session.AddFlashSuccess(c, "Configuration updated successfully")
	return c.Redirect(http.StatusFound, "/admin/stt-configs")
}

func (h *Handler) DeleteSTTConfig(c echo.Context) error {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		session.AddFlashError(c, "Invalid ID")
		return c.Redirect(http.StatusFound, "/admin/stt-configs")
	}

	if err := h.svc.DeleteSTTConfig(uint(id)); err != nil {
		session.AddFlashError(c, "Failed to delete configuration")
		return c.Redirect(http.StatusFound, "/admin/stt-configs")
	}

	session.AddFlashSuccess(c, "Configuration deleted successfully")
	return c.Redirect(http.StatusFound, "/admin/stt-configs")
}

func (h *Handler) ListTTSConfigs(c echo.Context) error {
	configs, err := h.svc.GetAllTTSConfigs()
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to fetch configs")
	}

	infos := make([]dto.TTSConfigInfo, len(configs))
	for i, cfg := range configs {
		infos[i] = dto.ConvertTTSConfigToInfo(cfg)
	}

	return h.inertiaSvc.Render(c, "Admin/TTSConfigs", map[string]any{
		"title":   "TTS Configurations",
		"configs": infos,
	})
}

func (h *Handler) ShowCreateTTSConfig(c echo.Context) error {
	return h.inertiaSvc.Render(c, "Admin/TTSConfigForm", map[string]any{
		"title":  "Create TTS Configuration",
		"config": nil,
	})
}

func (h *Handler) CreateTTSConfig(c echo.Context) error {
	var req dto.TTSConfigRequest
	if err := c.Bind(&req); err != nil {
		session.AddFlashError(c, "Invalid request")
		return c.Redirect(http.StatusFound, "/admin/tts-configs/create")
	}

	config := &models.OpenAITTSConfig{
		Name:      req.Name,
		BaseURL:   req.BaseURL,
		APIKey:    req.APIKey,
		ModelName: req.ModelName,
		Voice:     req.Voice,
		Speed:     req.Speed,
		Timeout:   req.Timeout,
	}

	if config.ModelName == "" {
		config.ModelName = "tts-1"
	}
	if config.Voice == "" {
		config.Voice = "alloy"
	}
	if config.Speed == 0 {
		config.Speed = 1.0
	}
	if config.Timeout == 0 {
		config.Timeout = 30
	}

	if err := h.svc.CreateTTSConfig(config); err != nil {
		session.AddFlashError(c, "Failed to create configuration")
		return c.Redirect(http.StatusFound, "/admin/tts-configs/create")
	}

	session.AddFlashSuccess(c, "Configuration created successfully")
	return c.Redirect(http.StatusFound, "/admin/tts-configs")
}

func (h *Handler) ShowEditTTSConfig(c echo.Context) error {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid ID")
	}

	config, err := h.svc.GetTTSConfig(uint(id))
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "configuration not found")
	}

	return h.inertiaSvc.Render(c, "Admin/TTSConfigForm", map[string]any{
		"title":  "Edit TTS Configuration",
		"config": dto.ConvertTTSConfigToInfo(*config),
	})
}

func (h *Handler) UpdateTTSConfig(c echo.Context) error {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid ID")
	}

	config, err := h.svc.GetTTSConfig(uint(id))
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "configuration not found")
	}

	var req dto.TTSConfigRequest
	if err := c.Bind(&req); err != nil {
		session.AddFlashError(c, "Invalid request")
		return c.Redirect(http.StatusFound, "/admin/tts-configs/"+c.Param("id")+"/edit")
	}

	config.Name = req.Name
	config.BaseURL = req.BaseURL
	if req.APIKey != "" {
		config.APIKey = req.APIKey
	}
	config.ModelName = req.ModelName
	config.Voice = req.Voice
	config.Speed = req.Speed
	config.Timeout = req.Timeout

	if err := h.svc.UpdateTTSConfig(config); err != nil {
		session.AddFlashError(c, "Failed to update configuration")
		return c.Redirect(http.StatusFound, "/admin/tts-configs/"+c.Param("id")+"/edit")
	}

	session.AddFlashSuccess(c, "Configuration updated successfully")
	return c.Redirect(http.StatusFound, "/admin/tts-configs")
}

func (h *Handler) DeleteTTSConfig(c echo.Context) error {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		session.AddFlashError(c, "Invalid ID")
		return c.Redirect(http.StatusFound, "/admin/tts-configs")
	}

	if err := h.svc.DeleteTTSConfig(uint(id)); err != nil {
		session.AddFlashError(c, "Failed to delete configuration")
		return c.Redirect(http.StatusFound, "/admin/tts-configs")
	}

	session.AddFlashSuccess(c, "Configuration deleted successfully")
	return c.Redirect(http.StatusFound, "/admin/tts-configs")
}

func (h *Handler) ListVADConfigs(c echo.Context) error {
	configs, err := h.svc.GetAllVADConfigs()
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to fetch configs")
	}

	infos := make([]dto.VADConfigInfo, len(configs))
	for i, cfg := range configs {
		infos[i] = dto.ConvertVADConfigToInfo(cfg)
	}

	return h.inertiaSvc.Render(c, "Admin/VADConfigs", map[string]any{
		"title":   "VAD Configurations",
		"configs": infos,
	})
}

func (h *Handler) ShowCreateVADConfig(c echo.Context) error {
	return h.inertiaSvc.Render(c, "Admin/VADConfigForm", map[string]any{
		"title":  "Create VAD Configuration",
		"config": nil,
	})
}

func (h *Handler) CreateVADConfig(c echo.Context) error {
	var req dto.VADConfigRequest
	if err := c.Bind(&req); err != nil {
		session.AddFlashError(c, "Invalid request")
		return c.Redirect(http.StatusFound, "/admin/vad-configs/create")
	}

	config := &models.WebRTCVADConfig{
		Name:                req.Name,
		Mode:                req.Mode,
		SilenceDurationMS:   req.SilenceDurationMS,
		MinSpeechDurationMS: req.MinSpeechDurationMS,
		MaxSpeechDurationMS: req.MaxSpeechDurationMS,
	}

	if config.Mode == 0 {
		config.Mode = 3
	}
	if config.SilenceDurationMS == 0 {
		config.SilenceDurationMS = 1200
	}
	if config.MinSpeechDurationMS == 0 {
		config.MinSpeechDurationMS = 300
	}
	if config.MaxSpeechDurationMS == 0 {
		config.MaxSpeechDurationMS = 30000
	}

	if err := h.svc.CreateVADConfig(config); err != nil {
		session.AddFlashError(c, "Failed to create configuration")
		return c.Redirect(http.StatusFound, "/admin/vad-configs/create")
	}

	session.AddFlashSuccess(c, "Configuration created successfully")
	return c.Redirect(http.StatusFound, "/admin/vad-configs")
}

func (h *Handler) ShowEditVADConfig(c echo.Context) error {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid ID")
	}

	config, err := h.svc.GetVADConfig(uint(id))
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "configuration not found")
	}

	return h.inertiaSvc.Render(c, "Admin/VADConfigForm", map[string]any{
		"title":  "Edit VAD Configuration",
		"config": dto.ConvertVADConfigToInfo(*config),
	})
}

func (h *Handler) UpdateVADConfig(c echo.Context) error {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid ID")
	}

	config, err := h.svc.GetVADConfig(uint(id))
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "configuration not found")
	}

	var req dto.VADConfigRequest
	if err := c.Bind(&req); err != nil {
		session.AddFlashError(c, "Invalid request")
		return c.Redirect(http.StatusFound, "/admin/vad-configs/"+c.Param("id")+"/edit")
	}

	config.Name = req.Name
	config.Mode = req.Mode
	config.SilenceDurationMS = req.SilenceDurationMS
	config.MinSpeechDurationMS = req.MinSpeechDurationMS
	config.MaxSpeechDurationMS = req.MaxSpeechDurationMS

	if err := h.svc.UpdateVADConfig(config); err != nil {
		session.AddFlashError(c, "Failed to update configuration")
		return c.Redirect(http.StatusFound, "/admin/vad-configs/"+c.Param("id")+"/edit")
	}

	session.AddFlashSuccess(c, "Configuration updated successfully")
	return c.Redirect(http.StatusFound, "/admin/vad-configs")
}

func (h *Handler) DeleteVADConfig(c echo.Context) error {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		session.AddFlashError(c, "Invalid ID")
		return c.Redirect(http.StatusFound, "/admin/vad-configs")
	}

	if err := h.svc.DeleteVADConfig(uint(id)); err != nil {
		session.AddFlashError(c, "Failed to delete configuration")
		return c.Redirect(http.StatusFound, "/admin/vad-configs")
	}

	session.AddFlashSuccess(c, "Configuration deleted successfully")
	return c.Redirect(http.StatusFound, "/admin/vad-configs")
}

func (h *Handler) ListMCPServers(c echo.Context) error {
	configs, err := h.svc.GetAllMCPServers()
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to fetch configs")
	}

	infos := make([]dto.MCPServerInfo, len(configs))
	for i, cfg := range configs {
		infos[i] = dto.ConvertMCPServerToInfo(cfg)
	}

	return h.inertiaSvc.Render(c, "Admin/MCPServers", map[string]any{
		"title":   "MCP Server Configurations",
		"configs": infos,
	})
}

func (h *Handler) ShowCreateMCPServer(c echo.Context) error {
	return h.inertiaSvc.Render(c, "Admin/MCPServerForm", map[string]any{
		"title":  "Create MCP Server",
		"config": nil,
	})
}

func (h *Handler) CreateMCPServer(c echo.Context) error {
	var req dto.MCPServerRequest
	if err := c.Bind(&req); err != nil {
		session.AddFlashError(c, "Invalid request")
		return c.Redirect(http.StatusFound, "/admin/mcp-servers/create")
	}

	config := &models.MCPServerConfig{
		Name:           req.Name,
		Transport:      req.Transport,
		Command:        req.Command,
		Args:           req.Args,
		Env:            req.Env,
		URL:            req.URL,
		Headers:        req.Headers,
		ConnectTimeout: req.ConnectTimeout,
		Enabled:        req.Enabled,
	}

	if config.Transport == "" {
		config.Transport = models.MCPTransportStdio
	}
	if config.ConnectTimeout == 0 {
		config.ConnectTimeout = 30
	}

	if err := h.svc.CreateMCPServer(config); err != nil {
		session.AddFlashError(c, "Failed to create MCP server")
		return c.Redirect(http.StatusFound, "/admin/mcp-servers/create")
	}

	session.AddFlashSuccess(c, "MCP server created successfully")
	return c.Redirect(http.StatusFound, "/admin/mcp-servers")
}

func (h *Handler) ShowEditMCPServer(c echo.Context) error {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid ID")
	}

	config, err := h.svc.GetMCPServer(uint(id))
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "MCP server not found")
	}

	return h.inertiaSvc.Render(c, "Admin/MCPServerForm", map[string]any{
		"title":  "Edit MCP Server",
		"config": dto.ConvertMCPServerToInfo(*config),
	})
}

func (h *Handler) UpdateMCPServer(c echo.Context) error {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid ID")
	}

	config, err := h.svc.GetMCPServer(uint(id))
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "MCP server not found")
	}

	var req dto.MCPServerRequest
	if err := c.Bind(&req); err != nil {
		session.AddFlashError(c, "Invalid request")
		return c.Redirect(http.StatusFound, "/admin/mcp-servers/"+c.Param("id")+"/edit")
	}

	config.Name = req.Name
	config.Transport = req.Transport
	config.Command = req.Command
	config.Args = req.Args
	if req.Env != "" {
		config.Env = req.Env
	}
	config.URL = req.URL
	if req.Headers != "" {
		config.Headers = req.Headers
	}
	config.ConnectTimeout = req.ConnectTimeout
	config.Enabled = req.Enabled

	if err := h.svc.UpdateMCPServer(config); err != nil {
		session.AddFlashError(c, "Failed to update MCP server")
		return c.Redirect(http.StatusFound, "/admin/mcp-servers/"+c.Param("id")+"/edit")
	}

	session.AddFlashSuccess(c, "MCP server updated successfully")
	return c.Redirect(http.StatusFound, "/admin/mcp-servers")
}

func (h *Handler) DeleteMCPServer(c echo.Context) error {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		session.AddFlashError(c, "Invalid ID")
		return c.Redirect(http.StatusFound, "/admin/mcp-servers")
	}

	if err := h.svc.DeleteMCPServer(uint(id)); err != nil {
		session.AddFlashError(c, "Failed to delete MCP server")
		return c.Redirect(http.StatusFound, "/admin/mcp-servers")
	}

	session.AddFlashSuccess(c, "MCP server deleted successfully")
	return c.Redirect(http.StatusFound, "/admin/mcp-servers")
}
