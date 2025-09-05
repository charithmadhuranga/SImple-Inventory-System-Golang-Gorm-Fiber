package models

import "gorm.io/gorm"

type Item struct {
	gorm.Model `swaggerignore:"true"`
	SKU        string   `json:"sku" gorm:"uniqueIndex;size:64;not null"`
	Name       string   `json:"name" gorm:"size:150;not null"`
	CategoryID uint     `json:"category_id"`
	Category   Category `json:"category" gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
	Quantity   int      `json:"quantity" gorm:"default:0;not null"`
	Price      float64  `json:"price" gorm:"not null"`
}
