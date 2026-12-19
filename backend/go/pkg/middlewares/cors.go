package middlewares

import (
	"os"
	"strings"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func allowedCORSOrigins() map[string]struct{} {
	origins := make(map[string]struct{})

	raw := strings.TrimSpace(os.Getenv("CORS_ALLOWED_ORIGINS"))
	if raw != "" {
		for _, item := range strings.Split(raw, ",") {
			origin := strings.TrimRight(strings.TrimSpace(item), "/")
			if origin != "" {
				origins[origin] = struct{}{}
			}
		}
		return origins
	}

	if strings.EqualFold(strings.TrimSpace(os.Getenv("GO_ENV")), "production") {
		origins["https://speak-up.xyz"] = struct{}{}
		origins["https://www.speak-up.xyz"] = struct{}{}
		return origins
	}

	for _, devOrigin := range []string{
		"http://localhost:5175",
		"http://127.0.0.1:5175",
		"http://localhost:5173",
		"http://127.0.0.1:5173",
		"http://localhost:3000",
		"http://127.0.0.1:3000",
	} {
		origins[devOrigin] = struct{}{}
	}
	return origins
}

func CorsMiddleware() gin.HandlerFunc {
	allowed := allowedCORSOrigins()

	config := cors.DefaultConfig()
	config.AllowOriginFunc = func(origin string) bool {
		normalized := strings.TrimRight(strings.TrimSpace(origin), "/")
		_, ok := allowed[normalized]
		return ok
	}
	config.AllowCredentials = true
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"}
	config.AllowHeaders = []string{
		"Authorization",
		"Content-Type",
		"X-AI-Provider",
		"Origin",
		"Accept",
	}

	return cors.New(config)
}

// SecurityHeadersMiddleware adds baseline HTTP security headers to all responses.
func SecurityHeadersMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Header("X-XSS-Protection", "0")
		c.Next()
	}
}
