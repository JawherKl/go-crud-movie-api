package db

import (
	"fmt"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"example.com/go-crud-api/models"
	"example.com/go-crud-api/repositories"
)

var MovieRepo repositories.MovieRepository
var UserRepo repositories.UserRepository

func InitPostgresDB() {
	databaseURL := os.Getenv("DATABASE_URL")
	dsn := databaseURL
	if dsn == "" {
		dsn = fmt.Sprintf(
			"host=%s port=%s user=%s dbname=%s password=%s sslmode=disable",
			os.Getenv("DB_HOST"),
			os.Getenv("DB_PORT"),
			os.Getenv("DB_USER"),
			os.Getenv("DB_NAME"),
			os.Getenv("DB_PASSWORD"),
		)
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}

	if err := db.AutoMigrate(&repositories.Movie{}, &models.User{}); err != nil {
		log.Fatal(err)
	}
	MovieRepo = repositories.NewGormMovieRepository(db)
	UserRepo = repositories.NewGormUserRepository(db)
}
