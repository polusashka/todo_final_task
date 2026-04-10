package main

import (
	"go_final_project/api"
	"go_final_project/db"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}
	password := os.Getenv("TODO_PASSWORD")
	if password == "" {
		log.Fatal("TODO_PASSWORD is required")
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("JWT_SECRET is required")
	}

	dbPath := os.Getenv("TODO_DBFILE")
	if dbPath == "" {
		dbPath = "scheduler.db"
		log.Printf("TODO_DBFILE not set, using default: %s", dbPath)
	}

	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
	}

	db.Init(dbPath)
	webDir := "./web"

	api.Init(password, jwtSecret)
	addr := ":" + port
	http.Handle("/", http.FileServer(http.Dir(webDir)))
	http.ListenAndServe(addr, nil)

}
