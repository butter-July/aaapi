package util

import (
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"github.com/labstack/echo/v4"
)

var jwtkey = []byte("secret_key")
var tokens []string

// 一堆jwt
type Claims struct {
	Username  string    `json:"username"`
	Id        int       `json:"id"`
	Email     string    `json:"email"`
	Password  string    `json:"password"`
	CreatedAt time.Time `json:"created_at"`
	jwt.RegisteredClaims
}

func GenerateToken(id int, password string) (string, error) {
	claims := Claims{
		Id:       id,
		Password: password,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(1 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(os.Getenv("SECRET_KET")))
	if err != nil {
		return "", err
	}
	return tokenString, nil
}

func ValidateToken(tokenString string) (*Claims, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(os.Getenv("SECRET_KET")), nil
	})
	if err != nil || !token.Valid {
		return nil, err
	}
	return claims, nil
}

// 这里是jwt认证

func ROleMiddleware(id int) echo.HandlerFunc {
	return func(c echo.Context) error {
		tokenString, err := c.Cookie("Authorization")
		if err != nil {
			c.JSON(http.StatusUnauthorized, "unauthorized")

			return nil
		}

		claim, err := ValidateToken(tokenString.Name)
		if err != nil {
			c.JSON(http.StatusUnauthorized, "unauthorized")

			return nil
		}
		if id == claim.Id {
			c.Set("id", claim.Id)
			c.Set("password", claim.Password)
		} else {
			c.JSON(http.StatusUnauthorized, "unauthorized")

			return nil

		}

		return nil
	}

}
