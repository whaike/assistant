package dao

import (
	"github.com/whaike/life-assistant/internal/model"
	"gorm.io/gorm"
)

// AIConfigDAO AI配置数据访问对象
type AIConfigDAO struct {
	*BaseDAO
}

// NewAIConfigDAO 创建AIConfigDAO实例
func NewAIConfigDAO(db *gorm.DB) *AIConfigDAO {
	return &AIConfigDAO{
		BaseDAO: NewBaseDAO(db),
	}
}

// GetAllConfigs 获取所有配置
func (dao *AIConfigDAO) GetAllConfigs() ([]model.AIConfig, error) {
	var configs []model.AIConfig
	err := dao.DB.Order("priority ASC").Find(&configs).Error
	if err != nil {
		return nil, err
	}
	return configs, nil
}

// GetEnabledConfigs 获取启用的配置
func (dao *AIConfigDAO) GetEnabledConfigs() ([]model.AIConfig, error) {
	var configs []model.AIConfig
	err := dao.DB.Where("is_enabled = ?", true).Order("priority ASC").Find(&configs).Error
	if err != nil {
		return nil, err
	}
	return configs, nil
}

// GetConfigByProvider 根据提供者获取配置
func (dao *AIConfigDAO) GetConfigByProvider(provider string) (*model.AIConfig, error) {
	var config model.AIConfig
	err := dao.DB.Where("provider = ?", provider).First(&config).Error
	if err != nil {
		return nil, err
	}
	return &config, nil
}

// UpdateConfig 更新配置
func (dao *AIConfigDAO) UpdateConfig(config *model.AIConfig) error {
	return dao.DB.Save(config).Error
}

// CreateConfig 创建配置
func (dao *AIConfigDAO) CreateConfig(config *model.AIConfig) error {
	return dao.DB.Create(config).Error
}
