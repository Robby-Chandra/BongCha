package models

import "gorm.io/gorm"

type Product struct {
	gorm.Model

	Name        string `json:"name" gorm:"not null"`
	Description string `json:"description"`
	Price       int    `json:"price" gorm:"not null"`
	Stock       int    `json:"stock" gorm:"not null;default:0"`
	ImageURL    string `json:"imageurl"`
}
