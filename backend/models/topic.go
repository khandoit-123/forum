package models

import "gorm.io/gorm"

type Topic struct {
    gorm.Model

    Topic string `gorm:"not null;unique"`
}