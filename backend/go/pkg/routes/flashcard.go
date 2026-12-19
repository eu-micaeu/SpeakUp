package routes

import (
	"speakup/pkg/handlers"
	"speakup/pkg/middlewares"

	"github.com/gin-gonic/gin"
)

func FlashcardRoutes(r *gin.Engine, handler *handlers.FlashcardHandler) {
	api := r.Group("/api/flashcards")
	api.Use(middlewares.AuthMiddleware())
	{
		api.POST("", handler.CreateFlashcard)
		api.GET("", handler.GetFlashcards)
		api.POST("/:id/review", handler.ReviewFlashcard)
		api.DELETE("/:id", handler.DeleteFlashcard)
	}
}
