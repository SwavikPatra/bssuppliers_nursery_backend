package routes

import (
	"log"
	"bssuppliers_nursery/handlers"
	"bssuppliers_nursery/middleware"
	"github.com/gin-gonic/gin"
)

// TagRoutes registers tag endpoints
func TagRoutes(r *gin.Engine) {
	log.Println("Registering tag routes...")
	tag := r.Group("/api/tags")
	{
		tag.GET("", handlers.GetTagsHandler)
		tag.POST("", middleware.AuthRequired(), handlers.CreateTagHandler)
		tag.GET(":id", handlers.GetTagHandler)
		tag.DELETE(":id", middleware.AuthRequired(), handlers.DeleteTagHandler)
	}
	log.Println("Tag routes registered")
}
