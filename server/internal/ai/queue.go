package ai

import (
	"sync"

	"github.com/whaike/life-assistant/config"
	"github.com/whaike/life-assistant/internal/dao"
	"github.com/whaike/life-assistant/internal/model"
	"github.com/whaike/life-assistant/internal/pkg/logger"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// ClassificationQueue 分类队列
type ClassificationQueue struct {
	taskChan  chan uint         // 任务channel（交易ID）
	workerNum int               // worker数量
	manager   *AIServiceManager // AI服务管理器
	db        *gorm.DB
	stopChan  chan struct{}  // 停止信号
	wg        sync.WaitGroup // 等待组
}

// NewClassificationQueue 创建分类队列
func NewClassificationQueue(db *gorm.DB, cfg *config.Config) (*ClassificationQueue, error) {
	// 创建AI服务管理器
	manager, err := NewAIServiceManager(db)
	if err != nil {
		return nil, err
	}

	// 获取配置
	workerNum := cfg.AI.Queue.WorkerNum
	bufferSize := cfg.AI.Queue.BufferSize

	if workerNum <= 0 {
		workerNum = 3
	}
	if bufferSize <= 0 {
		bufferSize = 100
	}

	return &ClassificationQueue{
		taskChan:  make(chan uint, bufferSize),
		workerNum: workerNum,
		manager:   manager,
		db:        db,
		stopChan:  make(chan struct{}),
	}, nil
}

// Start 启动队列
func (q *ClassificationQueue) Start() {
	logger.Info("启动AI分类队列", zap.Int("worker_num", q.workerNum))

	// 启动多个worker
	for i := 0; i < q.workerNum; i++ {
		q.wg.Add(1)
		go q.worker(i)
	}
}

// Stop 停止队列
func (q *ClassificationQueue) Stop() {
	logger.Info("停止AI分类队列")
	close(q.stopChan)
	q.wg.Wait()
	logger.Info("AI分类队列已停止")
}

// AddTask 添加分类任务
func (q *ClassificationQueue) AddTask(transactionID uint) {
	select {
	case q.taskChan <- transactionID:
		logger.Debug("添加分类任务到队列", zap.Uint("transaction_id", transactionID))
	default:
		logger.Warn("分类队列已满，任务被丢弃", zap.Uint("transaction_id", transactionID))
	}
}

// worker 工作协程
func (q *ClassificationQueue) worker(workerID int) {
	defer q.wg.Done()

	logger.Info("Worker启动", zap.Int("worker_id", workerID))

	for {
		select {
		case <-q.stopChan:
			logger.Info("Worker停止", zap.Int("worker_id", workerID))
			return
		case transactionID := <-q.taskChan:
			q.processTask(workerID, transactionID)
		}
	}
}

// processTask 处理分类任务
func (q *ClassificationQueue) processTask(workerID int, transactionID uint) {
	logger.Info("开始处理分类任务",
		zap.Int("worker_id", workerID),
		zap.Uint("transaction_id", transactionID),
	)

	// 1. 获取交易记录
	transactionDAO := dao.NewTransactionDAO(q.db)
	transaction, err := transactionDAO.GetTransactionByID(transactionID)
	if err != nil {
		logger.Error("获取交易记录失败",
			zap.Uint("transaction_id", transactionID),
			zap.Error(err),
		)
		return
	}

	// 2. 检查是否已经处理过或正在处理
	if transaction.AIProcessingStatus == model.StatusCompleted ||
		transaction.AIProcessingStatus == model.StatusProcessing {
		logger.Debug("交易记录已处理或正在处理，跳过",
			zap.Uint("transaction_id", transactionID),
			zap.String("status", string(transaction.AIProcessingStatus)),
		)
		return
	}

	// 3. 更新状态为processing
	transaction.AIProcessingStatus = model.StatusProcessing
	if err := transactionDAO.UpdateTransaction(transaction); err != nil {
		logger.Error("更新AI处理状态失败", zap.Error(err))
		return
	}

	// 4. 调用AI进行分类
	result, err := q.manager.ClassifyTransaction(transaction.Description, transaction.Type)
	if err != nil {
		logger.Error("AI分类失败",
			zap.Uint("transaction_id", transactionID),
			zap.Error(err),
		)

		// 更新状态为failed
		transaction.AIProcessingStatus = model.StatusFailed
		transactionDAO.UpdateTransaction(transaction)
		return
	}

	// 5. 更新AI建议分类
	transaction.AISuggestedCategoryID = &result.CategoryID
	transaction.AIProcessingStatus = model.StatusCompleted

	// 6. 如果用户未手动修改过分类，自动应用AI建议
	// 判断依据：final_category_id是否为初始值（创建时指定的分类）
	// 如果AI建议的分类与当前不同，且置信度足够高，则自动更新
	cfg := config.GetConfig()
	if cfg.AI.Classification.AutoApply && result.Confidence >= cfg.AI.Classification.MinConfidence {
		// 这里简化处理：直接应用AI建议
		transaction.FinalCategoryID = result.CategoryID
		logger.Info("自动应用AI分类建议",
			zap.Uint("transaction_id", transactionID),
			zap.Uint("category_id", result.CategoryID),
			zap.String("category_name", result.CategoryName),
		)
	}

	// 7. 保存更新
	if err := transactionDAO.UpdateTransaction(transaction); err != nil {
		logger.Error("更新AI分类结果失败",
			zap.Uint("transaction_id", transactionID),
			zap.Error(err),
		)
		return
	}

	logger.Info("AI分类任务完成",
		zap.Int("worker_id", workerID),
		zap.Uint("transaction_id", transactionID),
		zap.Uint("category_id", result.CategoryID),
		zap.String("category_name", result.CategoryName),
		zap.String("provider", result.Provider),
		zap.Float64("confidence", result.Confidence),
	)
}
