package model

import "time"

// AIConfig AI配置模型
type AIConfig struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Provider    string    `gorm:"size:50;uniqueIndex;not null" json:"provider"`
	IsEnabled   bool      `gorm:"default:true" json:"is_enabled"`
	Priority    int       `gorm:"default:0" json:"priority"`
	APIKey      string    `gorm:"size:255" json:"-"`
	APIEndpoint string    `gorm:"size:255" json:"api_endpoint"`
	ModelName   string    `gorm:"size:100" json:"model_name"`
	MaxRetries  int       `gorm:"default:3" json:"max_retries"`
	Timeout     int       `gorm:"default:30" json:"timeout"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TableName 指定表名
func (AIConfig) TableName() string {
	return "ai_configs"
}
