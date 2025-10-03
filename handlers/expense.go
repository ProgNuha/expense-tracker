package handlers

import (
	"expense-tracker-api/database"
	"expense-tracker-api/models"
	"time"

	"github.com/gin-gonic/gin"
)

type CreateExpenseRequest struct {
	CategoryID  uint    `json:"category_id" binding:"required"`
	Amount      float64 `json:"amount" binding:"required,gt=0"`
	Description string  `json:"description"`
	Date        string  `json:"date" binding:"required"` // Format: 2006-01-02
}

type UpdateExpenseRequest struct {
	CategoryID  uint    `json:"category_id"`
	Amount      float64 `json:"amount" binding:"gt=0"`
	Description string  `json:"description"`
	Date        string  `json:"date"` // Format: 2006-01-02
}

// CreateExpense creates a new expense
func CreateExpense(c *gin.Context) {
	var req CreateExpenseRequest

	// Validate request body
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	// Get user ID from context with proper error handling
	userIDInterface, exists := c.Get("user_id")
	if !exists {
		c.JSON(401, gin.H{"error": "Unauthorized - user_id not found in context"})
		return
	}

	userID, ok := userIDInterface.(uint)
	if !ok {
		c.JSON(500, gin.H{"error": "Invalid user_id type"})
		return
	}

	// Parse date
	expenseDate, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid date format. Use YYYY-MM-DD"})
		return
	}

	// Check if category exists
	var category models.Category
	if err := database.DB.First(&category, req.CategoryID).Error; err != nil {
		c.JSON(404, gin.H{"error": "Category not found"})
		return
	}

	// Create expense
	expense := models.Expense{
		UserID:      userID,
		CategoryID:  req.CategoryID,
		Amount:      req.Amount,
		Description: req.Description,
		Date:        expenseDate,
	}

	if err := database.DB.Create(&expense).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to create expense"})
		return
	}

	// Load category relation
	database.DB.Preload("Category").First(&expense, expense.ID)

	c.JSON(201, expense)
}

// GetExpenses returns all expenses for the authenticated user
func GetExpenses(c *gin.Context) {
	// Get user ID from context
	userID, _ := c.Get("user_id")

	// Get query parameters for filtering
	categoryID := c.Query("category_id")
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")

	// Build query
	query := database.DB.Where("user_id = ?", userID)

	// Filter by category if provided
	if categoryID != "" {
		query = query.Where("category_id = ?", categoryID)
	}

	// Filter by date range if provided
	if startDate != "" {
		query = query.Where("date >= ?", startDate)
	}
	if endDate != "" {
		query = query.Where("date <= ?", endDate)
	}

	// Get expenses with category
	var expenses []models.Expense
	if err := query.Preload("Category").Order("date DESC").Find(&expenses).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to fetch expenses"})
		return
	}

	c.JSON(200, expenses)
}

// GetExpenseByID returns a single expense by ID
func GetExpenseByID(c *gin.Context) {
	// Get user ID from context
	userID, _ := c.Get("user_id")

	// Get expense ID from URL
	expenseID := c.Param("id")

	// Find expense
	var expense models.Expense
	if err := database.DB.Where("id = ? AND user_id = ?", expenseID, userID).
		Preload("Category").
		First(&expense).Error; err != nil {
		c.JSON(404, gin.H{"error": "Expense not found"})
		return
	}

	c.JSON(200, expense)
}

// UpdateExpense updates an existing expense
func UpdateExpense(c *gin.Context) {
	var req UpdateExpenseRequest

	// Validate request body
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	// Get user ID from context
	userID, _ := c.Get("user_id")

	// Get expense ID from URL
	expenseID := c.Param("id")

	// Find expense
	var expense models.Expense
	if err := database.DB.Where("id = ? AND user_id = ?", expenseID, userID).
		First(&expense).Error; err != nil {
		c.JSON(404, gin.H{"error": "Expense not found"})
		return
	}

	// Update fields if provided
	if req.CategoryID != 0 {
		// Check if category exists
		var category models.Category
		if err := database.DB.First(&category, req.CategoryID).Error; err != nil {
			c.JSON(404, gin.H{"error": "Category not found"})
			return
		}
		expense.CategoryID = req.CategoryID
	}

	if req.Amount != 0 {
		expense.Amount = req.Amount
	}

	if req.Description != "" {
		expense.Description = req.Description
	}

	if req.Date != "" {
		expenseDate, err := time.Parse("2006-01-02", req.Date)
		if err != nil {
			c.JSON(400, gin.H{"error": "Invalid date format. Use YYYY-MM-DD"})
			return
		}
		expense.Date = expenseDate
	}

	// Save updates
	if err := database.DB.Save(&expense).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to update expense"})
		return
	}

	// Load category relation
	database.DB.Preload("Category").First(&expense, expense.ID)

	c.JSON(200, expense)
}

// DeleteExpense deletes an expense (soft delete)
func DeleteExpense(c *gin.Context) {
	// Get user ID from context
	userID, _ := c.Get("user_id")

	// Get expense ID from URL
	expenseID := c.Param("id")

	// Find expense
	var expense models.Expense
	if err := database.DB.Where("id = ? AND user_id = ?", expenseID, userID).
		First(&expense).Error; err != nil {
		c.JSON(404, gin.H{"error": "Expense not found"})
		return
	}

	// Delete expense (soft delete)
	if err := database.DB.Delete(&expense).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to delete expense"})
		return
	}

	c.JSON(200, gin.H{"message": "Expense deleted successfully"})
}

// GetCategories returns all available categories
func GetCategories(c *gin.Context) {
	var categories []models.Category
	if err := database.DB.Find(&categories).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to fetch categories"})
		return
	}

	c.JSON(200, categories)
}
