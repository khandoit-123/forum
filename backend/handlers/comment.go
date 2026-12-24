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

func GetComments(db *gorm.DB, w http.ResponseWriter, r *http.Request) HandlerResponse[[]models.Comment] {
	idParam := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idParam)

	if err != nil {
		return HandlerResponse[[]models.Comment]{
			Error:  "Failed to convert post ID",
			Status: http.StatusBadRequest,
		}
	}

	_, err = gorm.G[models.Post](db).Where("id = ?", id).First(r.Context())

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return HandlerResponse[[]models.Comment]{
			Error:  "Failed to find post",
			Status: http.StatusNotFound,
		}
	}

	if err != nil {
		return HandlerResponse[[]models.Comment]{
			Error:  "Failed to retrieve post",
			Status: http.StatusInternalServerError,
		}
	}

	comments, err := gorm.G[models.Comment](db).Where("post_id = ?", id).Find(r.Context())

	if err != nil {
		return HandlerResponse[[]models.Comment]{
			Error:  "Failed to retrieve comments",
			Status: http.StatusInternalServerError,
		}
	}

	return HandlerResponse[[]models.Comment]{
		Data:   &comments,
		Status: http.StatusOK,
	}
}

func GetCommentsHandler(db *gorm.DB) http.HandlerFunc {
	return basehandler(db, GetComments)
}

func CreateComment(db *gorm.DB, w http.ResponseWriter, r *http.Request) HandlerResponse[models.Comment] {
	idParam := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idParam)

	if err != nil {
		return HandlerResponse[models.Comment]{
			Error:  "Failed to convert ID",
			Status: http.StatusBadRequest,
		}
	}

	var comment models.Comment
	err = json.NewDecoder(r.Body).Decode(&comment)
	comment.PostID = uint(id)

	if err != nil {
		return HandlerResponse[models.Comment]{
			Error:  "Failed to decode body",
			Status: http.StatusBadRequest,
		}
	}

	userID, ok := r.Context().Value(UserID).(uint)
	if !ok {
		return HandlerResponse[models.Comment]{
			Error:  "Failed to get UserID",
			Status: http.StatusBadRequest,
		}
	}
	comment.UserID = userID

	_, err = gorm.G[models.Post](db).Where("id = ?", id).First(r.Context())

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return HandlerResponse[models.Comment]{
			Error:  "Failed to find post",
			Status: http.StatusNotFound,
		}
	}

	if err != nil {
		return HandlerResponse[models.Comment]{
			Error:  "Failed to retrieve post",
			Status: http.StatusInternalServerError,
		}
	}

	err = gorm.G[models.Comment](db).Create(r.Context(), &comment)

	if err != nil {
		return HandlerResponse[models.Comment]{
			Error:  "Failed to create comment",
			Status: http.StatusInternalServerError,
		}
	}

	return HandlerResponse[models.Comment]{
		Status: http.StatusOK,
	}
}

func CreateCommentHandler(db *gorm.DB) http.HandlerFunc {
	return basehandler(db, CreateComment)
}

func UpdateComment(db *gorm.DB, w http.ResponseWriter, r *http.Request) HandlerResponse[models.Comment] {
	idParam := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idParam)

	if err != nil {
		return HandlerResponse[models.Comment]{
			Error:  "Failed to convert ID",
			Status: http.StatusBadRequest,
		}
	}

	var comment models.Comment

	err = json.NewDecoder(r.Body).Decode(&comment)
	if err != nil {
		return HandlerResponse[models.Comment]{
			Error:  "Failed to decode body",
			Status: http.StatusBadRequest,
		}
	}

	userID, ok := r.Context().Value(UserID).(uint)
	if !ok {
		return HandlerResponse[models.Comment]{
			Error:  "Failed to retrieve user ID",
			Status: http.StatusUnauthorized,
		}
	}

	rows, err := gorm.G[models.Comment](db).Where("id = ? AND user_id = ?", id, userID).Select("Content").Updates(r.Context(), comment)

	if err != nil {
		return HandlerResponse[models.Comment]{
			Error:  "Failed to update comment",
			Status: http.StatusInternalServerError,
		}
	}

	if rows == 0 {
		return HandlerResponse[models.Comment]{
			Error:  "Comment not found",
			Status: http.StatusNotFound,
		}
	}

	return HandlerResponse[models.Comment]{
		Status: http.StatusOK,
	}
}

func UpdateCommentHandler(db *gorm.DB) http.HandlerFunc {
	return basehandler(db, UpdateComment)
}

func DeleteComment(db *gorm.DB, w http.ResponseWriter, r *http.Request) HandlerResponse[models.Comment] {
	idParam := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idParam)

	if err != nil {
		return HandlerResponse[models.Comment]{
			Error:  "Failed to convert ID",
			Status: http.StatusBadRequest,
		}
	}

	userID, ok := r.Context().Value(UserID).(uint)
	if !ok {
		return HandlerResponse[models.Comment]{
			Error:  "Failed to get UserID",
			Status: http.StatusBadRequest,
		}
	}

	comment, err := gorm.G[models.Comment](db).Where("id = ? AND user_id = ?", id, userID).First(r.Context())

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return HandlerResponse[models.Comment]{
			Error:  "Comment not found",
			Status: http.StatusNotFound,
		}
	}

	if err != nil {
		return HandlerResponse[models.Comment]{
			Error:  "Failed to retrieve comment",
			Status: http.StatusInternalServerError,
		}
	}

	err = db.Delete(&comment).Error
	if err != nil {
		return HandlerResponse[models.Comment]{
			Error:  "Failed to delete comment",
			Status: http.StatusInternalServerError,
		}
	}

	return HandlerResponse[models.Comment]{
		Status: http.StatusOK,
	}
}

func DeleteCommentHandler(db *gorm.DB) http.HandlerFunc {
	return basehandler(db, DeleteComment)
}
