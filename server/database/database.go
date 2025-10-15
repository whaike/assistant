package database

import (
	"fmt"
	"time"

	"github.com/whaike/life-assistant/config"
	"github.com/whaike/life-assistant/internal/model"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// InitDB 初始化数据库连接
func InitDB(cfg *config.Config) (*gorm.DB, error) {
	var db *gorm.DB
	var err error

	// 配置GORM
	gormConfig := &gorm.Config{
		DisableForeignKeyConstraintWhenMigrating: false,
		NowFunc: func() time.Time {
			return time.Now().UTC()
		},
	}

	// 设置日志级别
	switch cfg.Log.Level {
	case "debug":
		gormConfig.Logger = logger.Default.LogMode(logger.Info)
	default:
		gormConfig.Logger = logger.Default.LogMode(logger.Warn)
	}

	// 连接数据库
	if cfg.Database.Type == "sqlite" {
		db, err = gorm.Open(sqlite.Open(cfg.Database.Path), gormConfig)
	} else {
		return nil, fmt.Errorf("unsupported database type: %s", cfg.Database.Type)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to connect database: %w", err)
	}

	// 配置连接池（SQLite不需要，但为将来迁移做准备）
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get database instance: %w", err)
	}

	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	return db, nil
}

// AutoMigrate 自动迁移所有模型
func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&model.User{},
		&model.Family{},
		&model.FamilyMember{},
		&model.Category{},
		&model.Transaction{},
		&model.Budget{},
		&model.AIConfig{},
	)
}

// SeedInitialData 插入初始数据
func SeedInitialData(db *gorm.DB) error {
	// 检查是否已有数据
	var count int64
	db.Model(&model.Category{}).Count(&count)
	if count > 0 {
		return nil // 已有数据，跳过
	}

	// 插入预设分类（支出类）
	expenseCategories := []model.Category{
		{Name: "餐饮", Icon: "food", Type: model.TypeExpense, IsSystem: true, SortOrder: 1},
		{Name: "交通", Icon: "transport", Type: model.TypeExpense, IsSystem: true, SortOrder: 2},
		{Name: "购物", Icon: "shopping", Type: model.TypeExpense, IsSystem: true, SortOrder: 3},
		{Name: "娱乐", Icon: "entertainment", Type: model.TypeExpense, IsSystem: true, SortOrder: 4},
		{Name: "教育", Icon: "education", Type: model.TypeExpense, IsSystem: true, SortOrder: 5},
		{Name: "医疗", Icon: "medical", Type: model.TypeExpense, IsSystem: true, SortOrder: 6},
		{Name: "居住", Icon: "home", Type: model.TypeExpense, IsSystem: true, SortOrder: 7},
		{Name: "通讯", Icon: "communication", Type: model.TypeExpense, IsSystem: true, SortOrder: 8},
		{Name: "人情往来", Icon: "social", Type: model.TypeExpense, IsSystem: true, SortOrder: 9},
		{Name: "其他", Icon: "other", Type: model.TypeExpense, IsSystem: true, SortOrder: 10},
	}

	// 插入预设分类（收入类）
	incomeCategories := []model.Category{
		{Name: "工资", Icon: "salary", Type: model.TypeIncome, IsSystem: true, SortOrder: 1},
		{Name: "奖金", Icon: "bonus", Type: model.TypeIncome, IsSystem: true, SortOrder: 2},
		{Name: "理财", Icon: "investment", Type: model.TypeIncome, IsSystem: true, SortOrder: 3},
		{Name: "其他收入", Icon: "other", Type: model.TypeIncome, IsSystem: true, SortOrder: 4},
	}

	if err := db.Create(&expenseCategories).Error; err != nil {
		return fmt.Errorf("failed to seed expense categories: %w", err)
	}

	if err := db.Create(&incomeCategories).Error; err != nil {
		return fmt.Errorf("failed to seed income categories: %w", err)
	}

	// 插入AI配置（暂不设置API Key，需要用户后续配置）
	aiConfigs := []model.AIConfig{
		{
			Provider:    "deepseek",
			IsEnabled:   false,
			Priority:    1,
			APIEndpoint: "https://api.deepseek.com",
			ModelName:   "deepseek-chat",
			MaxRetries:  3,
			Timeout:     30,
		},
		{
			Provider:    "qianwen",
			IsEnabled:   false,
			Priority:    2,
			APIEndpoint: "https://dashscope.aliyuncs.com/api/v1",
			ModelName:   "qwen-max",
			MaxRetries:  3,
			Timeout:     30,
		},
	}

	if err := db.Create(&aiConfigs).Error; err != nil {
		return fmt.Errorf("failed to seed AI configs: %w", err)
	}

	// 为没有邀请码的家庭生成邀请码
	if err := generateInviteCodesForFamilies(db); err != nil {
		return fmt.Errorf("failed to generate invite codes: %w", err)
	}

	return nil
}

// generateInviteCodesForFamilies 为没有邀请码的家庭生成邀请码
func generateInviteCodesForFamilies(db *gorm.DB) error {
	var families []model.Family
	// 查询所有邀请码为空的家庭
	if err := db.Where("invite_code = ?", "").Or("invite_code IS NULL").Find(&families).Error; err != nil {
		return err
	}

	if len(families) == 0 {
		return nil
	}

	for _, family := range families {
		inviteCode := generateInviteCode()
		if err := db.Model(&model.Family{}).Where("id = ?", family.ID).Update("invite_code", inviteCode).Error; err != nil {
			return err
		}
	}

	return nil
}

// generateInviteCode 生成邀请码的简单实现
func generateInviteCode() string {
	// 使用时间戳生成简单的邀请码
	return fmt.Sprintf("FAM%d", time.Now().UnixNano())
}
