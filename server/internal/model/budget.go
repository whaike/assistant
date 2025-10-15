package model

import "time"

// PeriodType 预算周期类型
type PeriodType string

const (
	PeriodMonth    PeriodType = "month"
	PeriodHalfYear PeriodType = "half_year"
	PeriodYear     PeriodType = "year"
)

// Budget 预算模型
type Budget struct {
	ID             uint       `gorm:"primaryKey" json:"id"`
	FamilyID       *uint      `gorm:"index" json:"family_id"`
	UserID         *uint      `gorm:"index" json:"user_id"`
	PeriodType     PeriodType `gorm:"size:20;not null" json:"period_type"`
	Amount         float64    `gorm:"type:decimal(10,2);not null" json:"amount"`
	CategoryID     *uint      `gorm:"index" json:"category_id"`
	StartDate      time.Time  `gorm:"not null" json:"start_date"`
	EndDate        time.Time  `gorm:"not null" json:"end_date"`
	AlertThreshold float64    `gorm:"type:decimal(5,2);default:0.80" json:"alert_threshold"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`

	// 关联
	Family   *Family   `gorm:"foreignKey:FamilyID" json:"family,omitempty"`
	User     *User     `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Category *Category `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
}

// TableName 指定表名
func (Budget) TableName() string {
	return "budgets"
}
