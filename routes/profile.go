package routes

import (
	"log"

	"bssuppliers_nursery/handlers"
	"bssuppliers_nursery/middleware"

	"github.com/gin-gonic/gin"
)

// ProfileRoutes registers profile and picture endpoints
func ProfileRoutes(r *gin.Engine) {
	log.Println("Registering profile routes...")
	profile := r.Group("/api/profile")
	{
		// Upload profile or cover picture
		profile.POST("/picture/upload", middleware.AuthRequired(), handlers.UploadProfilePictureHandler)

		// Delete profile or cover picture
		profile.DELETE("/picture/:type", middleware.AuthRequired(), handlers.DeleteProfilePictureHandler)

		// Get signed URL for profile or cover picture (for private buckets) - MUST BE BEFORE :userId/:type
		profile.GET("/picture/:userId/:type/url", handlers.GetProfilePictureURLHandler)

		// Update profile or cover picture for a specific user (admin endpoint)
		profile.POST("/picture/:userId/upload", middleware.AuthRequired(), handlers.UpdateUserProfilePictureHandler)

		// Get profile or cover picture for a user
		profile.GET("/picture/:userId/:type", handlers.GetProfilePictureHandler)
	}
	log.Println("Profile routes registered")
}
