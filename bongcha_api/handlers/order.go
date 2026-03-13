package handlers

import (
	"BongCha/config"
	"BongCha/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

type OrderItemInput struct {
	ProductID uint `json:"product_id" binding:"required"`
	Quantity  int  `json:"quantity" binding:"required"`
}

type CreateOrderInput struct {
	Items []OrderItemInput `json:"items" binding:"required"`
}

func CreateOrder(c *gin.Context) {
	var input CreateOrderInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"Error": err.Error()})
		return
	}

	userID := uint(c.MustGet("user_id").(float64))

	totalPrice := 0
	var orderItems []models.OrderItem

	for _, item := range input.Items {
		var product models.Product
		if err := config.DB.First(&product, item.ProductID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"Error": "Product not found!"})
			return
		}

		// CHECKING STOCK
		if product.Stock < item.Quantity {
			c.JSON(http.StatusBadRequest, gin.H{
				"Error": "Stock " + product.Name + " out of amount",
			})
			return
		}

		// DECREASING STOCK
		product.Stock -= item.Quantity
		config.DB.Save(&product)

		// CALCULATE ITEM PRICE
		itemPrice := product.Price * item.Quantity
		totalPrice += itemPrice

		orderItems = append(orderItems, models.OrderItem{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
			Price:     itemPrice,
		})
	}

	// CREATE ORDER
	order := models.Order{
		UserID:     userID,
		TotalPrice: totalPrice,
		Status:     "Pending",
		Items:      orderItems,
	}

	config.DB.Create(&order)

	// LOAD RELATION FOR RESPONSE
	config.DB.Preload("Items.Product").First(&order, order.ID)

	c.JSON(http.StatusCreated, gin.H{
		"Message": "Successfully create order! 🍵",
		"Data":    order,
	})
}

// GET ALL ORDER DATA
func GetOrders(c *gin.Context) {
	userID := uint(c.MustGet("user_id").(float64))

	var orders []models.Order
	config.DB.Where("user_id = ?", userID).Preload("Items.Product").Order("id asc").Find(&orders)

	c.JSON(http.StatusOK, gin.H{
		"Message": "Your order history 🍵",
		"Data":    orders,
	})
}

// GET ORDER DATA BY ID
func GetOrderByID(c *gin.Context) {
	userID := uint(c.MustGet("user_id").(float64))

	var order models.Order
	if err := config.DB.Where("id = ? AND user_id = ?", c.Param("id"), userID).Preload("Items.Product").First(&order).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"Error": "Order not found!"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"Data": order})
}
