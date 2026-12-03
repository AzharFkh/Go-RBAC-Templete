package models

import "github.com/golang-jwt/jwt/v5"

type Permission struct {
	ID          uint   `gorm:"primaryKey" json:"id"`
	Name        string `gorm:"unique;not null" json:"name"` // contoh: pages:read, pages:create, pages:delete, iam:manage
	Description string `json:"description"`
}

type Role struct {
	ID          uint         `gorm:"primaryKey" json:"id"`
	Name        string       `gorm:"unique;not null" json:"name"` // admin, user, guest
	Permissions []Permission `gorm:"many2many:role_permissions" json:"permissions,omitempty"`
}

type User struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	Username string `gorm:"unique;not null" json:"username"`
	Password string `json:"-"` // use bcrypt
	Roles    []Role `gorm:"many2many:user_roles" json:"roles,omitempty"`
}

type JWTClaim struct {
	UserID   uint     `json:"user_id"`
	Username string   `json:"username"`
	Roles    []string `json:"roles"`
	jwt.RegisteredClaims
}
