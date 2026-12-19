package main

import (
	"log"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"speakup/pkg/config"
	"speakup/pkg/handlers"
	"speakup/pkg/middlewares"
	"speakup/pkg/repositories"
	"speakup/pkg/routes"
)

// @title           SpeakUp API
// @version         1.0
// @description     API para o projeto SpeakUp
// @host            localhost:8082
// @BasePath        /

func main() {
	// Carregar variáveis de ambiente do arquivo .env único da raiz do projeto
	_ = godotenv.Load("../../.env", "../.env", ".env")

	jwtKey := strings.TrimSpace(os.Getenv("JWT_KEY"))
	isProd := strings.EqualFold(strings.TrimSpace(os.Getenv("GO_ENV")), "production")
	if jwtKey == "" {
		log.Fatal("JWT_KEY não está definida")
	}
	if isProd && (len(jwtKey) < 32 || strings.Contains(jwtKey, "change-me") || strings.Contains(jwtKey, "dev-jwt")) {
		log.Println("AVISO DE SEGURANÇA: JWT_KEY parece fraca ou padrão em produção. Defina uma chave aleatória forte com 32+ caracteres.")
	}

	r := gin.Default()

	// Do not trust spoofable proxy headers unless explicitly configured
	var trustedProxies []string
	if rawProxies := strings.TrimSpace(os.Getenv("TRUSTED_PROXIES")); rawProxies != "" {
		for _, p := range strings.Split(rawProxies, ",") {
			if trimmed := strings.TrimSpace(p); trimmed != "" {
				trustedProxies = append(trustedProxies, trimmed)
			}
		}
	}
	if err := r.SetTrustedProxies(trustedProxies); err != nil {
		log.Printf("Aviso ao configurar TRUSTED_PROXIES: %v", err)
	}

	// Security headers & CORS
	r.Use(middlewares.SecurityHeadersMiddleware())
	r.Use(middlewares.CorsMiddleware())

	// Connect to MongoDB
	config.ConnectMongoDB()

	// Initialize Dependencies
	dbClient := config.GetMongoClient()
	dbName := config.GetDBName()
	db := dbClient.Database(dbName)
	config.EnsureIndexes(db)

	// Repositories
	chatRepo := repositories.NewMongoChatRepository(db)
	userRepo := repositories.NewMongoUserRepository(db)
	messageRepo := repositories.NewMongoMessageRepository(db)
	flashcardRepo := repositories.NewMongoFlashcardRepository(db)

	// Handlers
	chatHandler := handlers.NewChatHandler(chatRepo, messageRepo)
	userHandler := handlers.NewUserHandler(userRepo, chatRepo, messageRepo, flashcardRepo)
	messageHandler := handlers.NewMessageHandler(messageRepo, chatRepo)
	flashcardHandler := handlers.NewFlashcardHandler(flashcardRepo)

	// Load routes
	routes.UserRoutes(r, userHandler)
	routes.ChatRoutes(r, chatHandler)
	routes.MessageRoutes(r, messageHandler)
	routes.AIRoutes(r)
	routes.FlashcardRoutes(r, flashcardHandler)

	// Expose Swagger only outside production
	if !isProd {
		r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}

	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = "8082"
	}
	r.Run(":" + port)
}
