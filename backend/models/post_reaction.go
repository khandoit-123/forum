package models

import "gorm.io/gorm"

type PostReaction struct {
    gorm.Model

    UserID   uint   `gorm:"not null;uniqueIndex:post"`
    User     User
    PostID   uint   `gorm:"not null;uniqueIndex:post"`
    Post     Post
    Reaction string `gorm:"not null"`
}