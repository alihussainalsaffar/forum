package dbase

import (
	"database/sql"
	"errors"
	"fmt"
	"forum/utils"
	"net/http"
	"strings"
)

// UserExists checks if a user with the given UUID exists in the database
func (db *DataBase) UserExists(masterkey string) (bool, error) {
	query := `SELECT 1 FROM users WHERE uuid = ? LIMIT 1`
	row := db.Conn.QueryRow(query, masterkey)

	var exists int
	err := row.Scan(&exists)
	if err == sql.ErrNoRows {
		return false, nil 
	} else if err != nil {
		return false, err 
	}

	return true, nil // user exists
}

// ForceLogout clears the user cookie to log out the user
func (db *DataBase) ForceLogout(w http.ResponseWriter, uuid string) error {
	exists, err := db.UserExists(uuid)
	if err != nil {
		return err
	}
	if !exists {
		return errors.New("user doesn't exist")
	}

	utils.ClearUserCookie(w)
	return nil
}

// DeleteUser removes a guest user from the database
func (db *DataBase) DeleteUser(uuid string) error {
	var is_guest bool
	aerr := GetnotRegisteredQuery(uuid, &is_guest)
	if aerr != nil {
		return aerr
	}
	if !is_guest {
		return errors.New("cannot delete a registered user")
	}

	query := `
		DELETE FROM users
		WHERE uuid = ? AND notregistered = true
	`

	res, err := db.Conn.Exec(query, uuid)
	if err != nil {
		return fmt.Errorf("failed to delete guest user: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("could not check deletion result: %w", err)
	}

	if rowsAffected == 0 {
		return errors.New("no guest user found with the provided UUID")
	}

	return nil
}

// GetStoredOTP retrieves the OTP and its expiration time for a given email
func GetStoredOTP(email string) (otp string, expiresAt int64, err error) {
	row := Db.Conn.QueryRow(`SELECT otp, expires_at FROM email_otps WHERE email = ?`, email)
	err = row.Scan(&otp, &expiresAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", 0, fmt.Errorf("no OTP found for email")
		}
		return "", 0, err
	}
	return otp, expiresAt, nil
}

// RegisterUser creates a new registered user in the database
func RegisterUser(username, email, password string) (*utils.User, error) {
	user, err := Db.Register(nil, username, email, password)
	if err != nil {
		return nil, err
	}
	return user, nil
}

// GetPostsByCategoriesQuery fetches posts that belong to any of the given categories.
// categories: slice of category names to match
func GetPostsByCategoriesQuery(categories []string) (*sql.Rows, error) {
	if len(categories) == 0 {
		return nil, fmt.Errorf("no categories provided")
	}

	// Build placeholders
	placeholders := make([]string, len(categories))
	args := make([]interface{}, len(categories))
	for i, c := range categories {
		placeholders[i] = "?"
		args[i] = c
	}

	query := fmt.Sprintf(`
        SELECT DISTINCT posts.id, posts.title, posts.content, users.username
        FROM posts
        JOIN users ON posts.author_uuid = users.uuid
        JOIN post_categories ON posts.id = post_categories.post_id
        JOIN categories ON post_categories.category_id = categories.id
        WHERE categories.name IN (%s)
        ORDER BY posts.id DESC
    `, strings.Join(placeholders, ","))

	return Db.Conn.Query(query, args...)
}

// GetCategoriesByPostID retrieves category names associated with a given post ID
func GetCategoriesByPostID(postID int) ([]string, error) {
	rows, err := Db.Conn.Query(`
        SELECT c.name
        FROM categories c
        JOIN post_categories pc ON c.id = pc.category_id
        WHERE pc.post_id = ?`, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []string
	for rows.Next() {
		var name string
		rows.Scan(&name)
		categories = append(categories, name)
	}
	return categories, nil
}
