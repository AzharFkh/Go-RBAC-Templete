package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB
var JWTKey = []byte(os.Getenv("JWT_KEY")) 

func LoadEnv() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Failed to get .env")
	}
	JWTKey = []byte(os.Getenv("JWT_KEY"))
}

func ConnectDB() {
	var err error
	dsn := os.Getenv("DB_URL")

	if dsn == "" {
		log.Fatal("DB_URL di file .env kosong atau tidak ditemukan!")
	}

	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		log.Fatal("Failed to connect to database")
	}

}
