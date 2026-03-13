package main

import (
	"BongCha/config"
	"BongCha/handlers"
	"BongCha/middleware"
	"fmt"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	config.InitDB()

	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE"},
		AllowHeaders:     []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

	// PUBLIC ROUTES (NO NEED TOKEN)
	r.POST("/register", handlers.Register)
	r.POST("/login", handlers.Login)
	r.GET("/products", handlers.GetProducts)
	r.GET("/products/:id", handlers.GetProductById)

	// PROTECTED ROUTES (NEED TOKEN)
	protected := r.Group("/")
	protected.Use(middleware.AuthMiddleware())
	{

		// Auth
		protected.GET("/profile", handlers.Profile)

		// Products
		protected.POST("/products", handlers.CreateProduct)
		protected.PUT("/products/:id", handlers.UpdateProduct)
		protected.DELETE("/products/:id", handlers.DeleteProduct)

		// Orders
		protected.POST("/orders", handlers.CreateOrder)
		protected.GET("/orders", handlers.GetOrders)
		protected.GET("/orders/:id", handlers.GetOrderByID)
	}

	fmt.Println("BongCha API runs at http://localhost:8080 🍵")
	r.Run(":8080")
}
