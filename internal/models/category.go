package models

import "gorm.io/gorm"

type Category struct {
	gorm.Model `swaggerignore:"true"`
	Name       string `json:"name" gorm:"uniqueIndex;size:100;not null"`
}
