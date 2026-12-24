package handlers

import (
	"backend/models"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var Key = []byte("super_secret_key_unhackable123")

type LoginRequest struct {
	Username string
	Password string
}

type Claim struct {
	UserID uint
	jwt.RegisteredClaims
}

type LoginResponse struct {
	User UserResponse
}

func GenerateJWT(userID uint) (string, error) {
	claim := Claim{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claim)

	tokenString, err := token.SignedString(Key)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func Login(db *gorm.DB, w http.ResponseWriter, r *http.Request) HandlerResponse[LoginResponse] {
	var login LoginRequest

	err := json.NewDecoder(r.Body).Decode(&login)
	if err != nil {
		return HandlerResponse[LoginResponse]{
			Error:  "Failed to decode body",
			Status: http.StatusBadRequest,
		}
	}

	user, err := gorm.G[models.User](db).Where("username = ?", login.Username).First(r.Context())

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return HandlerResponse[LoginResponse]{
			Error:  "Failed to find user",
			Status: http.StatusNotFound,
		}
	}

	if err != nil {
		return HandlerResponse[LoginResponse]{
			Error:  "Failed to retrieve user",
			Status: http.StatusInternalServerError,
		}
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(login.Password))

	if err != nil {
		return HandlerResponse[LoginResponse]{
			Error:  "Invalid username or password",
			Status: http.StatusUnauthorized,
		}
	}

	token, err := GenerateJWT(user.ID)
	if err != nil {
		return HandlerResponse[LoginResponse]{
			Error:  "Failed to generate token",
			Status: http.StatusInternalServerError,
		}
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "token",
		Value:    token,
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
		Path:     "/",
		MaxAge:   86400,
	})

	userResponse := UserResponse{
		ID:        user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		DeletedAt: user.DeletedAt,
		Username:  user.Username,
		Email:     user.Email,
		Contact:   user.Contact,
	}

	loginResponse := LoginResponse{
		User: userResponse,
	}

	return HandlerResponse[LoginResponse]{
		Data:   &loginResponse,
		Status: http.StatusOK,
	}
}

func LoginHandler(db *gorm.DB) http.HandlerFunc {
	return basehandler(db, Login)
}
