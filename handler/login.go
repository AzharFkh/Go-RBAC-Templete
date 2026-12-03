package handler

import (
	"net/http"
	"rbac-apply/config"
	"rbac-apply/iam"
	"rbac-apply/models"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type LoginRequest struct {
	Username string `json:"username" example:"admin"`
	Password string `json:"password" example:"password"`
}

// @Summary     Login User & Dapatkan Token
// @Description Endpoint autentikasi untuk memverifikasi kredensial user. Jika berhasil, mengembalikan JWT token yang berisi informasi data diri dan "Roles" untuk digunakan pada endpoint yang diamankan oleh middleware RBAC.
// @Tags        Auth
// @Accept      json
// @Produce     json
// @Param       request body LoginRequest true "Payload Kredensial User"
// @Success     200 {object} map[string]interface{} "Berhasil login, mengembalikan token dan roles"
// @Failure     400 {object} map[string]interface{} "Bad Request - Format JSON salah atau kredensial tidak cocok"
// @Failure     500 {object} map[string]interface{} "Internal Server Error - Gagal membuat token JWT"
// @Router      /login [post]
func LoginHandler(c *gin.Context) {
	var req LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request parameters",
		})
		return
	}
	var user models.User

	// Verifikasi user & password menggunakan bcrypt
	if err := config.DB.Preload("Roles.Permissions").Where("username = ?", req.Username).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Username or password is incorrect",
		})
		return
	}
	if !iam.CheckPassword(user.Password, req.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Username or password is incorrect",
		})
		return
	}

	var roleNames []string

	for _, role := range user.Roles {
		roleNames = append(roleNames, role.Name)
	}

	permissions := iam.ExtractUniquePermissions(user.Roles)
	iam.Cache.Set(user.ID, permissions)

	expiration := time.Now().Add(time.Hour)

	claims := &models.JWTClaim{
		UserID:   user.ID,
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
		"username":    user.Username,
		"token":       tokenString,
		"roles":       roleNames,
		"permissions": permissions,
	})
}
