package routes

import (
	"bssuppliers_nursery/handlers"
	"bssuppliers_nursery/middleware"
	"log"

	"github.com/gin-gonic/gin"
)

// SuppliersRoutes registers suppliers endpoints
func SuppliersRoutes(r *gin.Engine) {
	log.Println("Registering suppliers routes...")
	suppliers := r.Group("/api/suppliers")
	{
		suppliers.GET("", handlers.GetSuppliersHandler)
		suppliers.POST("", middleware.AuthRequired(), handlers.CreateSupplierHandler)
		suppliers.GET("/:id", handlers.GetSupplierHandler)
		suppliers.PATCH("/:id", middleware.AuthRequired(), handlers.UpdateSupplierHandler)
		suppliers.DELETE("/:id", middleware.AuthRequired(), handlers.DeleteSupplierHandler)
	}
	log.Println("Suppliers routes registered")
}
