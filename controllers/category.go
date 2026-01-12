package controllers

import (
	"gin-mall/services"
	"gin-mall/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

type CategoryController struct {
	categoryService *services.CategoryService
}

type CreateCategoryRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
}

func NewCategoryController(categoryService *services.CategoryService) *CategoryController {
	return &CategoryController{categoryService: categoryService}
}

// Create godoc
// @Summary      Create a new category
// @Description  Create a new category with name and description
// @Tags         categories
// @Accept       json
// @Produce      json
// @Param        request body CreateCategoryRequest true "Category info"
// @Success      200  {object}  models.Category
// @Failure      400  {object}  utils.Response
// @Failure      500  {object}  utils.Response
// @Router       /categories/add [post]
func (c *CategoryController) Create(ctx *gin.Context) {
	var req CreateCategoryRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(ctx, err.Error())
		return
	}

	category, err := c.categoryService.Create(req.Name, req.Description)
	if err != nil {
		utils.InternalServerError(ctx, err.Error())
		return
	}

	utils.Success(ctx, category)
}

// GetAll godoc
// @Summary      Get all categories
// @Description  Get a list of all categories
// @Tags         categories
// @Accept       json
// @Produce      json
// @Success      200  {array}   models.Category
// @Failure      500  {object}  utils.Response
// @Router       /categories [get]
func (c *CategoryController) GetAll(ctx *gin.Context) {
	categories, err := c.categoryService.GetAll()
	if err != nil {
		utils.InternalServerError(ctx, err.Error())
		return
	}

	utils.Success(ctx, categories)
}

// GetByID godoc
// @Summary      Get a category by ID
// @Description  Get details of a specific category
// @Tags         categories
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "Category ID"
// @Success      200  {object}  models.Category
// @Failure      400  {object}  utils.Response
// @Failure      404  {object}  utils.Response
// @Router       /categories/{id} [get]
func (c *CategoryController) GetByID(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.BadRequest(ctx, "invalid id")
		return
	}

	category, err := c.categoryService.GetByID(uint(id))
	if err != nil {
		utils.NotFound(ctx, "category not found")
		return
	}

	utils.Success(ctx, category)
}

type UpdateCategoryRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
}

// Update godoc
// @Summary      Update a category
// @Description  Update a category's name and description
// @Tags         categories
// @Accept       json
// @Produce      json
// @Param        id       path      int                    true  "Category ID"
// @Param        request  body      UpdateCategoryRequest  true  "Category info"
// @Success      200      {object}  models.Category
// @Failure      400      {object}  utils.Response
// @Failure      500      {object}  utils.Response
// @Router       /categories/{id} [put]
func (c *CategoryController) Update(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.BadRequest(ctx, "invalid id")
		return
	}

	var req UpdateCategoryRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(ctx, err.Error())
		return
	}

	category, err := c.categoryService.Update(uint(id), req.Name, req.Description)
	if err != nil {
		utils.InternalServerError(ctx, err.Error())
		return
	}

	utils.Success(ctx, category)
}

// Delete godoc
// @Summary      Delete a category
// @Description  Delete a category by ID
// @Tags         categories
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "Category ID"
// @Success      200  {object}  utils.Response
// @Failure      400  {object}  utils.Response
// @Failure      500  {object}  utils.Response
// @Router       /categories/{id} [delete]
func (c *CategoryController) Delete(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils.BadRequest(ctx, "invalid id")
		return
	}

	err = c.categoryService.Delete(uint(id))
	if err != nil {
		utils.InternalServerError(ctx, err.Error())
		return
	}

	utils.SuccessWithMessage[any](ctx, "category deleted successfully", nil)
}
