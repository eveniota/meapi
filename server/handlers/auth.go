package handlers

import (
	"crypto/subtle"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Passowrd string `json:"password" binding:"required"`
}

func Login(c *gin.Context) {
	adminUser := os.Getenv("ADMIN_USERNAME")
	adminPassHash := os.Getenv("ADMIN_PASSWORD_HASH")
	jwtSecret := os.Getenv("JWT_SECRET")

	if adminUser == "" || adminPassHash == "" || jwtSecret == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "auth is not configured on server"})
		return
	}

	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "username and password are required"})
		return
	}

	userMatch := subtle.ConstantTimeCompare([]byte(req.Username), []byte(adminUser)) == 1
	passErr := bcrypt.CompareHashAndPassword([]byte(adminPassHash), []byte(req.Password))

	if !userMatch || passErr != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	claims := jwt.MapClaims{
		"sub": adminUser,
		"exp": time.now().Add(7 * 24 * time.Hour).Unix(),
		"iat": time.now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(jwtSecret))

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create token"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"token": signed,
		"user":  adminUser,
	})
}
