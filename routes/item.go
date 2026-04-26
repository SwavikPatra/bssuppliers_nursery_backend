package routes

import (
	"bssuppliers_nursery/handlers"
	"bssuppliers_nursery/middleware"
	"log"

	"github.com/gin-gonic/gin"
)

// ItemRoutes registers item endpoints
func ItemRoutes(r *gin.Engine) {
	log.Println("Registering item routes...")
	item := r.Group("/api/items")
	{
		item.GET("", handlers.GetItemsHandler)
		item.GET("/:id", handlers.GetItemHandler)
		item.POST("", middleware.AuthRequired(), handlers.CreateItemHandler)
		item.PUT("/:id", middleware.AuthRequired(), handlers.UpdateItemHandler)
		item.DELETE("/:id", middleware.AuthRequired(), handlers.DeleteItemHandler)
		item.POST("/upload/image", middleware.AuthRequired(), handlers.UploadItemImageHandler)
	}
	log.Println("Item routes registered")
}
