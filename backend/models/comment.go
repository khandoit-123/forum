package models

import "gorm.io/gorm"

type Comment struct {
	gorm.Model

	UserID  uint `gorm:"not null"`
	User    User
	PostID  uint `gorm:"not null"`
	Post    Post
	Content string `gorm:"not null"`
}

func (c *Comment) BeforeDelete(tx *gorm.DB) error {
	return tx.Where("comment_id = ?", c.ID).Delete(&CommentReaction{}).Error
}
