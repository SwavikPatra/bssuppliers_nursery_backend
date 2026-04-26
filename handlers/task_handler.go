package handlers

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"bssuppliers_nursery/config"
	"bssuppliers_nursery/models"
	"bssuppliers_nursery/repository"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// CreateTaskHandler creates a new task
func CreateTaskHandler(c *gin.Context) {
	// Optional: restrict to auth user, but for now open CRUD
	var req struct {
		Title       string `json:"title" binding:"required"`
		Description string `json:"description" binding:"required"`
		Priority    string `json:"priority"`
		Status      string `json:"status"`
		DueDate     string `json:"due_date" binding:"required"` // ISO string
		AssigneeID  string `json:"assignee_id"`
		SupplierID  string `json:"supplier_id"`
		Category    string `json:"category" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	priority := req.Priority
	if priority == "" {
		priority = "Medium"
	}
	status := req.Status
	if status == "" {
		status = "Pending"
	}

	dueDate, err := time.Parse(time.RFC3339, req.DueDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid due_date format, use ISO 3339"})
		return
	}

	var assigneeID *uuid.UUID
	if req.AssigneeID != "" {
		id, err := uuid.Parse(req.AssigneeID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid assignee_id UUID"})
			return
		}
		assigneeID = &id
	}

	var supplierID *uuid.UUID
	if req.SupplierID != "" {
		id, err := uuid.Parse(req.SupplierID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid supplier_id UUID"})
			return
		}
		supplierID = &id
	}

	task := &models.Task{
		ID:          uuid.New(),
		Title:       req.Title,
		Description: req.Description,
		Priority:    priority,
		Status:      status,
		DueDate:     dueDate,
		AssigneeID:  assigneeID,
		SupplierID:  supplierID,
		Category:    req.Category,
	}

	taskRepo := repository.NewTaskRepository(config.DB)
	if err := taskRepo.Create(task); err != nil {
		log.Printf("Create task error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Task created successfully",
		"task":    task,
	})
}

// GetTasksHandler lists tasks with optional status, limit, offset
func GetTasksHandler(c *gin.Context) {
	status := c.Query("status")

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

	taskRepo := repository.NewTaskRepository(config.DB)
	tasks, err := taskRepo.List(status, limit, offset)
	if err != nil {
		log.Printf("List tasks error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch tasks"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"tasks": tasks,
		"count": len(tasks),
	})
}

// GetTaskHandler gets task by ID
func GetTaskHandler(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid task ID"})
		return
	}

	taskRepo := repository.NewTaskRepository(config.DB)
	task, err := taskRepo.GetByID(id)
	if err != nil {
		log.Printf("Get task error: %v", err)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch task"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"task": task,
	})
}

// UpdateTaskHandler updates a task
func UpdateTaskHandler(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid task ID"})
		return
	}

	var req struct {
		Title       *string `json:"title"`
		Description *string `json:"description"`
		Priority    *string `json:"priority"`
		Status      *string `json:"status"`
		DueDate     *string `json:"due_date"`
		AssigneeID  *string `json:"assignee_id"`
		SupplierID  *string `json:"supplier_id"`
		Category    *string `json:"category"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	taskRepo := repository.NewTaskRepository(config.DB)
	task, err := taskRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		return
	}

	if req.Title != nil {
		task.Title = *req.Title
	}
	if req.Description != nil {
		task.Description = *req.Description
	}
	if req.Priority != nil {
		task.Priority = *req.Priority
	}
	if req.Status != nil {
		task.Status = *req.Status
	}
	if req.DueDate != nil {
		d, err := time.Parse(time.RFC3339, *req.DueDate)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid due_date"})
			return
		}
		task.DueDate = d
	}
	if req.AssigneeID != nil && *req.AssigneeID != "" {
		aID, err := uuid.Parse(*req.AssigneeID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid assignee_id"})
			return
		}
		task.AssigneeID = &aID
	}
	if req.SupplierID != nil && *req.SupplierID != "" {
		sID, err := uuid.Parse(*req.SupplierID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid supplier_id"})
			return
		}
		task.SupplierID = &sID
	}
	if req.Category != nil {
		task.Category = *req.Category
	}

	if err := taskRepo.Update(task); err != nil {
		log.Printf("Update task error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Task updated successfully",
		"task":    task,
	})
}

// DeleteTaskHandler deletes a task
func DeleteTaskHandler(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid task ID"})
		return
	}

	taskRepo := repository.NewTaskRepository(config.DB)
	if err := taskRepo.Delete(id); err != nil {
		log.Printf("Delete task error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete task"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Task deleted successfully"})
}
