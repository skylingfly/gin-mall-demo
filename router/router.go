package router

import (
	"gin-mall/controllers"
	"gin-mall/dao"
	"gin-mall/database"
	_ "gin-mall/docs" // Import swagger docs
	"gin-mall/middlewares"
	"gin-mall/services"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func InitRouter() *gin.Engine {
	r := gin.Default()

	// Swagger route
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// 使用 CORS 中间件
	r.Use(middlewares.Cors())

	// 初始化 DAO
	db := database.GetDB()
	categoryDao := dao.NewCategoryDao(db)
	productDao := dao.NewProductDao(db)

	// 初始化 Service
	categoryService := services.NewCategoryService(categoryDao)
	productService := services.NewProductService(productDao)

	// 初始化 Controller
	categoryController := controllers.NewCategoryController(categoryService)
	productController := controllers.NewProductController(productService)

	// API 路由组
	api := r.Group("/api")
	{
		RegisterCategoryRoutes(api, categoryController)
		RegisterProductRoutes(api, productController)
	}

	return r
}
