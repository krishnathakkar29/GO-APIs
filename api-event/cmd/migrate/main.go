package main

import (
	"database/sql"
	"log"
	"os"

	"github.com/golang-migrate/migrate"
	"github.com/golang-migrate/migrate/database/sqlite3"
	"github.com/golang-migrate/migrate/source/file"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("please provide a migration direction: 'up' or 'down'")
	}

	direction := os.Args[1]

	db, err := sql.Open("sqlite3", "./data.db")

	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer db.Close()

	instance, err := sqlite3.WithInstance(db, &sqlite3.Config{})

	if err != nil {
		log.Fatalf("failed to create sqlite3 instance: %v", err)
	}

	fSrc, err := (&file.File{}).Open("cmd/migrate/migrations")

	if err != nil {
		log.Fatalf("failed to open migration files: %v", err)
	}

	m , err := migrate.NewWithInstance("file",fSrc, "sqlite3" , instance)

	if err != nil {
		log.Fatalf("failed to create migrate instance: %v", err)
	}

	switch direction {
		case "up":
			if err := m.Up(); err != nil && err != migrate.ErrNoChange {
				log.Fatalf("migration up failed: %v", err)
			}
		case "down": 
			if err := m.Down(); err != nil && err != migrate.ErrNoChange {
				log.Fatalf("migration down failed: %v", err)
			}
		default:
			log.Fatalf("unknown migration direction: %s", direction)
	}

}
