package handlers

import (
	"encoding/json"
	"net/http"
    "strconv"

	"backend/generated"
	"backend/models"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

func GetCommentsHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		comments, err := generated.Query[models.Comment](db).GetAll(r.Context())

        if err != nil {
            http.Error(w, "Failed to retrieve comments", http.StatusInternalServerError)
            return
        }

		w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(comments)
	}
}

func CreateCommentHandler(db *gorm.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        var comment models.Comment

        err := json.NewDecoder(r.Body).Decode(&comment)

        if err != nil {
            http.Error(w, "Invalid request body", http.StatusBadRequest)
            return
        }

        err = gorm.G[models.Comment](db).Create(r.Context(), &comment)

        if err != nil {
            http.Error(w, "Failed to create comment", http.StatusInternalServerError)
            return
        }

        w.WriteHeader(http.StatusNoContent)
    }
}

func UpdateCommentHandler(db *gorm.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        idParam := chi.URLParam(r, "id")
        id, err := strconv.Atoi(idParam)

        if err != nil {
            http.Error(w, "Invalid comment ID", http.StatusBadRequest)
            return
        }

        var comment models.Comment

        err = json.NewDecoder(r.Body).Decode(&comment)

        if err != nil {
            http.Error(w, "Invalid request body", http.StatusBadRequest)
            return
        }

        rows, err := gorm.G[models.Comment](db).Where("id = ?", id).Select("Content").Updates(r.Context(), comment)

        if err != nil {
            http.Error(w, "Failed to update comment", http.StatusInternalServerError)
            return
        }

        if rows == 0 {
            http.Error(w, "Comment not found", http.StatusNotFound)
            return
        }

        w.WriteHeader(http.StatusNoContent)
    }
}

func DeleteCommentHandler(db *gorm.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        idParam := chi.URLParam(r, "id")
        id, err := strconv.Atoi(idParam)

        if err != nil {
            http.Error(w, "Invalid comment ID", http.StatusBadRequest)
            return
        }

        rows, err := gorm.G[models.Comment](db).Where("id = ?", id).Delete(r.Context())

        if err != nil {
            http.Error(w, "Failed to delete comment", http.StatusInternalServerError)
            return
        }

        if rows == 0 {
            http.Error(w, "Comment not found", http.StatusNotFound)
            return
        }

        w.WriteHeader(http.StatusNoContent)
    }
}