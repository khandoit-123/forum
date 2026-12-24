package models

import "gorm.io/gorm"

type Topic struct {
	gorm.Model

	Topic string `gorm:"not null;unique"`
}

func (t *Topic) BeforeDelete(tx *gorm.DB) error {
	var posts []Post

	if err := tx.Where("topic_id = ?", t.ID).Find(&posts).Error; err != nil {
		return err
	}

	for _, post := range posts {
		err := tx.Delete(&post).Error
		if err != nil {
			return err
		}
	}

	return nil
}
