package handlers

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"bssuppliers_nursery/config"
	"bssuppliers_nursery/models"
	"bssuppliers_nursery/repository"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/lib/pq"
)

// UploadImageHandler handles image upload to Backblaze B2 for blogs
func UploadImageHandler(c *gin.Context) {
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

// CreateBlogHandler creates a new blog post with image upload support
func CreateBlogHandler(c *gin.Context) {
	userIDInterface, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var userUUID uuid.UUID
	switch v := userIDInterface.(type) {
	case uuid.UUID:
		userUUID = v
	case string:
		var err error
		userUUID, err = uuid.Parse(v)
		if err != nil {
			log.Printf("UUID parse error: %v for input: %v", err, v)
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Parse error: %v", err)})
			return
		}
	default:
		log.Printf("Invalid user ID type: %T value: %v", userIDInterface, userIDInterface)
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Invalid user ID type: %T", userIDInterface)})
		return
	}

	log.Printf("Parsed user UUID: %s", userUUID.String())

	// Parse multipart form (max 10MB)
	if err := c.Request.ParseMultipartForm(10 << 20); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse form: " + err.Error()})
		return
	}

	title := c.PostForm("title")
	if title == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "title is required"})
		return
	}

	content := c.PostForm("content")
	if content == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "content is required"})
		return
	}

	status := c.PostForm("status")
	if status == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "status is required"})
		return
	}

	bucketName := os.Getenv("B2_BUCKET_NAME")
	if bucketName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "B2_BUCKET_NAME not set"})
		return
	}

	// Handle multiple images
	imageURLs := []string{}
	files := c.Request.MultipartForm.File["images"]
	for _, fileHeader := range files {
		url, err := config.UploadFileHeaderToB2(fileHeader, bucketName)
		if err != nil {
			log.Printf("Failed to upload %s: %v", fileHeader.Filename, err)
			continue
		}
		imageURLs = append(imageURLs, url)
	}

	blog := models.Blog{
		ID:        uuid.New(),
		UserID:    userUUID,
		Title:     title,
		Content:   content,
		ImageURLs: pq.StringArray(imageURLs),
		Status:    models.BlogStatus(status),
	}

	blogRepo := repository.NewBlogRepository(config.DB)
	if err := blogRepo.Create(&blog); err != nil {
		log.Printf("Repository Error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Blog created successfully with images",
		"blog":    blog,
	})
}

// GetBlogsHandler returns blogs with optional status, limit, and offset filters
func GetBlogsHandler(c *gin.Context) {
	status := c.Query("status")

	limit := 0
	if limitStr := c.Query("limit"); limitStr != "" {
		parsedLimit, err := strconv.Atoi(limitStr)
		if err != nil || parsedLimit < 1 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "limit must be a positive integer"})
			return
		}
		limit = parsedLimit
	}

	offset := 0
	if offsetStr := c.Query("offset"); offsetStr != "" {
		parsedOffset, err := strconv.Atoi(offsetStr)
		if err != nil || parsedOffset < 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "offset must be a non-negative integer"})
			return
		}
		offset = parsedOffset
	}

	blogRepo := repository.NewBlogRepository(config.DB)
	blogs, err := blogRepo.List(status, limit, offset)
	if err != nil {
		log.Printf("Repository Error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch blogs"})
		return
	}

	// Replace image_urls with signed URLs
	for i := range blogs {
		for j, img := range blogs[i].ImageURLs {
			fileName := img
			if strings.HasPrefix(img, "http") {
				parts := strings.Split(img, "/")
				fileName = parts[len(parts)-1]
			}
			signedURL, err := config.GenerateB2SignedURL(fileName)
			if err == nil {
				blogs[i].ImageURLs[j] = signedURL
			}
		}
	}
	c.JSON(http.StatusOK, gin.H{
		"blogs": blogs,
		"count": len(blogs),
	})
}

// DeleteBlogHandler deletes a blog post by ID
func DeleteBlogHandler(c *gin.Context) {
	idStr := c.Param("id")
	blogID, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid blog ID"})
		return
	}

	blogRepo := repository.NewBlogRepository(config.DB)
	if err := blogRepo.Delete(blogID); err != nil {
		log.Printf("Repository Error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete blog"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "Blog deleted successfully",
	})
}

func UpdateBlogStatusHandler(c *gin.Context) {
	idStr := c.Param("id")
	blogID, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid blog ID"})
		return
	}
	var req struct {
		Status string `json:"status" form:"status"`
	}
	if err := c.ShouldBind(&req); err != nil || req.Status == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "status is required"})
		return
	}
	blogRepo := repository.NewBlogRepository(config.DB)
	blog, err := blogRepo.GetByID(blogID)
	if err != nil {
		log.Printf("Repository Error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch blog"})
		return
	}
	blog.Status = models.BlogStatus(req.Status)
	if err := blogRepo.Update(blog); err != nil {
		log.Printf("Repository Error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update blog status"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "Blog status updated successfully",
		"blog":    blog,
	})
}

func UpdateBlogHandler(c *gin.Context) {
	idStr := c.Param("id")
	blogID, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid blog ID"})
		return
	}
	var req struct {
		Title     string   `json:"title" form:"title"`
		Content   string   `json:"content" form:"content"`
		ImageURLs []string `json:"image_urls" form:"image_urls[]"`
		Status    string   `json:"status" form:"status"`
	}
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	blogRepo := repository.NewBlogRepository(config.DB)
	blog, err := blogRepo.GetByID(blogID)
	if err != nil {
		log.Printf("Repository Error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch blog"})
		return
	}
	if req.Title != "" {
		blog.Title = req.Title
	}
	if req.Content != "" {
		blog.Content = req.Content
	}
	if req.ImageURLs != nil {
		blog.ImageURLs = req.ImageURLs
	}
	if req.Status != "" {
		blog.Status = models.BlogStatus(req.Status)
	}
	if err := blogRepo.Update(blog); err != nil {
		log.Printf("Repository Error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update blog"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "Blog updated successfully",
		"blog":    blog,
	})
}

// DeleteImageHandler deletes an image from a blog post
func DeleteImageHandler(c *gin.Context) {
	idStr := c.Param("id")
	blogID, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid blog ID"})
		return
	}

	var req struct {
		ImageURL string `json:"image_url"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.ImageURL == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "image_url is required"})
		return
	}

	blogRepo := repository.NewBlogRepository(config.DB)
	blog, err := blogRepo.GetByID(blogID)
	if err != nil {
		log.Printf("Repository Error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch blog"})
		return
	}

	// Remove image URL from blog's image_urls array
	updatedImages := []string{}
	for _, url := range blog.ImageURLs {
		if url != req.ImageURL {
			updatedImages = append(updatedImages, url)
		}
	}
	blog.ImageURLs = updatedImages

	if err := blogRepo.Update(blog); err != nil {
		log.Printf("Repository Error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update blog"})
		return
	}

	// Delete from B2
	bucketName := os.Getenv("B2_BUCKET_NAME")
	if bucketName != "" {
		fileName := req.ImageURL
		// Extract filename from URL if it's a full URL
		if strings.HasPrefix(req.ImageURL, "http") {
			parts := strings.Split(req.ImageURL, "/")
			if len(parts) > 0 {
				fileName = parts[len(parts)-1]
			}
		}
		// Delete from B2 asynchronously (don't block response)
		go config.DeleteFromB2(bucketName, fileName)
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Image deleted successfully",
		"blog":    blog,
	})
}
