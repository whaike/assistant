package service

import (
	"fmt"
	"time"

	"github.com/whaike/life-assistant/internal/dao"
	"github.com/whaike/life-assistant/internal/model"
	"github.com/whaike/life-assistant/internal/pkg/logger"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// AnalyticsService 数据分析服务
type AnalyticsService struct {
	analyticsDAO   *dao.AnalyticsDAO
	transactionDAO *dao.TransactionDAO
}

// NewAnalyticsService 创建AnalyticsService实例
func NewAnalyticsService(db *gorm.DB) *AnalyticsService {
	return &AnalyticsService{
		analyticsDAO:   dao.NewAnalyticsDAO(db),
		transactionDAO: dao.NewTransactionDAO(db),
	}
}

// TrendsResponse 趋势分析响应
type TrendsResponse struct {
	MonthlyTrends []dao.MonthlyStatistics `json:"monthly_trends"`
	Trend         string                  `json:"trend"`       // increasing/decreasing/stable
	AvgIncome     float64                 `json:"avg_income"`  // 平均收入
	AvgExpense    float64                 `json:"avg_expense"` // 平均支出
}

// CategoryAnalysisResponse 分类分析响应
type CategoryAnalysisResponse struct {
	Month         string                   `json:"month"`
	TotalAmount   float64                  `json:"total_amount"`
	Categories    []dao.CategoryStatistics `json:"categories"`
	TopCategory   string                   `json:"top_category"`   // 占比最高的分类
	TopPercentage float64                  `json:"top_percentage"` // 最高占比
}

// ComparisonResponse 对比分析响应
type ComparisonResponse struct {
	CurrentMonth      *dao.MonthlyStatistics `json:"current_month"`
	LastMonth         *dao.MonthlyStatistics `json:"last_month"`
	LastYearSameMonth *dao.MonthlyStatistics `json:"last_year_same_month"`
	MonthOverMonth    *ChangeData            `json:"month_over_month"` // 环比
	YearOverYear      *ChangeData            `json:"year_over_year"`   // 同比
}

// ChangeData 变化数据
type ChangeData struct {
	ExpenseChange     float64 `json:"expense_change"`      // 支出变化金额
	ExpenseChangeRate float64 `json:"expense_change_rate"` // 支出变化率(%)
	IncomeChange      float64 `json:"income_change"`       // 收入变化金额
	IncomeChangeRate  float64 `json:"income_change_rate"`  // 收入变化率(%)
}

// GetTrends 获取消费趋势
func (s *AnalyticsService) GetTrends(familyID uint, months int) (*TrendsResponse, error) {
	// 1. 获取月度趋势数据
	trends, err := s.analyticsDAO.GetMonthlyTrends(familyID, months)
	if err != nil {
		logger.Error("获取月度趋势失败", zap.Uint("family_id", familyID), zap.Error(err))
		return nil, fmt.Errorf("获取趋势数据失败: %w", err)
	}

	// 2. 计算平均值
	var totalIncome, totalExpense float64
	for _, trend := range trends {
		totalIncome += trend.TotalIncome
		totalExpense += trend.TotalExpense
	}
	avgIncome := 0.0
	avgExpense := 0.0
	if len(trends) > 0 {
		avgIncome = totalIncome / float64(len(trends))
		avgExpense = totalExpense / float64(len(trends))
	}

	// 3. 判断趋势
	trendDirection := s.determineTrend(trends)

	logger.Info("获取消费趋势成功",
		zap.Uint("family_id", familyID),
		zap.Int("months", len(trends)),
		zap.String("trend", trendDirection),
	)

	return &TrendsResponse{
		MonthlyTrends: trends,
		Trend:         trendDirection,
		AvgIncome:     avgIncome,
		AvgExpense:    avgExpense,
	}, nil
}

// GetCategoryAnalysis 获取分类分析
func (s *AnalyticsService) GetCategoryAnalysis(familyID uint, month string, transactionType model.TransactionType) (*CategoryAnalysisResponse, error) {
	// 1. 如果未指定月份，使用当月
	if month == "" {
		month = time.Now().Format("2006-01")
	}

	// 2. 获取分类统计
	categories, err := s.analyticsDAO.GetCategoryStatistics(familyID, month, transactionType)
	if err != nil {
		logger.Error("获取分类统计失败", zap.Uint("family_id", familyID), zap.Error(err))
		return nil, fmt.Errorf("获取分类统计失败: %w", err)
	}

	// 确保返回空数组而不是nil
	if categories == nil {
		categories = []dao.CategoryStatistics{}
	}

	// 3. 计算总金额
	var totalAmount float64
	for _, cat := range categories {
		totalAmount += cat.Amount
	}

	// 4. 计算占比和排名
	for i := range categories {
		if totalAmount > 0 {
			categories[i].Percentage = (categories[i].Amount / totalAmount) * 100
		}
		categories[i].Rank = i + 1
	}

	// 5. 提取Top分类
	topCategory := ""
	topPercentage := 0.0
	if len(categories) > 0 {
		topCategory = categories[0].CategoryName
		topPercentage = categories[0].Percentage
	}

	logger.Info("获取分类分析成功",
		zap.Uint("family_id", familyID),
		zap.String("month", month),
		zap.Int("category_count", len(categories)),
	)

	return &CategoryAnalysisResponse{
		Month:         month,
		TotalAmount:   totalAmount,
		Categories:    categories,
		TopCategory:   topCategory,
		TopPercentage: topPercentage,
	}, nil
}

// GetComparison 获取对比分析
func (s *AnalyticsService) GetComparison(familyID uint, month string) (*ComparisonResponse, error) {
	// 1. 如果未指定月份，使用当月
	if month == "" {
		month = time.Now().Format("2006-01")
	}

	// 2. 解析月份
	currentTime, err := time.Parse("2006-01", month)
	if err != nil {
		return nil, fmt.Errorf("月份格式错误: %w", err)
	}

	// 3. 计算上月和去年同月
	lastMonthTime := currentTime.AddDate(0, -1, 0)
	lastYearTime := currentTime.AddDate(-1, 0, 0)

	lastMonth := lastMonthTime.Format("2006-01")
	lastYearSameMonth := lastYearTime.Format("2006-01")

	// 4. 获取三个月的数据
	currentMonthData, err := s.analyticsDAO.GetMonthStatistics(familyID, month)
	if err != nil {
		logger.Error("获取当月数据失败", zap.Error(err))
		return nil, err
	}

	lastMonthData, _ := s.analyticsDAO.GetMonthStatistics(familyID, lastMonth)
	lastYearData, _ := s.analyticsDAO.GetMonthStatistics(familyID, lastYearSameMonth)

	// 5. 计算环比
	var mom *ChangeData
	if lastMonthData != nil {
		mom = &ChangeData{
			ExpenseChange:     currentMonthData.TotalExpense - lastMonthData.TotalExpense,
			ExpenseChangeRate: s.calculateChangeRate(currentMonthData.TotalExpense, lastMonthData.TotalExpense),
			IncomeChange:      currentMonthData.TotalIncome - lastMonthData.TotalIncome,
			IncomeChangeRate:  s.calculateChangeRate(currentMonthData.TotalIncome, lastMonthData.TotalIncome),
		}
	}

	// 6. 计算同比
	var yoy *ChangeData
	if lastYearData != nil {
		yoy = &ChangeData{
			ExpenseChange:     currentMonthData.TotalExpense - lastYearData.TotalExpense,
			ExpenseChangeRate: s.calculateChangeRate(currentMonthData.TotalExpense, lastYearData.TotalExpense),
			IncomeChange:      currentMonthData.TotalIncome - lastYearData.TotalIncome,
			IncomeChangeRate:  s.calculateChangeRate(currentMonthData.TotalIncome, lastYearData.TotalIncome),
		}
	}

	logger.Info("获取对比分析成功",
		zap.Uint("family_id", familyID),
		zap.String("month", month),
	)

	return &ComparisonResponse{
		CurrentMonth:      currentMonthData,
		LastMonth:         lastMonthData,
		LastYearSameMonth: lastYearData,
		MonthOverMonth:    mom,
		YearOverYear:      yoy,
	}, nil
}

// determineTrend 判断趋势（私有方法）
func (s *AnalyticsService) determineTrend(trends []dao.MonthlyStatistics) string {
	if len(trends) < 2 {
		return "stable"
	}

	// 如果数据不足6个月，使用所有数据
	if len(trends) < 6 {
		if len(trends) < 4 {
			// 数据太少，只比较最近两个月
			if trends[0].TotalExpense > trends[1].TotalExpense*1.05 {
				return "increasing"
			} else if trends[0].TotalExpense < trends[1].TotalExpense*0.95 {
				return "decreasing"
			}
			return "stable"
		}
		// 比较前半和后半
		half := len(trends) / 2
		recent := average(trends[0:half])
		previous := average(trends[half:])
		if recent > previous*1.05 {
			return "increasing"
		} else if recent < previous*0.95 {
			return "decreasing"
		}
		return "stable"
	}

	// 数据充足，比较最近3个月和之前3个月的平均值
	recent3Avg := average(trends[0:3])
	previous3Avg := average(trends[3:6])

	if recent3Avg > previous3Avg*1.05 {
		return "increasing" // 增长>5%
	} else if recent3Avg < previous3Avg*0.95 {
		return "decreasing" // 下降>5%
	}
	return "stable"
}

// average 计算平均支出（辅助函数）
func average(trends []dao.MonthlyStatistics) float64 {
	if len(trends) == 0 {
		return 0
	}
	var total float64
	for _, trend := range trends {
		total += trend.TotalExpense
	}
	return total / float64(len(trends))
}

// calculateChangeRate 计算变化率（私有方法）
func (s *AnalyticsService) calculateChangeRate(current, previous float64) float64 {
	if previous == 0 {
		if current > 0 {
			return 100.0 // 从0增长到有值，视为100%增长
		}
		return 0
	}
	return ((current - previous) / previous) * 100
}
