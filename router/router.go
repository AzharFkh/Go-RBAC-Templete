package router

import (
	"rbac-apply/handler"
	"rbac-apply/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	r.POST("/login", handler.LoginHandler)

	r.GET("/public/pages", handler.GetPages )

	userGroup := r.Group("/user")
	userGroup.Use(middleware.AuthMiddleware(), middleware.RoleMiddleware("user", "admin"))
	{
		userGroup.POST("/pages", handler.CreatePages)
	}

	adminGroup := r.Group("/admin")
	adminGroup.Use(middleware.AuthMiddleware(), middleware.RoleMiddleware("admin"))
	{
		adminGroup.DELETE("/pages/:id", handler.DeletePages)
	}
	return r
}
