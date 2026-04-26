// auth_handler.go - Handles authentication-related endpoints for BSSuppliers backend
package handlers

import (
	"log"
	"net/http"
	"os"
	"time"

	"bssuppliers_nursery/config"
	"bssuppliers_nursery/models"
	"bssuppliers_nursery/repository"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// LoginRequest represents the login payload
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// LoginResponse represents the login response
type LoginResponse struct {
	Token string           `json:"token"`
	User  models.AdminUser `json:"user"`
}

// UpdateAdminUserRequest represents the update payload for admin users
type UpdateAdminUserRequest struct {
	Email        string `json:"email" binding:"omitempty,email"`
	Name         string `json:"name" binding:"omitempty"`
	IsActive     *bool  `json:"is_active" binding:"omitempty"`
	IsSuperAdmin *bool  `json:"is_superadmin" binding:"omitempty"`
	RoleID       *int64 `json:"role_id" binding:"omitempty"`
}

// GetAdminUsersResponse represents a list of admin users
type GetAdminUsersResponse struct {
	Users []models.AdminUser `json:"users"`
	Count int                `json:"count"`
}

// LoginHandler validates credentials and returns JWT token
func LoginHandler(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	userRepo := repository.NewAdminUserRepository(config.DB)
	user, err := userRepo.FindByEmail(req.Email)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}

	// Check if account is active
	if !user.IsActive {
		c.JSON(http.StatusForbidden, gin.H{"error": "Account is deactivated"})
		return
	}

	// Compare password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}

	// Update last_login
	now := time.Now()
	if err := userRepo.UpdateLastLogin(user.ID, now); err != nil {
		log.Printf("Failed to update last_login: %v", err)
	}
	user.LastLogin = &now

	// Generate JWT token
	token, err := generateToken(*user)
	if err != nil {
		log.Printf("Failed to generate token: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	// Clear password hash before sending response
	user.PasswordHash = ""

	c.JSON(http.StatusOK, LoginResponse{
		Token: token,
		User:  *user,
	})
}

// GetCurrentUserHandler returns the authenticated user's profile
func GetCurrentUserHandler(c *gin.Context) {
	userIDVal, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	// Convert to UUID for authenticated user
	userID, ok := userIDVal.(uuid.UUID)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid user ID type"})
		return
	}

	userRepo := repository.NewAdminUserRepository(config.DB)
	user, err := userRepo.FindByUUID(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// Replace profile picture URLs with signed URLs
	if user.ProfilePictureKey != nil && *user.ProfilePictureKey != "" {
		signedURL, err := config.GenerateB2SignedURL(*user.ProfilePictureKey)
		if err == nil {
			user.ProfilePictureURL = &signedURL
		}
	}
	if user.CoverPictureKey != nil && *user.CoverPictureKey != "" {
		signedURL, err := config.GenerateB2SignedURL(*user.CoverPictureKey)
		if err == nil {
			user.CoverPictureURL = &signedURL
		}
	}

	c.JSON(http.StatusOK, *user)
}

// GetAdminUsersHandler returns all admin users
func GetAdminUsersHandler(c *gin.Context) {
	userRepo := repository.NewAdminUserRepository(config.DB)
	users, err := userRepo.FindAll()
	if err != nil {
		log.Printf("Failed to fetch users: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch users"})
		return
	}

	// Replace profile picture URLs with signed URLs
	for i := range users {
		if users[i].ProfilePictureKey != nil && *users[i].ProfilePictureKey != "" {
			signedURL, err := config.GenerateB2SignedURL(*users[i].ProfilePictureKey)
			if err == nil {
				users[i].ProfilePictureURL = &signedURL
			}
		}
		if users[i].CoverPictureKey != nil && *users[i].CoverPictureKey != "" {
			signedURL, err := config.GenerateB2SignedURL(*users[i].CoverPictureKey)
			if err == nil {
				users[i].CoverPictureURL = &signedURL
			}
		}
	}

	c.JSON(http.StatusOK, GetAdminUsersResponse{
		Users: users,
		Count: len(users),
	})
}

// GetAdminUserHandler returns an admin user's profile by ID
func GetAdminUserHandler(c *gin.Context) {
	userID := c.Param("id")

	userRepo := repository.NewAdminUserRepository(config.DB)
	user, err := userRepo.FindByUUID(uuid.MustParse(userID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// Replace profile picture URLs with signed URLs
	if user.ProfilePictureKey != nil && *user.ProfilePictureKey != "" {
		signedURL, err := config.GenerateB2SignedURL(*user.ProfilePictureKey)
		if err == nil {
			user.ProfilePictureURL = &signedURL
		}
	}
	if user.CoverPictureKey != nil && *user.CoverPictureKey != "" {
		signedURL, err := config.GenerateB2SignedURL(*user.CoverPictureKey)
		if err == nil {
			user.CoverPictureURL = &signedURL
		}
	}

	c.JSON(http.StatusOK, *user)
}

// UpdateAdminUserHandler updates an admin user's profile (PATCH)
func UpdateAdminUserHandler(c *gin.Context) {
	userID := c.Param("id")
	var req UpdateAdminUserRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	userRepo := repository.NewAdminUserRepository(config.DB)
	user, err := userRepo.FindByUUID(uuid.MustParse(userID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// Update fields if provided
	if req.Email != "" && req.Email != user.Email {
		user.Email = req.Email
	}
	if req.Name != "" {
		user.Name = req.Name
	}
	if req.IsActive != nil {
		user.IsActive = *req.IsActive
	}
	if req.IsSuperAdmin != nil {
		user.IsSuperAdmin = *req.IsSuperAdmin
	}
	if req.RoleID != nil {
		user.RoleID = req.RoleID
	}

	if err := userRepo.Update(user); err != nil {
		log.Printf("Failed to update user: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update user"})
		return
	}

	c.JSON(http.StatusOK, *user)
}

// generateToken creates a JWT token for the given user
func generateToken(user models.AdminUser) (string, error) {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "your-secret-key-change-in-production"
	}

	expirationTime := time.Now().Add(24 * time.Hour)

	claims := jwt.MapClaims{
		"user_id": user.ID.String(),

		"email":         user.Email,
		"is_superadmin": user.IsSuperAdmin,
		"role_id":       user.RoleID, // optional, but useful for quick checks
		"exp":           expirationTime.Unix(),
		"iat":           time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}
