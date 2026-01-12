package controllers

import (
	"gin-mall/models"
	"gin-mall/services"
	"gin-mall/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ProductController struct {
	productService *services.ProductService
}

func NewProductController(productService *services.ProductService) *ProductController {
	return &ProductController{productService: productService}
}

type CreateProductRequest struct {
	CategoryIDs []uint  `json:"category_ids" binding:"required"`
	Name        string  `json:"name" binding:"required"`
	Price       float64 `json:"price" binding:"required"`
	Stock       int     `json:"stock"`
	Description string  `json:"description"`
}

// Create godoc
// @Summary      Create a new product
// @Description  Create a new product with category, name, price, etc.
// @Tags         products
// @Accept       json
// @Produce      json
// @Param        request body CreateProductRequest true "Product info"
// @Success      200  {object}  models.Product
// @Failure      400  {object}  utils.Response
// @Failure      500  {object}  utils.Response
// @Router       /products/add [post]
func (c *ProductController) Create(ctx *gin.Context) {
	var req CreateProductRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(ctx, err.Error())
		return
	}

	product, err := c.productService.Create(req.CategoryIDs, req.Name, req.Price, req.Stock, req.Description)
	if err != nil {
		if err == models.CategoryNotFoundError {
			utils.BadRequest(ctx, err.Error())
		} else {
			utils.InternalServerError(ctx, err.Error())
		}
		return
	}

	utils.Success(ctx, product)
}

// GetAll godoc
// @Summary      Get all products
// @Description  Get a list of products with pagination and optional filtering
// @Tags         products
// @Accept       json
// @Produce      json
// @Param        page         query     int     false  "Page number"
// @Param        page_size    query     int     false  "Page size"
// @Param        category_id  query     int     false  "Filter by Category ID"
// @Success      200          {object}  map[string]interface{}
// @Failure      500          {object}  utils.Response
// @Router       /products [get]
func (c *ProductController) GetAll(ctx *gin.Context) {
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(ctx.DefaultQuery("page_size", "10"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}

	var categoryID *uint
	if catIDStr := ctx.Query("category_id"); catIDStr != "" {
		if id, err := strconv.ParseUint(catIDStr, 10, 32); err == nil {
			uid := uint(id)
			categoryID = &uid
		}
	}

	products, total, err := c.productService.GetAll(page, pageSize, categoryID)
	if err != nil {
		utils.InternalServerError(ctx, err.Error())
		return
	}

	utils.Success(ctx, gin.H{
		"list":      products,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// GetByID godoc
// @Summary      Get a product by ID
// @Description  Get details of a specific product
// @Tags         products
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "Product ID"
// @Success      200  {object}  models.Product
// @Failure      400  {object}  utils.Response
// @Failure      404  {object}  utils.Response
// @Router       /products/{id} [get]
func (c *ProductController) GetByID(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.BadRequest(ctx, "invalid id")
		return
	}

	product, err := c.productService.GetByID(uint(id))
	if err != nil {
		utils.NotFound(ctx, "product not found")
		return
	}

	utils.Success(ctx, product)
}

type UpdateProductRequest struct {
	CategoryIDs []uint  `json:"category_ids" binding:"required"`
	Name        string  `json:"name" binding:"required"`
	Price       float64 `json:"price" binding:"required"`
	Stock       int     `json:"stock"`
	Description string  `json:"description"`
}

// Update godoc
// @Summary      Update a product
// @Description  Update a product's details
// @Tags         products
// @Accept       json
// @Produce      json
// @Param        id       path      int                   true  "Product ID"
// @Param        request  body      UpdateProductRequest  true  "Product info"
// @Success      200      {object}  models.Product
// @Failure      400      {object}  utils.Response
// @Failure      500      {object}  utils.Response
// @Router       /products/{id} [put]
func (c *ProductController) Update(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.BadRequest(ctx, "invalid id")
		return
	}

	var req UpdateProductRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(ctx, err.Error())
		return
	}

	product, err := c.productService.Update(uint(id), req.CategoryIDs, req.Name, req.Price, req.Stock, req.Description)
	if err != nil {
		if err == models.CategoryNotFoundError {
			utils.BadRequest(ctx, err.Error())
		} else {
			utils.InternalServerError(ctx, err.Error())
		}
		return
	}

	utils.Success(ctx, product)
}

// Delete godoc
// @Summary      Delete a product
// @Description  Delete a product by ID
// @Tags         products
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "Product ID"
// @Success      200  {object}  utils.Response
// @Failure      400  {object}  utils.Response
// @Failure      500  {object}  utils.Response
// @Router       /products/{id} [delete]
func (c *ProductController) Delete(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.BadRequest(ctx, "invalid id")
		return
	}

	err = c.productService.Delete(uint(id))
	if err != nil {
		utils.InternalServerError(ctx, err.Error())
		return
	}

	utils.SuccessWithMessage[any](ctx, "product deleted successfully", nil)
}
