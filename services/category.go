package services

import (
	"gin-mall/dao"
	"gin-mall/models"
)

type CategoryService struct {
	categoryDao *dao.CategoryDao
}

func NewCategoryService(categoryDao *dao.CategoryDao) *CategoryService {
	return &CategoryService{categoryDao: categoryDao}
}

func (s *CategoryService) Create(name, description string) (*models.Category, error) {
	category := &models.Category{
		Name:        name,
		Description: description,
	}
	if err := s.categoryDao.Create(category); err != nil {
		return nil, err
	}
	return category, nil
}

func (s *CategoryService) GetByID(id uint) (*models.Category, error) {
	return s.categoryDao.GetByID(id)
}

func (s *CategoryService) GetAll() ([]models.Category, error) {
	return s.categoryDao.GetAll()
}

func (s *CategoryService) Update(id uint, name, description string) (*models.Category, error) {
	category, err := s.categoryDao.GetByID(id)
	if err != nil {
		return nil, err
	}

	category.Name = name
	category.Description = description

	if err := s.categoryDao.Update(category); err != nil {
		return nil, err
	}
	return category, nil
}

func (s *CategoryService) Delete(id uint) error {
	return s.categoryDao.Delete(id)
}

func (s *CategoryService) Exists(id uint) (bool, error) {
	return s.categoryDao.Exists(id)
}
