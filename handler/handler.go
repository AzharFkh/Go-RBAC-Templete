package handler

import (
	"net/http"
	"rbac-apply/config"
	"rbac-apply/models"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func LoginHandler(c *gin.Context) {
	var req LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request parameters",
		})
		return
	}
	var user models.User

	// logic untuk login (gunakan bcrypt)
	if err := config.DB.Preload("Roles").Where("username = ? AND password = ?", req.Username, req.Password).First(&user).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "User name or password is incorrect",
		})
		return
	}

	var roleNames []string

	for _, role := range user.Roles {
		roleNames = append(roleNames, role.Name)
	}

	expiration := time.Now().Add(time.Hour)

	claims := &models.JWTClaim{
		Username: user.Username,
		Roles:    roleNames,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiration),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(config.JWTKey)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to create token",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"username": user.Username,
		"token":    tokenString,
		"roles":    roleNames,
	})
}
