package controller

import (
	"github.com/gin-gonic/gin"
	"github.com/whaike/life-assistant/internal/pkg/logger"
	"github.com/whaike/life-assistant/internal/pkg/response"
	"github.com/whaike/life-assistant/internal/service"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// AIConfigController AI配置控制器
type AIConfigController struct {
	aiConfigService *service.AIConfigService
}

// NewAIConfigController 创建AI配置控制器
func NewAIConfigController(db *gorm.DB) *AIConfigController {
	return &AIConfigController{
		aiConfigService: service.NewAIConfigService(db),
	}
}

// List 获取AI配置列表
func (ctrl *AIConfigController) List(c *gin.Context) {
	// 调用服务层获取配置列表
	result, err := ctrl.aiConfigService.ListConfigs()
	if err != nil {
		logger.Error("获取AI配置列表失败", zap.Error(err))
		response.Error(c, response.CodeInternalError, "获取配置列表失败")
		return
	}

	response.Success(c, result)
}

// Update 更新AI配置
func (ctrl *AIConfigController) Update(c *gin.Context) {
	var req service.UpdateAIConfigRequest

	// 绑定请求参数
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Warn("参数绑定失败", zap.Error(err))
		response.Error(c, response.CodeInvalidParams, "请求参数错误")
		return
	}

	// 调用服务层更新配置
	err := ctrl.aiConfigService.UpdateConfig(&req)
	if err != nil {
		logger.Error("更新AI配置失败",
			zap.String("provider", req.Provider),
			zap.Error(err),
		)

		errorMsg := err.Error()
		if errorMsg == "AI配置不存在" {
			response.Error(c, response.CodeRecordNotFound, errorMsg)
		} else {
			response.Error(c, response.CodeInternalError, errorMsg)
		}
		return
	}

	logger.Info("更新AI配置成功", zap.String("provider", req.Provider))
	response.Success(c, gin.H{"message": "更新成功"})
}
