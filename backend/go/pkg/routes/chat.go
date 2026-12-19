package routes

import (
	"time"

	"github.com/gin-gonic/gin"

	"speakup/pkg/handlers"
	"speakup/pkg/middlewares"
)

func ChatRoutes(router *gin.Engine, chatHandler *handlers.ChatHandler) {
	chatRoutes := router.Group("api/chat")
	chatRoutes.Use(middlewares.AuthMiddleware())
	{
		// CRUD operations for chat
		chatRoutes.POST("", chatHandler.CreateChat)
		chatRoutes.GET("/:id", chatHandler.GetChatById)
		chatRoutes.GET("/", chatHandler.GetChats)
		chatRoutes.PUT("/:id", chatHandler.UpdateChat)
		chatRoutes.DELETE("/:id", chatHandler.DeleteChat)

		// special routes
		chatRoutes.GET("/user", chatHandler.GetChatsByUserId)
		chatRoutes.POST("/send", middlewares.RateLimitByUserOrIP(30, time.Minute), chatHandler.SendTurn)
	}
}