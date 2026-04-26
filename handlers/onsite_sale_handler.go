package handlers

import (
	"bssuppliers_nursery/models"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// GetOnSiteSalesHandler returns all onsite sales
func GetOnSiteSalesHandler(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	var sales []models.OnSiteSale
	if err := db.Preload("Items").Preload("Items.Item").Find(&sales).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, sales)
}

// GetOnSiteSaleHandler returns a single onsite sale by ID
func GetOnSiteSaleHandler(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	id := c.Param("id")
	var sale models.OnSiteSale
	if err := db.Preload("Items").Preload("Items.Item").First(&sale, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "OnSiteSale not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, sale)
}

// CreateOnSiteSaleHandler creates a new onsite sale
func CreateOnSiteSaleHandler(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	type saleInput struct {
		CustomerName     string                  `json:"customer_name" binding:"required"`
		CustomerContact  string                  `json:"customer_contact"`
		CustomerEmail    string                  `json:"customer_email"`
		Company          string                  `json:"company"`
		ServiceAddress   string                  `json:"service_address"`
		SaleDatetime     string                  `json:"sale_datetime"`
		Subtotal         float64                 `json:"subtotal"`
		DiscountPercent float64                 `json:"discount_percent"`
		DiscountAmount   float64                 `json:"discount_amount"`
		Total            float64                 `json:"total" binding:"required"`
		Notes            string                  `json:"notes"`
		Items            []struct {
			ItemID    string  `json:"item_id" binding:"required"`
			Quantity  int     `json:"quantity" binding:"required"`
			UnitPrice float64 `json:"unit_price" binding:"required"`
			LineTotal float64 `json:"line_total" binding:"required"`
		} `json:"items"`
	}

	var input saleInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	sale := models.OnSiteSale{
		CustomerName:     input.CustomerName,
		CustomerContact:  input.CustomerContact,
		CustomerEmail:   input.CustomerEmail,
		Company:         input.Company,
		ServiceAddress:  input.ServiceAddress,
		Subtotal:        input.Subtotal,
		DiscountPercent: input.DiscountPercent,
		DiscountAmount: input.DiscountAmount,
		Total:           input.Total,
		Notes:           input.Notes,
		SaleDatetime:    time.Now(),
	}

	if input.SaleDatetime != "" {
		// Try parsing the datetime string
		parsed, err := time.Parse(time.RFC3339, input.SaleDatetime)
		if err == nil {
			sale.SaleDatetime = parsed
		}
	}

	if err := db.Create(&sale).Error; err != nil {
		log.Printf("Database error creating onsite sale: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Create line items
	for _, item := range input.Items {
		itemID, err := uuid.Parse(item.ItemID)
		if err != nil {
			log.Printf("Invalid item ID: %v", err)
			continue
		}
		lineItem := models.OnSiteSaleItem{
			OnSiteSaleID: sale.ID,
			ItemID:     itemID,
			Quantity:   item.Quantity,
			UnitPrice:  item.UnitPrice,
			LineTotal:  item.LineTotal,
		}
		if err := db.Create(&lineItem).Error; err != nil {
			log.Printf("Database error creating onsite sale item: %v", err)
		}
	}

	// Reload with items
	if err := db.Preload("Items").Preload("Items.Item").First(&sale, "id = ?", sale.ID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, sale)
}

// DeleteOnSiteSaleHandler deletes an onsite sale by ID
func DeleteOnSiteSaleHandler(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	id := c.Param("id")
	log.Printf("Deleting onsite sale with ID: %s", id)

	if err := db.Delete(&models.OnSiteSale{}, "id = ?", id).Error; err != nil {
		log.Printf("Database error deleting onsite sale: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	log.Printf("OnSiteSale deleted successfully: %s", id)
	c.JSON(http.StatusOK, gin.H{"message": "OnSiteSale deleted"})
}