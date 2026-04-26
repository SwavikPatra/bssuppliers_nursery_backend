package main

import (
	"log"
	"net/http"
	"time"

	"bssuppliers_nursery/config"
	"bssuppliers_nursery/routes"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: could not load .env file: %v", err)
	}
	// Connect to PostgreSQL
	config.ConnectDatabase()
	defer config.CloseDatabase()

	// Initialize tables and seed data
	config.InitializeDatabase()

	// Create Gin router
	r := gin.New()

	// Add logger and recovery manually
	r.Use(gin.Logger(), gin.Recovery())

	// CORS middleware (MUST be before routes)
	corsConfig := cors.Config{
		AllowAllOrigins:  true,
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Requested-With"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}
	r.Use(cors.New(corsConfig))

	// Health check endpoint
	r.GET("/ping", func(c *gin.Context) {
		dbHealthy := config.HealthCheck()
		if !dbHealthy {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"message": "pong (database unavailable)",
			})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	// Init B2
	config.InitB2()

	// Inject DB into context for all requests
	r.Use(func(c *gin.Context) {
		c.Set("db", config.DB)
		c.Next()
	})

	// Register routes
	routes.AuthRoutes(r)
	routes.BlogRoutes(r)
	routes.ProfileRoutes(r)
	routes.TaskRoutes(r)
	routes.SuppliersRoutes(r)
	routes.TagRoutes(r)
	routes.CategoryRoutes(r)
	routes.ItemRoutes(r)
	routes.OnSiteSalesRoutes(r)

	// Start server
	log.Println("Starting server on :8080")
	r.Run(":8080")

}
