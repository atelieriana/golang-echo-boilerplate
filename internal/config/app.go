package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

func GetAppPort() string {
	appEnv := os.Getenv("APP_ENV")
	if appEnv != "production" {
		err := godotenv.Load()
		if err != nil {
			log.Println("Error loading .env file")
		}
	}

	port := os.Getenv("APP_PORT")
	return port
}
