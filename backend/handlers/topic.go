package handlers

import (
    "encoding/json"
    "net/http"

    "backend/generated"
    "backend/models"

    "gorm.io/gorm"
)

func GetTopicsHandler(db *gorm.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {

        topics, err := generated.Query[models.Topic](db).
            GetAll(r.Context())

        if err != nil {
            http.Error(w, "Failed to retrieve topics",
                http.StatusInternalServerError)
            return
        }

        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(topics)
    }
}