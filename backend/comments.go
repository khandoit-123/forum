package main
import sql "database/sql"

type Comment struct {
    Comment_ID int
    Likes int
    Dislikes int
    User_ID int
    Post_ID int
    Content string
    CreatedAt string
}

// Enters new comment into the comments table
func createComment(db *sql.DB, user_ID int, post_ID int, content string) error {
    postInfo := `
        INSERT INTO comments (likes, dislikes, user_id, post_id, content)
        VALUES (?, ?, ?, ?, ?);
    `
    _, err := db.Exec(postInfo, 0, 0, user_ID, post_ID, content)

    return err
}

// Gets all comments filtered based on post_ID
func getComments(db *sql.DB, Post_ID int) ([]Comment, error) {
    query := `SELECT id, likes, dislikes, user_id, post_id, content, created_at FROM comments`
    rows, err:= db.Query(query)
    var comments []Comment

    if err != nil {
        return nil, err
    }

    defer rows.Close()

    for rows.Next() {
        var comment Comment
        err := rows.Scan(
            &comment.Comment_ID,
            &comment.Likes,
            &comment.Dislikes,
            &comment.User_ID,
            &comment.Post_ID,
            &comment.Content,
            &comment.CreatedAt,
        )

        if err != nil {
            return nil, err
        }

        if comment.Post_ID == Post_ID {
            comments = append(comments, comment)
        }
    }

    err = rows.Err()
    if err != nil {
        return nil, err
    }

    return comments, nil
}

