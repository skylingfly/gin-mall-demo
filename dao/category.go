package dao

import (
	"gin-mall/models"

	"gorm.io/gorm"
)

type CategoryDao struct {
	BaseDao[models.Category]
}

func NewCategoryDao(db *gorm.DB) *CategoryDao {
	return &CategoryDao{
		BaseDao: NewBaseDao[models.Category](db),
	}
}

func (dao *CategoryDao) GetAll() ([]models.Category, error) {
	var categories []models.Category
	err := dao.db.Find(&categories).Error
	if err != nil {
		return nil, err
	}
	return categories, nil
}
