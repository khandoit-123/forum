package main
import sql "database/sql"

// Enters new user into the users table
func createUser(db *sql.DB, username string, email string, password string, phoneNum string) error {
    userInfo := `
        INSERT INTO users (username, email, password, phone_num)
        VALUES (?, ?, ?, ?);
    `
    _, err := db.Exec(userInfo, username, email, password, phoneNum)

    return err
}
