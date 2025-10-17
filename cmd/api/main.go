package main

import (
	"backend/internal/config"
	database "backend/internal/db"
	"backend/internal/pkg"
	customMiddleware "backend/internal/shared/custom-middleware"
	"backend/internal/shared/utils"
	"database/sql"
	"fmt"
	"log"

	"github.com/go-playground/validator/v10"
	"github.com/golang-jwt/jwt/v5"
	echojwt "github.com/labstack/echo-jwt/v4"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	_ "github.com/lib/pq"
	"github.com/pressly/goose/v3"
	echoSwagger "github.com/swaggo/echo-swagger"
	"golang.org/x/time/rate"
)

// @title Backend API
// @version 1.0
// @description This is your backend API documentation
// @host localhost:8080
// @BasePath /api

func main() {
	config.Init()
	database.Init()
	defer database.CloseDB()

	fmt.Println("Running database migrations")

	db, err := database.GetStdlibDB()
	if err != nil {
		log.Fatalf("Failed to get standard DB connection for migration")
	}

	//get the handle and then defer closing it
	defer func(db *sql.DB) {
		err := db.Close()
		if err != nil {
			log.Printf("WARN: Error closing migration DB handle: %v", err)
		}
	}(db)

	migrationDir := "internal/data/migrations"

	error := goose.Up(db, migrationDir)
	if error != nil {
		log.Fatalf("Failed to run migrations")
	}

	fmt.Println("Database migrations completed successfully")

	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())
	e.Use(middleware.RateLimiter(middleware.NewRateLimiterMemoryStore(rate.Limit(50))))

	e.HTTPErrorHandler = customMiddleware.ErrorHandlerMiddleware
	e.Validator = &customMiddleware.CustomValidator{Validator: validator.New()}

	pkg.PublicRoutesInit(e.Group("/api/public/v1"))

	jwtConfig := echojwt.Config{
		SigningKey:  []byte(config.GetEnv("JWT_SECRET", "")),
		TokenLookup: "header:Authorization",
		ContextKey:  "user",
		NewClaimsFunc: func(c echo.Context) jwt.Claims {
			return &utils.Claims{}
		},
	}
	protectedRoutes := e.Group("/api/v1")
	protectedRoutes.Use(echojwt.WithConfig(jwtConfig))
	pkg.AppRoutesInit(protectedRoutes)

	// Swagger endpoint
	e.GET("/swagger/*", echoSwagger.WrapHandler)

	log.Fatal(e.Start(config.GetEnv("SERVER_ADDR", "localhost:8080")))
}
