package main

import (
	"log"
	"rbac-apply/config"
	"rbac-apply/router"
)

// @title           Go RBAC Template API
// @version         1.0
// @description     API documentation untuk template Role-Based Access Control (RBAC) di Golang.
// @description     Template ini menyediakan sistem autentikasi dan otorisasi dengan dukungan multi-role (Admin, User, Guest) menggunakan JWT.
// @description     
// @description     Cara menggunakan autentikasi pada Swagger:
// @description     1. Login menggunakan endpoint auth untuk mendapatkan token.
// @description     2. Klik tombol "Authorize" di atas.
// @description     3. Masukkan token dengan format: Bearer <spasi> <token Anda>.

// @host            localhost:8700
// @BasePath        

// @securityDefinitions.apikey BearerAuth
// @in              header
// @name            Authorization
// @description     Masukkan token JWT dengan format: Bearer {token}

func main() {
	config.LoadEnv()
	config.ConnectDB()

	r := router.SetupRouter()
	err := r.Run(":8700")

	if err != nil {
		log.Fatal("Server failed to start")
	}
}
