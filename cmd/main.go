package main

import (
	"boiler-plate-echo/internal/config"
	"boiler-plate-echo/internal/database"
	"boiler-plate-echo/internal/server"
	"fmt"
	"log"
	"os"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"gorm.io/gorm"
)

func main() {
	var db *gorm.DB

	// Init echo and .env
	runEcho := echo.New()
	port := config.GetAppPort()

	// Setup Middleware
	runEcho.Use(middleware.RequestLogger())
	runEcho.Use(middleware.Recover())

	// Open Connection to Database
	dbEnginee := os.Getenv("DB_ENGINE")
	if dbEnginee == "pgsql" {
		db, err := database.ConnectPostgres()
		if err != nil {
			fmt.Println(err)
		}
		defer func() {
			sqlDB, _ := db.DB()
			if errClose := sqlDB.Close(); errClose != nil {
				fmt.Println(errClose)
			}
		}()
	}

	// Registering Route
	server.RegisterRoute(runEcho, db)
	if err := runEcho.Start(":" + port); err != nil {
		log.Fatal(err)
	}
}
