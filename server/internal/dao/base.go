package dao

import "gorm.io/gorm"

// BaseDAO 基础数据访问对象
type BaseDAO struct {
	DB *gorm.DB
}

// NewBaseDAO 创建基础DAO
func NewBaseDAO(db *gorm.DB) *BaseDAO {
	return &BaseDAO{DB: db}
}
