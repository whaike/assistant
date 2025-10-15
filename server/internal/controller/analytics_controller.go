package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/whaike/life-assistant/internal/model"
	"github.com/whaike/life-assistant/internal/pkg/logger"
	"github.com/whaike/life-assistant/internal/pkg/response"
	"github.com/whaike/life-assistant/internal/service"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// AnalyticsController 数据分析控制器
type AnalyticsController struct {
	analyticsService *service.AnalyticsService
}

// NewAnalyticsController 创建AnalyticsController实例
func NewAnalyticsController(db *gorm.DB) *AnalyticsController {
	return &AnalyticsController{
		analyticsService: service.NewAnalyticsService(db),
	}
}

// GetTrends 获取消费趋势
// @Summary 获取消费趋势
// @Tags 数据分析
// @Accept json
// @Produce json
// @Param months query int false "月份数量（默认6，范围1-24）"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/v1/analytics/trends [get]
func (ctrl *AnalyticsController) GetTrends(c *gin.Context) {
	familyID, _ := c.Get("family_id")

	// 解析查询参数
	months := 6 // 默认6个月
	if monthsParam := c.Query("months"); monthsParam != "" {
		m, err := strconv.Atoi(monthsParam)
		if err != nil || m < 1 || m > 24 {
			response.Error(c, http.StatusBadRequest, "月份数量应在1-24之间")
			return
		}
		months = m
	}

	// 调用服务层
	result, err := ctrl.analyticsService.GetTrends(familyID.(uint), months)
	if err != nil {
		logger.Error("获取消费趋势失败", zap.Uint("family_id", familyID.(uint)), zap.Error(err))
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, result)
}

// GetCategoryAnalysis 获取分类分析
// @Summary 获取分类分析
// @Tags 数据分析
// @Accept json
// @Produce json
// @Param month query string false "月份（格式：2025-10，默认当月）"
// @Param type query string false "交易类型（income/expense，默认expense）"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/v1/analytics/categories [get]
func (ctrl *AnalyticsController) GetCategoryAnalysis(c *gin.Context) {
	familyID, _ := c.Get("family_id")

	// 解析查询参数
	month := c.Query("month") // 可选，默认当月
	transactionType := model.TypeExpense
	if typeParam := c.Query("type"); typeParam != "" {
		if typeParam == "income" {
			transactionType = model.TypeIncome
		} else if typeParam != "expense" {
			response.Error(c, http.StatusBadRequest, "交易类型只能是income或expense")
			return
		}
	}

	// 调用服务层
	result, err := ctrl.analyticsService.GetCategoryAnalysis(familyID.(uint), month, transactionType)
	if err != nil {
		logger.Error("获取分类分析失败", zap.Uint("family_id", familyID.(uint)), zap.Error(err))
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, result)
}

// GetComparison 获取对比分析
// @Summary 获取对比分析
// @Tags 数据分析
// @Accept json
// @Produce json
// @Param month query string false "月份（格式：2025-10，默认当月）"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/v1/analytics/comparison [get]
func (ctrl *AnalyticsController) GetComparison(c *gin.Context) {
	familyID, _ := c.Get("family_id")

	// 解析查询参数
	month := c.Query("month") // 可选，默认当月

	// 调用服务层
	result, err := ctrl.analyticsService.GetComparison(familyID.(uint), month)
	if err != nil {
		logger.Error("获取对比分析失败", zap.Uint("family_id", familyID.(uint)), zap.Error(err))
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, result)
}
