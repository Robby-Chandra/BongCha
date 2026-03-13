package models

import "gorm.io/gorm"

type Order struct {
	gorm.Model

	UserID     uint        `json:"user_id" gorm:"not null"`
	User       User        `json:"user" gorm:"foreignKey:UserID"`
	TotalPrice int         `json:"total_price" gorm:"not null"`
	Status     string      `json:"status" gorm:"default:'pending'"`
	Items      []OrderItem `json:"items,omiempty" gorm:"foreignKey:OrderID"`
}

type OrderItem struct {
	gorm.Model

	OrderID   uint    `json:"order_id" gorm:"not null"`
	ProductID uint    `json:"product_id" gorm:"not null"`
	Product   Product `json:"product,omiempty" gorm:"foreignKey:ProductID"`
	Quantity  int     `json:"quantity" gorm:"not null"`
	Price     int     `json:"price" gorm:"not null"`
}
