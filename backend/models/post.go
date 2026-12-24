package models

import "gorm.io/gorm"

type Post struct {
	gorm.Model

	TopicID uint `gorm:"not null"`
	Topic   Topic
	UserID  uint `gorm:"not null"`
	User    User
	Title   string `gorm:"not null"`
	Content string `gorm:"not null"`
}

func (p *Post) BeforeDelete(tx *gorm.DB) error {
	var comments []Comment

	if err := tx.Where("post_id = ?", p.ID).Find(&comments).Error; err != nil {
		return err
	}

	for _, comment := range comments {
		if err := tx.Delete(&comment).Error; err != nil {
			return err
		}
	}

	return tx.Where("post_id = ?", p.ID).Delete(&PostReaction{}).Error
}
