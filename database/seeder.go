package database

import (
	"gin-mall/models"
	"log"

	"gorm.io/gorm"
)

func SeedDB() {
	db := GetDB()

	// AutoMigrate is usually done in InitDB, but ensuring it here doesn't hurt if we want to be safe
	// However, usually we assume tables exist.

	seedCategories(db)
	seedProducts(db)
}

func seedCategories(db *gorm.DB) {
	var count int64
	db.Model(&models.Category{}).Count(&count)
	if count > 0 {
		return // Already seeded
	}

	categories := []models.Category{
		{Name: "Electronics", Description: "Gadgets and devices"},
		{Name: "Books", Description: "Fiction and non-fiction"},
		{Name: "Clothing", Description: "Men and Women fashion"},
	}

	if err := db.Create(&categories).Error; err != nil {
		log.Printf("Failed to seed categories: %v", err)
	} else {
		log.Println("Seeded categories")
	}
}

func seedProducts(db *gorm.DB) {
	var count int64
	db.Model(&models.Product{}).Count(&count)
	if count > 0 {
		return // Already seeded
	}

	// We need category IDs, so we fetch them first
	var electronics, books models.Category
	db.Where("name = ?", "Electronics").First(&electronics)
	db.Where("name = ?", "Books").First(&books)

	if electronics.ID == 0 || books.ID == 0 {
		log.Println("Skipping product seeding: required categories not found")
		return
	}

	products := []models.Product{
		{
			Categories:  []models.Category{electronics},
			Name:        "Smartphone X",
			Price:       999.99,
			Stock:       50,
			Description: "Latest model smartphone",
		},
		{
			Categories:  []models.Category{electronics},
			Name:        "Laptop Pro",
			Price:       1499.00,
			Stock:       30,
			Description: "High performance laptop",
		},
		{
			Categories:  []models.Category{books},
			Name:        "Go Programming",
			Price:       49.99,
			Stock:       100,
			Description: "Learn Go language",
		},
	}

	if err := db.Create(&products).Error; err != nil {
		log.Printf("Failed to seed products: %v", err)
	} else {
		log.Println("Seeded products")
	}
}
