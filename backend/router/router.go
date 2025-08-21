package routes

import (
	"github.com/Sherinas/chat-bot/handlers"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	// WebSocket endpoint
	r.GET("/ws", handlers.ChatHandler)
}
