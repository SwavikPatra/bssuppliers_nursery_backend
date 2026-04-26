// catagory_handler.go
package handlers

import (
	"bssuppliers_nursery/config"
	"bssuppliers_nursery/models"
	"github.com/gin-gonic/gin"
	"log"
	"net/http"
	// "strings"
)

// CreateCategoryHandler handles POST /categories
func CreateCategoryHandler(c *gin.Context) {
	var category models.Category
	if err := c.ShouldBindJSON(&category); err != nil {
		log.Printf("JSON binding error: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	log.Printf("Received category data - Name: '%s', Description: '%s'", category.Category, category.Details)
	// Validate required fields
	if category.Category == "" {
		log.Printf("Validation failed: category field is empty")
		c.JSON(http.StatusBadRequest, gin.H{"error": "category field is required and cannot be empty"})
		return
	}

	// Trim whitespace
	// category.Category = category.Category
	// category.Details = category.Details

	// log.Printf("After trimming - Name: '%s', Description: '%s'", category.Category, category.Details)

	if err := config.DB.Create(&category).Error; err != nil {
		log.Printf("Database error creating category: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	log.Printf("Category created successfully with ID: %s", category.ID)
	c.JSON(http.StatusCreated, gin.H{
		"message":  "Category created successfully",
		"category": category,
	})
}

// GetCategoriesHandler handles GET /categories
func GetCategoriesHandler(c *gin.Context) {
	var categories []models.Category
	if err := config.DB.Find(&categories).Error; err != nil {
		log.Printf("Database error fetching categories: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, categories)
}
