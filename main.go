package main

import (
	"expense-tracker-api/database"
	"expense-tracker-api/handlers"
	"expense-tracker-api/middleware"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// Initialize database
	database.Connect()
	database.Migrate()

	// Initialize Gin router
	router := gin.Default()

	// Basic health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"message": "Expense Tracker API is running",
		})
	})

	// API v1 group
	v1 := router.Group("/api/v1")
	{
		// Auth routes
		auth := v1.Group("/auth")
		{
			auth.POST("/register", handlers.Register)
			auth.POST("/login", handlers.Login)
		}

		protected := v1.Group("")
		protected.Use(middleware.AuthMiddleware())
		{
			// User profile
			protected.GET("/profile", handlers.GetProfile)

			// Expenses routes
			protected.GET("/expenses", handlers.GetExpenses)
			protected.POST("/expenses", handlers.CreateExpense)
			protected.GET("/expenses/:id", handlers.GetExpenseByID)
			protected.PUT("/expenses/:id", handlers.UpdateExpense)
			protected.DELETE("/expenses/:id", handlers.DeleteExpense)

			// Categories
			protected.GET("/categories", handlers.GetCategories)
		}

	}

	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
