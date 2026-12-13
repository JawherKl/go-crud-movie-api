package main

import (
	"errors"
	"log"
	"os"

	"example.com/go-crud-api/auth"
	"example.com/go-crud-api/db"
	"example.com/go-crud-api/router"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatal("load environment: ", err)
	}
	if err := auth.ValidateConfig(); err != nil {
		log.Fatal(err)
	}

	db.InitPostgresDB()
	if err := router.InitRouter().Run(); err != nil {
		log.Fatal(err)
	}
}
