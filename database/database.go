package database

import (
	"fmt"
	"gin-mall/config"
	"gin-mall/models"
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func InitDB() {
	cfg := config.GetConfig()
	config.PrintConfig(cfg)

	dsn := cfg.GetDSN()

	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})

	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	log.Println("Database connection established successfully")

	sqlDB, err := DB.DB()
	if err != nil {
		log.Fatalf("Failed to get database instance: %v", err)
	}

	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)

	if err := AutoMigrate(); err != nil {
		log.Fatalf("Failed to auto migrate: %v", err)
	}

	log.Println("Database auto migration completed")
}

func AutoMigrate() error {
	if err := DB.AutoMigrate(
		&models.Category{},
		&models.Product{},
	); err != nil {
		return err
	}

	// 检查并删除 products 表中的 category_id 字段（如果存在）
	// 因为我们已经迁移到了多对多关系，不再需要在 products 表中保留 category_id
	if DB.Migrator().HasColumn(&models.Product{}, "category_id") {
		log.Println("Dropping legacy column 'category_id' from 'products' table...")

		// 尝试删除可能存在的外键约束
		// GORM 默认的外键命名规则或者之前的迁移可能创建了不同的外键名
		// 根据报错 Error 1828: needed in a foreign key constraint 'fk_categories_products'
		constraints := []string{"fk_categories_products", "fk_products_category", "fk_products_categories"}
		for _, constraint := range constraints {
			if DB.Migrator().HasConstraint(&models.Product{}, constraint) {
				log.Printf("Dropping constraint '%s'...", constraint)
				if err := DB.Migrator().DropConstraint(&models.Product{}, constraint); err != nil {
					log.Printf("Warning: failed to drop constraint '%s': %v", constraint, err)
				}
			}
		}

		if err := DB.Migrator().DropColumn(&models.Product{}, "category_id"); err != nil {
			return fmt.Errorf("failed to drop category_id column: %v", err)
		}
		log.Println("Legacy column 'category_id' dropped successfully")
	}

	return nil
}

func GetDB() *gorm.DB {
	if DB == nil {
		panic(fmt.Errorf("database not initialized"))
	}
	return DB
}
