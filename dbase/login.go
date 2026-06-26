package dbase

import (
	"database/sql"
	"errors"
	"forum/utils"
	"net/http"

	"golang.org/x/crypto/bcrypt"
)

var (
	ErrMissingCredentials  = errors.New("username/email and password are required")
	ErrCookieFetch         = errors.New("error fetching cookie")
	ErrUserAlreadyLoggedIn = errors.New("user already logged in, forced re-login")
	ErrUserNotFound        = errors.New("username/email doesn't exist")
	ErrInvalidPassword     = errors.New("invalid password")
)

// Login authenticates a user and manages session and cookies.
func Login(w http.ResponseWriter, r *http.Request, usernameOrEmail, password string) (utils.User, error) {
	var user utils.User

	uuid, err := utils.GetUserFromCookie(r)
	if err == nil && uuid != "" {
		var alreadyLoggedIn bool
		err := GetLoggedInQueryByUUID(uuid, &alreadyLoggedIn)
		if err == nil && alreadyLoggedIn {
			// Instead of rejecting, force re-login
			var is_guest bool
			if err := GetnotRegisteredQuery(uuid, &is_guest); err != nil {
				return utils.User{}, err
			}
			if is_guest {
				DeleteUserQueryByUUID(uuid)
			} else {
				if err := UpdateLoggedInTo0UserQueryByUUID(uuid); err != nil {
					return utils.User{}, err
				}
				return utils.User{UUID: uuid}, ErrUserAlreadyLoggedIn
			}
		}
	} else if err != nil && uuid != "" {
		return utils.User{}, ErrCookieFetch
	}

	if usernameOrEmail == "" || password == "" {
		return utils.User{}, ErrMissingCredentials
	}

	errScan := GetUserQuery(usernameOrEmail, &user)
	if errScan == sql.ErrNoRows {
		return utils.User{}, errors.New("username/email doesn't exist")
	}
	if errScan != nil {
		if errScan == sql.ErrNoRows {
			return utils.User{}, ErrUserNotFound
		}
		return utils.User{}, errScan
	}

	if user.LoggedIn {
		err := UpdateLoggedInTo0UserQueryByUUID(user.UUID)
		if err != nil {
			return utils.User{}, err
		}
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return utils.User{}, ErrInvalidPassword
	}

	if err := Db.RefreshSession(user.UUID); err != nil {
		return utils.User{}, err
	}

	if err := UpdateLoggedInTo1UserQueryByUUID(user.UUID); err != nil {
		return utils.User{}, err
	}

	user.LoggedIn = true
	return user, nil
}

// Logout logs the user out by clearing session and updating DB.
func (db *DataBase) Logout(w http.ResponseWriter, r *http.Request) {
	uuid, err := utils.GetUserFromCookie(r)
	if err != nil || uuid == "" {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	if err := UpdateLoggedinUserByuuidQuery(uuid); err != nil {
		utils.RenderError(w, "Failed to log out: "+err.Error(), http.StatusInternalServerError)
		return
	}

	utils.ClearUserCookie(w)

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
