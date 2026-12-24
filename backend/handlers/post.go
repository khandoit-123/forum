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

func GetPosts(db *gorm.DB, w http.ResponseWriter, r *http.Request) HandlerResponse[[]models.Post] {
	idParam := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idParam)

	if err != nil {
		return HandlerResponse[[]models.Post]{
			Error:  "Failed to convert topic ID",
			Status: http.StatusBadRequest,
		}
	}

	_, err = gorm.G[models.Topic](db).Where("id = ?", id).First(r.Context())

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return HandlerResponse[[]models.Post]{
			Error:  "Failed to find topic",
			Status: http.StatusNotFound,
		}
	}

	if err != nil {
		return HandlerResponse[[]models.Post]{
			Error:  "Failed to retrieve topic",
			Status: http.StatusInternalServerError,
		}
	}

	posts, err := gorm.G[models.Post](db).Where("topic_id = ?", id).Find(r.Context())

	if err != nil {
		return HandlerResponse[[]models.Post]{
			Error:  "Failed to retrieve posts",
			Status: http.StatusInternalServerError,
		}
	}

	return HandlerResponse[[]models.Post]{
		Data:   &posts,
		Status: http.StatusOK,
	}
}

func GetPostsHandler(db *gorm.DB) http.HandlerFunc {
	return basehandler(db, GetPosts)
}

func CreatePost(db *gorm.DB, w http.ResponseWriter, r *http.Request) HandlerResponse[models.Post] {
	idParam := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idParam)

	if err != nil {
		return HandlerResponse[models.Post]{
			Error:  "Failed to convert topicID",
			Status: http.StatusBadRequest,
		}
	}

	var post models.Post
	err = json.NewDecoder(r.Body).Decode(&post)

	if err != nil {
		return HandlerResponse[models.Post]{
			Error:  "Failed to decode",
			Status: http.StatusBadRequest,
		}
	}

	userID, ok := r.Context().Value(UserID).(uint)

	if !ok {
		return HandlerResponse[models.Post]{
			Error:  "Failed to retrieve user ID",
			Status: http.StatusUnauthorized,
		}
	}

	post.TopicID = uint(id)
	post.UserID = userID

	_, err = gorm.G[models.Topic](db).Where("id = ?", id).First(r.Context())

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return HandlerResponse[models.Post]{
			Error:  "Failed to find topic",
			Status: http.StatusNotFound,
		}
	}

	if err != nil {
		return HandlerResponse[models.Post]{
			Error:  "Failed to retrieve topic",
			Status: http.StatusInternalServerError,
		}
	}

	err = gorm.G[models.Post](db).Create(r.Context(), &post)

	if err != nil {
		return HandlerResponse[models.Post]{
			Error:  "Failed to create post",
			Status: http.StatusInternalServerError,
		}
	}

	return HandlerResponse[models.Post]{
		Status: http.StatusOK,
	}
}

func CreatePostHandler(db *gorm.DB) http.HandlerFunc {
	return basehandler(db, CreatePost)
}

func GetPost(db *gorm.DB, w http.ResponseWriter, r *http.Request) HandlerResponse[models.Post] {
	idParam := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idParam)

	if err != nil {
		return HandlerResponse[models.Post]{
			Error:  "Failed to convert post ID",
			Status: http.StatusBadRequest,
		}
	}

	post, err := gorm.G[models.Post](db).Where("id = ?", id).First(r.Context())

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return HandlerResponse[models.Post]{
			Error:  "Failed to find post",
			Status: http.StatusNotFound,
		}
	}

	if err != nil {
		return HandlerResponse[models.Post]{
			Error:  "Failed to retrieve post",
			Status: http.StatusInternalServerError,
		}
	}

	return HandlerResponse[models.Post]{
		Data:   &post,
		Status: http.StatusOK,
	}
}

func GetPostHandler(db *gorm.DB) http.HandlerFunc {
	return basehandler(db, GetPost)
}

func UpdatePost(db *gorm.DB, w http.ResponseWriter, r *http.Request) HandlerResponse[models.Post] {
	idParam := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idParam)

	if err != nil {
		return HandlerResponse[models.Post]{
			Error:  "Failed to convert post ID",
			Status: http.StatusBadRequest,
		}
	}

	userID, ok := r.Context().Value(UserID).(uint)
	if !ok {
		return HandlerResponse[models.Post]{
			Error:  "Failed to get UserID",
			Status: http.StatusBadRequest,
		}
	}

	var post models.Post
	err = json.NewDecoder(r.Body).Decode(&post)

	if err != nil {
		return HandlerResponse[models.Post]{
			Error:  "Failed to decode request",
			Status: http.StatusBadRequest,
		}
	}

	rows, err := gorm.G[models.Post](db).Where("id = ? AND user_id = ?", id, userID).Select("Title", "Content").Updates(r.Context(), post)

	if err != nil {
		return HandlerResponse[models.Post]{
			Error:  "Failed to update post",
			Status: http.StatusInternalServerError,
		}
	}

	if rows == 0 {
		return HandlerResponse[models.Post]{
			Error:  "failed to find post",
			Status: http.StatusNotFound,
		}
	}

	return HandlerResponse[models.Post]{
		Status: http.StatusOK,
	}
}

func UpdatePostHandler(db *gorm.DB) http.HandlerFunc {
	return basehandler(db, UpdatePost)
}

func DeletePost(db *gorm.DB, w http.ResponseWriter, r *http.Request) HandlerResponse[models.Post] {
	idParam := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idParam)

	if err != nil {
		return HandlerResponse[models.Post]{
			Error:  "Failed to convert post ID",
			Status: http.StatusBadRequest,
		}
	}

	userID, ok := r.Context().Value(UserID).(uint)
	if !ok {
		return HandlerResponse[models.Post]{
			Error:  "Failed to get UserID",
			Status: http.StatusBadRequest,
		}
	}
	post, err := gorm.G[models.Post](db).Where("id = ? AND user_id = ?", id, userID).First(r.Context())

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return HandlerResponse[models.Post]{
			Error:  "Post not found",
			Status: http.StatusNotFound,
		}
	}

	if err != nil {
		return HandlerResponse[models.Post]{
			Error:  "Failed to retrieve post",
			Status: http.StatusInternalServerError,
		}
	}

	err = db.Delete(&post).Error
	if err != nil {
		return HandlerResponse[models.Post]{
			Error:  "Failed to delete post",
			Status: http.StatusInternalServerError,
		}
	}

	return HandlerResponse[models.Post]{
		Status: http.StatusOK,
	}
}

func DeletePostHandler(db *gorm.DB) http.HandlerFunc {
	return basehandler(db, DeletePost)
}
