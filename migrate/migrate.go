package main

import (
	"log"
	"rbac-apply/config"
	"rbac-apply/models"
	"rbac-apply/test"
)

func main() {

	config.LoadEnv()
	config.ConnectDB()

	err := config.DB.AutoMigrate(&models.User{}, &models.Role{}, &models.Permission{})

	if err != nil {
		log.Fatal("Failed to connect to database")
	}
	test.FeedData(config.DB)

	log.Println("Migrasi dan Seeding data berhasil!")
}
