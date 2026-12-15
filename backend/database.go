package main

import (
    "gorm.io/gorm"
    "gorm.io/driver/postgres"
)

// Connects and returns database
func connectDatabase() (*gorm.DB, error) {
    dsn := "host=localhost user=khan password=banana12345 dbname=database port=5432 sslmode=disable"

    db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

    if err != nil {
        return nil, err
    }

    return db, nil
}