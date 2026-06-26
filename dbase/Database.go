package dbase

import (
	"database/sql"
	"errors"
	"fmt"
	"forum/encrypt"
	"forum/utils"
	"net/http"
	"os"
	"reflect"
	"strings"
	"sync"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type DataBase struct {
	Conn  *sql.DB
	Write sync.Mutex
}

var Db *DataBase

// DBInitialize connects to SQLite
func DBInitialize(dataSourceName string) (*DataBase, error) {
	conn, err := sql.Open("sqlite3", "./"+dataSourceName+".db")
	if err != nil {
		return nil, err
	}
	if err := conn.Ping(); err != nil {
		return nil, err
	}
	Db = &DataBase{Conn: conn}

	if err := Db.ExecuteSQLFile("sql/tables.sql"); err != nil {
		fmt.Println("Error initializing tables:", err)
	}
	return Db, nil
}

// ExecuteSQLFile reads an SQL file and executes all statements in it.
func (db *DataBase) ExecuteSQLFile(filepath string) error {
	db.Write.Lock()
	defer db.Write.Unlock()

	sqlBytes, err := os.ReadFile(filepath)
	if err != nil {
		return fmt.Errorf("failed to read SQL file: %w", err)
	}

	sqlContent := string(sqlBytes)

	statements := strings.Split(sqlContent, ";")

	for _, stmt := range statements {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}

		_, err := db.Conn.Exec(stmt)
		if err != nil {
			return fmt.Errorf("failed to execute statement: %w \nstmt: %s", err, stmt)
		}
	}

	return nil
}

// flattenStruct recursively flattens a struct into column names and values
// It skips unexported fields and ID if it's zero (to allow AUTOINCREMENT)
func flattenStruct(data interface{}) ([]string, []interface{}) {
	v := reflect.ValueOf(data)
	if v.Kind() != reflect.Struct {
		panic("flattenStruct expects a struct")
	}

	var columns []string
	var values []interface{}
	t := v.Type()

	for i := 0; i < v.NumField(); i++ {
		field := t.Field(i)
		fieldValue := v.Field(i)

		if !fieldValue.CanInterface() {
			continue
		}

		if strings.ToLower(field.Name) == "id" && fieldValue.Int() == 0 {
			continue
		}

		if fieldValue.Kind() == reflect.Struct && fieldValue.Type().Name() != "Time" {
			subCols, subVals := flattenStruct(fieldValue.Interface())
			for j, c := range subCols {
				columns = append(columns, strings.ToLower(field.Name)+"_"+c)
				values = append(values, subVals[j])
			}
		} else {
			columns = append(columns, strings.ToLower(field.Name))
			values = append(values, fieldValue.Interface())
		}
	}

	return columns, values
}

// SafeWriter inserts a single struct into the table safely
func (db *DataBase) SafeWriter(table string, data interface{}) error {
	db.Write.Lock()
	defer db.Write.Unlock()

	columns, values := flattenStruct(data)

	placeholders := make([]string, len(values))
	for i := range placeholders {
		placeholders[i] = "?"
	}

	query := fmt.Sprintf(
		"INSERT INTO %s (%s) VALUES (%s)",
		table,
		strings.Join(columns, ", "),
		strings.Join(placeholders, ", "),
	)

	_, err := db.Conn.Exec(query, values...)
	return err
}

// CheckSession verifies if the session is still valid based on lastseen timestamp
func (db *DataBase) CheckSession(w http.ResponseWriter, uuid string) error {
	var lastseenStr string

	err := db.Conn.QueryRow("SELECT lastseen FROM users WHERE uuid = ?", uuid).Scan(&lastseenStr)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return errors.New("user not found")
		}
		return fmt.Errorf("database error: %w", err)
	}

	lastseen, err := time.Parse(time.RFC3339, lastseenStr)
	if err != nil {
		const layout = "2006-01-02 15:04:05.999999999Z07:00"
		lastseen, err = time.Parse(layout, lastseenStr)
		if err != nil {
			return fmt.Errorf("invalid timestamp format in database: %w", err)
		}
	}

	// Check session timeout
	if time.Since(lastseen) > utils.SessionTimeout {
		utils.ClearUserCookie(w)
		db.Conn.Exec("UPDATE users SET loggedin = 0 WHERE uuid = ?", uuid)
		db.DeleteUser(uuid)
		return errors.New("session timeout")
	}
	return nil
}

// RefreshSession updates the lastseen timestamp for the user
func (db *DataBase) RefreshSession(uuid string) error {
	query := "UPDATE users SET lastseen = ? WHERE uuid = ?"
	_, err := db.Conn.Exec(query, time.Now().Format(time.RFC3339), uuid)
	return err
}

// GenerateGuestAndSetCookies creates a guest user in the DB and sets cookies
func GenerateGuestAndSetCookies(w http.ResponseWriter, r *http.Request) (*utils.User, error) {
	user, err := Db.Guest()
	if err != nil {
		return nil, err
	}

	utils.SetGuestCookies(w, user, r)

	_, err = Db.Conn.Exec("UPDATE users SET sessionid = ? WHERE uuid = ?", user.SessionID, user.UUID)
	if err != nil {
		return &utils.User{}, err
	}

	return user, nil
}

// Guest creates a guest user in the database
func (db *DataBase) Guest() (*utils.User, error) {
	uuid, err := utils.GenerateUserID()
	if err != nil {
		return nil, err
	}
	session_uuid, err := utils.GenerateUserID()
	if err != nil {
		return nil, err
	}

	user := utils.User{
		UUID:          uuid,
		NotRegistered: true,
		Username:      "guest_" + uuid[:8],
		Email:         "",
		Password:      "",
		Lastseen:      time.Now(),
		SessionID:     session_uuid,
	}

	if err := db.SafeWriter("users", user); err != nil {
		return nil, err
	}

	return &user, nil
}

// Register creates a new registered user in the database
func (db *DataBase) Register(w http.ResponseWriter, username, email, password string) (*utils.User, error) {
	uuid, err := utils.GenerateUserID()
	if err != nil {
		return nil, err
	}

	hash, err := encrypt.HashPassword(password)
	if err != nil {
		return nil, err
	}
	password = hash

	user := utils.User{
		UUID:          uuid,
		NotRegistered: false,
		Username:      username,
		Email:         email,
		Password:      password,
		Lastseen:      time.Now(),
		LoggedIn:      false,
	}

	if err := db.SafeWriter("users", user); err != nil {
		utils.RenderError(w, "Internal server error", http.StatusInternalServerError)
		return nil, err
	}

	return &user, nil
}

// Check if the user has liked the post, and remove it if it exists
func RemoveLikeIfExists(userUUID string, postID int) (bool, error) {
	var exists int
	err := Db.Conn.QueryRow("SELECT COUNT(*) FROM interactions WHERE user_uuid = ? AND post_id = ? AND liked = 1", userUUID, postID).Scan(&exists)
	if err != nil {
		return false, err
	}
	if exists > 0 {
		_, err := Db.Conn.Exec("DELETE FROM interactions WHERE user_uuid = ? AND post_id = ? AND liked = 1", userUUID, postID)
		if err != nil {
			return false, err
		}
		return true, nil
	}
	return false, nil
}

// Check if the user has disliked the post, and remove it if it exists
func RemoveDislikeIfExists(userUUID string, postID int) (bool, error) {
	var exists int
	err := Db.Conn.QueryRow("SELECT COUNT(*) FROM interactions WHERE user_uuid = ? AND post_id = ? AND disliked = 1", userUUID, postID).Scan(&exists)
	if err != nil {
		return false, err
	}
	if exists > 0 {
		_, err := Db.Conn.Exec("DELETE FROM interactions WHERE user_uuid = ? AND post_id = ? AND disliked = 1", userUUID, postID)
		if err != nil {
			return false, err
		}
		return true, nil
	}
	return false, nil
}
