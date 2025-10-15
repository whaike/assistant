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

// DeepSeekAdapter DeepSeek AI适配器
type DeepSeekAdapter struct {
	config *model.AIConfig
	client *http.Client
}

// DeepSeekRequest DeepSeek API请求
type DeepSeekRequest struct {
	Model    string            `json:"model"`
	Messages []DeepSeekMessage `json:"messages"`
}

// DeepSeekMessage 消息
type DeepSeekMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// DeepSeekResponse DeepSeek API响应
type DeepSeekResponse struct {
	Choices []struct {
		Message DeepSeekMessage `json:"message"`
	} `json:"choices"`
}

// NewDeepSeekAdapter 创建DeepSeek适配器
func NewDeepSeekAdapter(config *model.AIConfig) *DeepSeekAdapter {
	return &DeepSeekAdapter{
		config: config,
		client: &http.Client{
			Timeout: time.Duration(config.Timeout) * time.Second,
		},
	}
}

// ClassifyTransaction 分类交易记录
func (a *DeepSeekAdapter) ClassifyTransaction(description string, categories []model.Category) (uint, float64, error) {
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

	// 3. 调用DeepSeek API
	categoryName, err := a.callAPI(systemPrompt, userPrompt)
	if err != nil {
		return 0, 0, err
	}

	// 4. 匹配分类名称到分类ID
	categoryID := a.matchCategory(categoryName, categories)
	if categoryID == 0 {
		return 0, 0, fmt.Errorf("无法匹配分类: %s", categoryName)
	}

	// DeepSeek的置信度设为0.8（高质量AI）
	return categoryID, 0.8, nil
}

// buildCategoryList 构建分类列表字符串
func (a *DeepSeekAdapter) buildCategoryList(categories []model.Category) string {
	var builder strings.Builder
	for _, cat := range categories {
		builder.WriteString(fmt.Sprintf("- %s (%s)\n", cat.Name, cat.Type))
	}
	return builder.String()
}

// callAPI 调用DeepSeek API
func (a *DeepSeekAdapter) callAPI(systemPrompt, userPrompt string) (string, error) {
	// 构建请求
	reqBody := DeepSeekRequest{
		Model: a.config.ModelName,
		Messages: []DeepSeekMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		},
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("序列化请求失败: %w", err)
	}

	// 创建HTTP请求
	url := fmt.Sprintf("%s/chat/completions", a.config.APIEndpoint)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("创建请求失败: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", a.config.APIKey))

	// 发送请求
	logger.Debug("调用DeepSeek API",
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
	var apiResp DeepSeekResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return "", fmt.Errorf("解析响应失败: %w", err)
	}

	if len(apiResp.Choices) == 0 {
		return "", fmt.Errorf("API返回空结果")
	}

	categoryName := strings.TrimSpace(apiResp.Choices[0].Message.Content)
	logger.Debug("DeepSeek分类结果",
		zap.String("description", userPrompt),
		zap.String("category", categoryName),
	)

	return categoryName, nil
}

// matchCategory 匹配分类名称到分类ID
func (a *DeepSeekAdapter) matchCategory(categoryName string, categories []model.Category) uint {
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
func (a *DeepSeekAdapter) GetProviderName() string {
	return "deepseek"
}

// IsEnabled 是否启用
func (a *DeepSeekAdapter) IsEnabled() bool {
	return a.config.IsEnabled
}

// GetPriority 获取优先级
func (a *DeepSeekAdapter) GetPriority() int {
	return a.config.Priority
}
