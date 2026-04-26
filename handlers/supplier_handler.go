package handlers

import (
	"log"
	"net/http"
	"strconv"

	"bssuppliers_nursery/config"
	"bssuppliers_nursery/models"
	"bssuppliers_nursery/repository"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// CreateSupplierHandler creates a new supplier
func CreateSupplierHandler(c *gin.Context) {
	var req struct {
		Name         string `json:"name" binding:"required"`
		Phone        string `json:"phone"`
		Email        string `json:"email"`
		Bio          string `json:"bio"`
		Company      string `json:"company"`
		Address      string `json:"address"`
		Website      string `json:"website"`
		SupplierType string `json:"supplier_type"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	supplier := &models.Supplier{
		ID:           uuid.New(),
		Name:         req.Name,
		Phone:        strToPtr(req.Phone),
		Email:        strToPtr(req.Email),
		Bio:          strToPtr(req.Bio),
		Company:      strToPtr(req.Company),
		Address:      strToPtr(req.Address),
		Website:      strToPtr(req.Website),
		SupplierType: req.SupplierType,
	}

	repo := repository.NewSupplierRepository(config.DB)
	if err := repo.Create(supplier); err != nil {
		log.Printf("Create supplier error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":  "Supplier created successfully",
		"supplier": supplier,
	})
}

// GetSuppliersHandler lists suppliers with pagination
func GetSuppliersHandler(c *gin.Context) {
	limitStr := c.Query("limit")
	offsetStr := c.Query("offset")
	limit := 0
	offset := 0
	if limitStr != "" {
		l, err := strconv.Atoi(limitStr)
		if err == nil && l > 0 {
			limit = l
		}
	}
	if offsetStr != "" {
		o, err := strconv.Atoi(offsetStr)
		if err == nil && o >= 0 {
			offset = o
		}
	}

	repo := repository.NewSupplierRepository(config.DB)
	suppliers, err := repo.List(limit, offset)
	if err != nil {
		log.Printf("List suppliers error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch suppliers"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"suppliers": suppliers,
		"count":     len(suppliers),
	})
}

// GetSupplierHandler gets supplier by ID
func GetSupplierHandler(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid supplier ID"})
		return
	}

	repo := repository.NewSupplierRepository(config.DB)
	supplier, err := repo.GetByID(id)
	if err != nil {
		log.Printf("Get supplier error: %v", err)
		c.JSON(http.StatusNotFound, gin.H{"error": "supplier not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"supplier": supplier,
	})
}

// UpdateSupplierHandler updates a supplier
func UpdateSupplierHandler(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid supplier ID"})
		return
	}

	var req struct {
		Name         string `json:"name"`
		Phone        string `json:"phone"`
		Email        string `json:"email"`
		Bio          string `json:"bio"`
		Company      string `json:"company"`
		Address      string `json:"address"`
		Website      string `json:"website"`
		SupplierType string `json:"supplier_type"`
		IsActive     *bool  `json:"is_active"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	repo := repository.NewSupplierRepository(config.DB)
	supplier, err := repo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "supplier not found"})
		return
	}

	if req.Name != "" {
		supplier.Name = req.Name
	}
	if req.Phone != "" {
		supplier.Phone = strToPtr(req.Phone)
	}
	if req.Email != "" {
		supplier.Email = strToPtr(req.Email)
	}
	if req.Bio != "" {
		supplier.Bio = strToPtr(req.Bio)
	}
	if req.Company != "" {
		supplier.Company = strToPtr(req.Company)
	}
	if req.Address != "" {
		supplier.Address = strToPtr(req.Address)
	}
	if req.Website != "" {
		supplier.Website = strToPtr(req.Website)
	}
	if req.SupplierType != "" {
		supplier.SupplierType = req.SupplierType
	}
	if req.IsActive != nil {
		supplier.IsActive = *req.IsActive
	}

	if err := repo.Update(supplier); err != nil {
		log.Printf("Update supplier error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Supplier updated successfully",
		"supplier": supplier,
	})
}

// DeleteSupplierHandler deletes a supplier
func DeleteSupplierHandler(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid supplier ID"})
		return
	}

	repo := repository.NewSupplierRepository(config.DB)
	if err := repo.Delete(id); err != nil {
		log.Printf("Delete supplier error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete supplier"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Supplier deleted successfully"})
}

// strToPtr converts string to *string
func strToPtr(s string) *string {
	return &s
}
