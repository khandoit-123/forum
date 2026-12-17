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

func GetPostReactionsHandler(db *gorm.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        idParam := chi.URLParam(r, "id")
        id, err := strconv.Atoi(idParam)

        if err != nil {
            http.Error(w, "Invalid post ID", http.StatusBadRequest)
            return
        }

        reactions, err := gorm.G[models.PostReaction](db).Where("post_id = ?", id).Find(r.Context())

        if err != nil {
            http.Error(w, "Failed to retrieve reactions", http.StatusInternalServerError)
            return
        }

        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(reactions)
    }
}

func CreatePostReactionHandler(db *gorm.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        idParam := chi.URLParam(r, "id")
        id, err := strconv.Atoi(idParam)

        if err != nil {
            http.Error(w, "Invalid post ID", http.StatusBadRequest)
            return
        }

        var postreaction models.PostReaction
        err = json.NewDecoder(r.Body).Decode(&postreaction)

        if err != nil {
            http.Error(w, "Invalid request body", http.StatusBadRequest)
            return
        }

        if postreaction.Reaction != "like" && postreaction.Reaction != "dislike" {
            http.Error(w, "Invalid reaction", http.StatusBadRequest)
            return
        }

        err = gorm.G[models.PostReaction](db).Create(r.Context(), &postreaction)

        if err != nil {
            http.Error(w, "Failed to create post reaction", http.StatusInternalServerError)
            return
        }

        w.WriteHeader(http.StatusNoContent)
    }
}

func UpdatePostReactionHandler(db *gorm.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        idParam := chi.URLParam(r, "id")
        id, err := strconv.Atoi(idParam)

        if err != nil {
            http.Error(w, "Invalid post ID", http.StatusBadRequest)
            return
        }

        var postreaction models.PostReaction
        err = json.NewDecoder(r.Body).Decode(&postreaction)

        if err != nil {
            http.Error(w, "Invalid request body", http.StatusBadRequest)
            return
        }

        if postreaction.Reaction != "like" && postreaction.Reaction != "dislike" {
            http.Error(w, "Invalid reaction", http.StatusBadRequest)
            return
        }

        rows, err := gorm.G[models.PostReaction](db).Where("post_id = ?", id).Select("Reaction").Updates(r.Context(), postreaction)

        if err != nil {
            http.Error(w, "Failed to update post reaction", http.StatusInternalServerError)
            return
        }

        if rows == 0 {
            http.Error(w, "Post reaction not found", http.StatusNotFound)
            return
        }

        w.WriteHeader(http.StatusNoContent)
    }
}

func DeletePostReactionHandler(db *gorm.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        idParam := chi.URLParam(r, "id")
        id, err := strconv.Atoi(idParam)

        if err != nil {
            http.Error(w, "Invalid post ID", http.StatusBadRequest)
            return
        }

        rows, err := gorm.G[models.PostReaction](db).Where("post_id = ?", id).Delete(r.Context())

        if err != nil {
            http.Error(w, "Failed to delete post reaction", http.StatusInternalServerError)
            return
        }

        if rows == 0 {
            http.Error(w, "Post reaction not found", http.StatusNotFound)
            return
        }

        w.WriteHeader(http.StatusNoContent)
    }
}