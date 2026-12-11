package hello_world

import (
	"boiler-plate-echo/internal/response"
	"net/http"

	"github.com/labstack/echo/v5"
)

func HelloWorldHandler(c *echo.Context) error {
	return c.JSON(http.StatusOK, response.SingleResponse{
		HttpCode: http.StatusOK,
		Message:  "Success",
		Data:     "Hello World",
	})
}
