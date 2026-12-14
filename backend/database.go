package main

import (
    sql "database/sql"
    _ "modernc.org/sqlite"
)

func createDatabase() (*sql.DB, error) {
    db, err := sql.Open("sqlite", "file:forum.db?_pragma=foreign_keys(1)")
    if err != nil {
        return nil, err
    }

    // Creates users table
    usersQuery := `
        CREATE TABLE IF NOT EXISTS users (
            id INTEGER PRIMARY KEY,
            username TEXT NOT NULL UNIQUE,
            email TEXT NOT NULL,
            password TEXT NOT NULL,
            phone_num TEXT NOT NULL
        );
    `
    _, err = db.Exec(usersQuery)
    if err != nil {
        db.Close()
        return nil, err
    }

    // Creates topics table
    topicsQuery := `
        CREATE TABLE IF NOT EXISTS topics (
            id INTEGER PRIMARY KEY,
            topic TEXT NOT NULL UNIQUE
        );
    `
    _, err = db.Exec(topicsQuery)
    if err != nil {
        db.Close()
        return nil, err
    }

    // Creates posts table
    postsQuery := `
        CREATE TABLE IF NOT EXISTS posts (
            id INTEGER PRIMARY KEY,
            topic_id INTEGER NOT NULL,
            likes INTEGER NOT NULL,
            dislikes INTEGER NOT NULL,
            user_id INTEGER NOT NULL,
            title TEXT NOT NULL,
            content TEXT NOT NULL,
            created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
            FOREIGN KEY (topic_id) REFERENCES topics(id),
            FOREIGN KEY (user_id) REFERENCES users(id)
        );
    `
    _, err = db.Exec(postsQuery)
    if err != nil {
        db.Close()
        return nil, err
    }

    // Creates comments table
    commentsQuery := `
        CREATE TABLE IF NOT EXISTS comments (
            id INTEGER PRIMARY KEY,
            likes INTEGER NOT NULL,
            dislikes INTEGER NOT NULL,
            user_id INTEGER NOT NULL,
            post_id INTEGER NOT NULL,
            content TEXT NOT NULL,
            created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
            FOREIGN KEY (user_id) REFERENCES users(id),
            FOREIGN KEY (post_id) REFERENCES posts(id)
        );
    `
    _, err = db.Exec(commentsQuery)
    if err != nil {
        db.Close()
        return nil, err
    }

    return db, nil
}