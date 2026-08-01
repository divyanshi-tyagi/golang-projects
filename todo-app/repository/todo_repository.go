package repository

import (
	"errors"
	"fmt"
	"time"
	"todo-app/models"

	"gorm.io/gorm"
)

type TodoRepository struct {
	DB *gorm.DB
}

// create todo
func CreateTodo(db *gorm.DB, todo *models.Todo) error {
	if err := db.Create(todo).Error; err != nil {
		return fmt.Errorf("failed to create todo: %w", err)
	}
	return nil
}

// get todo by id
func GetTodoByID(db *gorm.DB, id int) (*models.Todo, error) {
	var todo models.Todo
	err := db.First(&todo, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get todo: %w", err)
	}
	return &todo, nil
}

// get todo by user ID
func GetTodosByUserID(db *gorm.DB, userID int) ([]models.Todo, error) {
	var todos []models.Todo
	err := db.
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&todos).Error

	if err != nil {
		return nil, fmt.Errorf("failed to scan todo: %w", err)
	}
	return todos, nil
}

// update todo
func UpdateTodo(db *gorm.DB, todo *models.Todo) error {
	//CURRENT_TIMESTAMP -automatically refreshes the timestamp
	result := db.Model(&models.Todo{}).
		Where("id = ?", todo.ID).
		Updates(map[string]interface{}{
			"user_id":     todo.UserID,
			"title":       todo.Title,
			"description": todo.Description,
			"completed":   todo.Completed,
			"due_date":    todo.DueDate,
			"created_at":  todo.CreatedAt,
			"updated_at":  todo.UpdatedAt,
		})
	if result.Error != nil {
		return fmt.Errorf("failed to update todo: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("failed to check updated rows: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// delete todo
func DeleteTodo(db *gorm.DB, id int) error {
	result := db.Delete(&models.User{}, id)
	if result.Error != nil {
		return fmt.Errorf("failed to delete todo: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *TodoRepository) UpdateDeadline(id uint, deadline time.Time) error {
	return r.DB.Model(&models.Todo{}).
		Where("id = ?", id).
		Update("deadline", deadline).Error
}
