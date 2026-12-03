package test

import (
	"log"
	"rbac-apply/iam"
	"rbac-apply/models"
	"strings"

	"gorm.io/gorm"
)

func FeedData(db *gorm.DB) {
	// 1. Seed default permissions
	permSeeds := []models.Permission{
		{Name: "pages:read", Description: "Melihat halaman"},
		{Name: "pages:create", Description: "Membuat halaman baru"},
		{Name: "pages:update", Description: "Mengubah halaman"},
		{Name: "pages:delete", Description: "Menghapus halaman"},
		{Name: "iam:read", Description: "Melihat data user, role, dan permission"},
		{Name: "iam:manage", Description: "Mengelola role, permission, dan assignment user"},
	}

	permMap := make(map[string]models.Permission, len(permSeeds))
	for _, p := range permSeeds {
		perm := p
		db.FirstOrCreate(&perm, models.Permission{Name: p.Name})
		permMap[p.Name] = perm
	}

	// 2. Seed roles & attach permissions
	adminRole := models.Role{Name: "admin"}
	userRole := models.Role{Name: "user"}
	db.FirstOrCreate(&adminRole, models.Role{Name: "admin"})
	db.FirstOrCreate(&userRole, models.Role{Name: "user"})

	db.Model(&adminRole).Association("Permissions").Replace([]models.Permission{
		permMap["pages:read"],
		permMap["pages:create"],
		permMap["pages:update"],
		permMap["pages:delete"],
		permMap["iam:read"],
		permMap["iam:manage"],
	})

	db.Model(&userRole).Association("Permissions").Replace([]models.Permission{
		permMap["pages:read"],
		permMap["pages:create"],
	})

	// 3. Seed default users dengan password bcrypt
	hash123, err := iam.HashPassword("123")
	if err != nil {
		log.Fatalf("gagal hash password seeder: %v", err)
	}
	hashAdmin, err := iam.HashPassword("password")
	if err != nil {
		log.Fatalf("gagal hash password admin seeder: %v", err)
	}

	seedUsers := []struct {
		Username       string
		HashedPassword string
		Roles          []models.Role
	}{
		{Username: "admin", HashedPassword: hashAdmin, Roles: []models.Role{adminRole}},
		{Username: "budi_admin", HashedPassword: hash123, Roles: []models.Role{adminRole}},
		{Username: "andi_user", HashedPassword: hash123, Roles: []models.Role{userRole}},
	}

	for _, u := range seedUsers {
		user := models.User{
			Username: u.Username,
			Password: u.HashedPassword,
			Roles:    u.Roles,
		}
		db.FirstOrCreate(&user, models.User{Username: u.Username})
		// Upgrade password plaintext lama jika user sudah ada sebelum migrasi bcrypt
		if !strings.HasPrefix(user.Password, "$2") {
			db.Model(&user).Update("password", u.HashedPassword)
		}
		db.Model(&user).Association("Roles").Replace(u.Roles)
	}
}
