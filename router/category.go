package router

import (
	"gin-mall/controllers"

	"github.com/gin-gonic/gin"
)

func RegisterCategoryRoutes(rg *gin.RouterGroup, c *controllers.CategoryController) {
	categories := rg.Group("/categories")
	{
		categories.POST("/add", c.Create)
		categories.GET("", c.GetAll)
		categories.GET("/:id", c.GetByID)
		categories.PUT("/:id", c.Update)
		categories.DELETE("/:id", c.Delete)
	}
}
