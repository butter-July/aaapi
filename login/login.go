package login

import (
	"aaapi/util"
	"context"
	"database/sql"
	"fmt"
	"net/http"
	//"strconv"
	"time"

	"aaapi/User"
	//"github.com/golang-jwt/jwt/v4"
	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"
)

type UsersInfo struct {
	db *sql.DB
}

func (DB *UsersInfo) checkId(email string) bool {
	var foundemail string
	err := DB.db.QueryRow("SELECT id FROM User WHERE id = ?", email).Scan(&foundemail)
	return err == nil
}
func Login(c echo.Context) error {

	/*	Id, err := strconv.Atoi(c.FormValue("id"))
		password := c.FormValue("password")
		util.GenerateToken(Id, password)
		claims := &util.Claims{
			Username: "admin",
			Id:       1,
			Email:    "admin",
			Password: password,
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour * time.Duration(1))),
			},
			CreatedAt: time.Now(),
			//这是注册了吧
		}

		tokens := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		t, err := tokens.SignedString([]byte("secret_key"))
		if err != nil {
			panic(err)
		}

		return c.JSON(http.StatusOK, echo.Map{"token": t})
	*/ //我在干嘛，为什么获得了一个token在网页界面啊
	var userdb UsersInfo
	var user User.User

	if err := c.Bind(&user); err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}
	_, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	//var existUser User.User

	err := userdb.checkId(user.Email)
	if err == false {
		c.JSON(http.StatusUnauthorized, "Invalid id")
	}

	fmt.Println(bcrypt.CompareHashAndPassword([]byte(user.Email), []byte(user.Password)))
	if err := bcrypt.CompareHashAndPassword([]byte(user.Email), []byte(user.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, "password or email wrong")
	}

	toString, _ := util.GenerateToken(user.Id, user.Password)
	c.JSON(http.StatusOK, toString)
	return nil

}
