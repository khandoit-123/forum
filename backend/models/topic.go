package models

type Topic struct {
    ID uint `gorm:"not null"`
    Topic string `gorm:"not null;unique"`
}