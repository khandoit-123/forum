package main
import sql "database/sql"

type Post struct {
    PostID int
    TopicID int
    UserID int
    Likes int
    Dislikes int
    Title string
    Content string
    CreatedAt string
}

// Enters new post into the posts table
func createPost(db *sql.DB, topic_ID int, user_ID int, title string, content string) error {
    postInfo := `
        INSERT INTO posts (topic_id, likes, dislikes, user_id, title, content)
        VALUES (?, ?, ?, ?, ?, ?);
    `
    _, err := db.Exec(postInfo, topic_ID, 0, 0, user_ID, title, content)

    return err
}

// Gets all posts from posts table filtered on topic_ID
func getPosts(db *sql.DB, topic_ID int) ([]Post, error) {
    query := `SELECT id, topic_id, user_id, likes, dislikes, title, content, created_at FROM posts`
    rows, err := db.Query(query)
    var posts []Post

    if err != nil {
        return nil, err
    }

    defer rows.Close()

    for rows.Next() {
        var post Post

        err := rows.Scan(
            &post.PostID,
            &post.TopicID,
            &post.UserID,
            &post.Likes,
            &post.Dislikes,
            &post.Title,
            &post.Content,
            &post.CreatedAt,
        )

        if err != nil {
            return nil, err
        }
        if post.TopicID == topic_ID {
            posts = append(posts, post)
        }
    }

    err = rows.Err()
    if err != nil {
        return nil, err
    }

    return posts, nil
}
