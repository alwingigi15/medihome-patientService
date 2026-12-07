package main

import (
	"log"
	"net/http"
	"os"

	"PatientService/config"
	"PatientService/routes"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	if _, err := config.LoadConfig(); err != nil {
		log.Fatal("can't load the Config:", err)
	}

	db, err := config.Dbconnection()
	if err != nil {
		log.Fatalf("Could not connect to the database: %v", err)
	}
	defer config.CloseDB()

	if err := config.MigrationTable(); err != nil {
		log.Fatal("Error Performing migration:", err)
	}

	log.Println("PatientService started; database connection is ready.")
	port := os.Getenv("PORT")
	if port == "" {
		port = "8085"
	}
	if port[0] != ':' {
		port = ":" + port
	}

	server := http.Server{
		Addr:    port,
		Handler: routes.Register(db),
	}
	log.Printf("HTTP server listening on http://localhost%s", port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("HTTP server stopped: %v", err)
	}
}
