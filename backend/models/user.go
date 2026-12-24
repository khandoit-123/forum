package models

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Username string `gorm:"not null;unique"`
	Email    string `gorm:"not null"`
	Password string `gorm:"not null"`
	Contact  string `gorm:"not null"`
}

func (u *User) BeforeDelete(tx *gorm.DB) error {

	var posts []Post
	if err := tx.Where("user_id = ?", u.ID).Find(&posts).Error; err != nil {
		return err
	}
	for _, post := range posts {
		err := tx.Delete(&post).Error
		if err != nil {
			return err
		}
	}

	var comments []Comment
	if err := tx.Where("user_id = ?", u.ID).Find(&comments).Error; err != nil {
		return err
	}
	for _, comment := range comments {
		err := tx.Delete(&comment).Error
		if err != nil {
			return err
		}
	}

	var postReactions []PostReaction
	if err := tx.Where("user_id = ?", u.ID).Find(&postReactions).Error; err != nil {
		return err
	}
	
	for _, reaction := range postReactions {
		err := tx.Delete(&reaction).Error
		if err != nil {
			return err
		}
	}

	var commentReactions []CommentReaction
	if err := tx.Where("user_id = ?", u.ID).Find(&commentReactions).Error; err != nil {
		return err
	}

	for _, reaction := range commentReactions {
		err := tx.Delete(&reaction).Error
		if err != nil {
			return err
		}
	}

	return nil
}
