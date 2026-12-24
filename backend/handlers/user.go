package handlers

import (
	"encoding/json"
	"errors"
	"golang.org/x/crypto/bcrypt"
	"net/http"
	"strconv"
	"time"

	"backend/models"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

type UserResponse struct {
	ID        uint
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt
	Username  string
	Email     string
	Contact   string
}

func toUserResponse(user models.User) UserResponse {
	return UserResponse{
		ID:        user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		DeletedAt: user.DeletedAt,
		Username:  user.Username,
		Email:     user.Email,
		Contact:   user.Contact,
	}
}

func GetUsers(db *gorm.DB, w http.ResponseWriter, r *http.Request) HandlerResponse[[]UserResponse] {
	users, err := gorm.G[models.User](db).Find(r.Context())
	if err != nil {
		return HandlerResponse[[]UserResponse]{
			Error:  "Failed to retrieve users",
			Status: http.StatusInternalServerError,
		}
	}

	response := make([]UserResponse, 0)

	for _, user := range users {
		response = append(response, toUserResponse(user))
	}

	return HandlerResponse[[]UserResponse]{
		Data:   &response,
		Status: http.StatusOK,
	}
}

func GetUsersHandler(db *gorm.DB) http.HandlerFunc {
	return basehandler(db, GetUsers)
}

func GetUser(db *gorm.DB, w http.ResponseWriter, r *http.Request) HandlerResponse[UserResponse] {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		return HandlerResponse[UserResponse]{
			Error:  "Invalid user ID",
			Status: http.StatusBadRequest,
		}
	}

	user, err := gorm.G[models.User](db).Where("id = ?", id).First(r.Context())

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return HandlerResponse[UserResponse]{
			Error:  "User not found",
			Status: http.StatusNotFound,
		}
	}

	if err != nil {
		return HandlerResponse[UserResponse]{
			Error:  "Failed to retrieve user",
			Status: http.StatusInternalServerError,
		}
	}

	response := toUserResponse(user)

	return HandlerResponse[UserResponse]{
		Data:   &response,
		Status: http.StatusOK,
	}
}

func GetUserHandler(db *gorm.DB) http.HandlerFunc {
	return basehandler(db, GetUser)
}

func CreateUser(db *gorm.DB, w http.ResponseWriter, r *http.Request) HandlerResponse[models.User] {
	var user models.User

	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		return HandlerResponse[models.User]{
			Error:  "Invalid request body",
			Status: http.StatusBadRequest,
		}
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)

	if err != nil {
		return HandlerResponse[models.User]{
			Error:  "Failed to hash password",
			Status: http.StatusInternalServerError,
		}
	}

	user.Password = string(hashedPassword)

	err = gorm.G[models.User](db).Select("Username", "Email", "Password", "Contact").Create(r.Context(), &user)

	if err != nil {
		return HandlerResponse[models.User]{
			Error:  "Failed to create user",
			Status: http.StatusInternalServerError,
		}
	}

	return HandlerResponse[models.User]{
		Status: http.StatusOK,
	}
}

func CreateUserHandler(db *gorm.DB) http.HandlerFunc {
	return basehandler(db, CreateUser)
}

func UpdateUser(db *gorm.DB, w http.ResponseWriter, r *http.Request) HandlerResponse[models.User] {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		return HandlerResponse[models.User]{
			Error:  "Invalid user ID",
			Status: http.StatusBadRequest,
		}
	}

	var user models.User

	err = json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		return HandlerResponse[models.User]{
			Error:  "Invalid request body",
			Status: http.StatusBadRequest,
		}
	}

	rows, err := gorm.G[models.User](db).Where("id = ?", id).Select("Username", "Email", "Contact").Updates(r.Context(), user)

	if err != nil {
		return HandlerResponse[models.User]{
			Error:  "Failed to update user",
			Status: http.StatusInternalServerError,
		}
	}

	if rows == 0 {
		return HandlerResponse[models.User]{
			Error:  "User not found",
			Status: http.StatusNotFound,
		}
	}

	return HandlerResponse[models.User]{
		Status: http.StatusNoContent,
	}
}

func UpdateUserHandler(db *gorm.DB) http.HandlerFunc {
	return basehandler(db, UpdateUser)
}

func DeleteUser(db *gorm.DB, w http.ResponseWriter, r *http.Request) HandlerResponse[models.User] {
	idParam := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idParam)

	if err != nil {
		return HandlerResponse[models.User]{
			Error:  "Failed to convert user ID",
			Status: http.StatusBadRequest,
		}
	}

	user, err := gorm.G[models.User](db).Where("id = ?", id).First(r.Context())

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return HandlerResponse[models.User]{
			Error:  "Failed to find user",
			Status: http.StatusNotFound,
		}
	}

	if err != nil {
		return HandlerResponse[models.User]{
			Error:  "Failed to retrieve user",
			Status: http.StatusInternalServerError,
		}
	}

	err = db.Delete(&user).Error
	if err != nil {
		return HandlerResponse[models.User]{
			Error:  "Failed to delete user",
			Status: http.StatusInternalServerError,
		}
	}

	return HandlerResponse[models.User]{
		Status: http.StatusOK,
	}
}

func DeleteUserHandler(db *gorm.DB) http.HandlerFunc {
	return basehandler(db, DeleteUser)
}
