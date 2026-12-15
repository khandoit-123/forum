package models

import "time"

type Post struct {
	ID uint `gorm:"not null"`
	TopicID uint   `gorm:"not null"`
	UserID  uint   `gorm:"not null"`
	Likes   uint   `gorm:"not null;default:0"`
	Dislikes uint  `gorm:"not null;default:0"`
	Title   string `gorm:"not null"`
	Content string `gorm:"not null"`
	CreatedAt time.Time `gorm:"not null"`

	User User
	Topic Topic
}