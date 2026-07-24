package test

import (
	"rbac-apply/models"

	"gorm.io/gorm"
)

func FeedData(db *gorm.DB) {
	adminRole := models.Role{Name: "admin"}
	userRole := models.Role{Name: "user"}
	db.FirstOrCreate(&adminRole, models.Role{Name: "admin"})
	db.FirstOrCreate(&userRole, models.Role{Name: "user"})

	db.FirstOrCreate(&models.User{Username: "budi_admin", Password: "123", Roles: []models.Role{adminRole}}, models.User{Username: "budi_admin"})
	db.FirstOrCreate(&models.User{Username: "andi_user", Password: "123", Roles: []models.Role{userRole}}, models.User{Username: "andi_user"})
}
