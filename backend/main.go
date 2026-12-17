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
        &models.PostReaction{},
        &models.CommentReaction{},
    )

    if err != nil {
        log.Fatal(err)
    }

    r := chi.NewRouter()

    // Registering routes
    r.Route("/topics", func(r chi.Router) {
        r.Get("/", handlers.GetTopicsHandler(db))
        r.Post("/", handlers.CreateTopicHandler(db))
        r.Get("/{id}", handlers.GetTopicHandler(db))
        r.Put("/{id}", handlers.UpdateTopicHandler(db))
        r.Delete("/{id}", handlers.DeleteTopicHandler(db))
    })

    r.Route("/posts", func(r chi.Router) {
        r.Get("/", handlers.GetPostsHandler(db))
        r.Post("/", handlers.CreatePostHandler(db))
        r.Get("/{id}", handlers.GetPostHandler(db))
        r.Put("/{id}", handlers.UpdatePostHandler(db))
        r.Delete("/{id}", handlers.DeletePostHandler(db))
    })

    r.Route("/comments", func(r chi.Router) {
        r.Get("/", handlers.GetCommentsHandler(db))
        r.Post("/", handlers.CreateCommentHandler(db))
        r.Put("/{id}", handlers.UpdateCommentHandler(db))
        r.Delete("/{id}", handlers.DeleteCommentHandler(db))
    })

    r.Route("/posts/{id}/reactions", func(r chi.Router) {
        r.Get("/", handlers.GetPostReactionsHandler(db))
        r.Post("/", handlers.CreatePostReactionHandler(db))
        r.Put("/", handlers.UpdatePostReactionHandler(db))
        r.Delete("/", handlers.DeletePostReactionHandler(db))
    })

    log.Println("Server running on port 8080")
    err = http.ListenAndServe(":8080", r)
    if err != nil {
        log.Fatal(err)
    }
}