package model

import "time"

// Category 分类模型
type Category struct {
	ID        uint            `gorm:"primaryKey" json:"id"`
	Name      string          `gorm:"size:50;not null" json:"name"`
	Icon      string          `gorm:"size:50" json:"icon"`
	ParentID  *uint           `gorm:"index" json:"parent_id"`
	Type      TransactionType `gorm:"size:10;not null" json:"type"`
	IsSystem  bool            `gorm:"default:false" json:"is_system"`
	SortOrder int             `gorm:"default:0" json:"sort_order"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

// TableName 指定表名
func (Category) TableName() string {
	return "categories"
}
