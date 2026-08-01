package routes

import (
	"todo-app/config"
	"todo-app/controllers"
	"todo-app/middleware"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterRoutes(
	router *gin.Engine,
	db *gorm.DB,
	cfg *config.Config,
) {

	//initialize controllers
	userController := controllers.NewUserController(db)
	todoController := controllers.NewTodoController(db)
	authController := controllers.NewAuthController(db, cfg)

	//user routes
	router.POST("/users", userController.CreateUser)
	router.GET("/users/:id", userController.GetUser)

	//login routes-- PUBLIC ROUTES
	router.POST("/register", authController.Register)
	router.POST("/login", authController.Login)

	//authorization
	authorized := router.Group("/")
	authorized.Use(middleware.AuthMiddleware(cfg))
	{
		//todo routes
		authorized.POST("/todos", todoController.CreateTodo)
		authorized.GET("/todos/:id", todoController.GetTodo)
		authorized.GET("/users/:id/todos", todoController.GetTodosByUser)
		authorized.PUT("/todos/:id", todoController.UpdateTodo)
		authorized.DELETE("/todos/:id", todoController.DeleteTodo)
	}

	//ADMIN ROUTES
	admin := router.Group("/")
	admin.Use(
		middleware.AuthMiddleware(cfg),
		middleware.AdminMiddleware(),
	)
	{
		//only admin can update deadlines
		admin.PUT("/todos/:id/deadline", todoController.UpdateDeadline)
	}

}
