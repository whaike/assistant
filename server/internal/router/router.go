package router

import (
	"github.com/gin-gonic/gin"
	"github.com/whaike/life-assistant/config"
	"github.com/whaike/life-assistant/internal/ai"
	"github.com/whaike/life-assistant/internal/controller"
	"github.com/whaike/life-assistant/internal/middleware"
	"github.com/whaike/life-assistant/internal/pkg/response"
	"github.com/whaike/life-assistant/internal/service"
	"gorm.io/gorm"
)

// SetupRouter 设置路由
func SetupRouter(db *gorm.DB, cfg *config.Config, queue service.QueueInterface, aiManager *ai.AIServiceManager) *gin.Engine {
	// 设置Gin模式
	gin.SetMode(cfg.Server.Mode)

	// 创建路由引擎
	r := gin.New()

	// 应用中间件
	r.Use(middleware.Recovery())
	r.Use(middleware.Logger())
	r.Use(middleware.CORS(cfg))

	// 初始化控制器
	authController := controller.NewAuthController(db)
	userController := controller.NewUserController(db)
	transactionController := controller.NewTransactionController(db, queue, aiManager)
	categoryController := controller.NewCategoryController(db)
	budgetController := controller.NewBudgetController(db)
	analyticsController := controller.NewAnalyticsController(db)
	aiConfigController := controller.NewAIConfigController(db)
	familyController := controller.NewFamilyController(db)

	// API v1 路由组
	v1 := r.Group("/api/v1")
	{
		// 健康检查（无需认证）
		v1.GET("/health", func(c *gin.Context) {
			response.Success(c, gin.H{
				"status":  "ok",
				"message": "Service is running",
			})
		})

		// 认证路由（无需认证）
		auth := v1.Group("/auth")
		{
			auth.POST("/register", authController.Register) // 注册
			auth.POST("/login", authController.Login)       // 登录
		}

		// 用户路由（需要认证）
		user := v1.Group("/user")
		user.Use(middleware.AuthMiddleware())
		{
			user.GET("/profile", func(c *gin.Context) {
				// 获取用户信息
				userID := middleware.GetUserID(c)
				familyID := middleware.GetFamilyID(c)
				role := middleware.GetRole(c)

				response.Success(c, gin.H{
					"user_id":   userID,
					"family_id": familyID,
					"role":      role,
				})
			})
			user.GET("/families", userController.GetFamilies)        // 获取用户家庭列表
			user.POST("/switch-family", userController.SwitchFamily) // 切换家庭
		}

		// 分类路由（需要认证）
		categories := v1.Group("/categories")
		categories.Use(middleware.AuthMiddleware())
		{
			categories.GET("", categoryController.List) // 获取分类列表
		}

		// 交易记录路由（需要认证）
		transactions := v1.Group("/transactions")
		transactions.Use(middleware.AuthMiddleware())
		{
			transactions.GET("", transactionController.List)                         // 查询列表
			transactions.POST("", transactionController.Create)                      // 创建记账
			transactions.GET("/statistics", transactionController.GetStatistics)     // 获取统计
			transactions.GET("/:id", transactionController.Get)                      // 获取详情
			transactions.PUT("/:id", transactionController.Update)                   // 更新记账
			transactions.DELETE("/:id", transactionController.Delete)                // 删除记账
			transactions.POST("/:id/classify", transactionController.ManualClassify) // 手动触发分类
			transactions.PUT("/:id/category", transactionController.UpdateCategory)  // 手动调整分类
			transactions.POST("/ai-classify", transactionController.AIClassify)      // AI分类建议
		}

		// AI配置路由（需要认证）
		aiConfig := v1.Group("/ai/configs")
		aiConfig.Use(middleware.AuthMiddleware())
		{
			aiConfig.GET("", aiConfigController.List)   // 获取配置列表
			aiConfig.PUT("", aiConfigController.Update) // 更新配置
		}

		// 预算路由（需要认证）
		budgets := v1.Group("/budgets")
		budgets.Use(middleware.AuthMiddleware())
		{
			budgets.POST("", budgetController.Create)              // 创建预算
			budgets.GET("", budgetController.List)                 // 预算列表
			budgets.GET("/progress", budgetController.GetProgress) // 预算进度
			budgets.GET("/alerts", budgetController.GetAlerts)     // 预警列表
			budgets.GET("/:id", budgetController.Get)              // 获取详情
			budgets.PUT("/:id", budgetController.Update)           // 更新预算
			budgets.DELETE("/:id", budgetController.Delete)        // 删除预算
		}

		// 数据分析路由（需要认证）
		analytics := v1.Group("/analytics")
		analytics.Use(middleware.AuthMiddleware())
		{
			analytics.GET("/trends", analyticsController.GetTrends)               // 消费趋势
			analytics.GET("/categories", analyticsController.GetCategoryAnalysis) // 分类占比
			analytics.GET("/comparison", analyticsController.GetComparison)       // 对比分析
		}

		// 家庭路由（需要认证）
		family := v1.Group("/family")
		family.Use(middleware.AuthMiddleware())
		{
			family.GET("", familyController.Get)                              // 获取家庭信息
			family.PUT("", familyController.Update)                           // 更新家庭信息
			family.GET("/members", familyController.GetMembers)               // 获取成员列表
			family.POST("/invite", familyController.GenerateInvite)           // 生成邀请码
			family.POST("/join", familyController.Join)                       // 加入家庭
			family.DELETE("/members/:user_id", familyController.RemoveMember) // 移除成员
			family.PUT("/members/role", familyController.UpdateRole)          // 更新成员角色
		}
	}

	return r
}
