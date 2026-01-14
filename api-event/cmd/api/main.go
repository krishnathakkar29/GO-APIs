package main

import (
	"database/sql"
	"log"

	"github.com/krishnathakkar29/api-event/internal/database"
	"github.com/krishnathakkar29/api-event/internal/env"
	_ "github.com/joho/godotenv/autoload"
	_ "github.com/mattn/go-sqlite3"
)

type application struct {
	port      int
	jwtSecret string
	models    database.Models
}

func main() {
	db, err := sql.Open("sqlite3", "./data.db")

	if err != nil {
		log.Fatal("error in connecting to the database", err)
	}

	defer db.Close()

	models := database.NewModels(db)

	app := &application{
		port: env.GetEnvInt("PORT",8080),
		jwtSecret: env.GetEnvString("JWT_SECRET", "123"),
		models: models,
	}

	if err := app.serve() ; err != nil {
		log.Fatal("error starting the server " , err)
	}

}
