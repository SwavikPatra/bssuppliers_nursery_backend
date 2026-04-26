package routes

import (
	"bssuppliers_nursery/handlers"
	"bssuppliers_nursery/middleware"
	"log"

	"github.com/gin-gonic/gin"
)

// OnSiteSalesRoutes registers onsite sales endpoints
func OnSiteSalesRoutes(r *gin.Engine) {
	log.Println("Registering onsite sales routes...")
	sales := r.Group("/api/onsite-sales")
	{
		sales.GET("", handlers.GetOnSiteSalesHandler)
		sales.GET("/:id", handlers.GetOnSiteSaleHandler)
		sales.POST("", middleware.AuthRequired(), handlers.CreateOnSiteSaleHandler)
		sales.DELETE("/:id", middleware.AuthRequired(), handlers.DeleteOnSiteSaleHandler)
	}
	log.Println("Onsite sales routes registered")
}