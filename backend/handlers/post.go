package handlers

import (
	"encoding/json"
	"net/http"
    "strconv"
    "errors"

	"backend/generated"
	"backend/models"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

func GetPostsHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		posts, err := generated.Query[models.Post](db).GetAll(r.Context())

        if err != nil {
            http.Error(w, "Failed to retrieve posts", http.StatusInternalServerError)
            return
        }

		w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(posts)
	}
}

func CreatePostHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
        var post models.Post

        err := json.NewDecoder(r.Body).Decode(&post)

        if err != nil {
            http.Error(w, "Invalid request body", http.StatusBadRequest)
            return
        }

		err = gorm.G[models.Post](db).Create(r.Context(), &post)

        if err != nil {
            http.Error(w, "Failed to create post", http.StatusInternalServerError)
            return
        }

        w.WriteHeader(http.StatusNoContent)
	}
}

func GetPostHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
        idParam := chi.URLParam(r, "id")
        id, err := strconv.Atoi(idParam)

        if err != nil {
            http.Error(w, "Invalid post ID", http.StatusBadRequest)
            return
        }

		post, err := gorm.G[models.Post](db).Where("id = ?", id).First(r.Context())

        if errors.Is(err, gorm.ErrRecordNotFound) {
            http.Error(w, "Post not found", http.StatusNotFound)
            return
        }

        if err != nil {
            http.Error(w, "Failed to retrieve post", http.StatusInternalServerError)
            return
        }

        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(post)
	}
}

func UpdatePostHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
        idParam := chi.URLParam(r, "id")
        id, err := strconv.Atoi(idParam)

		if err != nil {
			http.Error(w, "Invalid post ID", http.StatusBadRequest)
			return
		}

		var post models.Post
        err = json.NewDecoder(r.Body).Decode(&post)

		if err != nil {
            http.Error(w, "Invalid request body", http.StatusBadRequest)
            return
        }

        rows, err := gorm.G[models.Post](db).Where("id = ?", id).Select("Title", "Content").Updates(r.Context(), post)

        if err != nil {
            http.Error(w, "Failed to update post", http.StatusInternalServerError)
            return
        }

        if rows == 0 {
            http.Error(w, "Post not found", http.StatusNotFound)
            return
        }

		w.WriteHeader(http.StatusNoContent)
	}
}

func DeletePostHandler(db *gorm.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        idParam := chi.URLParam(r, "id")
        id, err := strconv.Atoi(idParam)

        if err != nil {
            http.Error(w, "Invalid post ID", http.StatusBadRequest)
            return
        }

        rows, err := gorm.G[models.Post](db).Where("id = ?", id).Delete(r.Context())

        if err != nil {
            http.Error(w, "Failed to delete post", http.StatusInternalServerError)
            return
        }

        if rows == 0 {
            http.Error(w, "Post not found", http.StatusNotFound)
            return
        }

        w.WriteHeader(http.StatusNoContent)
    }
}