package main

import (
	"crypto/subtle"
	"log"
	"net/http"
	"os"
	"strings"

	"meapi/server/database"
	"meapi/server/handlers"
	"meapi/server/services"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, X-API-Key, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE, PATCH")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func APIKeyMiddleware(expectedKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if expectedKey == "" {
			c.Next()
			return
		}

		providedKey := c.GetHeader("X-API-Key")
		if subtle.ConstantTimeCompare([]byte(providedKey), []byte(expectedKey)) != 1 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		c.Next()
	}
}

func AuthMiddleware(apiKey, jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if apiKey != "" {
			providedKey := c.GetHeader("X-API-Key")
			if subtle.ConstantTimeCompare([]byte(providedKey), []byte(apiKey)) == 1 {
				c.Next()
				return
			}
		}

		if jwtSecret != "" {
			authHeader := c.GetHeader("Authorization")
			if strings.HasPrefix(authHeader, "Bearer ") {
				tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
				token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
					if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
						return nil, jwt.ErrSignatureInvalid
					}
					return []byte(jwtSecret), nil
				})
				if err == nil && token.Valid {
					c.Next()
					return
				}
			}
		}
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
	}
}

func main() {
	log.Println("[meapi] Starting database initialization...")
	database.InitDB()
	jwtSecret := os.Getenv("JWT_SECRET")
	apiKey := os.Getenv("API_KEY")
	if apiKey == "" || jwtSecret == "" {
		log.Fatal("[meapi] API_KEY and JWT_SECRET must be set")
	}

	services.InitTelegram()
	services.StartScheduler()

	r := gin.Default()

	r.Use(CORSMiddleware())

	r.GET("/api/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "healthy",
			"service": "meapi-core",
		})
	})

	r.POST("/api/auth/login", handlers.Login)

	v1 := r.Group("/api/v1")
	v1.Use(AuthMiddleware(apiKey, jwtSecret))
	{
		wellbeing := v1.Group("/wellbeing")
		{
			wellbeing.POST("/mobile", handlers.SyncMobileTime)
			wellbeing.POST("/browser", handlers.SyncBrowserTime)
			wellbeing.GET("/summary", handlers.GetWellbeingSummary)
			wellbeing.GET("/day", handlers.GetWellbeingDay)
		}

		todos := v1.Group("/todos")
		{
			todos.GET("", handlers.GetTodos)
			todos.POST("", handlers.CreateTodo)
			todos.PUT("/:id", handlers.UpdateTodo)
			todos.DELETE("/:id", handlers.DeleteTodo)
		}

		habits := v1.Group("/habits")
		{
			habits.POST("/bath", handlers.LogBath)
			habits.GET("/bath/status", handlers.GetBathStatus)
		}

		playlists := v1.Group("/playlists")
		{
			playlists.GET("", handlers.GetPlaylists)
			playlists.POST("/import", handlers.ImportPlaylist)
			playlists.DELETE("/:id", handlers.DeletePlaylist)
			playlists.PUT("/videos/:id", handlers.TogglePlaylistVideo)
			playlists.DELETE("/videos/:id", handlers.DeletePlaylistVideo)
		}

		v1.POST("/watchlater", handlers.AddWatchLater)
	}

	log.Println("[meapi] Server listening on http://localhost:8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
