package main

import (
    "log"
    "net/http"
    

    "backend/models"
    "backend/handlers"

    "github.com/go-chi/chi/v5"
)

func main() {
    db, err := connectDatabase()
    if err != nil {
        log.Fatal(err)
    }

    err = db.AutoMigrate(
        &models.User{},
        &models.Topic{},
        &models.Post{},
        &models.Comment{},
    )

    if err != nil {
        log.Fatal(err)
    }

    r := chi.NewRouter()

    // Registering routes
    r.Get("/topics", handlers.GetTopicsHandler(db))
    r.Post("/topics", handlers.CreateTopicHandler(db))
    r.Get("/topics/{id}", handlers.GetTopicHandler(db))

    log.Println("Server running on port 8080")
    err = http.ListenAndServe(":8080", r)
    if err != nil {
        log.Fatal(err)
    }
}