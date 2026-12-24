package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"backend/generated"
	"backend/models"
	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

func getTopics(db *gorm.DB, w http.ResponseWriter, r *http.Request) HandlerResponse[[]models.Topic] {
	topics, err := generated.Query[models.Topic](db).GetAll(r.Context())

	if err != nil {
		return HandlerResponse[[]models.Topic]{
			Error:  "Failed to retrieve topics",
			Status: http.StatusInternalServerError,
		}
	}

	return HandlerResponse[[]models.Topic]{
		Data:   &topics,
		Status: http.StatusOK,
	}
}

func GetTopicsHandler(db *gorm.DB) http.HandlerFunc {
	return basehandler(db, getTopics)
}

func CreateTopic(db *gorm.DB, w http.ResponseWriter, r *http.Request) HandlerResponse[models.Topic] {
	var topic models.Topic

	err := json.NewDecoder(r.Body).Decode(&topic)

	if err != nil {
		return HandlerResponse[models.Topic]{
			Error:  "Failed to decode",
			Status: http.StatusBadRequest,
		}
	}

	err = gorm.G[models.Topic](db).Create(r.Context(), &topic)

	if err != nil {
		return HandlerResponse[models.Topic]{
			Error:  "Failed to create topic",
			Status: http.StatusInternalServerError,
		}
	}

	return HandlerResponse[models.Topic]{
		Status: http.StatusOK,
	}
}

func CreateTopicHandler(db *gorm.DB) http.HandlerFunc {
	return basehandler(db, CreateTopic)
}

func GetTopic(db *gorm.DB, w http.ResponseWriter, r *http.Request) HandlerResponse[models.Topic] {
	idParam := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idParam)

	if err != nil {
		return HandlerResponse[models.Topic]{
			Error:  "Failed to convert topic ID",
			Status: http.StatusBadRequest,
		}
	}

	topic, err := gorm.G[models.Topic](db).Where("id = ?", id).First(r.Context())

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return HandlerResponse[models.Topic]{
			Error:  "Failed to find record",
			Status: http.StatusNotFound,
		}
	}

	if err != nil {
		return HandlerResponse[models.Topic]{
			Error:  "Failed to retrieve topic",
			Status: http.StatusInternalServerError,
		}
	}

	return HandlerResponse[models.Topic]{
		Data:   &topic,
		Status: http.StatusOK,
	}
}

func GetTopicHandler(db *gorm.DB) http.HandlerFunc {
	return basehandler(db, GetTopic)
}

func UpdateTopic(db *gorm.DB, w http.ResponseWriter, r *http.Request) HandlerResponse[models.Topic] {
	idParam := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idParam)

	if err != nil {
		return HandlerResponse[models.Topic]{
			Error:  "Failed to convert topic ID",
			Status: http.StatusBadRequest,
		}
	}

	var topic models.Topic
	err = json.NewDecoder(r.Body).Decode(&topic)

	if err != nil {
		return HandlerResponse[models.Topic]{
			Error:  "Failed to decode",
			Status: http.StatusBadRequest,
		}
	}

	rows, err := gorm.G[models.Topic](db).Where("id = ?", id).Update(r.Context(), "topic", topic.Topic)

	if err != nil {
		return HandlerResponse[models.Topic]{
			Error:  "Failed to update topic",
			Status: http.StatusInternalServerError,
		}
	}

	if rows == 0 {
		return HandlerResponse[models.Topic]{
			Error:  "Failed to find row",
			Status: http.StatusNotFound,
		}
	}

	return HandlerResponse[models.Topic]{
		Status: http.StatusOK,
	}
}

func UpdateTopicHandler(db *gorm.DB) http.HandlerFunc {
	return basehandler(db, UpdateTopic)
}

func DeleteTopic(db *gorm.DB, w http.ResponseWriter, r *http.Request) HandlerResponse[models.Topic] {
	idParam := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idParam)

	if err != nil {
		return HandlerResponse[models.Topic]{
			Error:  "Failed to convert topic ID",
			Status: http.StatusBadRequest,
		}
	}

	topic, err := gorm.G[models.Topic](db).Where("id = ?", id).First(r.Context())

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return HandlerResponse[models.Topic]{
			Error:  "Failed to find topic",
			Status: http.StatusNotFound,
		}
	}

	if err != nil {
		return HandlerResponse[models.Topic]{
			Error:  "Failed to retrieve topic",
			Status: http.StatusInternalServerError,
		}
	}

	if err := db.Delete(&topic).Error; err != nil {
		return HandlerResponse[models.Topic]{
			Error:  "Failed to delete topic",
			Status: http.StatusInternalServerError,
		}
	}

	return HandlerResponse[models.Topic]{
		Status: http.StatusOK,
	}
}

func DeleteTopicHandler(db *gorm.DB) http.HandlerFunc {
	return basehandler(db, DeleteTopic)
}
