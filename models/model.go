package models

import "github.com/golang-jwt/jwt/v5"

type Role struct {
	ID   uint   `gorm:"primaryKey"`
	Name string `gorm:"unique"` // admin, user, guest
}

type User struct {
	ID       uint   `gorm:"primary_key"`
	Username string `gorm:"unique"`
	Password string // use bcrypt
	Roles    []Role `gorm:"many2many:user_roles"`
}

type JWTClaim struct {
	Username string   `json:"username"`
	Roles    []string `json:"roles"`
	jwt.RegisteredClaims
}
