package handlers

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"bssuppliers_nursery/config"
	"bssuppliers_nursery/repository"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// UploadProfilePictureRequest represents the profile picture upload request
type UploadProfilePictureRequest struct {
	UserID string `form:"user_id" binding:"required"`
	Type   string `form:"type" binding:"required,oneof=profile cover"`
}

// PictureUploadResponse represents the response after uploading a picture
type PictureUploadResponse struct {
	Message           string `json:"message"`
	PictureURL        string `json:"picture_url"`
	PictureKey        string `json:"picture_key"`
	Type              string `json:"type"`
	OldPictureDeleted bool   `json:"old_picture_deleted,omitempty"`
}

// UploadProfilePictureHandler handles profile and cover picture uploads
func UploadProfilePictureHandler(c *gin.Context) {
	userIDVal, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	authenticatedUserID, ok := userIDVal.(uuid.UUID)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid user ID type"})
		return
	}

	// Get the file from the request
	file, err := c.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No image provided"})
		return
	}

	// Get picture type from form
	pictureType := c.PostForm("type")
	if pictureType != "profile" && pictureType != "cover" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Type must be 'profile' or 'cover'"})
		return
	}

	// Validate image file
	if !config.IsImageFile(file) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid image format. Allowed: JPEG, PNG, GIF, WebP"})
		return
	}

	if file.Size > 10*1024*1024 { // 10MB limit
		c.JSON(http.StatusBadRequest, gin.H{"error": "Image size must be less than 10MB"})
		return
	}

	// Get B2 bucket name
	bucketName := os.Getenv("B2_BUCKET_NAME")
	if bucketName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "B2_BUCKET_NAME not set"})
		return
	}

	// Construct key first
	fileKey := fmt.Sprintf("profiles/%s/%s/%s", authenticatedUserID.String(), pictureType, file.Filename)

	// Upload using new S3 nested path function
	pictureURL, err := config.UploadFileToB2WithKey(file, bucketName, fileKey)
	if err != nil {
		log.Printf("Failed to upload to B2 key %s: %v", fileKey, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload image"})
		return
	}

	// Get current user
	userRepo := repository.NewAdminUserRepository(config.DB)
	user, err := userRepo.FindByUUID(authenticatedUserID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// Store old keys for deletion
	var oldKey *string
	oldDeleted := false

	// Update user with new picture URL and key
	if pictureType == "profile" {
		oldKey = user.ProfilePictureKey
		user.ProfilePictureURL = &pictureURL
		user.ProfilePictureKey = &fileKey
	} else {
		oldKey = user.CoverPictureKey
		user.CoverPictureURL = &pictureURL
		user.CoverPictureKey = &fileKey
	}

	// Save to database
	if err := userRepo.Update(user); err != nil {
		log.Printf("Failed to update user: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save picture information"})
		return
	}

	// Delete old picture from B2 if it exists
	if oldKey != nil && *oldKey != "" {
		extractedFileName := extractFileNameFromKey(*oldKey)
		go config.DeleteFromB2(bucketName, extractedFileName)
		oldDeleted = true
	}

	c.JSON(http.StatusOK, PictureUploadResponse{
		Message:           fmt.Sprintf("%s picture uploaded successfully", pictureType),
		PictureURL:        pictureURL,
		PictureKey:        fileKey,
		Type:              pictureType,
		OldPictureDeleted: oldDeleted,
	})
}

// DeleteProfilePictureHandler deletes a profile or cover picture
func DeleteProfilePictureHandler(c *gin.Context) {
	userIDVal, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	authenticatedUserID, ok := userIDVal.(uuid.UUID)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid user ID type"})
		return
	}

	pictureType := c.Param("type")
	if pictureType != "profile" && pictureType != "cover" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Type must be 'profile' or 'cover'"})
		return
	}

	// Get current user
	userRepo := repository.NewAdminUserRepository(config.DB)
	user, err := userRepo.FindByUUID(authenticatedUserID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	bucketName := os.Getenv("B2_BUCKET_NAME")

	var keyToDelete *string
	if pictureType == "profile" {
		keyToDelete = user.ProfilePictureKey
		user.ProfilePictureURL = nil
		user.ProfilePictureKey = nil
	} else {
		keyToDelete = user.CoverPictureKey
		user.CoverPictureURL = nil
		user.CoverPictureKey = nil
	}

	// Delete from B2 if key exists
	if keyToDelete != nil && *keyToDelete != "" && bucketName != "" {
		extractedFileName := extractFileNameFromKey(*keyToDelete)
		go config.DeleteFromB2(bucketName, extractedFileName)
	}

	// Update database
	if err := userRepo.Update(user); err != nil {
		log.Printf("Failed to update user: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete picture"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": fmt.Sprintf("%s picture deleted successfully", pictureType),
		"type":    pictureType,
	})
}

// GetProfilePictureHandler returns the current profile or cover picture
func GetProfilePictureHandler(c *gin.Context) {
	userID := c.Param("userId")
	pictureType := c.Param("type")

	if pictureType != "profile" && pictureType != "cover" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Type must be 'profile' or 'cover'"})
		return
	}

	userRepo := repository.NewAdminUserRepository(config.DB)
	user, err := userRepo.FindByUUID(uuid.MustParse(userID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	var pictureURL *string
	if pictureType == "profile" {
		pictureURL = user.ProfilePictureURL
	} else {
		pictureURL = user.CoverPictureURL
	}

	if pictureURL == nil || *pictureURL == "" {
		c.JSON(http.StatusNotFound, gin.H{"error": fmt.Sprintf("No %s picture found", pictureType)})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"url":  *pictureURL,
		"type": pictureType,
	})
}

// extractFileNameFromKey extracts the filename from a storage key
// e.g., "profiles/uuid/profile/photo.jpg" -> "photo.jpg"
func extractFileNameFromKey(key string) string {
	parts := strings.Split(key, "/")
	if len(parts) > 0 {
		return parts[len(parts)-1]
	}
	return key
}

// UpdateUserProfilePictureHandler handles profile and cover picture uploads for a specific user (admin endpoint)
func UpdateUserProfilePictureHandler(c *gin.Context) {
	userID := c.Param("userId")

	// Get the file from the request
	file, err := c.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No image provided"})
		return
	}

	// Get picture type from form
	pictureType := c.PostForm("type")
	if pictureType != "profile" && pictureType != "cover" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Type must be 'profile' or 'cover'"})
		return
	}

	// Parse and validate user ID
	parsedUserID, err := uuid.Parse(userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID format"})
		return
	}

	// Construct key first
	fileKey := fmt.Sprintf("profiles/%s/%s/%s", parsedUserID.String(), pictureType, file.Filename)

	// Validate image file
	if !config.IsImageFile(file) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid image format. Allowed: JPEG, PNG, GIF, WebP"})
		return
	}

	if file.Size > 10*1024*1024 { // 10MB limit
		c.JSON(http.StatusBadRequest, gin.H{"error": "Image size must be less than 10MB"})
		return
	}

	// Get B2 bucket name
	bucketName := os.Getenv("B2_BUCKET_NAME")
	if bucketName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "B2_BUCKET_NAME not set"})
		return
	}

	// Upload using new S3 nested path function
	pictureURL, err := config.UploadFileToB2WithKey(file, bucketName, fileKey)
	if err != nil {
		log.Printf("Failed to upload to B2: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload image"})
		return
	}

	// Get user
	userRepo := repository.NewAdminUserRepository(config.DB)
	user, err := userRepo.FindByUUID(parsedUserID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// Store old keys for deletion
	var oldKey *string
	oldDeleted := false

	// Update user with new picture URL and key
	if pictureType == "profile" {
		oldKey = user.ProfilePictureKey
		user.ProfilePictureURL = &pictureURL
		user.ProfilePictureKey = &fileKey
	} else {
		oldKey = user.CoverPictureKey
		user.CoverPictureURL = &pictureURL
		user.CoverPictureKey = &fileKey
	}

	// Save to database
	if err := userRepo.Update(user); err != nil {
		log.Printf("Failed to update user: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save picture information"})
		return
	}

	// Delete old picture from B2 if it exists
	if oldKey != nil && *oldKey != "" {
		extractedFileName := extractFileNameFromKey(*oldKey)
		go config.DeleteFromB2(bucketName, extractedFileName)
		oldDeleted = true
	}

	c.JSON(http.StatusOK, PictureUploadResponse{
		Message:           fmt.Sprintf("%s picture uploaded successfully", pictureType),
		PictureURL:        pictureURL,
		PictureKey:        fileKey,
		Type:              pictureType,
		OldPictureDeleted: oldDeleted,
	})
}

// GetProfilePictureURLHandler returns a valid signed URL for a profile or cover picture
func GetProfilePictureURLHandler(c *gin.Context) {
	userID := c.Param("userId")
	pictureType := c.Param("type")

	if pictureType != "profile" && pictureType != "cover" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Type must be 'profile' or 'cover'"})
		return
	}

	userRepo := repository.NewAdminUserRepository(config.DB)
	user, err := userRepo.FindByUUID(uuid.MustParse(userID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	var pictureKey *string
	if pictureType == "profile" {
		pictureKey = user.ProfilePictureKey
	} else {
		pictureKey = user.CoverPictureKey
	}

	if pictureKey == nil || *pictureKey == "" {
		c.JSON(http.StatusNotFound, gin.H{"error": fmt.Sprintf("No %s picture found", pictureType)})
		return
	}

	// Generate signed URL valid for 15 minutes
	signedURL, err := config.GenerateB2SignedURL(*pictureKey)
	if err != nil {
		log.Printf("Failed to generate signed URL: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate picture URL"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"url":  signedURL,
		"type": pictureType,
	})
}
