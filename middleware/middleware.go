package middleware

import (
	"fmt"
	"net/http"
	"rbac-apply/config"
	"rbac-apply/iam"
	"rbac-apply/models"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {

		authHeader := c.GetHeader("Authorization")

		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token tidak ditemukan"})
			c.Abort()
			return
		}
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		claims := &models.JWTClaim{}

		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {

			// cheking token
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("algoritma token tidak valid") // Tolak jika tidak sesuai
			}

			return config.JWTKey, nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token tidak valid"})
			c.Abort()
			return
		}
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("roles", claims.Roles)
		c.Next()
	}
}

func RoleMiddleware(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRolesContext, exists := c.Get("roles")
		if !exists {
			c.JSON(http.StatusForbidden, gin.H{"error": "Role tidak ditemukan"})
			c.Abort()
			return
		}

		userRoles := userRolesContext.([]string)
		hasAccess := false

		for _, uRole := range userRoles {
			for _, aRole := range allowedRoles {
				if strings.ToLower(uRole) == strings.ToLower(aRole) {
					hasAccess = true
					break
				}
			}
		}
		if !hasAccess {
			c.JSON(http.StatusForbidden, gin.H{"error": "Akses ditolak"})
			c.Abort()
			return
		}
		c.Next()
	}
}

// PermissionMiddleware memverifikasi apakah user memiliki SEMUA permission yang dibutuhkan (logika AND).
func PermissionMiddleware(requiredPermissions ...string) gin.HandlerFunc {
	return requirePermissions(true, requiredPermissions...)
}

// PermissionAnyMiddleware memverifikasi apakah user memiliki SALAH SATU permission yang dibutuhkan (logika OR).
func PermissionAnyMiddleware(requiredPermissions ...string) gin.HandlerFunc {
	return requirePermissions(false, requiredPermissions...)
}

func requirePermissions(matchAll bool, requiredPermissions ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userIDVal, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID tidak ditemukan di token"})
			c.Abort()
			return
		}

		userID, ok := userIDVal.(uint)
		if !ok || userID == 0 {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID tidak valid"})
			c.Abort()
			return
		}

		userPerms, err := iam.GetUserPermissions(config.DB, userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memuat permission user"})
			c.Abort()
			return
		}

		permSet := make(map[string]struct{}, len(userPerms))
		for _, p := range userPerms {
			permSet[strings.ToLower(p)] = struct{}{}
		}

		if !hasRequiredPermissions(permSet, matchAll, requiredPermissions) {
			c.JSON(http.StatusForbidden, gin.H{
				"error":                "Akses ditolak: permission tidak mencukupi",
				"required_permissions": requiredPermissions,
			})
			c.Abort()
			return
		}

		c.Set("permissions", userPerms)
		c.Next()
	}
}

func hasRequiredPermissions(permSet map[string]struct{}, matchAll bool, required []string) bool {
	if len(required) == 0 {
		return true
	}
	for _, reqPerm := range required {
		_, found := permSet[strings.ToLower(reqPerm)]
		if matchAll && !found {
			return false
		}
		if !matchAll && found {
			return true
		}
	}
	return matchAll
}