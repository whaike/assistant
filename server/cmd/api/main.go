package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/whaike/life-assistant/config"
	"github.com/whaike/life-assistant/database"
	"github.com/whaike/life-assistant/internal/ai"
	"github.com/whaike/life-assistant/internal/pkg/logger"
	"github.com/whaike/life-assistant/internal/router"
	"go.uber.org/zap"
)

func main() {
	// 1. 加载配置文件
	cfg, err := config.LoadConfig("./config/config.yaml")
	if err != nil {
		fmt.Printf("Failed to load config: %v\n", err)
		os.Exit(1)
	}

	// 2. 初始化日志系统
	if err := logger.InitLogger(cfg); err != nil {
		fmt.Printf("Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync()

	logger.Info("Starting Life Assistant API Server...")

	// 3. 初始化数据库连接
	db, err := database.InitDB(cfg)
	if err != nil {
		logger.Fatal("Failed to initialize database", zap.Error(err))
	}
	logger.Info("Database connected successfully")

	// 4. 执行数据库迁移
	if err := database.AutoMigrate(db); err != nil {
		logger.Fatal("Failed to migrate database", zap.Error(err))
	}
	logger.Info("Database migrated successfully")

	// 5. 插入初始数据
	if err := database.SeedInitialData(db); err != nil {
		logger.Fatal("Failed to seed initial data", zap.Error(err))
	}
	logger.Info("Initial data seeded successfully")

	// 6. 初始化AI分类队列
	classificationQueue, err := ai.NewClassificationQueue(db, cfg)
	if err != nil {
		logger.Fatal("Failed to initialize classification queue", zap.Error(err))
	}
	classificationQueue.Start()
	logger.Info("Classification queue started")

	// 7. 初始化AI服务管理器
	aiManager, err := ai.NewAIServiceManager(db)
	if err != nil {
		logger.Fatal("Failed to initialize AI service manager", zap.Error(err))
	}
	logger.Info("AI service manager initialized")

	// 8. 设置路由
	r := router.SetupRouter(db, cfg, classificationQueue, aiManager)

	// 8. 启动HTTP服务器
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	srv := &http.Server{
		Addr:    addr,
		Handler: r,
	}

	// 启动服务器（goroutine）
	go func() {
		logger.Info("Server is running", zap.String("address", addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Failed to start server", zap.Error(err))
		}
	}()

	// 9. 等待中断信号以优雅关闭服务器
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	// 停止AI分类队列
	classificationQueue.Stop()

	// 设置5秒超时的上下文
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 优雅关闭服务器
	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("Server forced to shutdown", zap.Error(err))
	}

	logger.Info("Server exited")
}
