package controllers

import (
	"net/http"
	"os"
	"time"
	"strings"

	"go-backend/config"
	"go-backend/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"github.com/alexandrevicenzi/unchained"
)

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	Access  string `json:"access"`
	Refresh string `json:"refresh"`
}

// checkPasswordHash checks the password against a typical Django hash
// using the unchained library for pbkdf2_sha256 and bcrypt as a fallback.
func checkPasswordHash(password, hash string) bool {
	// If it's a Django hash (starts with an algorithm identifier like pbkdf2_sha256)
	if strings.HasPrefix(hash, "pbkdf2_sha256$") {
		valid, err := unchained.CheckPassword(password, hash)
		if err != nil {
			return false
		}
		return valid
	}

	// Fallback to basic bcrypt compare
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var user models.CustomUser
	// Search by username
	if err := config.DB.Where("username = ?", req.Username).First(&user).Error; err != nil {
		// Try by email if username fails
		if err := config.DB.Where("email = ?", req.Username).First(&user).Error; err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
			return
		}
	}

	// Password validation
	// Currently basic implementation, replace with unchained or full PBKDF2 implementation if using django default hashes.
	// We will attempt bcrypt comparison. If it fails, we will reject.
	// For real production with Django hashes, you must implement pbkdf2 validation!
	if !checkPasswordHash(req.Password, user.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	// Generate JWT Tokens
	secretKey := os.Getenv("SECRET_KEY")
	if secretKey == "" {
		secretKey = "django-insecure-fallback-key"
	}

	accessClaims := jwt.MapClaims{
		"user_id": user.ID,
		"exp":     time.Now().Add(time.Minute * 15).Unix(),
	}
	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessString, err := accessToken.SignedString([]byte(secretKey))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not generate token"})
		return
	}

	refreshClaims := jwt.MapClaims{
		"user_id": user.ID,
		"exp":     time.Now().Add(time.Hour * 24).Unix(),
	}
	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshString, _ := refreshToken.SignedString([]byte(secretKey))

	// Get specific user role details to append
	var roleData interface{}
	switch user.UserType {
	case "1": // SA
		var sa models.SA
		config.DB.Where("admin_id = ?", user.ID).First(&sa)
		roleData = sa
	case "2": // Staff
		var staff models.Staff
		config.DB.Where("admin_id = ?", user.ID).First(&staff)
		roleData = staff
	case "3": // Agent
		var agent models.Agent
		config.DB.Where("admin_id = ?", user.ID).First(&agent)
		roleData = agent
	case "4": // Client
		var client models.Client
		config.DB.Where("admin_id = ?", user.ID).First(&client)
		roleData = client
	}

	c.JSON(http.StatusOK, gin.H{
		"access":  accessString,
		"refresh": refreshString,
		"user": gin.H{
			"id":         user.ID,
			"username":   user.Username,
			"email":      user.Email,
			"first_name": user.FirstName,
			"last_name":  user.LastName,
			"user_type":  user.UserType,
			"role_data":  roleData,
		},
	})
}
