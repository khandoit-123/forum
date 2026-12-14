package main

import (
    "net/http"
)

func main() {
    db, err := createDatabase()
    if err != nil {

        return
    }

    http.HandleFunc("/topics", getTopicsHandler(db))
    
    err = http.ListenAndServe(":8080", nil)
    if err != nil {
        
    }
}