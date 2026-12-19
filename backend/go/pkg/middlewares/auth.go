package middlewares

import (
	"errors"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt"
)

type CustomClaims struct {
	UserID   string `json:"user_id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Language string `json:"language"`
	Level    string `json:"level"`
	jwt.StandardClaims
}

func getJWTKey() ([]byte, error) {
	secret := strings.TrimSpace(os.Getenv("JWT_KEY"))
	if secret == "" {
		return nil, errors.New("JWT_KEY is not configured")
	}
	return []byte(secret), nil
}

// GenerateJWT generates a JWT token
func GenerateJWT(id, name, email, language, level string) (string, error) {
	jwtKey, err := getJWTKey()
	if err != nil {
		return "", err
	}

	expirationTime := time.Now().Add(24 * time.Hour)

	claims := &CustomClaims{
		UserID:   id,
		Name:     name,
		Email:    email,
		Language: language,
		Level:    level,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: expirationTime.Unix(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString(jwtKey)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

// AuthMiddleware is a middleware that checks if the request is authenticated
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header is required"})
			c.Abort()
			return
		}

		// Split the header to remove "Bearer " prefix if present
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header format must be 'Bearer <token>'"})
			c.Abort()
			return
		}

		token := parts[1] // Get the actual token part

		secretBytes, err := getJWTKey()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "JWT secret not configured"})
			c.Abort()
			return
		}

		claims, err := VerifyToken(token, string(secretBytes))
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		c.Set("user_id", claims.UserID)
		c.Set("language", claims.Language)
		c.Set("level", claims.Level)

		c.Next()
	}
}

// VerifyToken verifies the JWT token and returns the claims
func VerifyToken(tokenString string, secret string) (*CustomClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &CustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(secret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*CustomClaims); ok && token.Valid {
		if claims.ExpiresAt < time.Now().Unix() {
			return nil, errors.New("token is expired")
		}
		return claims, nil
	}

	return nil, errors.New("invalid token")
}

// GetUserIDFromContext gets the user ID from the context
func GetUserIDFromContext(c *gin.Context) string {
	userID, exists := c.Get("user_id")
	if !exists {
		return ""
	}

	return userID.(string)
}

// GetLanguageFromContext gets the language from the context
func GetLanguageFromContext(c *gin.Context) string {
	language, exists := c.Get("language")
	if !exists {
		return ""
	}

	return language.(string)
}

// GetLevelFromContext gets the user's level from the context
func GetLevelFromContext(c *gin.Context) string {
	level, exists := c.Get("level")
	if !exists {
		return ""
	}

	return level.(string)
}