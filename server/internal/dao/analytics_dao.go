package dao

import (
	"time"

	"github.com/whaike/life-assistant/internal/model"
	"gorm.io/gorm"
)

// MonthlyStatistics 月度统计数据
type MonthlyStatistics struct {
	Month            string  `json:"month"`             // 月份 "2025-10"
	TotalIncome      float64 `json:"total_income"`      // 总收入
	TotalExpense     float64 `json:"total_expense"`     // 总支出
	Balance          float64 `json:"balance"`           // 结余
	TransactionCount int     `json:"transaction_count"` // 交易笔数
}

// CategoryStatistics 分类统计数据
type CategoryStatistics struct {
	CategoryID       uint    `json:"category_id"`
	CategoryName     string  `json:"category_name"`
	Amount           float64 `json:"amount"`
	Percentage       float64 `json:"percentage"`        // 占比（在Service层计算）
	Rank             int     `json:"rank"`              // 排名（在Service层计算）
	TransactionCount int     `json:"transaction_count"` // 交易笔数
}

// AnalyticsDAO 数据分析数据访问对象
type AnalyticsDAO struct {
	*BaseDAO
}

// NewAnalyticsDAO 创建AnalyticsDAO实例
func NewAnalyticsDAO(db *gorm.DB) *AnalyticsDAO {
	return &AnalyticsDAO{
		BaseDAO: NewBaseDAO(db),
	}
}

// GetMonthlyTrends 获取最近N个月的趋势数据
func (dao *AnalyticsDAO) GetMonthlyTrends(familyID uint, months int) ([]MonthlyStatistics, error) {
	// 计算起始时间（N个月前的1号）
	startTime := time.Now().AddDate(0, -months, 0)
	startTime = time.Date(startTime.Year(), startTime.Month(), 1, 0, 0, 0, 0, startTime.Location())

	var results []MonthlyStatistics

	// 使用原生SQL查询，按月分组统计
	err := dao.DB.Raw(`
		SELECT 
			strftime('%Y-%m', transaction_time) as month,
			COALESCE(SUM(CASE WHEN type = 'income' THEN amount ELSE 0 END), 0) as total_income,
			COALESCE(SUM(CASE WHEN type = 'expense' THEN amount ELSE 0 END), 0) as total_expense,
			COUNT(*) as transaction_count
		FROM transactions
		WHERE family_id = ? AND transaction_time >= ?
		GROUP BY strftime('%Y-%m', transaction_time)
		ORDER BY month DESC
	`, familyID, startTime).Scan(&results).Error

	if err != nil {
		return nil, err
	}

	// 计算Balance
	for i := range results {
		results[i].Balance = results[i].TotalIncome - results[i].TotalExpense
	}

	return results, nil
}

// GetCategoryStatistics 获取某月的分类统计
func (dao *AnalyticsDAO) GetCategoryStatistics(familyID uint, month string, transactionType model.TransactionType) ([]CategoryStatistics, error) {
	var results []CategoryStatistics

	// 使用原生SQL查询，JOIN categories表
	err := dao.DB.Raw(`
		SELECT 
			c.id as category_id,
			c.name as category_name,
			COALESCE(SUM(t.amount), 0) as amount,
			COUNT(t.id) as transaction_count
		FROM transactions t
		JOIN categories c ON t.final_category_id = c.id
		WHERE t.family_id = ?
		  AND t.type = ?
		  AND strftime('%Y-%m', t.transaction_time) = ?
		GROUP BY c.id, c.name
		ORDER BY amount DESC
	`, familyID, transactionType, month).Scan(&results).Error

	if err != nil {
		return nil, err
	}

	return results, nil
}

// GetMonthStatistics 获取某月的统计数据
func (dao *AnalyticsDAO) GetMonthStatistics(familyID uint, month string) (*MonthlyStatistics, error) {
	var result MonthlyStatistics

	err := dao.DB.Raw(`
		SELECT 
			? as month,
			COALESCE(SUM(CASE WHEN type = 'income' THEN amount ELSE 0 END), 0) as total_income,
			COALESCE(SUM(CASE WHEN type = 'expense' THEN amount ELSE 0 END), 0) as total_expense,
			COUNT(*) as transaction_count
		FROM transactions
		WHERE family_id = ?
		  AND strftime('%Y-%m', transaction_time) = ?
	`, month, familyID, month).Scan(&result).Error

	if err != nil {
		return nil, err
	}

	result.Balance = result.TotalIncome - result.TotalExpense
	return &result, nil
}
