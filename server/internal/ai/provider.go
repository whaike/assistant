package ai

import "github.com/whaike/life-assistant/internal/model"

// AIProvider AI服务提供者接口
type AIProvider interface {
	// ClassifyTransaction 分类交易记录
	// 参数：description 交易描述, categories 可用分类列表
	// 返回：分类ID、置信度、错误
	ClassifyTransaction(description string, categories []model.Category) (uint, float64, error)

	// GetProviderName 获取提供者名称
	GetProviderName() string

	// IsEnabled 是否启用
	IsEnabled() bool

	// GetPriority 获取优先级
	GetPriority() int
}

// ClassificationResult 分类结果
type ClassificationResult struct {
	CategoryID   uint    `json:"category_id"`   // 分类ID
	CategoryName string  `json:"category_name"` // 分类名称
	Confidence   float64 `json:"confidence"`    // 置信度 (0-1)
	Provider     string  `json:"provider"`      // 使用的AI提供者
}
