package main

import (
    "fmt"
    "net/http"
)

func main() {
    db, err := createDatabase()
    if err != nil {
        fmt.Println("Database connection failed:", err)
        return
    }

    fmt.Println("Database connected successfully!")
    http.HandleFunc("/topics", getTopicsHandler(db))
    fmt.Println("Server running on http://localhost:8080")
    err = http.ListenAndServe(":8080", nil)
    if err != nil {
        fmt.Println("Server failed:", err)
    }
}