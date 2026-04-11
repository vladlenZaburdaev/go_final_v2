package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"go_final_project/pkg/api"
	"go_final_project/pkg/db"
)

func main() {
	dbFile := os.Getenv("TODO_DBFILE")
	if dbFile == "" {
		dbFile = "scheduler.db"
	}

	if err := db.Init(dbFile); err != nil {
		log.Fatal("Database initialization error:", err)
	}
	defer db.Close()

	fmt.Println("The database has been successfully initialized")

	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
	}

	mux := http.NewServeMux()

	api.RegisterHandlers(mux)

	webDir := "./web"
	fs := http.FileServer(http.Dir(webDir))
	mux.Handle("/", fs)

	fmt.Printf("The server is running on the port %s\n", port)
	fmt.Printf("Open http://localhost:%s\n", port)

	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal("Server startup error:", err)
	}
}
