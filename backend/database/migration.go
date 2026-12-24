package database

import (
    "backend/models"

    "gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
    return db.AutoMigrate(
        &models.User{},
        &models.Topic{},
        &models.Post{},
        &models.Comment{},
        &models.PostReaction{},
        &models.CommentReaction{},
    )
}