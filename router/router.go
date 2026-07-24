package router

import (
	"net/http"
	"rbac-apply/handler"
	"rbac-apply/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()
	r.POST("/login", handler.LoginHandler)

	r.GET("/public/articles", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "public access endpoint"})
	})

	userGroup := r.Group("/user")
	userGroup.Use(middleware.AuthMiddleware(), middleware.RoleMiddleware("user", "admin"))
	{
		userGroup.POST("/articles", func(c *gin.Context) {
			username, _ := c.Get("username")
			c.JSON(http.StatusOK, gin.H{"message": "dibuat oleh " + username.(string)})
		})
	}

	adminGroup := r.Group("/admin")
	adminGroup.Use(middleware.AuthMiddleware(), middleware.RoleMiddleware("admin"))
	{
		adminGroup.DELETE("/articles/:id", func(c *gin.Context) {
			id := c.Param("id")
			c.JSON(http.StatusOK, gin.H{
				"message": "article dihapus oleh admin",
				"id":      id,
			})
		})
	}
	return r
}
