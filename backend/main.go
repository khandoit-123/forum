package main

import (
    "log"
    "net/http"

    "backend/database"
    "backend/routes"
    "github.com/joho/godotenv"
)

func main() {
    err := godotenv.Load()
    if err != nil {
        log.Fatal("Error loading .env file")
    }
    db, err := database.ConnectDatabase()
	if err != nil {
		log.Fatal(err)
	}

    err = database.Migrate(db)
	if err != nil {
		log.Fatal(err)
	}

    r := routes.SetupRouter(db)

    log.Println("Server running on port 8080")
    log.Fatal(http.ListenAndServe(":8080", r))
}