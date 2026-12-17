package models

import "gorm.io/gorm"

type Post struct {
    gorm.Model

    TopicID uint   `gorm:"not null"`
    Topic Topic
    UserID  uint   `gorm:"not null"`
    User  User
    Title   string `gorm:"not null"`
    Content string `gorm:"not null"`
}