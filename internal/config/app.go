package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

func GetAppPort() string {
	err := godotenv.Load()
	if err != nil {
		log.Println("Error loading .env file")
	}

	port := os.Getenv("APP_PORT")
	return port
}
