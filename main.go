package main

import (
	"aaapi/config"
	"aaapi/login"
	"aaapi/register"

	"net/http"

	//"aaapi/util"
	"github.com/labstack/echo/v4"
)

func main() {
	_, err := config.DatabaseInit()
	if err != nil {
		panic(err)
	}

	e := echo.New()
	e.GET("/resource", func(c echo.Context) error {
		c.String(http.StatusOK, "Hello, World!")
		return nil
	})
	e.GET("/login", login.Login)

	e.GET("/register", register.Register)
	e.Logger.Fatal(e.Start(":8080"))
}
