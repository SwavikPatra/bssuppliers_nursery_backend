package handlers

import (
"log"
"net/http"
"strings"
"github.com/gin-gonic/gin"
"bssuppliers_nursery/models"
"bssuppliers_nursery/config"
)

// CreateTagHandler handles POST /tags
func CreateTagHandler(c *gin.Context) {
var tag models.Tag
if err := c.ShouldBindJSON(&tag); err != nil {
log.Printf("JSON binding error: %v", err)
c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
return
}

log.Printf("Received tag data - Tag: '%s', Details: '%s'", tag.Tag, tag.Details)

// Validate required fields
if strings.TrimSpace(tag.Tag) == "" {
log.Printf("Validation failed: tag field is empty after trimming")
c.JSON(http.StatusBadRequest, gin.H{"error": "tag field is required and cannot be empty"})
return
}

// Trim whitespace
tag.Tag = strings.TrimSpace(tag.Tag)
tag.Details = strings.TrimSpace(tag.Details)

log.Printf("After trimming - Tag: '%s', Details: '%s'", tag.Tag, tag.Details)

if err := config.DB.Create(&tag).Error; err != nil {
log.Printf("Database error creating tag: %v", err)
c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
return
}
log.Printf("Tag created successfully with ID: %s", tag.ID)
c.JSON(http.StatusCreated, tag)
}

// GetTagsHandler handles GET /tags
func GetTagsHandler(c *gin.Context) {
var tags []models.Tag
if err := config.DB.Find(&tags).Error; err != nil {
log.Printf("Database error fetching tags: %v", err)
c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
return
}
log.Printf("Found %d tags", len(tags))
c.JSON(http.StatusOK, tags)
}

// GetTagHandler handles GET /tags/:id
func GetTagHandler(c *gin.Context) {
var tag models.Tag
id := c.Param("id")
log.Printf("Fetching tag with ID: %s", id)
if err := config.DB.First(&tag, "id = ?", id).Error; err != nil {
log.Printf("Tag not found: %v", err)
c.JSON(http.StatusNotFound, gin.H{"error": "Tag not found"})
return
}
c.JSON(http.StatusOK, tag)
}

// DeleteTagHandler handles DELETE /tags/:id
func DeleteTagHandler(c *gin.Context) {
id := c.Param("id")
log.Printf("Deleting tag with ID: %s", id)
if err := config.DB.Delete(&models.Tag{}, "id = ?", id).Error; err != nil {
log.Printf("Database error deleting tag: %v", err)
c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
return
}
log.Printf("Tag deleted successfully: %s", id)
c.JSON(http.StatusOK, gin.H{"message": "Tag deleted"})
}
