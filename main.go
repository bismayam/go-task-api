package main

import (
	"go-task-api/config"
	"go-task-api/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	config.Connect()
	routes.TaskRoute(r)
	routes.AuthRoute(r)
	r.Run(":8080")
}
