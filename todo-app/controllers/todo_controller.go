package controllers

import (
	"database/sql"
	"net/http"
	"strconv"
	"time"
	"todo-app/models"
	"todo-app/repository"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type TodoController struct {
	DB *gorm.DB
}

// constructor
func NewTodoController(db *gorm.DB) *TodoController {
	return &TodoController{
		DB: db,
	}
}

// POST /todos
func (tc *TodoController) CreateTodo(c *gin.Context) {
	var todo models.Todo

	//Read JSON request
	if err := c.ShouldBindJSON(&todo); err != nil {
		c.JSON(400, gin.H{
			"error": err.Error(),
		})
		return
	}
	//get authenticated user' ID from middleware
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(403, gin.H{
			"error": "user not aunthenticated",
		})
		return
	}
	//convert to int and assing to todo
	uid, ok := userID.(uint)
	if !ok {
		c.JSON(500, gin.H{
			"error": "Invalid user ID in context",
		})
		return
	}
	todo.UserID = int(uid)
	//save todo
	err := repository.CreateTodo(tc.DB, &todo)
	if err != nil {
		c.JSON(500, gin.H{
			"error": "failed to create todo" + err.Error(),
		})
		return
	}
	c.JSON(201, todo)
}

// GET /todos/:id
func (tc *TodoController) GetTodo(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(400, gin.H{
			"error": "invalid todo id",
		})
		return
	}
	todo, err := repository.GetTodoByID(tc.DB, id)
	if err != nil {
		c.JSON(500, gin.H{
			"error": err.Error(),
		})
		return
	}
	if todo == nil {
		c.JSON(404, gin.H{
			"error": "todo not found",
		})
		return
	}
	c.JSON(200, todo)
}

// get /users/:id/todos
func (tc *TodoController) GetTodosByUser(c *gin.Context) {
	idParam := c.Param("id")
	userID, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(400, gin.H{
			"error": "invalid user id",
		})
		return
	}
	todos, err := repository.GetTodosByUserID(tc.DB, userID)
	if err != nil {
		c.JSON(500, gin.H{
			"error": err.Error(),
		})
		return
	}
	c.JSON(200, todos)
}

// PUT /todos/:id
func (tc *TodoController) UpdateTodo(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(400, gin.H{
			"error": "invalid todo id",
		})
		return
	}
	var todo models.Todo
	if err := c.ShouldBindJSON(&todo); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}
	todo.ID = id

	err = repository.UpdateTodo(tc.DB, &todo)

	if err != nil {

		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "todo not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "todo updated successfully",
	})
}

// DELETE /todos/:id
func (tc *TodoController) DeleteTodo(c *gin.Context) {

	idParam := c.Param("id")

	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid todo id",
		})
		return
	}

	err = repository.DeleteTodo(tc.DB, id)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "todo not found",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return

	}
	c.JSON(http.StatusOK, gin.H{
		"message": "todo deleted successfully",
	})
}

type UpdateDeadlineRequest struct {
	Deadline time.Time `json:"deadline"`
}

func (tc *TodoController) UpdateDeadline(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		c.JSON(400, gin.H{
			"error": "invalid todo id",
		})
		return
	}
	var req UpdateDeadlineRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{
			"error": err.Error(),
		})
		return
	}
	err = tc.DB.Model(&models.Todo{}).
		Where("id = ?", id).
		Update("due_date", req.Deadline).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to update deadline",
		})
		return
	}
	/*err = tc.Repo.UpdateDeadline(uint(id), req.Deadline)
	if err != nil {
		c.JSON(500, gin.H{
			"error": "failed to update successfully",
		})
		return
	}
	c.JSON(200, gin.H{
		"message": "deadline updated successfully",
	})*/
}
