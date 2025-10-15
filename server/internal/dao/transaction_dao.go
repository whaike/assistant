package dao

import (
	"time"

	"github.com/whaike/life-assistant/internal/model"
	"gorm.io/gorm"
)

// TransactionDAO 交易记录数据访问对象
type TransactionDAO struct {
	*BaseDAO
}

// NewTransactionDAO 创建TransactionDAO实例
func NewTransactionDAO(db *gorm.DB) *TransactionDAO {
	return &TransactionDAO{
		BaseDAO: NewBaseDAO(db),
	}
}

// TransactionQuery 交易查询参数
type TransactionQuery struct {
	Type          string
	CategoryID    uint
	StartDate     time.Time
	EndDate       time.Time
	PaymentMethod string
	Page          int
	PageSize      int
}

// Statistics 统计数据
type Statistics struct {
	TotalIncome  float64
	TotalExpense float64
	Balance      float64
	Count        int64
}

// CreateTransaction 创建交易记录
func (dao *TransactionDAO) CreateTransaction(tx *model.Transaction) error {
	return dao.DB.Create(tx).Error
}

// GetTransactionByID 根据ID获取交易记录
func (dao *TransactionDAO) GetTransactionByID(id uint) (*model.Transaction, error) {
	var transaction model.Transaction
	err := dao.DB.Preload("FinalCategory").Where("id = ?", id).First(&transaction).Error
	if err != nil {
		return nil, err
	}
	return &transaction, nil
}

// UpdateTransaction 更新交易记录
func (dao *TransactionDAO) UpdateTransaction(tx *model.Transaction) error {
	return dao.DB.Model(&model.Transaction{}).Where("id = ?", tx.ID).Updates(tx).Error
}

// DeleteTransaction 删除交易记录（软删除）
func (dao *TransactionDAO) DeleteTransaction(id uint) error {
	return dao.DB.Delete(&model.Transaction{}, id).Error
}

// ListTransactions 查询交易记录列表
func (dao *TransactionDAO) ListTransactions(userID, familyID uint, query *TransactionQuery) ([]model.Transaction, int64, error) {
	var transactions []model.Transaction
	var total int64

	// 构建查询
	db := dao.DB.Model(&model.Transaction{}).Where("family_id = ?", familyID)

	// 添加筛选条件
	if query.Type != "" {
		db = db.Where("type = ?", query.Type)
	}
	if query.CategoryID > 0 {
		db = db.Where("final_category_id = ?", query.CategoryID)
	}
	if !query.StartDate.IsZero() {
		db = db.Where("transaction_time >= ?", query.StartDate)
	}
	if !query.EndDate.IsZero() {
		db = db.Where("transaction_time <= ?", query.EndDate)
	}
	if query.PaymentMethod != "" {
		db = db.Where("payment_method = ?", query.PaymentMethod)
	}

	// 获取总数
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (query.Page - 1) * query.PageSize
	err := db.Preload("FinalCategory").
		Order("transaction_time DESC").
		Offset(offset).
		Limit(query.PageSize).
		Find(&transactions).Error

	if err != nil {
		return nil, 0, err
	}

	return transactions, total, nil
}

// GetStatistics 获取统计数据
func (dao *TransactionDAO) GetStatistics(familyID uint, startTime, endTime time.Time) (*Statistics, error) {
	var stats Statistics

	// 构建基础查询条件的辅助函数
	buildBaseQuery := func() *gorm.DB {
		db := dao.DB.Model(&model.Transaction{}).Where("family_id = ?", familyID)
		if !startTime.IsZero() {
			db = db.Where("transaction_time >= ?", startTime)
		}
		if !endTime.IsZero() {
			db = db.Where("transaction_time <= ?", endTime)
		}
		return db
	}

	// 获取总记录数
	if err := buildBaseQuery().Count(&stats.Count).Error; err != nil {
		return nil, err
	}

	// 计算总收入
	var totalIncome float64
	err := buildBaseQuery().Where("type = ?", model.TypeIncome).
		Select("COALESCE(SUM(amount), 0)").
		Scan(&totalIncome).Error
	if err != nil {
		return nil, err
	}
	stats.TotalIncome = totalIncome

	// 计算总支出
	var totalExpense float64
	err = buildBaseQuery().Where("type = ?", model.TypeExpense).
		Select("COALESCE(SUM(amount), 0)").
		Scan(&totalExpense).Error
	if err != nil {
		return nil, err
	}
	stats.TotalExpense = totalExpense

	// 计算结余
	stats.Balance = stats.TotalIncome - stats.TotalExpense

	return &stats, nil
}
