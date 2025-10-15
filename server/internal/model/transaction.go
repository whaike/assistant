package model

import "time"

// TransactionType 交易类型
type TransactionType string

// AIProcessingStatus AI处理状态
type AIProcessingStatus string

const (
	TypeIncome  TransactionType = "income"
	TypeExpense TransactionType = "expense"
)

const (
	StatusPending    AIProcessingStatus = "pending"
	StatusProcessing AIProcessingStatus = "processing"
	StatusCompleted  AIProcessingStatus = "completed"
	StatusFailed     AIProcessingStatus = "failed"
)

// Transaction 交易记录模型
type Transaction struct {
	ID                    uint               `gorm:"primaryKey" json:"id"`
	UserID                uint               `gorm:"index;not null" json:"user_id"`
	FamilyID              uint               `gorm:"index;not null" json:"family_id"`
	Type                  TransactionType    `gorm:"size:10;not null" json:"type"`
	Amount                float64            `gorm:"type:decimal(10,2);not null" json:"amount"`
	TransactionTime       time.Time          `gorm:"index;not null" json:"transaction_time"`
	PaymentMethod         string             `gorm:"size:50" json:"payment_method"`
	Description           string             `gorm:"size:500" json:"description"`
	AISuggestedCategoryID *uint              `gorm:"column:ai_suggested_category_id;index" json:"ai_suggested_category_id"`
	FinalCategoryID       uint               `gorm:"column:final_category_id;index;not null" json:"final_category_id"`
	ImageURL              string             `gorm:"column:image_url;size:255" json:"image_url"`
	AIProcessingStatus    AIProcessingStatus `gorm:"column:ai_processing_status;size:20;default:'pending'" json:"ai_processing_status"`
	CreatedAt             time.Time          `json:"created_at"`
	UpdatedAt             time.Time          `json:"updated_at"`

	// 关联
	User                User      `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Family              Family    `gorm:"foreignKey:FamilyID" json:"family,omitempty"`
	AISuggestedCategory *Category `gorm:"foreignKey:AISuggestedCategoryID" json:"ai_suggested_category,omitempty"`
	FinalCategory       Category  `gorm:"foreignKey:FinalCategoryID" json:"final_category,omitempty"`
}

// TableName 指定表名
func (Transaction) TableName() string {
	return "transactions"
}
