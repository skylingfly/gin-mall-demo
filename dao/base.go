package dao

import "gorm.io/gorm"

// BaseDao 是一个泛型 DAO，封装了通用的 CRUD 操作
// T 是具体的模型类型 (如 models.Product)
type BaseDao[T any] struct {
	db *gorm.DB
}

// NewBaseDao 创建一个新的 BaseDao 实例
func NewBaseDao[T any](db *gorm.DB) BaseDao[T] {
	return BaseDao[T]{db: db}
}

// Create 创建一条记录
func (dao *BaseDao[T]) Create(entity *T) error {
	return dao.db.Create(entity).Error
}

// GetByID 根据 ID 获取记录
// 注意：如果需要 Preload 关联数据，请在子结构体中重写此方法
func (dao *BaseDao[T]) GetByID(id uint) (*T, error) {
	var entity T
	if err := dao.db.First(&entity, id).Error; err != nil {
		return nil, err
	}
	return &entity, nil
}

// Update 更新记录
func (dao *BaseDao[T]) Update(entity *T) error {
	return dao.db.Save(entity).Error
}

// Delete 根据 ID 删除记录
func (dao *BaseDao[T]) Delete(id uint) error {
	var entity T
	return dao.db.Delete(&entity, id).Error
}

// Exists 检查 ID 是否存在
func (dao *BaseDao[T]) Exists(id uint) (bool, error) {
	var entity T
	var count int64
	if err := dao.db.Model(&entity).Where("id = ?", id).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// DB 返回底层的 *gorm.DB 实例，供子类进行复杂查询
func (dao *BaseDao[T]) DB() *gorm.DB {
	return dao.db
}
