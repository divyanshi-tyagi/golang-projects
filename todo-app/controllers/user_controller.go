package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"todo-app/models"
	"todo-app/repository"
)

type UserController struct {
	DB *gorm.DB
}

// Constructor
func NewUserController(db *gorm.DB) *UserController {
	return &UserController{
		DB: db,
	}
}

// POST /users
func (uc *UserController) CreateUser(c *gin.Context) {
	var user models.User

	// Read JSON request body
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Set default role
	if user.Role == "" {
		user.Role = "user"
	}

	// Create user
	err := repository.CreateUser(uc.DB, &user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Return created user
	c.JSON(http.StatusCreated, user)
}

// get/users/:id
func (uc *UserController) GetUser(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(404, gin.H{
			"error": "invalid user id",
		})
		return
	}
	user, err := repository.GetUserByID(uc.DB, id)
	if err != nil {
		c.JSON(500, gin.H{
			"error": err.Error(),
		})
		return
	}
	if user == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "user not found",
		})
		return
	}
	c.JSON(200, user)
}
