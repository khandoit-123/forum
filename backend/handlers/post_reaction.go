package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"backend/models"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

func GetPostReactions(db *gorm.DB, w http.ResponseWriter, r *http.Request) HandlerResponse[[]models.PostReaction] {
	idParam := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idParam)

	if err != nil {
		return HandlerResponse[[]models.PostReaction]{
			Error:  "Failed to convert post ID",
			Status: http.StatusBadRequest,
		}
	}

	_, err = gorm.G[models.Post](db).Where("id = ?", id).First(r.Context())

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return HandlerResponse[[]models.PostReaction]{
			Error:  "Failed to find post",
			Status: http.StatusNotFound,
		}
	}

	if err != nil {
		return HandlerResponse[[]models.PostReaction]{
			Error:  "Failed to retrieve post",
			Status: http.StatusInternalServerError,
		}
	}

	reactions, err := gorm.G[models.PostReaction](db).Where("post_id = ?", id).Find(r.Context())

	if err != nil {
		return HandlerResponse[[]models.PostReaction]{
			Error:  "Failed to get post reactions",
			Status: http.StatusInternalServerError,
		}
	}

	return HandlerResponse[[]models.PostReaction]{
		Data:   &reactions,
		Status: http.StatusOK,
	}
}

func GetPostReactionsHandler(db *gorm.DB) http.HandlerFunc {
	return basehandler(db, GetPostReactions)
}

func CreatePostReaction(db *gorm.DB, w http.ResponseWriter, r *http.Request) HandlerResponse[models.PostReaction] {
	idParam := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idParam)

	if err != nil {
		return HandlerResponse[models.PostReaction]{
			Error:  "Failed to convert Post ID",
			Status: http.StatusBadRequest,
		}
	}

	_, err = gorm.G[models.Post](db).Where("id = ?", id).First(r.Context())

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return HandlerResponse[models.PostReaction]{
			Error:  "Failed to find post",
			Status: http.StatusNotFound,
		}
	}

	if err != nil {
		return HandlerResponse[models.PostReaction]{
			Error:  "Failed to retrieve post",
			Status: http.StatusInternalServerError,
		}
	}

	var postreaction models.PostReaction
	err = json.NewDecoder(r.Body).Decode(&postreaction)
	postreaction.PostID = uint(id)
	userID, ok := r.Context().Value(UserID).(uint)
	postreaction.UserID = userID
	if !ok {
		return HandlerResponse[models.PostReaction]{
			Error:  "Failed to get UserID",
			Status: http.StatusBadRequest,
		}
	}

	if err != nil {
		return HandlerResponse[models.PostReaction]{
			Error:  "Failed to decode request",
			Status: http.StatusBadRequest,
		}
	}

	if postreaction.Reaction != "like" && postreaction.Reaction != "dislike" {
		return HandlerResponse[models.PostReaction]{
			Error:  "Invalid input",
			Status: http.StatusBadRequest,
		}
	}

	err = gorm.G[models.PostReaction](db).Create(r.Context(), &postreaction)

	if err != nil {
		return HandlerResponse[models.PostReaction]{
			Error:  "Failed to create post reaction",
			Status: http.StatusInternalServerError,
		}
	}

	return HandlerResponse[models.PostReaction]{
		Status: http.StatusOK,
	}
}

func CreatePostReactionHandler(db *gorm.DB) http.HandlerFunc {
	return basehandler(db, CreatePostReaction)
}

func UpdatePostReaction(db *gorm.DB, w http.ResponseWriter, r *http.Request) HandlerResponse[models.PostReaction] {
	idParam := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idParam)

	if err != nil {
		return HandlerResponse[models.PostReaction]{
			Error:  "Failed to convert post ID",
			Status: http.StatusBadRequest,
		}
	}

	var postreaction models.PostReaction
	err = json.NewDecoder(r.Body).Decode(&postreaction)

	if err != nil {
		return HandlerResponse[models.PostReaction]{
			Error:  "Failed to decode request",
			Status: http.StatusBadRequest,
		}
	}

	if postreaction.Reaction != "like" && postreaction.Reaction != "dislike" {
		return HandlerResponse[models.PostReaction]{
			Error:  "Invalid input",
			Status: http.StatusBadRequest,
		}
	}

	userID, ok := r.Context().Value(UserID).(uint)

	if !ok {
		return HandlerResponse[models.PostReaction]{
			Error:  "Failed to get UserID",
			Status: http.StatusBadRequest,
		}
	}

	rows, err := gorm.G[models.PostReaction](db).Where("id = ? AND user_id = ?", id, userID).Select("Reaction").Updates(r.Context(), postreaction)

	if err != nil {
		return HandlerResponse[models.PostReaction]{
			Error:  "Failed to update post reaction",
			Status: http.StatusInternalServerError,
		}
	}

	if rows == 0 {
		return HandlerResponse[models.PostReaction]{
			Error:  "Failed to find post reaction",
			Status: http.StatusNotFound,
		}
	}

	return HandlerResponse[models.PostReaction]{
		Status: http.StatusOK,
	}
}

func UpdatePostReactionHandler(db *gorm.DB) http.HandlerFunc {
	return basehandler(db, UpdatePostReaction)
}

func DeletePostReaction(db *gorm.DB, w http.ResponseWriter, r *http.Request) HandlerResponse[models.PostReaction] {
	idParam := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idParam)

	if err != nil {
		return HandlerResponse[models.PostReaction]{
			Error:  "Failed to convert postReaction ID",
			Status: http.StatusBadRequest,
		}
	}

	userID, ok := r.Context().Value(UserID).(uint)

	if !ok {
		return HandlerResponse[models.PostReaction]{
			Error:  "Failed to get UserID",
			Status: http.StatusBadRequest,
		}
	}

	rows, err := gorm.G[models.PostReaction](db).Where("id = ? AND user_id = ?", id, userID).Delete(r.Context())

	if err != nil {
		return HandlerResponse[models.PostReaction]{
			Error:  "Failed to delete post reaction",
			Status: http.StatusInternalServerError,
		}
	}

	if rows == 0 {
		return HandlerResponse[models.PostReaction]{
			Error:  "Failed to find post reaction",
			Status: http.StatusNotFound,
		}
	}

	return HandlerResponse[models.PostReaction]{
		Status: http.StatusOK,
	}
}

func DeletePostReactionHandler(db *gorm.DB) http.HandlerFunc {
	return basehandler(db, DeletePostReaction)
}
