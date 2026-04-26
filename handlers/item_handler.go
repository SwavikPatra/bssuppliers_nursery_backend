package handlers

import (
	"bssuppliers_nursery/config"
	"bssuppliers_nursery/models"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// GetItemsHandler returns all items
func GetItemsHandler(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	var items []models.Item
	if err := db.Preload("Category").Preload("Tags").Find(&items).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	// Replace image URLs with signed URLs
	for i := range items {
		if items[i].Image != "" {
			fileName := items[i].Image
			if strings.HasPrefix(items[i].Image, "http") {
				parts := strings.Split(items[i].Image, "/")
				fileName = parts[len(parts)-1]
			}
			signedURL, err := config.GenerateB2SignedURL(fileName)
			if err == nil {
				items[i].Image = signedURL
			}
		}
	}
	c.JSON(http.StatusOK, items)
}

// GetItemHandler returns a single item by ID
func GetItemHandler(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	id := c.Param("id")
	var item models.Item
	if err := db.Preload("Category").Preload("Tags").First(&item, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Item not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	// Replace image URL with signed URL
	if item.Image != "" {
		fileName := item.Image
		if strings.HasPrefix(item.Image, "http") {
			parts := strings.Split(item.Image, "/")
			fileName = parts[len(parts)-1]
		}
		signedURL, err := config.GenerateB2SignedURL(fileName)
		if err == nil {
			item.Image = signedURL
		}
	}
	c.JSON(http.StatusOK, item)
}

// CreateItemHandler creates a new item
func CreateItemHandler(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	var item models.Item
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := db.Create(&item).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	// Replace image URL with signed URL
	if item.Image != "" {
		fileName := item.Image
		if strings.HasPrefix(item.Image, "http") {
			parts := strings.Split(item.Image, "/")
			fileName = parts[len(parts)-1]
		}
		signedURL, err := config.GenerateB2SignedURL(fileName)
		if err == nil {
			item.Image = signedURL
		}
	}
	c.JSON(http.StatusCreated, item)
}

// UpdateItemHandler updates an item by ID
func UpdateItemHandler(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	id := c.Param("id")
	var item models.Item

	if err := db.First(&item, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Item not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var updateData models.Item
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := db.Model(&item).Updates(updateData).Error; err != nil {
		log.Printf("Database error updating item: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Update many-to-many tag associations explicitly
	if len(updateData.Tags) > 0 {
		if err := db.Model(&item).Association("Tags").Replace(updateData.Tags); err != nil {
			log.Printf("Database error updating item tags: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	} else {
		if err := db.Model(&item).Association("Tags").Clear(); err != nil {
			log.Printf("Database error clearing item tags: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

	if err := db.Preload("Category").Preload("Tags").First(&item, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Replace image URL with signed URL
	if item.Image != "" {
		fileName := item.Image
		if strings.HasPrefix(item.Image, "http") {
			parts := strings.Split(item.Image, "/")
			fileName = parts[len(parts)-1]
		}
		signedURL, err := config.GenerateB2SignedURL(fileName)
		if err == nil {
			item.Image = signedURL
		}
	}

	log.Printf("Item updated successfully: %s", id)
	c.JSON(http.StatusOK, item)
}

// UploadItemImageHandler handles image upload for items to Backblaze B2
func UploadItemImageHandler(c *gin.Context) {
	bucketName := os.Getenv("B2_BUCKET_NAME")
	if bucketName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "B2_BUCKET_NAME not set"})
		return
	}

	url, err := config.UploadToB2(c, bucketName, "image")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"url": url,
	})
}

// DeleteItemHandler deletes an item by ID
func DeleteItemHandler(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	id := c.Param("id")
	log.Printf("Deleting item with ID: %s", id)

	if err := db.Delete(&models.Item{}, "id = ?", id).Error; err != nil {
		log.Printf("Database error deleting item: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	log.Printf("Item deleted successfully: %s", id)
	c.JSON(http.StatusOK, gin.H{"message": "Item deleted"})
}
