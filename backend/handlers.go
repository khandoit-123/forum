package main

import (
    "database/sql"
    "net/http"
    "encoding/json"
)

func getTopicsHandler(db *sql.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        topics, err := getTopics(db)
        if err != nil {
            http.Error(w, "Internal Server Error", http.StatusInternalServerError)
            return
        }

        err = json.NewEncoder(w).Encode(topics)
        if err != nil {
            http.Error(w, "Internal Server Error", http.StatusInternalServerError)
            return
        }
    }
}