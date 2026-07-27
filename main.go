package main

import (
	"log"
	"rbac-apply/config"
	"rbac-apply/router"
)


func main() {
	config.LoadEnv()
	config.ConnectDB()

	r := router.SetupRouter()
	err := r.Run(":8700")

	if err != nil {
		log.Fatal("Server failed to start")
	}
}
