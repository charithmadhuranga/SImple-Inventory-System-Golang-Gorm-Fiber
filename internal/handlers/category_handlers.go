package handlers

import (
	"inventory-api/internal/database"
	"inventory-api/internal/models"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type CategoryDTO struct {
	Name string `json:"name" validate:"required,min=2"`
}

// @Summary List categories
// @Tags Categories
// @Produce json
// @Success 200 {array} models.Category
// @Router /categories [get]
func GetCategories(c *fiber.Ctx) error {
	var cats []models.Category
	if err := database.DB.Order("name asc").Find(&cats).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(cats)
}

// @Summary Create category
// @Tags Categories
// @Accept json
// @Produce json
// @Param payload body CategoryDTO true "Category"
// @Success 201 {object} models.Category
// @Failure 400 {object} map[string]string
// @Router /categories [post]
func CreateCategory(c *fiber.Ctx) error {
	var dto CategoryDTO
	if err := c.BodyParser(&dto); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	if err := validator.New().Struct(dto); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	cat := models.Category{Name: dto.Name}
	if err := database.DB.Create(&cat).Error; err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.Status(fiber.StatusCreated).JSON(cat)
}

// @Summary Delete category
// @Tags Categories
// @Param id path int true "Category ID"
// @Success 204 "No Content"
// @Failure 404 {object} map[string]string
// @Router /categories/{id} [delete]
func DeleteCategory(c *fiber.Ctx) error {
	id := c.Params("id")
	res := database.DB.Delete(&models.Category{}, id)
	if res.Error != nil {
		return fiber.NewError(fiber.StatusInternalServerError, res.Error.Error())
	}
	if res.RowsAffected == 0 {
		return fiber.NewError(fiber.StatusNotFound, "category not found")
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// @Summary Get category
// @Tags Categories
// @Produce json
// @Param id path int true "Category ID"
// @Success 200 {object} models.Category
// @Failure 404 {object} map[string]string
// @Router /categories/{id} [get]
func GetCategory(c *fiber.Ctx) error {
	id := c.Params("id")
	var cat models.Category
	if err := database.DB.First(&cat, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fiber.NewError(fiber.StatusNotFound, "category not found")
		}
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(cat)
}
