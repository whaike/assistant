package service

import (
	"errors"
	"fmt"

	"github.com/whaike/life-assistant/internal/dao"
	"github.com/whaike/life-assistant/internal/model"
	"github.com/whaike/life-assistant/internal/pkg/logger"
	"github.com/whaike/life-assistant/internal/pkg/util"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// BudgetService 预算服务
type BudgetService struct {
	budgetDAO      *dao.BudgetDAO
	transactionDAO *dao.TransactionDAO
	categoryDAO    *dao.CategoryDAO
}

// NewBudgetService 创建BudgetService实例
func NewBudgetService(db *gorm.DB) *BudgetService {
	return &BudgetService{
		budgetDAO:      dao.NewBudgetDAO(db),
		transactionDAO: dao.NewTransactionDAO(db),
		categoryDAO:    dao.NewCategoryDAO(db),
	}
}

// BudgetProgress 预算进度
type BudgetProgress struct {
	BudgetID       uint    `json:"budget_id"`
	CategoryID     *uint   `json:"category_id"`
	CategoryName   string  `json:"category_name"`
	PeriodType     string  `json:"period_type"`
	Amount         float64 `json:"amount"`
	Spent          float64 `json:"spent"`
	Remaining      float64 `json:"remaining"`
	Progress       float64 `json:"progress"`        // 百分比 0-100+
	IsOverBudget   bool    `json:"is_over_budget"`  // 超标
	IsNearLimit    bool    `json:"is_near_limit"`   // 接近预警线
	AlertThreshold float64 `json:"alert_threshold"` // 预警阈值
	StartDate      string  `json:"start_date"`
	EndDate        string  `json:"end_date"`
	DaysRemaining  int     `json:"days_remaining"`
	IsExpired      bool    `json:"is_expired"`
}

// BudgetAlert 预算预警
type BudgetAlert struct {
	BudgetID     uint    `json:"budget_id"`
	CategoryName string  `json:"category_name"`
	Amount       float64 `json:"amount"`
	Spent        float64 `json:"spent"`
	Progress     float64 `json:"progress"`
	AlertType    string  `json:"alert_type"` // "near_limit" / "over_budget"
	Message      string  `json:"message"`
}

// CreateBudgetRequest 创建预算请求
type CreateBudgetRequest struct {
	CategoryID     *uint            `json:"category_id"`
	PeriodType     model.PeriodType `json:"period_type"`
	Amount         float64          `json:"amount"`
	AlertThreshold *float64         `json:"alert_threshold"`
}

// UpdateBudgetRequest 更新预算请求
type UpdateBudgetRequest struct {
	Amount         float64  `json:"amount"`
	AlertThreshold *float64 `json:"alert_threshold"`
}

// CreateBudget 创建预算
func (s *BudgetService) CreateBudget(familyID uint, req *CreateBudgetRequest) (*model.Budget, error) {
	// 1. 自动计算周期日期
	startDate, endDate := util.GetCurrentPeriodDates(req.PeriodType)

	// 2. 检查预算是否已存在
	exists, err := s.budgetDAO.CheckBudgetExists(familyID, req.CategoryID, req.PeriodType, startDate, endDate, nil)
	if err != nil {
		logger.Error("检查预算唯一性失败", zap.Error(err))
		return nil, fmt.Errorf("检查预算失败: %w", err)
	}

	if exists {
		return nil, errors.New("该分类在此周期已有预算")
	}

	// 3. 如果指定了分类，验证分类是否存在
	if req.CategoryID != nil {
		category, err := s.categoryDAO.GetCategoryByID(*req.CategoryID)
		if err != nil {
			return nil, errors.New("分类不存在")
		}
		// 预算只能针对支出类分类
		if category.Type != model.TypeExpense {
			return nil, errors.New("只能为支出类分类创建预算")
		}
	}

	// 4. 设置默认预警阈值
	alertThreshold := 0.80
	if req.AlertThreshold != nil {
		alertThreshold = *req.AlertThreshold
	}

	// 5. 创建预算
	budget := &model.Budget{
		FamilyID:       &familyID,
		CategoryID:     req.CategoryID,
		PeriodType:     req.PeriodType,
		Amount:         req.Amount,
		StartDate:      startDate,
		EndDate:        endDate,
		AlertThreshold: alertThreshold,
	}

	if err := s.budgetDAO.CreateBudget(budget); err != nil {
		logger.Error("创建预算失败", zap.Error(err))
		return nil, fmt.Errorf("创建预算失败: %w", err)
	}

	logger.Info("创建预算成功",
		zap.Uint("family_id", familyID),
		zap.String("period_type", string(req.PeriodType)),
		zap.Float64("amount", req.Amount),
	)

	// 重新查询以加载关联数据
	return s.budgetDAO.GetBudgetByID(budget.ID)
}

// GetBudget 获取预算详情
func (s *BudgetService) GetBudget(id, familyID uint) (*model.Budget, error) {
	budget, err := s.budgetDAO.GetBudgetByID(id)
	if err != nil {
		return nil, err
	}

	// 验证是否属于该家庭
	if budget.FamilyID == nil || *budget.FamilyID != familyID {
		return nil, errors.New("无权限访问此预算")
	}

	return budget, nil
}

// UpdateBudget 更新预算
func (s *BudgetService) UpdateBudget(id, familyID uint, req *UpdateBudgetRequest) error {
	// 1. 获取预算并验证权限
	budget, err := s.GetBudget(id, familyID)
	if err != nil {
		return err
	}

	// 2. 更新字段
	budget.Amount = req.Amount
	if req.AlertThreshold != nil {
		budget.AlertThreshold = *req.AlertThreshold
	}

	// 3. 保存更新
	if err := s.budgetDAO.UpdateBudget(budget); err != nil {
		logger.Error("更新预算失败", zap.Uint("budget_id", id), zap.Error(err))
		return fmt.Errorf("更新预算失败: %w", err)
	}

	logger.Info("更新预算成功", zap.Uint("budget_id", id))
	return nil
}

// DeleteBudget 删除预算
func (s *BudgetService) DeleteBudget(id, familyID uint) error {
	// 1. 验证权限
	_, err := s.GetBudget(id, familyID)
	if err != nil {
		return err
	}

	// 2. 删除
	if err := s.budgetDAO.DeleteBudget(id); err != nil {
		logger.Error("删除预算失败", zap.Uint("budget_id", id), zap.Error(err))
		return fmt.Errorf("删除预算失败: %w", err)
	}

	logger.Info("删除预算成功", zap.Uint("budget_id", id))
	return nil
}

// ListBudgets 查询预算列表
func (s *BudgetService) ListBudgets(familyID uint, periodType model.PeriodType) ([]model.Budget, error) {
	budgets, err := s.budgetDAO.ListBudgets(familyID, periodType)
	if err != nil {
		logger.Error("查询预算列表失败", zap.Uint("family_id", familyID), zap.Error(err))
		return nil, fmt.Errorf("查询预算列表失败: %w", err)
	}
	return budgets, nil
}

// GetBudgetProgress 获取所有预算进度
func (s *BudgetService) GetBudgetProgress(familyID uint) ([]BudgetProgress, error) {
	// 1. 获取所有有效预算
	budgets, err := s.budgetDAO.GetActiveBudgets(familyID)
	if err != nil {
		logger.Error("获取有效预算失败", zap.Uint("family_id", familyID), zap.Error(err))
		return nil, fmt.Errorf("获取预算失败: %w", err)
	}

	// 2. 计算每个预算的进度
	progressList := make([]BudgetProgress, 0, len(budgets))
	for _, budget := range budgets {
		// 获取已消费金额
		spent, err := s.budgetDAO.GetSpentAmount(familyID, budget.CategoryID, budget.StartDate, budget.EndDate)
		if err != nil {
			logger.Warn("获取消费金额失败", zap.Uint("budget_id", budget.ID), zap.Error(err))
			spent = 0
		}

		// 计算进度
		progress := s.calculateProgress(&budget, spent)
		progressList = append(progressList, *progress)
	}

	return progressList, nil
}

// GetBudgetAlerts 获取预警列表
func (s *BudgetService) GetBudgetAlerts(familyID uint) ([]BudgetAlert, error) {
	// 1. 获取所有预算进度
	progressList, err := s.GetBudgetProgress(familyID)
	if err != nil {
		return nil, err
	}

	// 2. 筛选需要预警的预算
	alerts := make([]BudgetAlert, 0)
	for _, progress := range progressList {
		var alert *BudgetAlert

		if progress.IsOverBudget {
			// 超标预警
			alert = &BudgetAlert{
				BudgetID:     progress.BudgetID,
				CategoryName: progress.CategoryName,
				Amount:       progress.Amount,
				Spent:        progress.Spent,
				Progress:     progress.Progress,
				AlertType:    "over_budget",
				Message:      fmt.Sprintf("%s预算已超标%.0f%%，已支出%.2f元，超出%.2f元", progress.CategoryName, progress.Progress-100, progress.Spent, progress.Spent-progress.Amount),
			}
		} else if progress.IsNearLimit {
			// 接近预警线
			alert = &BudgetAlert{
				BudgetID:     progress.BudgetID,
				CategoryName: progress.CategoryName,
				Amount:       progress.Amount,
				Spent:        progress.Spent,
				Progress:     progress.Progress,
				AlertType:    "near_limit",
				Message:      fmt.Sprintf("%s预算已使用%.0f%%，已支出%.2f元，剩余%.2f元", progress.CategoryName, progress.Progress, progress.Spent, progress.Remaining),
			}
		}

		if alert != nil {
			alerts = append(alerts, *alert)
		}
	}

	logger.Info("获取预算预警", zap.Uint("family_id", familyID), zap.Int("alert_count", len(alerts)))
	return alerts, nil
}

// calculateProgress 计算单个预算进度（私有方法）
func (s *BudgetService) calculateProgress(budget *model.Budget, spent float64) *BudgetProgress {
	// 分类名称
	categoryName := "全部支出"
	if budget.Category != nil {
		categoryName = budget.Category.Name
	}

	// 计算进度
	remaining := budget.Amount - spent
	progress := 0.0
	if budget.Amount > 0 {
		progress = (spent / budget.Amount) * 100
	}

	// 判断状态
	isOverBudget := progress > 100
	isNearLimit := progress >= (budget.AlertThreshold*100) && !isOverBudget
	isExpired := util.IsPeriodExpired(budget.EndDate)
	daysRemaining := util.GetDaysRemaining(budget.EndDate)

	return &BudgetProgress{
		BudgetID:       budget.ID,
		CategoryID:     budget.CategoryID,
		CategoryName:   categoryName,
		PeriodType:     string(budget.PeriodType),
		Amount:         budget.Amount,
		Spent:          spent,
		Remaining:      remaining,
		Progress:       progress,
		IsOverBudget:   isOverBudget,
		IsNearLimit:    isNearLimit,
		AlertThreshold: budget.AlertThreshold,
		StartDate:      budget.StartDate.Format("2006-01-02"),
		EndDate:        budget.EndDate.Format("2006-01-02"),
		DaysRemaining:  daysRemaining,
		IsExpired:      isExpired,
	}
}
