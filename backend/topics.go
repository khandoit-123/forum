package main
import sql "database/sql"

type Topic struct {
    Topic_ID int
    Topic string
}

// Enters new topic into the topics table
func createTopic(db *sql.DB, topic string) error {
	topicInfo := `
        INSERT INTO topics (topic)
        VALUES (?);
    `
    _, err := db.Exec(topicInfo, topic)

    return err
}

// Gets all topics from topics table
func getTopics(db *sql.DB) ([]Topic, error) {
    query := "SELECT id, topic FROM topics;"
    rows, err := db.Query(query)
    var topics []Topic

    if err != nil {
        return nil, err
    }

    defer rows.Close()

    for rows.Next() {
        var topic Topic

        err := rows.Scan(&topic.Topic_ID, &topic.Topic)
        if err != nil {
            return nil, err
        }

        topics = append(topics, topic)
    }

    err = rows.Err()

    if err != nil {
        return nil, err
    }

    return topics, nil
}