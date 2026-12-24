package routes

import (
    "backend/handlers"
    "backend/middleware"

    "github.com/go-chi/chi/v5"
    "gorm.io/gorm"
)

func SetupRouter(db *gorm.DB) *chi.Mux {
    r := chi.NewRouter()

    r.Route("/topics", func(r chi.Router) {
        r.Get("/", handlers.GetTopicsHandler(db))
        r.Post("/", handlers.CreateTopicHandler(db))
        r.Get("/{id}", handlers.GetTopicHandler(db))
        r.Put("/{id}", handlers.UpdateTopicHandler(db))
        r.Delete("/{id}", handlers.DeleteTopicHandler(db))

        r.Route("/{id}/posts", func(r chi.Router) {
            r.Get("/", handlers.GetPostsHandler(db))
            r.With(middleware.Authenticate).Post("/", handlers.CreatePostHandler(db))
        })
    })

    r.Route("/posts", func(r chi.Router) {
        r.Get("/{id}", handlers.GetPostHandler(db))
        r.With(middleware.Authenticate).Put("/{id}", handlers.UpdatePostHandler(db))
        r.With(middleware.Authenticate).Delete("/{id}", handlers.DeletePostHandler(db))

        r.Route("/{id}/comments", func(r chi.Router) {
            r.Get("/", handlers.GetCommentsHandler(db))
            r.With(middleware.Authenticate).Post("/", handlers.CreateCommentHandler(db))
        })

        r.Route("/{id}/reactions", func(r chi.Router) {
            r.Get("/", handlers.GetPostReactionsHandler(db))
            r.With(middleware.Authenticate).Post("/", handlers.CreatePostReactionHandler(db))
        })
    })

    r.Route("/comments", func(r chi.Router) {
        r.With(middleware.Authenticate).Put("/{id}", handlers.UpdateCommentHandler(db))
        r.With(middleware.Authenticate).Delete("/{id}", handlers.DeleteCommentHandler(db))

        r.Route("/{id}/reactions", func(r chi.Router) {
            r.Get("/", handlers.GetCommentReactionsHandler(db))
            r.With(middleware.Authenticate).Post("/", handlers.CreateCommentReactionHandler(db))
        })
    })

    r.Route("/post-reactions", func(r chi.Router) {
        r.With(middleware.Authenticate).Put("/{id}", handlers.UpdatePostReactionHandler(db))
        r.With(middleware.Authenticate).Delete("/{id}", handlers.DeletePostReactionHandler(db))
    })

    r.Route("/comment-reactions", func(r chi.Router) {
        r.With(middleware.Authenticate).Put("/{id}", handlers.UpdateCommentReactionHandler(db))
        r.With(middleware.Authenticate).Delete("/{id}", handlers.DeleteCommentReactionHandler(db))
    })

    r.Route("/users", func(r chi.Router) {
        r.Get("/", handlers.GetUsersHandler(db))
        r.Post("/", handlers.CreateUserHandler(db))
        r.Get("/{id}", handlers.GetUserHandler(db))
        r.Put("/{id}", handlers.UpdateUserHandler(db))
        r.Delete("/{id}", handlers.DeleteUserHandler(db))
    })

    r.Post("/login", handlers.LoginHandler(db))
    r.Post("/logout", handlers.Logout)

    return r
}