package handlers

import (
	"encoding/json"
	"gorm.io/gorm"
	"net/http"

	"github.com/go-chi/chi/v5"
	"strconv"
)

type contextKey string

const UserID contextKey = "userID"

// Base handler function to prevent repetition
type HandlerResponse[T any] struct {
	Data   *T
	Error  string
	Status int
}

type HandlerFunc[T any] func(db *gorm.DB, w http.ResponseWriter, r *http.Request) HandlerResponse[T]

func basehandler[T any](db *gorm.DB, handler HandlerFunc[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		temp := handler(db, w, r)

		if temp.Error != "" {
			http.Error(w, temp.Error, temp.Status)
			return
		}

		if temp.Data != nil {
			w.Header().Set("Content-Type", "application/json")
		}

		w.WriteHeader(temp.Status)

		if temp.Data != nil {
			json.NewEncoder(w).Encode(temp.Data)
		}
	}
}

// ----------

func getID(r *http.Request) (int, error) {
    idParam := chi.URLParam(r, "id")
    id, err := strconv.Atoi(idParam)

    if err != nil {
        return 0, err
    }

    return id, nil
}