package service

import (
	"errors"
	"fmt"

	"github.com/whaike/life-assistant/internal/dao"
	"gorm.io/gorm"
)

// UpdateAIConfigRequest 更新AI配置请求
type UpdateAIConfigRequest struct {
	Provider    string `json:"provider" binding:"required"`
	IsEnabled   bool   `json:"is_enabled"`
	APIKey      string `json:"api_key"`
	APIEndpoint string `json:"api_endpoint"`
	ModelName   string `json:"model_name"`
	MaxRetries  int    `json:"max_retries"`
	Timeout     int    `json:"timeout"`
}

// AIConfigResponse AI配置响应（隐藏API Key）
type AIConfigResponse struct {
	ID          uint   `json:"id"`
	Provider    string `json:"provider"`
	IsEnabled   bool   `json:"is_enabled"`
	Priority    int    `json:"priority"`
	APIEndpoint string `json:"api_endpoint"`
	ModelName   string `json:"model_name"`
	MaxRetries  int    `json:"max_retries"`
	Timeout     int    `json:"timeout"`
	HasAPIKey   bool   `json:"has_api_key"` // 是否已配置API Key
}

// AIConfigService AI配置服务
type AIConfigService struct {
	aiConfigDAO *dao.AIConfigDAO
}

// NewAIConfigService 创建AI配置服务
func NewAIConfigService(db *gorm.DB) *AIConfigService {
	return &AIConfigService{
		aiConfigDAO: dao.NewAIConfigDAO(db),
	}
}

// ListConfigs 获取配置列表
func (s *AIConfigService) ListConfigs() ([]AIConfigResponse, error) {
	configs, err := s.aiConfigDAO.GetAllConfigs()
	if err != nil {
		return nil, fmt.Errorf("获取配置列表失败: %w", err)
	}

	// 转换为响应格式（隐藏API Key）
	responses := make([]AIConfigResponse, 0, len(configs))
	for _, cfg := range configs {
		responses = append(responses, AIConfigResponse{
			ID:          cfg.ID,
			Provider:    cfg.Provider,
			IsEnabled:   cfg.IsEnabled,
			Priority:    cfg.Priority,
			APIEndpoint: cfg.APIEndpoint,
			ModelName:   cfg.ModelName,
			MaxRetries:  cfg.MaxRetries,
			Timeout:     cfg.Timeout,
			HasAPIKey:   cfg.APIKey != "",
		})
	}

	return responses, nil
}

// UpdateConfig 更新配置
func (s *AIConfigService) UpdateConfig(req *UpdateAIConfigRequest) error {
	// 1. 查询配置
	config, err := s.aiConfigDAO.GetConfigByProvider(req.Provider)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("AI配置不存在")
		}
		return fmt.Errorf("查询配置失败: %w", err)
	}

	// 2. 更新字段
	config.IsEnabled = req.IsEnabled

	if req.APIKey != "" {
		config.APIKey = req.APIKey
	}
	if req.APIEndpoint != "" {
		config.APIEndpoint = req.APIEndpoint
	}
	if req.ModelName != "" {
		config.ModelName = req.ModelName
	}
	if req.MaxRetries > 0 {
		config.MaxRetries = req.MaxRetries
	}
	if req.Timeout > 0 {
		config.Timeout = req.Timeout
	}

	// 3. 保存更新
	if err := s.aiConfigDAO.UpdateConfig(config); err != nil {
		return fmt.Errorf("更新配置失败: %w", err)
	}

	return nil
}

// GetConfig 获取指定提供者的配置
func (s *AIConfigService) GetConfig(provider string) (*AIConfigResponse, error) {
	config, err := s.aiConfigDAO.GetConfigByProvider(provider)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("AI配置不存在")
		}
		return nil, fmt.Errorf("查询配置失败: %w", err)
	}

	return &AIConfigResponse{
		ID:          config.ID,
		Provider:    config.Provider,
		IsEnabled:   config.IsEnabled,
		Priority:    config.Priority,
		APIEndpoint: config.APIEndpoint,
		ModelName:   config.ModelName,
		MaxRetries:  config.MaxRetries,
		Timeout:     config.Timeout,
		HasAPIKey:   config.APIKey != "",
	}, nil
}
