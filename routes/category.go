package routes

import (
	"bssuppliers_nursery/handlers"
	"bssuppliers_nursery/middleware"
	"github.com/gin-gonic/gin"
	"log"
)

// CategoryRoutes registers category endpoints
func CategoryRoutes(r *gin.Engine) {
	log.Println("Registering category routes...")
	category := r.Group("/api/categories")
	{
		category.GET("", handlers.GetCategoriesHandler)
		category.POST("", middleware.AuthRequired(), handlers.CreateCategoryHandler)
		// category.GET("/:id", handlers.GetCategoryHandler)
		// category.PATCH("/:id", middleware.AuthRequired(), handlers.UpdateCategoryHandler)
		// category.DELETE("/:id", middleware.AuthRequired(), handlers.DeleteCategoryHandler)
	}
	log.Println("Tag routes registered")
}
