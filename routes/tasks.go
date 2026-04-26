package routes

import (
	"bssuppliers_nursery/handlers"
	"bssuppliers_nursery/middleware"

	"log"

	"github.com/gin-gonic/gin"
)

// TaskRoutes registers task endpoints
func TaskRoutes(r *gin.Engine) {
	log.Println("Registering task routes...")
	task := r.Group("/api/tasks")
	{
		task.GET("", handlers.GetTasksHandler)
		task.POST("", middleware.AuthRequired(), handlers.CreateTaskHandler)
		task.GET("/:id", handlers.GetTaskHandler)
		task.PATCH("/:id", middleware.AuthRequired(), handlers.UpdateTaskHandler)
		task.DELETE("/:id", middleware.AuthRequired(), handlers.DeleteTaskHandler)
	}
	log.Println("Task routes registered")
}
