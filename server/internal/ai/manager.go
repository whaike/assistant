package ai

import (
	"fmt"
	"sort"

	"github.com/whaike/life-assistant/internal/dao"
	"github.com/whaike/life-assistant/internal/model"
	"github.com/whaike/life-assistant/internal/pkg/logger"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// AIServiceManager AI服务管理器
type AIServiceManager struct {
	providers   []AIProvider
	db          *gorm.DB
	categoryDAO *dao.CategoryDAO
}

// NewAIServiceManager 创建AI服务管理器
func NewAIServiceManager(db *gorm.DB) (*AIServiceManager, error) {
	manager := &AIServiceManager{
		db:          db,
		categoryDAO: dao.NewCategoryDAO(db),
		providers:   make([]AIProvider, 0),
	}

	// 加载AI提供者
	if err := manager.loadProviders(); err != nil {
		return nil, err
	}

	return manager, nil
}

// loadProviders 加载AI提供者
func (m *AIServiceManager) loadProviders() error {
	// 1. 从数据库加载AI配置
	aiConfigDAO := dao.NewAIConfigDAO(m.db)
	configs, err := aiConfigDAO.GetAllConfigs()
	if err != nil {
		return fmt.Errorf("加载AI配置失败: %w", err)
	}

	// 2. 为每个配置创建适配器
	providers := make([]AIProvider, 0)

	for _, config := range configs {
		var provider AIProvider

		switch config.Provider {
		case "deepseek":
			provider = NewDeepSeekAdapter(&config)
		case "qianwen":
			provider = NewQianWenAdapter(&config)
		default:
			logger.Warn("未知的AI提供者", zap.String("provider", config.Provider))
			continue
		}

		providers = append(providers, provider)
	}

	// 3. 添加规则引擎（保底方案）
	providers = append(providers, NewRuleEngine())

	// 4. 按优先级排序
	sort.Slice(providers, func(i, j int) bool {
		return providers[i].GetPriority() < providers[j].GetPriority()
	})

	m.providers = providers

	logger.Info("AI提供者加载完成",
		zap.Int("count", len(m.providers)),
		zap.Strings("providers", m.getProviderNames()),
	)

	return nil
}

// getProviderNames 获取提供者名称列表
func (m *AIServiceManager) getProviderNames() []string {
	names := make([]string, 0, len(m.providers))
	for _, p := range m.providers {
		names = append(names, p.GetProviderName())
	}
	return names
}

// ClassifyTransaction 分类交易记录
func (m *AIServiceManager) ClassifyTransaction(description string, transactionType model.TransactionType) (*ClassificationResult, error) {
	// 1. 获取分类列表（根据交易类型筛选）
	categories, err := m.categoryDAO.GetCategoriesByType(transactionType)
	if err != nil {
		return nil, fmt.Errorf("获取分类列表失败: %w", err)
	}

	if len(categories) == 0 {
		return nil, fmt.Errorf("没有可用的分类")
	}

	// 2. 按优先级遍历AI提供者
	var lastError error
	for _, provider := range m.providers {
		// 跳过未启用的提供者（规则引擎除外）
		if !provider.IsEnabled() {
			logger.Debug("跳过未启用的提供者", zap.String("provider", provider.GetProviderName()))
			continue
		}

		logger.Info("尝试使用AI提供者",
			zap.String("provider", provider.GetProviderName()),
			zap.String("description", description),
		)

		// 调用分类
		categoryID, confidence, err := provider.ClassifyTransaction(description, categories)
		if err != nil {
			logger.Warn("AI提供者分类失败",
				zap.String("provider", provider.GetProviderName()),
				zap.Error(err),
			)
			lastError = err
			continue
		}

		// 查找分类名称
		var categoryName string
		for _, cat := range categories {
			if cat.ID == categoryID {
				categoryName = cat.Name
				break
			}
		}

		logger.Info("AI分类成功",
			zap.String("provider", provider.GetProviderName()),
			zap.String("description", description),
			zap.Uint("category_id", categoryID),
			zap.String("category_name", categoryName),
			zap.Float64("confidence", confidence),
		)

		return &ClassificationResult{
			CategoryID:   categoryID,
			CategoryName: categoryName,
			Confidence:   confidence,
			Provider:     provider.GetProviderName(),
		}, nil
	}

	// 所有提供者都失败
	if lastError != nil {
		return nil, fmt.Errorf("所有AI提供者均失败: %w", lastError)
	}

	return nil, fmt.Errorf("没有可用的AI提供者")
}

// ReloadConfig 重新加载配置
func (m *AIServiceManager) ReloadConfig() error {
	logger.Info("重新加载AI配置")
	return m.loadProviders()
}
