package routes

import (
	"bssuppliers_nursery/handlers"
	"bssuppliers_nursery/middleware"
	"log"

	"github.com/gin-gonic/gin"
)

// BlogRoutes registers blog endpoints
func BlogRoutes(r *gin.Engine) {
	log.Println("Registering blog routes...")
	blog := r.Group("/api/blogs")
	{
		blog.GET("", handlers.GetBlogsHandler)
		blog.POST("/upload/image", middleware.AuthRequired(), handlers.UploadImageHandler)
		blog.POST("", middleware.AuthRequired(), handlers.CreateBlogHandler)
		blog.DELETE("/:id", middleware.AuthRequired(), handlers.DeleteBlogHandler)
		blog.DELETE("/:id/image", middleware.AuthRequired(), handlers.DeleteImageHandler)
		blog.PATCH("/:id/status", middleware.AuthRequired(), handlers.UpdateBlogStatusHandler)
		blog.PATCH("/:id", middleware.AuthRequired(), handlers.UpdateBlogHandler)

	}
	log.Println("Blog routes registered")
}
