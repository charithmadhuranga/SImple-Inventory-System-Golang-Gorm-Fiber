package handlers

import (
	"strings"

	"inventory-api/internal/database"
	"inventory-api/internal/models"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

var validate = validator.New()

type ItemCreateDTO struct {
	SKU        string  `json:"sku" validate:"required,min=2"`
	Name       string  `json:"name" validate:"required,min=2"`
	CategoryID uint    `json:"category_id" validate:"required"`
	Quantity   int     `json:"quantity" validate:"gte=0"`
	Price      float64 `json:"price" validate:"gte=0"`
}

type ItemUpdateDTO struct {
	Name       *string  `json:"name,omitempty"`
	CategoryID *uint    `json:"category_id,omitempty"`
	Quantity   *int     `json:"quantity,omitempty" validate:"omitempty,gte=0"`
	Price      *float64 `json:"price,omitempty" validate:"omitempty,gte=0"`
}

type StockAdjustDTO struct {
	Delta int `json:"delta" validate:"required,ne=0"`
}

// @Summary List items
// @Description Get items with pagination, sort, and text search (name, sku).
// @Tags Items
// @Accept json
// @Produce json
// @Param q query string false "search query"
// @Param page query int false "page number (1-based)"
// @Param page_size query int false "items per page (1-100)"
// @Param sort query string false "sort by (name, sku, price, quantity, created_at) e.g. -price for desc"
// @Success 200 {object} map[string]interface{}
// @Router /items [get]
func GetItems(c *fiber.Ctx) error {
	q := strings.TrimSpace(c.Query("q", ""))
	page := c.QueryInt("page", 1)
	size := c.QueryInt("page_size", 20)
	if size <= 0 || size > 100 {
		size = 20
	}
	offset := (page - 1) * size

	sort := c.Query("sort", "created_at")
	order := "asc"
	if strings.HasPrefix(sort, "-") {
		order = "desc"
		sort = strings.TrimPrefix(sort, "-")
	}

	allowed := map[string]bool{
		"name": true, "sku": true, "price": true, "quantity": true, "created_at": true,
	}
	if !allowed[sort] {
		sort = "created_at"
	}
	orderBy := sort + " " + order

	db := database.DB.Model(&models.Item{}).Preload("Category")
	if q != "" {
		qLike := "%" + q + "%"
		db = db.Where("name LIKE ? OR sku LIKE ?", qLike, qLike)
	}

	var items []models.Item
	var total int64
	db.Count(&total)
	if err := db.Order(orderBy).Limit(size).Offset(offset).Find(&items).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(fiber.Map{
		"data":       items,
		"pagination": fiber.Map{"page": page, "page_size": size, "total": total},
	})
}

// @Summary Get item by ID
// @Tags Items
// @Produce json
// @Param id path int true "Item ID"
// @Success 200 {object} models.Item
// @Failure 404 {object} map[string]string
// @Router /items/{id} [get]
func GetItem(c *fiber.Ctx) error {
	id := c.Params("id")
	var item models.Item
	if err := database.DB.Preload("Category").First(&item, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fiber.NewError(fiber.StatusNotFound, "item not found")
		}
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(item)
}

// @Summary Create item
// @Tags Items
// @Accept json
// @Produce json
// @Param payload body ItemCreateDTO true "Item"
// @Success 201 {object} models.Item
// @Failure 400 {object} map[string]string
// @Router /items [post]
func CreateItem(c *fiber.Ctx) error {
	var dto ItemCreateDTO
	if err := c.BodyParser(&dto); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	if err := validate.Struct(dto); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	item := models.Item{
		SKU:        dto.SKU,
		Name:       dto.Name,
		CategoryID: dto.CategoryID,
		Quantity:   dto.Quantity,
		Price:      dto.Price,
	}
	if err := database.DB.Create(&item).Error; err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	if err := database.DB.Preload("Category").First(&item, item.ID).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.Status(fiber.StatusCreated).JSON(item)
}

// @Summary Update item
// @Tags Items
// @Accept json
// @Produce json
// @Param id path int true "Item ID"
// @Param payload body ItemUpdateDTO true "Update fields"
// @Success 200 {object} models.Item
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /items/{id} [patch]
func UpdateItem(c *fiber.Ctx) error {
	id := c.Params("id")
	var item models.Item
	if err := database.DB.First(&item, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fiber.NewError(fiber.StatusNotFound, "item not found")
		}
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	var dto ItemUpdateDTO
	if err := c.BodyParser(&dto); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	if err := validate.Struct(dto); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	if dto.Name != nil {
		item.Name = *dto.Name
	}
	if dto.CategoryID != nil {
		item.CategoryID = *dto.CategoryID
	}
	if dto.Quantity != nil {
		item.Quantity = *dto.Quantity
	}
	if dto.Price != nil {
		item.Price = *dto.Price
	}

	if err := database.DB.Save(&item).Error; err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	if err := database.DB.Preload("Category").First(&item, item.ID).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(item)
}

// @Summary Delete item
// @Tags Items
// @Param id path int true "Item ID"
// @Success 204 "No Content"
// @Failure 404 {object} map[string]string
// @Router /items/{id} [delete]
func DeleteItem(c *fiber.Ctx) error {
	id := c.Params("id")
	res := database.DB.Delete(&models.Item{}, id)
	if res.Error != nil {
		return fiber.NewError(fiber.StatusInternalServerError, res.Error.Error())
	}
	if res.RowsAffected == 0 {
		return fiber.NewError(fiber.StatusNotFound, "item not found")
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// @Summary Adjust stock quantity
// @Description Increment or decrement item quantity by delta (positive or negative).
// @Tags Items
// @Accept json
// @Produce json
// @Param id path int true "Item ID"
// @Param payload body StockAdjustDTO true "Stock delta"
// @Success 200 {object} models.Item
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /items/{id}/stock [post]
func AdjustStock(c *fiber.Ctx) error {
	id := c.Params("id")
	var item models.Item
	if err := database.DB.First(&item, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fiber.NewError(fiber.StatusNotFound, "item not found")
		}
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	var dto StockAdjustDTO
	if err := c.BodyParser(&dto); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	if err := validate.Struct(dto); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	newQty := item.Quantity + dto.Delta
	if newQty < 0 {
		return fiber.NewError(fiber.StatusBadRequest, "resulting quantity cannot be negative")
	}
	item.Quantity = newQty

	if err := database.DB.Save(&item).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(item)
}
