package dao

import (
	"time"

	"github.com/whaike/life-assistant/internal/model"
	"gorm.io/gorm"
)

// BudgetDAO 预算数据访问对象
type BudgetDAO struct {
	*BaseDAO
}

// NewBudgetDAO 创建BudgetDAO实例
func NewBudgetDAO(db *gorm.DB) *BudgetDAO {
	return &BudgetDAO{
		BaseDAO: NewBaseDAO(db),
	}
}

// CreateBudget 创建预算
func (dao *BudgetDAO) CreateBudget(budget *model.Budget) error {
	return dao.DB.Create(budget).Error
}

// GetBudgetByID 根据ID获取预算
func (dao *BudgetDAO) GetBudgetByID(id uint) (*model.Budget, error) {
	var budget model.Budget
	err := dao.DB.Preload("Category").First(&budget, id).Error
	if err != nil {
		return nil, err
	}
	return &budget, nil
}

// UpdateBudget 更新预算
func (dao *BudgetDAO) UpdateBudget(budget *model.Budget) error {
	return dao.DB.Model(&model.Budget{}).Where("id = ?", budget.ID).Updates(budget).Error
}

// DeleteBudget 删除预算（软删除）
func (dao *BudgetDAO) DeleteBudget(id uint) error {
	return dao.DB.Delete(&model.Budget{}, id).Error
}

// ListBudgets 查询预算列表
func (dao *BudgetDAO) ListBudgets(familyID uint, periodType model.PeriodType) ([]model.Budget, error) {
	var budgets []model.Budget
	query := dao.DB.Where("family_id = ?", familyID)

	// 如果指定了周期类型，则筛选
	if periodType != "" {
		query = query.Where("period_type = ?", periodType)
	}

	err := query.Preload("Category").Order("created_at DESC").Find(&budgets).Error
	if err != nil {
		return nil, err
	}
	return budgets, nil
}

// GetActiveBudgets 获取当前有效的预算（未过期）
func (dao *BudgetDAO) GetActiveBudgets(familyID uint) ([]model.Budget, error) {
	var budgets []model.Budget
	now := time.Now()

	err := dao.DB.Where("family_id = ? AND end_date >= ?", familyID, now).
		Preload("Category").
		Order("created_at DESC").
		Find(&budgets).Error
	if err != nil {
		return nil, err
	}
	return budgets, nil
}

// CheckBudgetExists 检查预算是否已存在（唯一性验证）
// 同一家庭、同一分类、同一周期类型、时间范围重叠时不允许创建
func (dao *BudgetDAO) CheckBudgetExists(familyID uint, categoryID *uint, periodType model.PeriodType, startDate, endDate time.Time, excludeID *uint) (bool, error) {
	query := dao.DB.Model(&model.Budget{}).
		Where("family_id = ?", familyID).
		Where("period_type = ?", periodType).
		Where("(start_date <= ? AND end_date >= ?)", endDate, startDate) // 时间范围重叠判断

	// 分类ID匹配（null也要精确匹配）
	if categoryID == nil {
		query = query.Where("category_id IS NULL")
	} else {
		query = query.Where("category_id = ?", *categoryID)
	}

	// 更新时排除当前记录
	if excludeID != nil {
		query = query.Where("id != ?", *excludeID)
	}

	var count int64
	err := query.Count(&count).Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

// GetSpentAmount 计算指定时间段和分类的消费金额
func (dao *BudgetDAO) GetSpentAmount(familyID uint, categoryID *uint, startDate, endDate time.Time) (float64, error) {
	var totalSpent float64

	query := dao.DB.Model(&model.Transaction{}).
		Where("family_id = ?", familyID).
		Where("type = ?", model.TypeExpense).
		Where("transaction_time BETWEEN ? AND ?", startDate, endDate)

	// 如果指定了分类，则只统计该分类；否则统计所有支出
	if categoryID != nil {
		query = query.Where("final_category_id = ?", *categoryID)
	}

	err := query.Select("COALESCE(SUM(amount), 0)").Scan(&totalSpent).Error
	if err != nil {
		return 0, err
	}

	return totalSpent, nil
}
