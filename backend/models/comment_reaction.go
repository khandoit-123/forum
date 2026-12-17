package models

import "gorm.io/gorm"

type CommentReaction struct {
    gorm.Model

    UserID    uint   `gorm:"not null;uniqueIndex:comment"`
    User      User
    CommentID uint   `gorm:"not null;uniqueIndex:comment"`
    Comment   Comment
    Reaction  string `gorm:"not null"`
}