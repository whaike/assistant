package controller

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/whaike/life-assistant/internal/ai"
	"github.com/whaike/life-assistant/internal/middleware"
	"github.com/whaike/life-assistant/internal/pkg/logger"
	"github.com/whaike/life-assistant/internal/pkg/response"
	"github.com/whaike/life-assistant/internal/service"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// TransactionController 交易控制器
type TransactionController struct {
	transactionService *service.TransactionService
}

// NewTransactionController 创建交易控制器实例
func NewTransactionController(db *gorm.DB, queue service.QueueInterface, aiManager *ai.AIServiceManager) *TransactionController {
	return &TransactionController{
		transactionService: service.NewTransactionService(db, queue, aiManager),
	}
}

// Create 创建交易记录
func (ctrl *TransactionController) Create(c *gin.Context) {
	var req service.CreateTransactionRequest

	// 绑定请求参数
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Warn("参数绑定失败", zap.Error(err))
		response.Error(c, response.CodeInvalidParams, "请求参数错误")
		return
	}

	// 获取用户信息
	userID := middleware.GetUserID(c)
	familyID := middleware.GetFamilyID(c)

	// 调用服务层创建交易
	result, err := ctrl.transactionService.CreateTransaction(userID, familyID, &req)
	if err != nil {
		logger.Error("创建交易记录失败",
			zap.Uint("user_id", userID),
			zap.Error(err),
		)

		errorMsg := err.Error()
		switch errorMsg {
		case "分类不存在":
			response.Error(c, response.CodeCategoryNotFound, errorMsg)
		case "分类类型与交易类型不匹配":
			response.Error(c, response.CodeInvalidParams, errorMsg)
		default:
			response.Error(c, response.CodeInternalError, errorMsg)
		}
		return
	}

	logger.Info("创建交易记录成功",
		zap.Uint("user_id", userID),
		zap.Uint("transaction_id", result.ID),
	)

	response.Success(c, result)
}

// Get 获取交易详情
func (ctrl *TransactionController) Get(c *gin.Context) {
	// 获取交易ID
	transactionID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.Error(c, response.CodeInvalidParams, "交易ID格式错误")
		return
	}

	// 获取用户信息
	userID := middleware.GetUserID(c)
	familyID := middleware.GetFamilyID(c)

	// 调用服务层获取交易详情
	result, err := ctrl.transactionService.GetTransaction(userID, familyID, uint(transactionID))
	if err != nil {
		errorMsg := err.Error()
		switch errorMsg {
		case "交易记录不存在":
			response.Error(c, response.CodeRecordNotFound, errorMsg)
		case "无权访问该交易记录":
			response.Error(c, response.CodePermissionDenied, errorMsg)
		default:
			response.Error(c, response.CodeInternalError, errorMsg)
		}
		return
	}

	response.Success(c, result)
}

// Update 更新交易记录
func (ctrl *TransactionController) Update(c *gin.Context) {
	// 获取交易ID
	transactionID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.Error(c, response.CodeInvalidParams, "交易ID格式错误")
		return
	}

	var req service.UpdateTransactionRequest

	// 绑定请求参数
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Warn("参数绑定失败", zap.Error(err))
		response.Error(c, response.CodeInvalidParams, "请求参数错误")
		return
	}

	// 获取用户信息
	userID := middleware.GetUserID(c)
	familyID := middleware.GetFamilyID(c)

	// 调用服务层更新交易
	err = ctrl.transactionService.UpdateTransaction(userID, familyID, uint(transactionID), &req)
	if err != nil {
		logger.Error("更新交易记录失败",
			zap.Uint("user_id", userID),
			zap.Uint("transaction_id", uint(transactionID)),
			zap.Error(err),
		)

		errorMsg := err.Error()
		switch errorMsg {
		case "交易记录不存在":
			response.Error(c, response.CodeRecordNotFound, errorMsg)
		case "无权修改该交易记录":
			response.Error(c, response.CodePermissionDenied, errorMsg)
		case "分类不存在":
			response.Error(c, response.CodeCategoryNotFound, errorMsg)
		default:
			response.Error(c, response.CodeInternalError, errorMsg)
		}
		return
	}

	logger.Info("更新交易记录成功",
		zap.Uint("user_id", userID),
		zap.Uint("transaction_id", uint(transactionID)),
	)

	response.Success(c, gin.H{"message": "更新成功"})
}

// Delete 删除交易记录
func (ctrl *TransactionController) Delete(c *gin.Context) {
	// 获取交易ID
	transactionID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.Error(c, response.CodeInvalidParams, "交易ID格式错误")
		return
	}

	// 获取用户信息
	userID := middleware.GetUserID(c)
	familyID := middleware.GetFamilyID(c)

	// 调用服务层删除交易
	err = ctrl.transactionService.DeleteTransaction(userID, familyID, uint(transactionID))
	if err != nil {
		logger.Error("删除交易记录失败",
			zap.Uint("user_id", userID),
			zap.Uint("transaction_id", uint(transactionID)),
			zap.Error(err),
		)

		errorMsg := err.Error()
		switch errorMsg {
		case "交易记录不存在":
			response.Error(c, response.CodeRecordNotFound, errorMsg)
		case "无权删除该交易记录":
			response.Error(c, response.CodePermissionDenied, errorMsg)
		default:
			response.Error(c, response.CodeInternalError, errorMsg)
		}
		return
	}

	logger.Info("删除交易记录成功",
		zap.Uint("user_id", userID),
		zap.Uint("transaction_id", uint(transactionID)),
	)

	response.Success(c, gin.H{"message": "删除成功"})
}

// List 查询交易列表
func (ctrl *TransactionController) List(c *gin.Context) {
	var req service.ListTransactionRequest

	// 绑定查询参数
	if err := c.ShouldBindQuery(&req); err != nil {
		logger.Warn("参数绑定失败", zap.Error(err))
		response.Error(c, response.CodeInvalidParams, "请求参数错误")
		return
	}

	// 获取用户信息
	userID := middleware.GetUserID(c)
	familyID := middleware.GetFamilyID(c)

	// 调用服务层查询列表
	result, err := ctrl.transactionService.ListTransactions(userID, familyID, &req)
	if err != nil {
		logger.Error("查询交易列表失败",
			zap.Uint("user_id", userID),
			zap.Error(err),
		)
		response.Error(c, response.CodeInternalError, "查询失败")
		return
	}

	response.Success(c, result)
}

// GetStatistics 获取统计数据
func (ctrl *TransactionController) GetStatistics(c *gin.Context) {
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")

	// 获取用户信息
	userID := middleware.GetUserID(c)
	familyID := middleware.GetFamilyID(c)

	// 调用服务层获取统计
	result, err := ctrl.transactionService.GetStatistics(userID, familyID, startDate, endDate)
	if err != nil {
		logger.Error("获取统计数据失败",
			zap.Uint("user_id", userID),
			zap.Error(err),
		)

		errorMsg := err.Error()
		if errorMsg == "开始日期格式错误" || errorMsg == "结束日期格式错误" {
			response.Error(c, response.CodeInvalidParams, errorMsg)
		} else {
			response.Error(c, response.CodeInternalError, "获取统计数据失败")
		}
		return
	}

	response.Success(c, result)
}

// ManualClassify 手动触发AI分类
func (ctrl *TransactionController) ManualClassify(c *gin.Context) {
	// 获取交易ID
	transactionID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.Error(c, response.CodeInvalidParams, "交易ID格式错误")
		return
	}

	// 获取用户信息
	userID := middleware.GetUserID(c)
	familyID := middleware.GetFamilyID(c)

	// 调用服务层手动分类
	err = ctrl.transactionService.ManualClassify(userID, familyID, uint(transactionID))
	if err != nil {
		logger.Error("手动触发AI分类失败",
			zap.Uint("user_id", userID),
			zap.Uint("transaction_id", uint(transactionID)),
			zap.Error(err),
		)

		errorMsg := err.Error()
		switch errorMsg {
		case "交易记录不存在":
			response.Error(c, response.CodeRecordNotFound, errorMsg)
		case "无权操作该交易记录":
			response.Error(c, response.CodePermissionDenied, errorMsg)
		case "分类队列未初始化":
			response.Error(c, response.CodeSystemError, errorMsg)
		default:
			response.Error(c, response.CodeInternalError, errorMsg)
		}
		return
	}

	logger.Info("手动触发AI分类成功",
		zap.Uint("user_id", userID),
		zap.Uint("transaction_id", uint(transactionID)),
	)

	response.Success(c, gin.H{"message": "已添加到分类队列"})
}

// UpdateCategory 手动调整分类
func (ctrl *TransactionController) UpdateCategory(c *gin.Context) {
	// 获取交易ID
	transactionID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.Error(c, response.CodeInvalidParams, "交易ID格式错误")
		return
	}

	// 绑定请求参数
	var req struct {
		CategoryID uint `json:"category_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, response.CodeInvalidParams, "请求参数错误")
		return
	}

	// 获取用户信息
	userID := middleware.GetUserID(c)
	familyID := middleware.GetFamilyID(c)

	// 调用服务层调整分类
	err = ctrl.transactionService.UpdateCategory(userID, familyID, uint(transactionID), req.CategoryID)
	if err != nil {
		logger.Error("手动调整分类失败",
			zap.Uint("user_id", userID),
			zap.Uint("transaction_id", uint(transactionID)),
			zap.Uint("category_id", req.CategoryID),
			zap.Error(err),
		)

		errorMsg := err.Error()
		switch errorMsg {
		case "交易记录不存在":
			response.Error(c, response.CodeRecordNotFound, errorMsg)
		case "无权操作该交易记录":
			response.Error(c, response.CodePermissionDenied, errorMsg)
		case "分类不存在":
			response.Error(c, response.CodeCategoryNotFound, errorMsg)
		case "分类类型与交易类型不匹配":
			response.Error(c, response.CodeInvalidParams, errorMsg)
		default:
			response.Error(c, response.CodeInternalError, errorMsg)
		}
		return
	}

	logger.Info("手动调整分类成功",
		zap.Uint("user_id", userID),
		zap.Uint("transaction_id", uint(transactionID)),
		zap.Uint("category_id", req.CategoryID),
	)

	response.Success(c, gin.H{"message": "分类调整成功"})
}

// AIClassify AI分类建议
func (ctrl *TransactionController) AIClassify(c *gin.Context) {
	var req struct {
		Description string `json:"description" binding:"required"`
		Type        string `json:"type" binding:"required,oneof=income expense"`
	}

	// 绑定请求参数
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Warn("参数绑定失败", zap.Error(err))
		response.Error(c, response.CodeInvalidParams, "请求参数错误")
		return
	}

	// 调用服务层进行AI分类
	result, err := ctrl.transactionService.AIClassify(req.Description, req.Type)
	if err != nil {
		logger.Error("AI分类失败",
			zap.String("description", req.Description),
			zap.String("type", req.Type),
			zap.Error(err),
		)
		response.Error(c, response.CodeInternalError, "AI分类失败")
		return
	}

	logger.Info("AI分类成功",
		zap.String("description", req.Description),
		zap.String("type", req.Type),
		zap.Uint("category_id", result.CategoryID),
		zap.String("category_name", result.CategoryName),
		zap.Float64("confidence", result.Confidence),
	)

	response.Success(c, result)
}
