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

// BudgetController 预算控制器
type BudgetController struct {
	budgetService *service.BudgetService
}

// NewBudgetController 创建BudgetController实例
func NewBudgetController(db *gorm.DB) *BudgetController {
	return &BudgetController{
		budgetService: service.NewBudgetService(db),
	}
}

// CreateBudgetRequest 创建预算请求
type CreateBudgetRequest struct {
	CategoryID     *uint            `json:"category_id"`
	PeriodType     model.PeriodType `json:"period_type" binding:"required,oneof=month half_year year"`
	Amount         float64          `json:"amount" binding:"required,gt=0"`
	AlertThreshold *float64         `json:"alert_threshold" binding:"omitempty,gte=0,lte=1"`
}

// UpdateBudgetRequest 更新预算请求
type UpdateBudgetRequest struct {
	Amount         float64  `json:"amount" binding:"required,gt=0"`
	AlertThreshold *float64 `json:"alert_threshold" binding:"omitempty,gte=0,lte=1"`
}

// Create 创建预算
// @Summary 创建预算
// @Tags 预算
// @Accept json
// @Produce json
// @Param request body CreateBudgetRequest true "创建预算请求"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/v1/budgets [post]
func (ctrl *BudgetController) Create(c *gin.Context) {
	familyID, exists := c.Get("family_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "未授权")
		return
	}

	var req CreateBudgetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "参数错误: "+err.Error())
		return
	}

	// 转换为service层请求
	serviceReq := &service.CreateBudgetRequest{
		CategoryID:     req.CategoryID,
		PeriodType:     req.PeriodType,
		Amount:         req.Amount,
		AlertThreshold: req.AlertThreshold,
	}

	budget, err := ctrl.budgetService.CreateBudget(familyID.(uint), serviceReq)
	if err != nil {
		if err.Error() == "该分类在此周期已有预算" || err.Error() == "分类不存在" || err.Error() == "只能为支出类分类创建预算" {
			response.Error(c, http.StatusBadRequest, err.Error())
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, budget)
}

// Get 获取预算详情
// @Summary 获取预算详情
// @Tags 预算
// @Accept json
// @Produce json
// @Param id path int true "预算ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/v1/budgets/:id [get]
func (ctrl *BudgetController) Get(c *gin.Context) {
	familyID, _ := c.Get("family_id")

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "无效的预算ID")
		return
	}

	budget, err := ctrl.budgetService.GetBudget(uint(id), familyID.(uint))
	if err != nil {
		if err.Error() == "无权限访问此预算" {
			response.Error(c, http.StatusForbidden, err.Error())
			return
		}
		response.Error(c, http.StatusNotFound, "预算不存在")
		return
	}

	response.Success(c, budget)
}

// Update 更新预算
// @Summary 更新预算
// @Tags 预算
// @Accept json
// @Produce json
// @Param id path int true "预算ID"
// @Param request body UpdateBudgetRequest true "更新预算请求"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/v1/budgets/:id [put]
func (ctrl *BudgetController) Update(c *gin.Context) {
	familyID, _ := c.Get("family_id")

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "无效的预算ID")
		return
	}

	var req UpdateBudgetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "参数错误: "+err.Error())
		return
	}

	// 转换为service层请求
	serviceReq := &service.UpdateBudgetRequest{
		Amount:         req.Amount,
		AlertThreshold: req.AlertThreshold,
	}

	if err := ctrl.budgetService.UpdateBudget(uint(id), familyID.(uint), serviceReq); err != nil {
		if err.Error() == "无权限访问此预算" {
			response.Error(c, http.StatusForbidden, err.Error())
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, gin.H{"message": "更新成功"})
}

// Delete 删除预算
// @Summary 删除预算
// @Tags 预算
// @Accept json
// @Produce json
// @Param id path int true "预算ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/v1/budgets/:id [delete]
func (ctrl *BudgetController) Delete(c *gin.Context) {
	familyID, _ := c.Get("family_id")

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "无效的预算ID")
		return
	}

	if err := ctrl.budgetService.DeleteBudget(uint(id), familyID.(uint)); err != nil {
		if err.Error() == "无权限访问此预算" {
			response.Error(c, http.StatusForbidden, err.Error())
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, gin.H{"message": "删除成功"})
}

// List 查询预算列表
// @Summary 查询预算列表
// @Tags 预算
// @Accept json
// @Produce json
// @Param period_type query string false "周期类型" Enums(month, half_year, year)
// @Success 200 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/v1/budgets [get]
func (ctrl *BudgetController) List(c *gin.Context) {
	familyID, _ := c.Get("family_id")

	// 获取查询参数
	periodType := model.PeriodType(c.Query("period_type"))

	budgets, err := ctrl.budgetService.ListBudgets(familyID.(uint), periodType)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, budgets)
}

// GetProgress 获取预算进度
// @Summary 获取预算进度
// @Tags 预算
// @Accept json
// @Produce json
// @Success 200 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/v1/budgets/progress [get]
func (ctrl *BudgetController) GetProgress(c *gin.Context) {
	familyID, _ := c.Get("family_id")

	progressList, err := ctrl.budgetService.GetBudgetProgress(familyID.(uint))
	if err != nil {
		logger.Error("获取预算进度失败", zap.Uint("family_id", familyID.(uint)), zap.Error(err))
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, progressList)
}

// GetAlerts 获取预警列表
// @Summary 获取预警列表
// @Tags 预算
// @Accept json
// @Produce json
// @Success 200 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/v1/budgets/alerts [get]
func (ctrl *BudgetController) GetAlerts(c *gin.Context) {
	familyID, _ := c.Get("family_id")

	alerts, err := ctrl.budgetService.GetBudgetAlerts(familyID.(uint))
	if err != nil {
		logger.Error("获取预算预警失败", zap.Uint("family_id", familyID.(uint)), zap.Error(err))
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, alerts)
}
