package ai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/whaike/life-assistant/internal/model"
	"github.com/whaike/life-assistant/internal/pkg/logger"
	"go.uber.org/zap"
)

// QianWenAdapter 通义千问适配器
type QianWenAdapter struct {
	config *model.AIConfig
	client *http.Client
}

// QianWenRequest 通义千问API请求
type QianWenRequest struct {
	Model string       `json:"model"`
	Input QianWenInput `json:"input"`
}

// QianWenInput 输入
type QianWenInput struct {
	Messages []QianWenMessage `json:"messages"`
}

// QianWenMessage 消息
type QianWenMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// QianWenResponse 通义千问API响应
type QianWenResponse struct {
	Output struct {
		Text string `json:"text"`
	} `json:"output"`
}

// NewQianWenAdapter 创建通义千问适配器
func NewQianWenAdapter(config *model.AIConfig) *QianWenAdapter {
	return &QianWenAdapter{
		config: config,
		client: &http.Client{
			Timeout: time.Duration(config.Timeout) * time.Second,
		},
	}
}

// ClassifyTransaction 分类交易记录
func (a *QianWenAdapter) ClassifyTransaction(description string, categories []model.Category) (uint, float64, error) {
	// 1. 构建分类列表字符串
	categoryList := a.buildCategoryList(categories)

	// 2. 构建Prompt
	systemPrompt := fmt.Sprintf(`你是一个专业的记账助手，负责将用户的消费或收入描述分类到合适的类别。

可用的分类有：
%s

规则：
1. 仔细分析用户的描述
2. 选择最合适的分类
3. 只返回分类名称，不要解释
4. 如果无法确定，返回"其他"或"其他收入"`, categoryList)

	userPrompt := fmt.Sprintf("请将以下交易描述分类：%s", description)

	// 3. 调用通义千问API
	categoryName, err := a.callAPI(systemPrompt, userPrompt)
	if err != nil {
		return 0, 0, err
	}

	// 4. 匹配分类名称到分类ID
	categoryID := a.matchCategory(categoryName, categories)
	if categoryID == 0 {
		return 0, 0, fmt.Errorf("无法匹配分类: %s", categoryName)
	}

	// 通义千问的置信度设为0.8
	return categoryID, 0.8, nil
}

// buildCategoryList 构建分类列表字符串
func (a *QianWenAdapter) buildCategoryList(categories []model.Category) string {
	var builder strings.Builder
	for _, cat := range categories {
		builder.WriteString(fmt.Sprintf("- %s (%s)\n", cat.Name, cat.Type))
	}
	return builder.String()
}

// callAPI 调用通义千问API
func (a *QianWenAdapter) callAPI(systemPrompt, userPrompt string) (string, error) {
	// 构建请求
	reqBody := QianWenRequest{
		Model: a.config.ModelName,
		Input: QianWenInput{
			Messages: []QianWenMessage{
				{Role: "system", Content: systemPrompt},
				{Role: "user", Content: userPrompt},
			},
		},
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("序列化请求失败: %w", err)
	}

	// 创建HTTP请求
	url := fmt.Sprintf("%s/services/aigc/text-generation/generation", a.config.APIEndpoint)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("创建请求失败: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", a.config.APIKey))

	// 发送请求
	logger.Debug("调用通义千问API",
		zap.String("url", url),
		zap.String("description", userPrompt),
	)

	resp, err := a.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("API请求失败: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取响应失败: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("API返回错误: %d, %s", resp.StatusCode, string(body))
	}

	// 解析响应
	var apiResp QianWenResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return "", fmt.Errorf("解析响应失败: %w", err)
	}

	if apiResp.Output.Text == "" {
		return "", fmt.Errorf("API返回空结果")
	}

	categoryName := strings.TrimSpace(apiResp.Output.Text)
	logger.Debug("通义千问分类结果",
		zap.String("description", userPrompt),
		zap.String("category", categoryName),
	)

	return categoryName, nil
}

// matchCategory 匹配分类名称到分类ID
func (a *QianWenAdapter) matchCategory(categoryName string, categories []model.Category) uint {
	categoryName = strings.TrimSpace(categoryName)

	// 精确匹配
	for _, cat := range categories {
		if cat.Name == categoryName {
			return cat.ID
		}
	}

	// 模糊匹配（包含关系）
	for _, cat := range categories {
		if strings.Contains(categoryName, cat.Name) || strings.Contains(cat.Name, categoryName) {
			return cat.ID
		}
	}

	return 0
}

// GetProviderName 获取提供者名称
func (a *QianWenAdapter) GetProviderName() string {
	return "qianwen"
}

// IsEnabled 是否启用
func (a *QianWenAdapter) IsEnabled() bool {
	return a.config.IsEnabled
}

// GetPriority 获取优先级
func (a *QianWenAdapter) GetPriority() int {
	return a.config.Priority
}
