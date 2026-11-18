package handlers

import (
	"errors"
	"net/http"
	"time"

	"meapi/server/database"
	"meapi/server/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type CreateTodoInput struct {
	Title    string     `json:"title" binding:"required"`
	Priority string     `json:"priority" binding:"omitempty,oneof=low medium high"`
	DueDate  *time.Time `json:"due_date"`
}

type UpdateTodoInput struct {
	Title     *string    `json:"title"`
	Completed *bool      `json:"completed"`
	Priority  *string    `json:"priority" binding:"omitempty,oneof=low medium high"`
	DueDate   *time.Time `json:"due_date"`
}

func GetTodos(c *gin.Context) {
	var todos []models.Todo
	statusFilter := c.Query("completed")
	query := database.DB.Order("created_at desc")

	if statusFilter == "true" {
		query = query.Where("completed = ?", true)
	} else if statusFilter == "false" {
		query = query.Where("completed = ?", false)
	}

	if err := query.Find(&todos).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch todos"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"todos": todos})
}

func CreateTodo(c *gin.Context) {
	var input CreateTodoInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.Priority == "" {
		input.Priority = "medium"
	}

	todo := models.Todo{
		Title:     input.Title,
		Priority:  input.Priority,
		DueDate:   input.DueDate,
		Completed: false,
	}

	if err := database.DB.Create(&todo).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create todo"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"todo": todo})
}

func UpdateTodo(c *gin.Context) {
	id := c.Param("id")
	var todo models.Todo

	if err := database.DB.First(&todo, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Todo not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	var input UpdateTodoInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updates := make(map[string]interface{})
	if input.Title != nil {
		updates["title"] = *input.Title
	}
	if input.Completed != nil {
		updates["completed"] = *input.Completed
	}
	if input.Priority != nil {
		updates["priority"] = *input.Priority
	}
	if input.DueDate != nil {
		updates["due_date"] = input.DueDate
	}

	if err := database.DB.Model(&todo).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update todo"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"todo": todo})
}

func DeleteTodo(c *gin.Context) {
	id := c.Param("id")
	var todo models.Todo

	if err := database.DB.First(&todo, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Todo not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	if err := database.DB.Delete(&todo).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete todo"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Todo deleted successfully"})
}
