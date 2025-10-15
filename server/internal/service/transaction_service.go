package service

import (
	"errors"
	"fmt"
	"time"

	"github.com/whaike/life-assistant/internal/ai"
	"github.com/whaike/life-assistant/internal/dao"
	"github.com/whaike/life-assistant/internal/model"
	"gorm.io/gorm"
)

// CreateTransactionRequest 创建交易请求
type CreateTransactionRequest struct {
	Type            string    `json:"type" binding:"required,oneof=income expense"`
	Amount          float64   `json:"amount" binding:"required,gt=0"`
	CategoryID      uint      `json:"category_id" binding:"required"`
	Description     string    `json:"description"`
	PaymentMethod   string    `json:"payment_method"`
	TransactionTime time.Time `json:"transaction_time"`
}

// UpdateTransactionRequest 更新交易请求
type UpdateTransactionRequest struct {
	Type            string    `json:"type" binding:"omitempty,oneof=income expense"`
	Amount          float64   `json:"amount" binding:"omitempty,gt=0"`
	CategoryID      uint      `json:"category_id"`
	Description     string    `json:"description"`
	PaymentMethod   string    `json:"payment_method"`
	TransactionTime time.Time `json:"transaction_time"`
}

// ListTransactionRequest 查询交易列表请求
type ListTransactionRequest struct {
	Type          string `form:"type"`
	CategoryID    uint   `form:"category_id"`
	StartDate     string `form:"start_date"` // YYYY-MM-DD
	EndDate       string `form:"end_date"`   // YYYY-MM-DD
	PaymentMethod string `form:"payment_method"`
	Page          int    `form:"page" binding:"omitempty,gt=0"`
	PageSize      int    `form:"page_size" binding:"omitempty,gt=0,lte=100"`
}

// TransactionResponse 交易响应
type TransactionResponse struct {
	ID                 uint      `json:"id"`
	Type               string    `json:"type"`
	Amount             float64   `json:"amount"`
	CategoryID         uint      `json:"category_id"`
	CategoryName       string    `json:"category_name"`
	Description        string    `json:"description"`
	PaymentMethod      string    `json:"payment_method"`
	TransactionTime    time.Time `json:"transaction_time"`
	AIProcessingStatus string    `json:"ai_processing_status"`
	CreatedAt          time.Time `json:"created_at"`
}

// ListTransactionResponse 交易列表响应
type ListTransactionResponse struct {
	List       []TransactionResponse `json:"list"`
	Total      int64                 `json:"total"`
	Page       int                   `json:"page"`
	PageSize   int                   `json:"page_size"`
	Statistics dao.Statistics        `json:"statistics"`
}

// TransactionService 交易服务
type TransactionService struct {
	transactionDAO  *dao.TransactionDAO
	categoryDAO     *dao.CategoryDAO
	familyMemberDAO *dao.FamilyMemberDAO
	queue           QueueInterface       // 分类队列接口
	aiManager       *ai.AIServiceManager // AI服务管理器
}

// QueueInterface 队列接口（用于解耦）
type QueueInterface interface {
	AddTask(transactionID uint)
}

// NewTransactionService 创建交易服务实例
func NewTransactionService(db *gorm.DB, queue QueueInterface, aiManager *ai.AIServiceManager) *TransactionService {
	return &TransactionService{
		transactionDAO:  dao.NewTransactionDAO(db),
		categoryDAO:     dao.NewCategoryDAO(db),
		familyMemberDAO: dao.NewFamilyMemberDAO(db),
		queue:           queue,
		aiManager:       aiManager,
	}
}

// CreateTransaction 创建交易记录
func (s *TransactionService) CreateTransaction(userID, familyID uint, req *CreateTransactionRequest) (*TransactionResponse, error) {
	// 1. 验证分类是否存在
	category, err := s.categoryDAO.GetCategoryByID(req.CategoryID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("分类不存在")
		}
		return nil, fmt.Errorf("查询分类失败: %w", err)
	}

	// 2. 验证分类类型与交易类型是否匹配
	if string(category.Type) != req.Type {
		return nil, errors.New("分类类型与交易类型不匹配")
	}

	// 3. 如果没有指定时间，使用当前时间
	transactionTime := req.TransactionTime
	if transactionTime.IsZero() {
		transactionTime = time.Now()
	}

	// 4. 创建交易记录
	transaction := &model.Transaction{
		UserID:             userID,
		FamilyID:           familyID,
		Type:               model.TransactionType(req.Type),
		Amount:             req.Amount,
		FinalCategoryID:    req.CategoryID,
		Description:        req.Description,
		PaymentMethod:      req.PaymentMethod,
		TransactionTime:    transactionTime,
		AIProcessingStatus: model.StatusPending,
	}

	if err := s.transactionDAO.CreateTransaction(transaction); err != nil {
		return nil, fmt.Errorf("创建交易记录失败: %w", err)
	}

	// 5. 添加到AI分类队列
	if s.queue != nil && transaction.Description != "" {
		s.queue.AddTask(transaction.ID)
	}

	// 6. 返回交易信息
	return &TransactionResponse{
		ID:                 transaction.ID,
		Type:               string(transaction.Type),
		Amount:             transaction.Amount,
		CategoryID:         transaction.FinalCategoryID,
		CategoryName:       category.Name,
		Description:        transaction.Description,
		PaymentMethod:      transaction.PaymentMethod,
		TransactionTime:    transaction.TransactionTime,
		AIProcessingStatus: string(transaction.AIProcessingStatus),
		CreatedAt:          transaction.CreatedAt,
	}, nil
}

// GetTransaction 获取交易详情
func (s *TransactionService) GetTransaction(userID, familyID, transactionID uint) (*TransactionResponse, error) {
	// 1. 获取交易记录
	transaction, err := s.transactionDAO.GetTransactionByID(transactionID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("交易记录不存在")
		}
		return nil, fmt.Errorf("查询交易记录失败: %w", err)
	}

	// 2. 验证权限（只能查看自己家庭的记录）
	if transaction.FamilyID != familyID {
		return nil, errors.New("无权访问该交易记录")
	}

	// 3. 返回交易信息
	return &TransactionResponse{
		ID:                 transaction.ID,
		Type:               string(transaction.Type),
		Amount:             transaction.Amount,
		CategoryID:         transaction.FinalCategoryID,
		CategoryName:       transaction.FinalCategory.Name,
		Description:        transaction.Description,
		PaymentMethod:      transaction.PaymentMethod,
		TransactionTime:    transaction.TransactionTime,
		AIProcessingStatus: string(transaction.AIProcessingStatus),
		CreatedAt:          transaction.CreatedAt,
	}, nil
}

// UpdateTransaction 更新交易记录
func (s *TransactionService) UpdateTransaction(userID, familyID, transactionID uint, req *UpdateTransactionRequest) error {
	// 1. 获取交易记录
	transaction, err := s.transactionDAO.GetTransactionByID(transactionID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("交易记录不存在")
		}
		return fmt.Errorf("查询交易记录失败: %w", err)
	}

	// 2. 验证权限
	if transaction.FamilyID != familyID {
		return errors.New("无权修改该交易记录")
	}

	// 3. 更新字段
	updated := false

	if req.Type != "" && req.Type != string(transaction.Type) {
		transaction.Type = model.TransactionType(req.Type)
		updated = true
	}

	if req.Amount > 0 && req.Amount != transaction.Amount {
		transaction.Amount = req.Amount
		updated = true
	}

	if req.CategoryID > 0 && req.CategoryID != transaction.FinalCategoryID {
		// 验证新分类是否存在
		_, err := s.categoryDAO.GetCategoryByID(req.CategoryID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("分类不存在")
			}
			return fmt.Errorf("查询分类失败: %w", err)
		}
		transaction.FinalCategoryID = req.CategoryID
		updated = true
	}

	if req.Description != transaction.Description {
		transaction.Description = req.Description
		// 如果修改了描述，重置AI处理状态
		transaction.AIProcessingStatus = model.StatusPending
		updated = true
	}

	if req.PaymentMethod != "" && req.PaymentMethod != transaction.PaymentMethod {
		transaction.PaymentMethod = req.PaymentMethod
		updated = true
	}

	if !req.TransactionTime.IsZero() && !req.TransactionTime.Equal(transaction.TransactionTime) {
		transaction.TransactionTime = req.TransactionTime
		updated = true
	}

	// 4. 保存更新
	if updated {
		if err := s.transactionDAO.UpdateTransaction(transaction); err != nil {
			return fmt.Errorf("更新交易记录失败: %w", err)
		}
	}

	return nil
}

// DeleteTransaction 删除交易记录
func (s *TransactionService) DeleteTransaction(userID, familyID, transactionID uint) error {
	// 1. 获取交易记录
	transaction, err := s.transactionDAO.GetTransactionByID(transactionID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("交易记录不存在")
		}
		return fmt.Errorf("查询交易记录失败: %w", err)
	}

	// 2. 验证权限
	if transaction.FamilyID != familyID {
		return errors.New("无权删除该交易记录")
	}

	// 3. 删除记录
	if err := s.transactionDAO.DeleteTransaction(transactionID); err != nil {
		return fmt.Errorf("删除交易记录失败: %w", err)
	}

	return nil
}

// ListTransactions 查询交易列表
func (s *TransactionService) ListTransactions(userID, familyID uint, req *ListTransactionRequest) (*ListTransactionResponse, error) {
	// 1. 设置默认分页参数
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}

	// 2. 构建查询参数
	query := &dao.TransactionQuery{
		Type:          req.Type,
		CategoryID:    req.CategoryID,
		PaymentMethod: req.PaymentMethod,
		Page:          req.Page,
		PageSize:      req.PageSize,
	}

	// 解析日期
	if req.StartDate != "" {
		startDate, err := time.Parse("2006-01-02", req.StartDate)
		if err == nil {
			query.StartDate = startDate
		}
	}
	if req.EndDate != "" {
		endDate, err := time.Parse("2006-01-02", req.EndDate)
		if err == nil {
			// 设置为当天的最后一秒
			query.EndDate = endDate.Add(24*time.Hour - time.Second)
		}
	}

	// 3. 查询列表
	transactions, total, err := s.transactionDAO.ListTransactions(userID, familyID, query)
	if err != nil {
		return nil, fmt.Errorf("查询交易列表失败: %w", err)
	}

	// 4. 转换为响应格式
	list := make([]TransactionResponse, 0, len(transactions))
	for _, tx := range transactions {
		list = append(list, TransactionResponse{
			ID:                 tx.ID,
			Type:               string(tx.Type),
			Amount:             tx.Amount,
			CategoryID:         tx.FinalCategoryID,
			CategoryName:       tx.FinalCategory.Name,
			Description:        tx.Description,
			PaymentMethod:      tx.PaymentMethod,
			TransactionTime:    tx.TransactionTime,
			AIProcessingStatus: string(tx.AIProcessingStatus),
			CreatedAt:          tx.CreatedAt,
		})
	}

	// 5. 获取统计数据
	statistics, err := s.transactionDAO.GetStatistics(familyID, query.StartDate, query.EndDate)
	if err != nil {
		return nil, fmt.Errorf("获取统计数据失败: %w", err)
	}

	return &ListTransactionResponse{
		List:       list,
		Total:      total,
		Page:       req.Page,
		PageSize:   req.PageSize,
		Statistics: *statistics,
	}, nil
}

// GetStatistics 获取统计数据
func (s *TransactionService) GetStatistics(userID, familyID uint, startDate, endDate string) (*dao.Statistics, error) {
	var startTime, endTime time.Time
	var err error

	// 解析日期
	if startDate != "" {
		startTime, err = time.Parse("2006-01-02", startDate)
		if err != nil {
			return nil, errors.New("开始日期格式错误")
		}
	}
	if endDate != "" {
		endTime, err = time.Parse("2006-01-02", endDate)
		if err != nil {
			return nil, errors.New("结束日期格式错误")
		}
		// 设置为当天的最后一秒
		endTime = endTime.Add(24*time.Hour - time.Second)
	}

	// 获取统计数据
	statistics, err := s.transactionDAO.GetStatistics(familyID, startTime, endTime)
	if err != nil {
		return nil, fmt.Errorf("获取统计数据失败: %w", err)
	}

	return statistics, nil
}

// ManualClassify 手动触发AI分类
func (s *TransactionService) ManualClassify(userID, familyID, transactionID uint) error {
	// 1. 获取交易记录
	transaction, err := s.transactionDAO.GetTransactionByID(transactionID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("交易记录不存在")
		}
		return fmt.Errorf("查询交易记录失败: %w", err)
	}

	// 2. 验证权限
	if transaction.FamilyID != familyID {
		return errors.New("无权操作该交易记录")
	}

	// 3. 重置AI处理状态
	transaction.AIProcessingStatus = model.StatusPending
	if err := s.transactionDAO.UpdateTransaction(transaction); err != nil {
		return fmt.Errorf("更新状态失败: %w", err)
	}

	// 4. 添加到分类队列
	if s.queue != nil {
		s.queue.AddTask(transactionID)
	} else {
		return errors.New("分类队列未初始化")
	}

	return nil
}

// UpdateCategory 手动调整分类
func (s *TransactionService) UpdateCategory(userID, familyID, transactionID, categoryID uint) error {
	// 1. 获取交易记录
	transaction, err := s.transactionDAO.GetTransactionByID(transactionID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("交易记录不存在")
		}
		return fmt.Errorf("查询交易记录失败: %w", err)
	}

	// 2. 验证权限
	if transaction.FamilyID != familyID {
		return errors.New("无权操作该交易记录")
	}

	// 3. 验证分类是否存在
	category, err := s.categoryDAO.GetCategoryByID(categoryID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("分类不存在")
		}
		return fmt.Errorf("查询分类失败: %w", err)
	}

	// 4. 验证分类类型匹配
	if category.Type != transaction.Type {
		return errors.New("分类类型与交易类型不匹配")
	}

	// 5. 更新分类
	transaction.FinalCategoryID = categoryID
	if err := s.transactionDAO.UpdateTransaction(transaction); err != nil {
		return fmt.Errorf("更新分类失败: %w", err)
	}

	return nil
}

// AIClassifyResult AI分类结果
type AIClassifyResult struct {
	CategoryID   uint    `json:"category_id"`
	CategoryName string  `json:"category_name"`
	Confidence   float64 `json:"confidence"`
	Provider     string  `json:"provider"`
}

// AIClassify AI分类建议
func (s *TransactionService) AIClassify(description, transactionType string) (*AIClassifyResult, error) {
	// 检查AI服务管理器是否已初始化
	if s.aiManager == nil {
		return nil, errors.New("AI服务未初始化")
	}

	// 调用AI服务管理器进行分类
	result, err := s.aiManager.ClassifyTransaction(description, model.TransactionType(transactionType))
	if err != nil {
		return nil, fmt.Errorf("AI分类失败: %w", err)
	}

	return &AIClassifyResult{
		CategoryID:   result.CategoryID,
		CategoryName: result.CategoryName,
		Confidence:   result.Confidence,
		Provider:     result.Provider,
	}, nil
}
