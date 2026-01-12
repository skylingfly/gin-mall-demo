package services

import (
	"gin-mall/dao"
	"gin-mall/models"
)

type ProductService struct {
	productDao *dao.ProductDao
}

func NewProductService(productDao *dao.ProductDao) *ProductService {
	return &ProductService{productDao: productDao}
}

func (s *ProductService) Create(categoryIDs []uint, name string, price float64, stock int, description string) (*models.Product, error) {
	exists, err := s.productDao.AreCategoriesExist(categoryIDs)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, models.CategoryNotFoundError
	}

	product := &models.Product{
		Name:        name,
		Price:       price,
		Stock:       stock,
		Description: description,
	}
	if err := s.productDao.CreateWithCategories(product, categoryIDs); err != nil {
		return nil, err
	}
	return product, nil
}

func (s *ProductService) GetByID(id uint) (*models.Product, error) {
	return s.productDao.GetByID(id)
}

func (s *ProductService) GetAll(page, pageSize int, categoryID *uint) ([]models.Product, int64, error) {
	return s.productDao.GetAll(page, pageSize, categoryID)
}

func (s *ProductService) Update(id uint, categoryIDs []uint, name string, price float64, stock int, description string) (*models.Product, error) {
	product, err := s.productDao.GetByID(id)
	if err != nil {
		return nil, err
	}

	exists, err := s.productDao.AreCategoriesExist(categoryIDs)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, models.CategoryNotFoundError
	}

	product.Name = name
	product.Price = price
	product.Stock = stock
	product.Description = description

	if err := s.productDao.UpdateWithCategories(product, categoryIDs); err != nil {
		return nil, err
	}
	return product, nil
}

func (s *ProductService) Delete(id uint) error {
	return s.productDao.Delete(id)
}

func (s *ProductService) Exists(id uint) (bool, error) {
	return s.productDao.Exists(id)
}
