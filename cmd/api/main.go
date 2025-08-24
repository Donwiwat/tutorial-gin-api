package main

import (
	"database/sql"
	"fmt"
	_ "gin_api/docs"
	"gin_api/internal/database"
	"gin_api/internal/env"
	"log"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
	_ "github.com/joho/godotenv/autoload"
)

// @title Go Gin Rest API
// @version 1.0
// @description A rest API in GO using Gin framework
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Enter your bearer token in the format **Bearer &lt;token&gt;**

type application struct {
	port      int
	jwtSecret string
	models    database.Models
}

type DBConfig struct {
	User     string
	Password string
	Host     string
	Port     string
	Name     string
}

func LoadDBConfig() *DBConfig {
	return &DBConfig{
		User:     os.Getenv("PG_USER"),
		Password: os.Getenv("PG_PASSWORD"),
		Host:     os.Getenv("PG_HOST"),
		Port:     os.Getenv("PG_PORT"),
		Name:     os.Getenv("PG_DB"),
	}
}

// ทำเป็น method ของ struct
func createDSN(cfg *DBConfig) string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.Name,
	)
}

func main() {
	cfg := LoadDBConfig()
	dsn := createDSN(cfg)

	// ใช้ dsn ไป connect DB
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatal(err)
	}

	models := database.NewModels(db)
	app := &application{
		port:      env.GetEnvInt("PORT", 8080),
		jwtSecret: env.GetEnvString("JWT_SECRET", "some-secret-123456"),
		models:    models,
	}

	if err := app.serve(); err != nil {
		log.Fatal(err)
	}
}
