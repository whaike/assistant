package ai

import (
	"fmt"
	"strings"

	"github.com/whaike/life-assistant/internal/model"
	"github.com/whaike/life-assistant/internal/pkg/logger"
	"go.uber.org/zap"
)

// RuleEngine 基于规则的分类引擎（降级方案）
type RuleEngine struct {
	rules map[string]string // 关键词 -> 分类名称映射
}

// NewRuleEngine 创建规则引擎
func NewRuleEngine() *RuleEngine {
	return &RuleEngine{
		rules: initRules(),
	}
}

// initRules 初始化规则
func initRules() map[string]string {
	return map[string]string{
		// 餐饮相关
		"外卖":  "餐饮",
		"麦当劳": "餐饮",
		"肯德基": "餐饮",
		"星巴克": "餐饮",
		"咖啡":  "餐饮",
		"午餐":  "餐饮",
		"晚餐":  "餐饮",
		"早餐":  "餐饮",
		"饭店":  "餐饮",
		"餐厅":  "餐饮",
		"火锅":  "餐饮",
		"烧烤":  "餐饮",

		// 交通相关
		"地铁":  "交通",
		"公交":  "交通",
		"滴滴":  "交通",
		"打车":  "交通",
		"出租车": "交通",
		"火车":  "交通",
		"高铁":  "交通",
		"飞机":  "交通",
		"机票":  "交通",
		"油费":  "交通",
		"停车":  "交通",

		// 购物相关
		"淘宝":  "购物",
		"京东":  "购物",
		"拼多多": "购物",
		"超市":  "购物",
		"买":   "购物",
		"衣服":  "购物",
		"鞋子":  "购物",
		"化妆品": "购物",
		"日用品": "购物",

		// 娱乐相关
		"电影":  "娱乐",
		"KTV": "娱乐",
		"游戏":  "娱乐",
		"唱歌":  "娱乐",
		"旅游":  "娱乐",
		"健身":  "娱乐",

		// 教育相关
		"培训": "教育",
		"课程": "教育",
		"学费": "教育",
		"书":  "教育",
		"教材": "教育",

		// 医疗相关
		"医院": "医疗",
		"药":  "医疗",
		"看病": "医疗",
		"体检": "医疗",

		// 居住相关
		"房租": "居住",
		"水费": "居住",
		"电费": "居住",
		"燃气": "居住",
		"物业": "居住",

		// 通讯相关
		"话费": "通讯",
		"流量": "通讯",
		"宽带": "通讯",

		// 人情往来
		"红包": "人情往来",
		"礼物": "人情往来",
		"送礼": "人情往来",

		// 收入相关
		"工资": "工资",
		"奖金": "奖金",
		"薪水": "工资",
		"提成": "奖金",
		"分红": "理财",
		"利息": "理财",
		"股票": "理财",
		"基金": "理财",
	}
}

// ClassifyTransaction 分类交易记录
func (e *RuleEngine) ClassifyTransaction(description string, categories []model.Category) (uint, float64, error) {
	logger.Debug("使用规则引擎分类", zap.String("description", description))

	// 转换为小写便于匹配
	descLower := strings.ToLower(description)

	// 遍历规则，查找匹配
	for keyword, categoryName := range e.rules {
		if strings.Contains(descLower, strings.ToLower(keyword)) {
			// 找到匹配的关键词，查找对应的分类ID
			for _, cat := range categories {
				if cat.Name == categoryName {
					logger.Info("规则引擎匹配成功",
						zap.String("keyword", keyword),
						zap.String("category", categoryName),
						zap.Uint("category_id", cat.ID),
					)
					// 规则引擎置信度设为0.6（中等）
					return cat.ID, 0.6, nil
				}
			}
		}
	}

	// 没有匹配到，返回"其他"分类
	for _, cat := range categories {
		if cat.Name == "其他" && cat.Type == model.TypeExpense {
			logger.Info("规则引擎使用默认分类（其他）",
				zap.String("description", description),
			)
			return cat.ID, 0.3, nil
		}
		if cat.Name == "其他收入" && cat.Type == model.TypeIncome {
			return cat.ID, 0.3, nil
		}
	}

	logger.Warn("规则引擎无法找到默认分类", zap.String("description", description))
	return 0, 0, fmt.Errorf("无法分类")
}

// GetProviderName 获取提供者名称
func (e *RuleEngine) GetProviderName() string {
	return "rule_engine"
}

// IsEnabled 是否启用（规则引擎永远启用）
func (e *RuleEngine) IsEnabled() bool {
	return true
}

// GetPriority 获取优先级（最低优先级）
func (e *RuleEngine) GetPriority() int {
	return 999
}
