package router

import (
	"gin-mall/controllers"

	"github.com/gin-gonic/gin"
)

func RegisterProductRoutes(rg *gin.RouterGroup, c *controllers.ProductController) {
	products := rg.Group("/products")
	{
		products.POST("/add", c.Create)
		products.GET("", c.GetAll)
		products.GET("/:id", c.GetByID)
		products.PUT("/:id", c.Update)
		products.DELETE("/:id", c.Delete)
	}
}
