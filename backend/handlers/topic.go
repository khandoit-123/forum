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

func GetTopicsHandler(db *gorm.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        topics, err := generated.Query[models.Topic](db).GetAll(r.Context())

        if err != nil {
            http.Error(w, "Failed to retrieve topics", http.StatusInternalServerError)
            return
        }

        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(topics)
    }
}

func CreateTopicHandler(db *gorm.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        var topic models.Topic

        err := json.NewDecoder(r.Body).Decode(&topic)

        if err != nil {
            http.Error(w, "Invalid request body", http.StatusBadRequest)
            return
        }

        err = gorm.G[models.Topic](db).Create(r.Context(), &topic)

        if err != nil {
            http.Error(w, "Failed to create topic", http.StatusInternalServerError)
            return
        }

        w.WriteHeader(http.StatusNoContent)
    }
}

func GetTopicHandler(db *gorm.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        idParam := chi.URLParam(r, "id")
        id, err := strconv.Atoi(idParam)

        if err != nil {
            http.Error(w, "Invalid topic ID", http.StatusBadRequest)
            return
        }

        topic, err := gorm.G[models.Topic](db).Where("id = ?", id).First(r.Context())

        if errors.Is(err, gorm.ErrRecordNotFound) {
            http.Error(w, "Topic not found", http.StatusNotFound)
            return
        }

        if err != nil {
            http.Error(w, "Failed to retrieve topic", http.StatusInternalServerError)
            return
        }

        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(topic)
    }
}

func UpdateTopicHandler(db *gorm.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        idParam := chi.URLParam(r, "id")
        id, err := strconv.Atoi(idParam)

        if err != nil {
            http.Error(w, "Invalid topic ID", http.StatusBadRequest)
            return
        }

        var topic models.Topic
        err = json.NewDecoder(r.Body).Decode(&topic)

        if err != nil {
            http.Error(w, "Invalid request body", http.StatusBadRequest)
            return
        }

        rows, err := gorm.G[models.Topic](db).Where("id = ?", id).Update(r.Context(), "topic", topic.Topic)

        if err != nil {
            http.Error(w, "Failed to update topic", http.StatusInternalServerError)
            return
        }

        if rows == 0 {
            http.Error(w, "Topic not found", http.StatusNotFound)
            return
        }

        w.WriteHeader(http.StatusNoContent)
    }
}

func DeleteTopicHandler(db *gorm.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        idParam := chi.URLParam(r, "id")
        id, err := strconv.Atoi(idParam)

        if err != nil {
            http.Error(w, "Invalid topic ID", http.StatusBadRequest)
            return
        }

        rows, err := gorm.G[models.Topic](db).Where("id = ?", id).Delete(r.Context())

        if err != nil {
            http.Error(w, "Failed to delete topic", http.StatusInternalServerError)
            return
        }

        if rows == 0 {
            http.Error(w, "Topic not found", http.StatusNotFound)
            return
        }

        w.WriteHeader(http.StatusNoContent)
    }
}