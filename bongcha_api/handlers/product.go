package handlers

import (
	"BongCha/config"
	"BongCha/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

type CreateProductInput struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	Price       int    `json:"price" binding:"required"`
	Stock       int    `json:"stock" binding:"required"`
	ImageURL    string `json:"image_url"`
}

type UpdateProductInput struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Price       int    `json:"price"`
	Stock       int    `json:"stock"`
	ImageURL    string `json:"image_url"`
}

// GET ALL PRODUCT DATA
func GetProducts(c *gin.Context) {
	var products []models.Product
	config.DB.Order("id asc").Find(&products)
	c.JSON(http.StatusOK, gin.H{
		"Message": "BongCha 🍵 Products",
		"Data":    products,
	})
}

// GET PRODUCT DATA BY ID
func GetProductById(c *gin.Context) {
	var product models.Product
	if err := config.DB.First(&product, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"Error": "Product not found!"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"Data": product})
}

// CREATE NEW PRODUCT
func CreateProduct(c *gin.Context) {
	var input CreateProductInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"Error": err.Error()})
		return
	}

	product := models.Product{
		Name:        input.Name,
		Description: input.Description,
		Price:       input.Price,
		Stock:       input.Stock,
		ImageURL:    input.ImageURL,
	}

	config.DB.Create(&product)
	c.JSON(http.StatusCreated, gin.H{
		"Message": "Successfully create new product!",
		"Data":    product,
	})
}

// UPDATE PRODUCT BY ID
func UpdateProduct(c *gin.Context) {
	var product models.Product
	if err := config.DB.First(&product, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"Error": "Product not found!"})
		return
	}

	var input UpdateProductInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"Error": err.Error()})
		return
	}

	if input.Name != "" {
		product.Name = input.Name
	}
	if input.Description != "" {
		product.Description = input.Description
	}
	if input.Price != 0 {
		product.Price = input.Price
	}
	if input.Stock != 0 {
		product.Stock = input.Stock
	}
	if input.ImageURL != "" {
		product.ImageURL = input.ImageURL
	}

	config.DB.Save(&product)
	c.JSON(http.StatusOK, gin.H{
		"Message": "Successfully update product!",
		"Data":    product,
	})
}

// DELETE PRODUCT BY ID
func DeleteProduct(c *gin.Context) {
	var product models.Product
	if err := config.DB.First(&product, c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"Error": "Product not found!"})
		return
	}

	config.DB.Delete(&product)
	c.JSON(http.StatusOK, gin.H{"Message": "Successfully delete product"})
}
