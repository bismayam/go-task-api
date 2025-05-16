package routes

import (
    "github.com/gin-gonic/gin"
    "go-task-api/controllers"
)

func AuthRoute(r *gin.Engine) {
    auth := r.Group("/api/auth")
    {
        auth.POST("/register", controllers.Register)
        auth.POST("/login", controllers.Login)
    }
}
