package routes

import (
	"go-task-api/controllers"
	"go-task-api/middleware"

	"github.com/gin-gonic/gin"
)

func TaskRoute(r *gin.Engine) {
	task := r.Group("/api/tasks")
	task.Use(middleware.AuthMiddleware()) // protect with JWT
	{
		task.POST("/", controllers.CreateTask)
		task.GET("/", controllers.GetTasks)
		task.PUT("/:id", controllers.UpdateTask)
		task.DELETE("/:id", controllers.DeleteTask)
	}
}
