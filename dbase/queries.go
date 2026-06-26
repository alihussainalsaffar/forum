package dbase

import (
	"database/sql"
	"errors"
	"fmt"

	"forum/utils"
	"net/http"
	"strings"
)

// Read
func GetLoggedInQuery(uuid, session string, loggedIn *bool) error {
	return Db.Conn.QueryRow("SELECT loggedin FROM users WHERE uuid = ? AND sessionid = ?", uuid, session).Scan(loggedIn)
}

// Write
func DeleteUserQueryByUUIDAndSession(userUUID, sessionID string) error {
	Db.Write.Lock()
	defer Db.Write.Unlock()
	_, err := Db.Conn.Exec("DELETE FROM users WHERE notregistered = 1 AND uuid = ? OR sessionid = ?", userUUID, sessionID)
	return err
}

// Read
func GetnotRegisteredQuery(uuid string, is_guest *bool) error {
	return Db.Conn.QueryRow("SELECT notregistered FROM users WHERE uuid = ?", uuid).Scan(is_guest)
}

// Write + Read (checks first, then deletes)
func DeleteUserQueryByUUID(uuid string) error {
	var is_guest bool
	aerr := GetnotRegisteredQuery(uuid, &is_guest)
	if aerr != nil {
		return aerr
	}
	if !is_guest {
		return errors.New("cannot delete a registered user")
	}
	Db.Write.Lock()
	defer Db.Write.Unlock()
	_, err := Db.Conn.Exec("DELETE FROM users WHERE uuid = ? AND notregistered = 1", uuid)
	return err
}

// Write
func UpdateLoggedInUserQueryByUUID(uuid string) error {
	Db.Write.Lock()
	defer Db.Write.Unlock()
	_, err := Db.Conn.Exec("UPDATE users SET loggedin = 0 WHERE uuid = ?", uuid)
	return err
}

// Read
func GetSessionIDQuery(userUUID string, dbSession *string) error {
	return Db.Conn.QueryRow("SELECT sessionid FROM users WHERE uuid = ?", userUUID).Scan(dbSession)
}

// Write
func UpdateSessionIDQuery(newSessionID, userUUID string) error {
	Db.Write.Lock()
	defer Db.Write.Unlock()
	_, err := Db.Conn.Exec("UPDATE users SET sessionid = ?, loggedin = 1 WHERE uuid = ?", newSessionID, userUUID)
	return err
}

// Read
func GetLoggedInQueryByUUID(uuid string, alreadyLoggedIn *bool) error {
	return Db.Conn.QueryRow("SELECT loggedin FROM users WHERE uuid = ?", uuid).Scan(alreadyLoggedIn)
}

// Read
func GetUsernameByUUIDQuery(uuid string, username *string) error {
	return Db.Conn.QueryRow("SELECT username FROM users WHERE uuid = ?", uuid).Scan(username)
}

// Write
func UpdateLoggedInTo0UserQueryByUUID(uuid string) error {
	Db.Write.Lock()
	defer Db.Write.Unlock()
	_, err := Db.Conn.Exec("UPDATE users SET loggedin = 0, sessionid = '' WHERE uuid = ?", uuid)
	return err
}

// Write
func InsertPostQuery(title, content, authorUUID string) (sql.Result, error) {
	Db.Write.Lock()
	defer Db.Write.Unlock()
	res, err := Db.Conn.Exec(
		"INSERT INTO posts (title, content, author_uuid) VALUES (?, ?, ?)",
		title, content, authorUUID,
	)
	return res, err
}

// Read
func GetUserQuery(usernameOrEmail string, user *utils.User) error {
	row := Db.Conn.QueryRow(
		"SELECT uuid, username, email, password, notregistered, loggedin, sessionid FROM users WHERE username = ? OR email = ?",
		usernameOrEmail, usernameOrEmail,
	)

	errScan := row.Scan(&user.UUID, &user.Username, &user.Email, &user.Password, &user.NotRegistered, &user.LoggedIn, &user.SessionID)

	return errScan
}

// Write
func UpdateLoggedInTo1UserQueryByUUID(uuid string) error {
	Db.Write.Lock()
	defer Db.Write.Unlock()
	_, err := Db.Conn.Exec("UPDATE users SET loggedin = 1 WHERE uuid = ?", uuid)
	return err
}

// Write
func UpdateLoggedinUserByuuidQuery(uuid string) error {
	Db.Write.Lock()
	defer Db.Write.Unlock()
	_, err := Db.Conn.Exec("UPDATE users SET loggedin = 0 WHERE uuid = ?", uuid)
	return err
}

// Read
func GetSessionIdbyUUIDQuery(userUUID string, dbSessionID *string) error {
	return Db.Conn.QueryRow("SELECT sessionid FROM users WHERE uuid = ?", userUUID).Scan(dbSessionID)
}

// Read
func FetchPostsQuery() (*sql.Rows, error) {
	rows, err := Db.Conn.Query(`
    SELECT posts.id, posts.title, posts.content, users.username
    FROM posts
    JOIN users ON posts.author_uuid = users.uuid
    ORDER BY posts.id DESC
`)
	return rows, err
}

// Read
func CategoryRowsQuery(id int) (*sql.Rows, error) {
	catRows, err := Db.Conn.Query(`
        SELECT categories.name 
        FROM categories
        JOIN post_categories ON categories.id = post_categories.category_id
        WHERE post_categories.post_id = ?
    `, id)

	return catRows, err
}

// Read
func FetchAllCategoriesQuery() (*sql.Rows, error) {
	return Db.Conn.Query("SELECT name FROM categories ORDER BY name ASC")
}

// Read
func CountCommentsQuery(postID int, count *int) error {
	return Db.Conn.QueryRow("SELECT COUNT(*) FROM comments WHERE post_id = ?", postID).Scan(count)
}

// Read
func CountLikesQuery(postID int, count *int) error {
	return Db.Conn.QueryRow("SELECT COUNT(*) FROM interactions WHERE post_id = ? AND liked = 1", postID).Scan(count)
}

// Read
func CountDislikesQuery(postID int, count *int) error {
	return Db.Conn.QueryRow("SELECT COUNT(*) FROM interactions WHERE post_id = ? AND disliked = 1", postID).Scan(count)
}

// Read
func GetPostByIDQuery(postID int, title, content, author *string) error {
	return Db.Conn.QueryRow(`
        SELECT posts.title, posts.content, users.username
        FROM posts
        JOIN users ON posts.author_uuid = users.uuid
        WHERE posts.id = ?
    `, postID).Scan(title, content, author)
}

// Read
func GetCommentsByPostIDQuery(postID int) (*sql.Rows, error) {
	return Db.Conn.Query(`
        SELECT
            comments.id,
            comments.content,
            users.username,
            (SELECT COUNT(*) FROM comment_interactions WHERE comment_id = comments.id AND liked = 1) as likes,
            (SELECT COUNT(*) FROM comment_interactions WHERE comment_id = comments.id AND disliked = 1) as dislikes
        FROM comments
        JOIN users ON comments.comment_author_uuid = users.uuid
        WHERE comments.post_id = ?
        ORDER BY comments.id DESC
    `, postID)
}

// Read
func GetPostsByCategoryQuery(category string) (*sql.Rows, error) {
	return Db.Conn.Query(`
        SELECT posts.id, posts.title, posts.content, users.username
        FROM posts
        JOIN users ON posts.author_uuid = users.uuid
        JOIN post_categories ON posts.id = post_categories.post_id
        JOIN categories ON post_categories.category_id = categories.id
        WHERE categories.name = ?
        ORDER BY posts.id DESC
    `, category)
}

// Read
func GetLikedPostsByUserQuery(userUUID string) (*sql.Rows, error) {
	return Db.Conn.Query(`
        SELECT posts.id, posts.title, posts.content, users.username
        FROM posts
        JOIN users ON posts.author_uuid = users.uuid
        JOIN interactions ON posts.id = interactions.post_id
        WHERE interactions.user_uuid = ? AND interactions.liked = 1
        ORDER BY posts.id DESC
    `, userUUID)
}

// Read
func GetCategoryIDByNameQuery(name string, catID *int) error {
	return Db.Conn.QueryRow("SELECT id FROM categories WHERE name = ?", name).Scan(catID)
}

// Write
func InsertPostCategoryQuery(postID, categoryID int) error {
	Db.Write.Lock()
	defer Db.Write.Unlock()
	_, err := Db.Conn.Exec("INSERT INTO post_categories (post_id, category_id) VALUES (?, ?)", postID, categoryID)
	return err
}

// Write
func InsertCommentQuery(content, authorUUID string, postID int) error {
	if len(content) > 500 {
		return utils.ErrCommentTooLong
	}
	Db.Write.Lock()
	defer Db.Write.Unlock()
	_, err := Db.Conn.Exec(
		"INSERT INTO comments (content, comment_author_uuid, post_id) VALUES (?, ?, ?)",
		content, authorUUID, postID,
	)
	return err
}

// Write
func DeleteInteractionQuery(userUUID string, postID int) error {
	Db.Write.Lock()
	defer Db.Write.Unlock()
	_, err := Db.Conn.Exec("DELETE FROM interactions WHERE user_uuid = ? AND post_id = ?", userUUID, postID)
	return err
}

// Write
func InsertInteractionQuery(userUUID string, postID int, liked, disliked int) error {
	Db.Write.Lock()
	defer Db.Write.Unlock()
	_, err := Db.Conn.Exec(
		"INSERT INTO interactions (user_uuid, post_id, liked, disliked) VALUES (?, ?, ?, ?)",
		userUUID, postID, liked, disliked,
	)
	return err
}

// Read
func GetPostsByUserQuery(userUUID string) (*sql.Rows, error) {
	return Db.Conn.Query(`
        SELECT posts.id, posts.title, posts.content, users.username
        FROM posts
        JOIN users ON posts.author_uuid = users.uuid
        WHERE users.uuid = ?
        ORDER BY posts.id DESC
    `, userUUID)
}

// Write
func OtpQuery(email, otp string, expiresAt int64) (sql.Result, error) {
	Db.Write.Lock()
	defer Db.Write.Unlock()
	res, err := Db.Conn.Exec(`
            INSERT OR REPLACE INTO email_otps (email, otp, expires_at) 
            VALUES (?, ?, ?)
            `, email, otp, expiresAt)
	return res, err
}

// Write
func DeleteStoredOTP(email string) error {
	Db.Write.Lock()
	defer Db.Write.Unlock()
	_, err := Db.Conn.Exec(`DELETE FROM email_otps WHERE email = ?`, email)
	return err
}

// Read
func DupEmailQuery(username, email string, existingUUID *string) error {
	email = strings.ToLower(email)
	return Db.Conn.QueryRow("SELECT uuid FROM users WHERE username = ? OR email = ?", username, email).Scan(existingUUID)
}

// Read
func CountCommentLikesQuery(commentID int, count *int) error {
	return Db.Conn.QueryRow("SELECT COUNT(*) FROM comment_interactions WHERE comment_id = ? AND liked = 1", commentID).Scan(count)
}

// Read
func CountCommentDislikesQuery(commentID int, count *int) error {
	return Db.Conn.QueryRow("SELECT COUNT(*) FROM comment_interactions WHERE comment_id = ? AND disliked = 1", commentID).Scan(count)
}

// Write
func DeleteCommentInteractionQuery(userUUID string, commentID int) error {
	Db.Write.Lock()
	defer Db.Write.Unlock()
	_, err := Db.Conn.Exec("DELETE FROM comment_interactions WHERE user_uuid = ? AND comment_id = ?", userUUID, commentID)
	return err
}

// Write
func InsertCommentInteractionQuery(userUUID string, commentID int, liked, disliked int) error {
	Db.Write.Lock()
	defer Db.Write.Unlock()
	_, err := Db.Conn.Exec(
		"INSERT INTO comment_interactions (user_uuid, comment_id, liked, disliked) VALUES (?, ?, ?, ?)",
		userUUID, commentID, liked, disliked,
	)
	return err
}

// Read
func HasUserLikedCommentQuery(userUUID string, commentID int, liked *bool) error {
	err := Db.Conn.QueryRow("SELECT liked FROM comment_interactions WHERE user_uuid = ? AND comment_id = ?", userUUID, commentID).Scan(liked)
	if err == sql.ErrNoRows {
		*liked = false
		return nil
	}
	return err
}

// Read
func HasUserDislikedCommentQuery(userUUID string, commentID int, disliked *bool) error {
	err := Db.Conn.QueryRow("SELECT disliked FROM comment_interactions WHERE user_uuid = ? AND comment_id = ?", userUUID, commentID).Scan(disliked)
	if err == sql.ErrNoRows {
		*disliked = false
		return nil
	}
	return err
}

// Write
func InsertCategories(db *sql.DB) error {
	categories := []string{
		"General Discussion",
		"Announcements",
		"Feedback & Suggestions",
		"Help & Support",
		"Programming",
		"Hardware",
		"Off-Topic",
		"Events",
		"News & Updates",
		"Guides & Tutorials",
		"Other",
	}

	query := "INSERT OR IGNORE INTO categories (name) VALUES (?)"
	stmt, err := db.Prepare(query)
	if err != nil {
		return fmt.Errorf("prepare insert failed: %w", err)
	}
	defer stmt.Close()

	for _, c := range categories {
		_, err := stmt.Exec(c)
		if err != nil {
			return fmt.Errorf("insert failed for category %q: %w", c, err)
		}
	}
	return nil
}

// Write
func UpdateinCookies(newSessionID, uuid string) error {
	// Update session in database
	_, err := Db.Conn.Exec("UPDATE users SET sessionid = ? WHERE uuid = ?", newSessionID, uuid)
	if err != nil {
		return err
	}
	return nil
}

// Read
func UpdateinCookies2(userUUID string, w http.ResponseWriter) error {
	// Fetch session from DB
	var dbSessionID string
	err := Db.Conn.QueryRow("SELECT sessionid FROM users WHERE uuid = ?", userUUID).Scan(&dbSessionID)
	if err != nil {
		utils.ClearUserCookie(w)
		utils.ClearSessionCookie(w)
		if err == sql.ErrNoRows {
			return errors.New("user does not exist")
		}
		return err
	}
	return nil
}
