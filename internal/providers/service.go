package providers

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

func (s *Service) GetAllLLMConfigs() ([]models.OpenAILLMConfig, error) {
	var configs []models.OpenAILLMConfig
	err := s.db.Order("name ASC").Find(&configs).Error
	return configs, err
}

func (s *Service) GetLLMConfig(id uint) (*models.OpenAILLMConfig, error) {
	var config models.OpenAILLMConfig
	err := s.db.First(&config, id).Error
	return &config, err
}

func (s *Service) CreateLLMConfig(config *models.OpenAILLMConfig) error {
	return s.db.Create(config).Error
}

func (s *Service) UpdateLLMConfig(config *models.OpenAILLMConfig) error {
	return s.db.Save(config).Error
}

func (s *Service) DeleteLLMConfig(id uint) error {
	return s.db.Delete(&models.OpenAILLMConfig{}, id).Error
}

func (s *Service) GetAllSTTConfigs() ([]models.OpenAISTTConfig, error) {
	var configs []models.OpenAISTTConfig
	err := s.db.Order("name ASC").Find(&configs).Error
	return configs, err
}

func (s *Service) GetSTTConfig(id uint) (*models.OpenAISTTConfig, error) {
	var config models.OpenAISTTConfig
	err := s.db.First(&config, id).Error
	return &config, err
}

func (s *Service) CreateSTTConfig(config *models.OpenAISTTConfig) error {
	return s.db.Create(config).Error
}

func (s *Service) UpdateSTTConfig(config *models.OpenAISTTConfig) error {
	return s.db.Save(config).Error
}

func (s *Service) DeleteSTTConfig(id uint) error {
	return s.db.Delete(&models.OpenAISTTConfig{}, id).Error
}

func (s *Service) GetAllTTSConfigs() ([]models.OpenAITTSConfig, error) {
	var configs []models.OpenAITTSConfig
	err := s.db.Order("name ASC").Find(&configs).Error
	return configs, err
}

func (s *Service) GetTTSConfig(id uint) (*models.OpenAITTSConfig, error) {
	var config models.OpenAITTSConfig
	err := s.db.First(&config, id).Error
	return &config, err
}

func (s *Service) CreateTTSConfig(config *models.OpenAITTSConfig) error {
	return s.db.Create(config).Error
}

func (s *Service) UpdateTTSConfig(config *models.OpenAITTSConfig) error {
	return s.db.Save(config).Error
}

func (s *Service) DeleteTTSConfig(id uint) error {
	return s.db.Delete(&models.OpenAITTSConfig{}, id).Error
}

func (s *Service) GetAllVADConfigs() ([]models.WebRTCVADConfig, error) {
	var configs []models.WebRTCVADConfig
	err := s.db.Order("name ASC").Find(&configs).Error
	return configs, err
}

func (s *Service) GetVADConfig(id uint) (*models.WebRTCVADConfig, error) {
	var config models.WebRTCVADConfig
	err := s.db.First(&config, id).Error
	return &config, err
}

func (s *Service) CreateVADConfig(config *models.WebRTCVADConfig) error {
	return s.db.Create(config).Error
}

func (s *Service) UpdateVADConfig(config *models.WebRTCVADConfig) error {
	return s.db.Save(config).Error
}

func (s *Service) DeleteVADConfig(id uint) error {
	return s.db.Delete(&models.WebRTCVADConfig{}, id).Error
}
