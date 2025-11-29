package device

import (
	"brx-starter-kit/models"

	"gorm.io/gorm"
)

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

func (s *Service) Create(device *models.Device) error {
	return s.db.Create(device).Error
}

func (s *Service) GetByID(id uint) (*models.Device, error) {
	var device models.Device
	err := s.db.First(&device, id).Error
	if err != nil {
		return nil, err
	}
	return &device, nil
}

func (s *Service) GetAll() ([]models.Device, error) {
	var devices []models.Device
	err := s.db.Order("name ASC").Find(&devices).Error
	return devices, err
}

func (s *Service) Update(device *models.Device) error {
	return s.db.Save(device).Error
}

func (s *Service) Delete(id uint) error {
	return s.db.Delete(&models.Device{}, id).Error
}

func (s *Service) Exists(id uint) (bool, error) {
	var count int64
	err := s.db.Model(&models.Device{}).Where("id = ?", id).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (s *Service) GetAllSTTConfigs() ([]models.OpenAISTTConfig, error) {
	var configs []models.OpenAISTTConfig
	err := s.db.Order("name ASC").Find(&configs).Error
	return configs, err
}

func (s *Service) GetAllTTSConfigs() ([]models.OpenAITTSConfig, error) {
	var configs []models.OpenAITTSConfig
	err := s.db.Order("name ASC").Find(&configs).Error
	return configs, err
}

func (s *Service) GetAllLLMConfigs() ([]models.OpenAILLMConfig, error) {
	var configs []models.OpenAILLMConfig
	err := s.db.Order("name ASC").Find(&configs).Error
	return configs, err
}

func (s *Service) GetAllVADConfigs() ([]models.WebRTCVADConfig, error) {
	var configs []models.WebRTCVADConfig
	err := s.db.Order("name ASC").Find(&configs).Error
	return configs, err
}

func (s *Service) GetSTTConfigName(providerType string, configID *uint) string {
	if configID == nil {
		return ""
	}
	switch providerType {
	case models.STTProviderOpenAI:
		var config models.OpenAISTTConfig
		if err := s.db.First(&config, *configID).Error; err != nil {
			return ""
		}
		return config.Name
	}
	return ""
}

func (s *Service) GetTTSConfigName(providerType string, configID *uint) string {
	if configID == nil {
		return ""
	}
	switch providerType {
	case models.TTSProviderOpenAI:
		var config models.OpenAITTSConfig
		if err := s.db.First(&config, *configID).Error; err != nil {
			return ""
		}
		return config.Name
	}
	return ""
}

func (s *Service) GetLLMConfigName(providerType string, configID *uint) string {
	if configID == nil {
		return ""
	}
	switch providerType {
	case models.LLMProviderOpenAI:
		var config models.OpenAILLMConfig
		if err := s.db.First(&config, *configID).Error; err != nil {
			return ""
		}
		return config.Name
	}
	return ""
}

func (s *Service) GetVADConfigName(providerType string, configID *uint) string {
	if configID == nil {
		return ""
	}
	switch providerType {
	case models.VADProviderWebRTC:
		var config models.WebRTCVADConfig
		if err := s.db.First(&config, *configID).Error; err != nil {
			return ""
		}
		return config.Name
	}
	return ""
}
