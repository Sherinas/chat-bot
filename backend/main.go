package main

import (
	routes "github.com/Sherinas/chat-bot/router"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// Setup routes
	routes.SetupRoutes(r)

	// Serve frontend
	r.Static("/static", "../frontend")
	r.StaticFile("/", "../frontend/index.html")

	r.Run(":8080")
}
