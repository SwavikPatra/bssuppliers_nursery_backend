package routes

import (
	"log"

	"bssuppliers_nursery/handlers"
	"bssuppliers_nursery/middleware"

	"github.com/gin-gonic/gin"
)

// AuthRoutes registers authentication endpoints
func AuthRoutes(r *gin.Engine) {
	log.Println("Registering auth routes...")
	auth := r.Group("/api/auth")
	{
		auth.POST("/login", handlers.LoginHandler)
		auth.GET("/me", middleware.AuthRequired(), handlers.GetCurrentUserHandler)
		auth.GET("/users", middleware.AuthRequired(), handlers.GetAdminUsersHandler)
		auth.GET("/users/:id", middleware.AuthRequired(), handlers.GetAdminUserHandler)
		auth.PATCH("/users/:id", middleware.AuthRequired(), handlers.UpdateAdminUserHandler)
	}
	log.Println("Auth routes registered")
}
