package models

import (
	"gorm.io/gorm"
)

type Product struct {
	gorm.Model
	Name        string     `gorm:"type:varchar(200);not null" json:"name"`
	Price       float64    `gorm:"type:decimal(10,2);not null" json:"price"`
	Stock       int        `gorm:"default:0" json:"stock"`
	Description string     `gorm:"type:text" json:"description"`
	Categories  []Category `gorm:"many2many:product_categories;" json:"categories,omitempty"`
}

func (Product) TableName() string {
	return "products"
}
