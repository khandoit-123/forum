package models

import "time"

type Comment struct {
	ID uint `gorm:"not null"`
    Likes uint `gorm:"not null;default:0"`
    Dislikes uint `gorm:"not null;default:0"`
	UserID uint `gorm:"not null"`
	PostID uint `gorm:"not null"`
	Content string `gorm:"not null"`
	CreatedAt time.Time `gorm:"not null"`

	User User
	Post Post
}