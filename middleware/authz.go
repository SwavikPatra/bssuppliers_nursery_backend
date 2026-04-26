package middleware

import (
	"net/http"

	"bssuppliers_nursery/config"
	"github.com/gin-gonic/gin"
)

// RequirePermission checks that the logged-in user has the given permission
func RequirePermission(permission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userIDVal, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			c.Abort()
			return
		}
		userID, ok := userIDVal.(int64)
		if !ok {
			// If JWT stored as float64 (JSON number), convert
			switch v := userIDVal.(type) {
			case float64:
				userID = int64(v)
			default:
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid user ID type"})
				c.Abort()
				return
			}
		}

		hasPerm, err := config.CheckUserPermission(userID, permission)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Permission check failed"})
			c.Abort()
			return
		}
		if !hasPerm {
			c.JSON(http.StatusForbidden, gin.H{"error": "Insufficient permissions"})
			c.Abort()
			return
		}
		c.Next()
	}
}

// RequireRole checks that the user has a specific role name
func RequireRole(roleName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userIDVal, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			c.Abort()
			return
		}
		userID, ok := userIDVal.(int64)
		if !ok {
			switch v := userIDVal.(type) {
			case float64:
				userID = int64(v)
			default:
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid user ID type"})
				c.Abort()
				return
			}
		}

		hasRole, err := config.CheckUserRole(userID, roleName)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Role check failed"})
			c.Abort()
			return
		}
		if !hasRole {
			c.JSON(http.StatusForbidden, gin.H{"error": "Insufficient role"})
			c.Abort()
			return
		}
		c.Next()
	}
}
