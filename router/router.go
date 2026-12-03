package router

import (
	"rbac-apply/handler"
	"rbac-apply/middleware"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	_ "rbac-apply/docs"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	// untuk swagger
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	r.POST("/login", handler.LoginHandler)

	r.GET("/public/pages", handler.GetPages )

	userGroup := r.Group("/user")
	userGroup.Use(middleware.AuthMiddleware(), middleware.PermissionMiddleware("pages:create"))
	{
		userGroup.POST("/pages", handler.CreatePages)
	}

	adminGroup := r.Group("/admin")
	adminGroup.Use(middleware.AuthMiddleware(), middleware.PermissionMiddleware("pages:delete"))
	{
		adminGroup.DELETE("/pages/:id", handler.DeletePages)
	}

	// Contoh template resource CRUD berbasis permission (tinggal copy-paste untuk fitur baru)
	pagesGroup := r.Group("/pages")
	pagesGroup.Use(middleware.AuthMiddleware())
	{
		pagesGroup.GET("", middleware.PermissionMiddleware("pages:read"), handler.GetProtectedPages)
		pagesGroup.POST("", middleware.PermissionMiddleware("pages:create"), handler.CreatePages)
		pagesGroup.PUT("/:id", middleware.PermissionAnyMiddleware("pages:update", "pages:create"), handler.UpdatePages)
		pagesGroup.DELETE("/:id", middleware.PermissionMiddleware("pages:delete"), handler.DeletePages)
	}

	iamGroup := r.Group("/iam")
	iamGroup.Use(middleware.AuthMiddleware())
	{
		iamGroup.GET("/me", handler.GetMyPermissions)

		iamGroup.GET("/permissions", middleware.PermissionMiddleware("iam:read"), handler.ListPermissions)
		iamGroup.POST("/permissions", middleware.PermissionMiddleware("iam:manage"), handler.CreatePermission)
		iamGroup.PUT("/permissions/:id", middleware.PermissionMiddleware("iam:manage"), handler.UpdatePermission)
		iamGroup.DELETE("/permissions/:id", middleware.PermissionMiddleware("iam:manage"), handler.DeletePermission)

		iamGroup.GET("/roles", middleware.PermissionMiddleware("iam:read"), handler.ListRoles)
		iamGroup.POST("/roles", middleware.PermissionMiddleware("iam:manage"), handler.CreateRole)
		iamGroup.PUT("/roles/:id", middleware.PermissionMiddleware("iam:manage"), handler.UpdateRole)
		iamGroup.DELETE("/roles/:id", middleware.PermissionMiddleware("iam:manage"), handler.DeleteRole)
		iamGroup.PUT("/roles/:id/permissions", middleware.PermissionMiddleware("iam:manage"), handler.UpdateRolePermissions)

		iamGroup.GET("/users", middleware.PermissionMiddleware("iam:read"), handler.ListUsers)
		iamGroup.POST("/users", middleware.PermissionMiddleware("iam:manage"), handler.CreateUser)
		iamGroup.DELETE("/users/:id", middleware.PermissionMiddleware("iam:manage"), handler.DeleteUser)
		iamGroup.PUT("/users/:id/roles", middleware.PermissionMiddleware("iam:manage"), handler.UpdateUserRoles)
	}
	return r
}
