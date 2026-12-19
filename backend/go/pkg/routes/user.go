package routes

import (
	"time"

	"github.com/gin-gonic/gin"
	"speakup/pkg/handlers"
	"speakup/pkg/middlewares"
)

// UserRoutes sets up the routes for the user
func UserRoutes(router *gin.Engine, userHandler *handlers.UserHandler) {
	userRoutes := router.Group("api/user")
	{
		// Public routes (rate-limited)
		userRoutes.POST("/", middlewares.RateLimitByIP(5, time.Minute), userHandler.CreateUser)
		userRoutes.POST("/login", middlewares.RateLimitByIP(10, time.Minute), userHandler.Login)
		userRoutes.POST("/forgot-password", middlewares.RateLimitByIP(5, 15*time.Minute), userHandler.ForgotPassword)
		userRoutes.POST("/reset-password", middlewares.RateLimitByIP(10, 15*time.Minute), userHandler.ResetPassword)

		// Protected user account routes
		userRoutes.GET("/:id", middlewares.AuthMiddleware(), userHandler.GetUsers)
		userRoutes.PUT("/:id", middlewares.AuthMiddleware(), userHandler.UpdateUser)
		userRoutes.DELETE("/:id", middlewares.AuthMiddleware(), userHandler.DeleteUser)
	}
}