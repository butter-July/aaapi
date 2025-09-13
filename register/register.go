package register

import (
	"aaapi/User"
	"aaapi/config"
	"fmt"
	"net/http"

	"github.com/labstack/echo/v4"
)

func Register(c echo.Context) error { //注册
	user := User.User{}
	db, err := config.DatabaseInit() //可是为什么显示会locked
	if err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}

	if err := c.Bind(&user); err != nil {
		c.JSON(http.StatusBadRequest, err.Error())
	}

	u := &User.User{
		user.Name,
		user.Id,
		user.Email,
		user.Password,
		user.CreatedAt,
	}
	db.SetMaxOpenConns(2)
	stmt, err := db.Prepare("INSERT INTO User(username,email,password) VALUES(?,?,?)")
	if err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}

	req, err := stmt.Exec(u.Name, u.Email, u.Password)
	if err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}

	affect, err := req.LastInsertId()
	fmt.Println(affect)
	return nil

}
