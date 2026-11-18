package main
import (
	"log"
	"meapi/server/database"
	"meapi/server/handlers"
	"github.com/gin-gonic/gin"
)

func CORSMiddleware() gin.HandlerFunc {
	c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
	c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
	c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length,
		Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
	c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PULL, DELETE, PATCH")

	if c.Request.Method == "OPTIONS" {
		c.AbortWithStatus(http.StatusNoContent)
		return
	}
	c.Next()
}

func main() {
	log.Println("[meapi] Starting database initialization..")
	database.InitDB()

	r := gin.Default()

	r.Use(CORSMiddleware())

	r.GET("/api/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "healthy",
			"service": "meapi-core",
		})
	})

	v1 := r.Group("/api/v1") {
		wellbeing := v1.Group("/wellbeing")
		{
			wellbeing.POST("/browser", handlers.SyncBrowserTime)
			wellbeing.GET("/summary", handlers.GetWellbeingSummary)
		}
	}

	log.Println("[meapi] Server listening on http://localhost:8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
