package main

import (
	"go_final_project/api"
	"go_final_project/db"
	"net/http"
	"os"
)

func main() {
	dbPath := os.Getenv("TODO_DBFILE")
	if dbPath == "" {
		dbPath = "scheduler.db"
	}
	db.Init(dbPath)
	os.Setenv("TODO_PASSWORD", "12345")
	os.Setenv("JWT_SECRET", "secret")
	webDir := "./web"

	api.Init()
	http.Handle("/", http.FileServer(http.Dir(webDir)))
	http.ListenAndServe(":7540", nil)

}
