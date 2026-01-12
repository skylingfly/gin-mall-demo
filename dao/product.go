package dao

import (
	"gin-mall/models"

	"gorm.io/gorm"
)

type ProductDao struct {
	BaseDao[models.Product]
}

func NewProductDao(db *gorm.DB) *ProductDao {
	return &ProductDao{
		BaseDao: NewBaseDao[models.Product](db),
	}
}

// GetByID 重写 BaseDao 的 GetByID，添加 Preload("Categories")
func (dao *ProductDao) GetByID(id uint) (*models.Product, error) {
	var product models.Product
	err := dao.db.Preload("Categories").First(&product, id).Error
	if err != nil {
		return nil, err
	}
	return &product, nil
}

// GetAll 获取所有商品
// page, pageSize: 分页参数
// categoryID: 分类ID，使用 *uint 指针类型是因为该参数是可选的。
//
//	如果传 uint，0 也是一个有效值，无法区分"未传参"和"传了0"。
//	使用指针，nil 表示未传参，非 nil 表示传了具体值。
func (dao *ProductDao) GetAll(page, pageSize int, categoryID *uint) ([]models.Product, int64, error) {
	var products []models.Product
	var total int64

	query := dao.db.Model(&models.Product{})

	if categoryID != nil {
		query = query.Joins("JOIN product_categories ON product_categories.product_id = products.id").
			Where("product_categories.category_id = ?", *categoryID)
	}

	query.Count(&total)

	offset := (page - 1) * pageSize

	err := query.Preload("Categories").Offset(offset).Limit(pageSize).Find(&products).Error

	if err != nil {
		return nil, 0, err
	}

	return products, total, nil
}

// CreateWithCategories 创建商品并关联分类
func (dao *ProductDao) CreateWithCategories(product *models.Product, categoryIDs []uint) error {
	var categories []models.Category
	for _, id := range categoryIDs {
		categories = append(categories, models.Category{Model: gorm.Model{ID: id}})
	}
	product.Categories = categories
	return dao.db.Create(product).Error
}

// UpdateWithCategories 更新商品及分类关联
func (dao *ProductDao) UpdateWithCategories(product *models.Product, categoryIDs []uint) error {
	return dao.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(product).Error; err != nil {
			return err
		}

		var categories []models.Category
		for _, id := range categoryIDs {
			categories = append(categories, models.Category{Model: gorm.Model{ID: id}})
		}

		if err := tx.Model(product).Association("Categories").Replace(categories); err != nil {
			return err
		}
		return nil
	})
}

// AreCategoriesExist 检查多个分类是否存在
func (dao *ProductDao) AreCategoriesExist(ids []uint) (bool, error) {
	if len(ids) == 0 {
		return true, nil
	}
	// 去重
	idMap := make(map[uint]bool)
	for _, id := range ids {
		idMap[id] = true
	}

	var count int64
	err := dao.db.Model(&models.Category{}).Where("id IN ?", ids).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count == int64(len(idMap)), nil
}
