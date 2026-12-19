package main

import (
	"crypto/subtle"
	"log"
	"net/http"
	"os"

	"meapi/server/database"
	"meapi/server/handlers"
	"meapi/server/services"

	"github.com/gin-gonic/gin"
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

func main() {
	log.Println("[meapi] Starting database initialization...")
	database.InitDB()

	apiKey := os.Getenv("API_KEY")
	if apiKey == "" {
		log.Println("[meapi] WARNING: API_KEY is not set; /api/v1 routes are unprotected")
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

	v1 := r.Group("/api/v1")
	v1.Use(APIKeyMiddleware(apiKey))
	{
		wellbeing := v1.Group("/wellbeing")
		{
			wellbeing.POST("/browser", handlers.SyncBrowserTime)
			wellbeing.GET("/summary", handlers.GetWellbeingSummary)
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
	}

	log.Println("[meapi] Server listening on http://localhost:8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
