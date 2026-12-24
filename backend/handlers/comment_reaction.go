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

func GetCommentReactions(db *gorm.DB, w http.ResponseWriter, r *http.Request) HandlerResponse[[]models.CommentReaction] {
	idParam := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return HandlerResponse[[]models.CommentReaction]{
			Error:  "Failed to convert comment ID",
			Status: http.StatusBadRequest,
		}
	}

	_, err = gorm.G[models.Comment](db).Where("id = ?", id).First(r.Context())
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return HandlerResponse[[]models.CommentReaction]{
			Error:  "Failed to find comment ID",
			Status: http.StatusNotFound,
		}
	}

	if err != nil {
		return HandlerResponse[[]models.CommentReaction]{
			Error:  "Failed to retrieve comment",
			Status: http.StatusInternalServerError,
		}
	}

	reactions, err := gorm.G[models.CommentReaction](db).Where("comment_id = ?", id).Find(r.Context())

	if err != nil {
		return HandlerResponse[[]models.CommentReaction]{
			Error:  "Failed to retrieve comment reactions",
			Status: http.StatusInternalServerError,
		}
	}

	return HandlerResponse[[]models.CommentReaction]{
		Data:   &reactions,
		Status: http.StatusOK,
	}
}

func GetCommentReactionsHandler(db *gorm.DB) http.HandlerFunc {
	return basehandler(db, GetCommentReactions)
}

func CreateCommentReaction(db *gorm.DB, w http.ResponseWriter, r *http.Request) HandlerResponse[models.CommentReaction] {
	idParam := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return HandlerResponse[models.CommentReaction]{
			Error:  "Failed to convert commentID",
			Status: http.StatusBadRequest,
		}
	}

	var reaction models.CommentReaction
	err = json.NewDecoder(r.Body).Decode(&reaction)
	if err != nil {
		return HandlerResponse[models.CommentReaction]{
			Error:  "Failed to decode reaction",
			Status: http.StatusBadRequest,
		}
	}

	userID, ok := r.Context().Value(UserID).(uint)
	reaction.UserID = userID
	if !ok {
		return HandlerResponse[models.CommentReaction]{
			Error:  "Failed to get UserID",
			Status: http.StatusBadRequest,
		}
	}

	reaction.CommentID = uint(id)

	_, err = gorm.G[models.Comment](db).Where("id = ?", id).First(r.Context())
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return HandlerResponse[models.CommentReaction]{
			Error:  "Failed to find comment",
			Status: http.StatusNotFound,
		}
	}

	if err != nil {
		return HandlerResponse[models.CommentReaction]{
			Error:  "Failed to retrieve comment",
			Status: http.StatusInternalServerError,
		}
	}

	if reaction.Reaction != "like" && reaction.Reaction != "dislike" {
		return HandlerResponse[models.CommentReaction]{
			Error:  "Reaction must be like or dislike",
			Status: http.StatusBadRequest,
		}
	}

	err = gorm.G[models.CommentReaction](db).Create(r.Context(), &reaction)
	if err != nil {
		return HandlerResponse[models.CommentReaction]{
			Error:  "Failed to create comment reaction",
			Status: http.StatusInternalServerError,
		}
	}

	return HandlerResponse[models.CommentReaction]{
		Status: http.StatusOK,
	}
}

func CreateCommentReactionHandler(db *gorm.DB) http.HandlerFunc {
	return basehandler(db, CreateCommentReaction)
}

func UpdateCommentReaction(db *gorm.DB, w http.ResponseWriter, r *http.Request) HandlerResponse[models.CommentReaction] {
	idParam := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return HandlerResponse[models.CommentReaction]{
			Error:  "Fao;ed tp convert ID",
			Status: http.StatusBadRequest,
		}
	}

	var reaction models.CommentReaction
	err = json.NewDecoder(r.Body).Decode(&reaction)

	if err != nil {
		return HandlerResponse[models.CommentReaction]{
			Error:  "Failed to decode reaction",
			Status: http.StatusBadRequest,
		}
	}

	userID, ok := r.Context().Value(UserID).(uint)

	if !ok {
		return HandlerResponse[models.CommentReaction]{
			Error:  "Failed to get UserID",
			Status: http.StatusBadRequest,
		}
	}

	if reaction.Reaction != "like" && reaction.Reaction != "dislike" {
		return HandlerResponse[models.CommentReaction]{
			Error:  "Reaction must be like or dislike",
			Status: http.StatusBadRequest,
		}
	}

	rows, err := gorm.G[models.CommentReaction](db).Where("id = ? AND user_id = ?", id, userID).Update(r.Context(), "Reaction", reaction.Reaction)

	if err != nil {
		return HandlerResponse[models.CommentReaction]{
			Error:  "Failed to update comment reaction",
			Status: http.StatusInternalServerError,
		}
	}

	if rows == 0 {
		return HandlerResponse[models.CommentReaction]{
			Error:  "Comment reaction not found",
			Status: http.StatusNotFound,
		}
	}

	return HandlerResponse[models.CommentReaction]{
		Status: http.StatusOK,
	}
}

func UpdateCommentReactionHandler(db *gorm.DB) http.HandlerFunc {
	return basehandler(db, UpdateCommentReaction)
}

func DeleteCommentReaction(db *gorm.DB, w http.ResponseWriter, r *http.Request) HandlerResponse[models.CommentReaction] {
	idParam := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return HandlerResponse[models.CommentReaction]{
			Error:  "Failed to convert ID",
			Status: http.StatusBadRequest,
		}
	}
	userID, ok := r.Context().Value(UserID).(uint)
	if !ok {
		return HandlerResponse[models.CommentReaction]{
			Error:  "Failed to get UserID",
			Status: http.StatusBadRequest,
		}
	}

	rows, err := gorm.G[models.CommentReaction](db).Where("id = ? AND user_id = ?", id, userID).Delete(r.Context())

	if err != nil {
		return HandlerResponse[models.CommentReaction]{
			Error:  "Failed to delete comment reaction",
			Status: http.StatusInternalServerError,
		}
	}

	if rows == 0 {
		return HandlerResponse[models.CommentReaction]{
			Error:  "Comment reaction not found",
			Status: http.StatusNotFound,
		}
	}

	return HandlerResponse[models.CommentReaction]{
		Status: http.StatusOK,
	}
}

func DeleteCommentReactionHandler(db *gorm.DB) http.HandlerFunc {
	return basehandler(db, DeleteCommentReaction)
}
