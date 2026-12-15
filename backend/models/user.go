package models

type User struct {
	ID uint `gorm:"not null"`
	Username string `gorm:"not null"`
	Email string `gorm:"not null"`
	Password string `gorm:"not null"`
	PhoneNum string `gorm:"not null"`
}