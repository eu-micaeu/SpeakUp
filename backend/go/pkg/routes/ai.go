package routes

import (
	"time"

	"speakup/pkg/handlers"
	"speakup/pkg/middlewares"

	"github.com/gin-gonic/gin"
)

func AIRoutes(router *gin.Engine) {
	aiRoutes := router.Group("api/ai")
	aiRoutes.Use(middlewares.AuthMiddleware(), middlewares.RateLimitByUserOrIP(30, time.Minute))
	{
		aiRoutes.POST("/generate-response-dialog", handlers.GenerateResponseDialog)
		aiRoutes.POST("/generate-response-correction", handlers.GenerateResponseCorrection)
		aiRoutes.POST("/generate-response-translation", handlers.GenerateResponseTranslate)
		aiRoutes.POST("/generate-response-topic", handlers.GenerateResponseTopic)
		aiRoutes.POST("/transcribe-audio", handlers.TranscribeAudio)
	}
}
