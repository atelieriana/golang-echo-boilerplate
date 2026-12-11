package server

import (
	"boiler-plate-echo/internal/domain/hello_world"

	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

func RegisterRoute(echo *echo.Echo, db *gorm.DB) {
	// Register Below
	echo.GET("/", hello_world.HelloWorldHandler)
}
