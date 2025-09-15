package router

import (
	"aaapi/database/model"
	"database/sql"
	"errors"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"golang.org/x/crypto/bcrypt"

	"net/http"
	"sync"

	_ "github.com/mattn/go-sqlite3"
)

type ErrorResponse struct {
	Error string `json:"error"`
}

type Server struct {
	database *sql.DB

	sessionTokens map[int]string

	sessionTokenLocker sync.RWMutex
}

func (s *Server) Run() error {
	router := echo.New()
	router.HideBanner = true
	router.HidePort = true

	router.Use(middleware.Recover())

	router.POST("/login", s.Login)
	router.POST("/register", s.Register)

	router.GET("/users/:userID", s.UserInfo, s.AuthMiddleware)

	router.HTTPErrorHandler = func(err error, c echo.Context) {
		_ = c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
	}

	return router.Start(":8000")
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	SessionToken string `json:"session_token"`
}

func (s *Server) Login(c echo.Context) error {
	var request LoginRequest
	if err := c.Bind(&request); err != nil {
		return c.JSON(http.StatusBadRequest, err)
	}

	var user model.User
	if err := s.database.
		QueryRow("SELECT id, name, email, password, created_at FROM users WHERE email = ?", request.Email).
		Scan(&user.ID, &user.Name, &user.Email, &user.Password, &user.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return c.JSON(http.StatusUnauthorized, ErrorResponse{
				Error: "invalid email or password",
			})
		}

		return c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error: " internet error ",
		})

	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(request.Password)); err != nil {
		return c.JSON(http.StatusUnauthorized, ErrorResponse{
			Error: "invalid email or password",
		})
	}

	sessionToken := uuid.New().String()

	s.sessionTokenLocker.Lock()
	defer s.sessionTokenLocker.Unlock()

	s.sessionTokens[user.ID] = sessionToken

	return c.JSON(http.StatusOK, LoginResponse{
		SessionToken: sessionToken,
	})
}

type RegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}
type RegisterResponse struct {
	ID        int       `json:"id"`
	CreatedAt time.Time `json:"created_at"`
}

func (s *Server) Register(c echo.Context) error {
	var request RegisterRequest
	if err := c.Bind(&request); err != nil {
		return c.JSON(http.StatusBadRequest, err)
	}

	var userID int
	if err := s.database.QueryRowContext(c.Request().Context(), "SELECT id FROM users WHERE email = ?", request.Email).Scan(&userID); err == nil {
		return errors.New("user with this email already exists")
	} else if !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	var user model.User
	if err := s.database.
		QueryRow("INSERT INTO users (name, email, password) VALUES (?, ?, ?) RETURNING id, created_at", request.Name, request.Email, passwordHash).
		Scan(&user.ID, &user.CreatedAt); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, RegisterResponse{
		ID:        user.ID,
		CreatedAt: time.Unix(user.CreatedAt, 0),
	})
}

type UserInfoResponse struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

func (s *Server) UserInfo(c echo.Context) error {
	userID, err := strconv.Atoi(c.Param("userID"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "invalid user id",
		})
	}
	var user model.User
	if err := s.database.
		QueryRow("SELECT * FROM users WHERE Id =$1", userID).
		Scan(&user.ID, &user.Name, &user.Email, &user.Password, &user.CreatedAt); err != nil {
		return c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
	}
	return c.JSON(http.StatusOK, UserInfoResponse{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: time.Unix(user.CreatedAt, 0),
	})

}
func (s *Server) AuthMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		userID, err := strconv.Atoi(c.Param("userID"))
		if err != nil {
			return c.JSON(http.StatusBadRequest, ErrorResponse{
				Error: "Invalid user id",
			})
		}
		s.sessionTokenLocker.Lock()
		defer s.sessionTokenLocker.Unlock()

		if sessionTken, found := s.sessionTokens[userID]; !found || sessionTken != c.Request().Header.Get("X-Session-Token") {
			return c.JSON(http.StatusUnauthorized, ErrorResponse{
				Error: "invalid token",
			})
		}
		return next(c)
	}
}

func NewServer(database *sql.DB) *Server {
	return &Server{
		database:      database,
		sessionTokens: make(map[int]string),
	}
}
