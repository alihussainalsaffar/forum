package dbase

import (
	"database/sql"
	"errors"
	"forum/utils"
	"net/http"
	"time"
)

// RegisterSession creates a new session, sets the cookie, and updates the database
func RegisterSession(w http.ResponseWriter, r *http.Request, uuid string) (string, error) {
	newSessionID, err := utils.GenerateUserID()
	if err != nil {
		return "", err
	}

	http.SetCookie(w, &http.Cookie{
		Name:     utils.SessionCookie,
		Value:    newSessionID,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   r.TLS != nil, 
		Expires:  time.Now().Add(1 * time.Hour),
	})

	errDb := UpdateinCookies(newSessionID, uuid)
	if errDb != nil {
		return "", err
	}

	return newSessionID, nil
}

// checks cookies and compares to database if error it forces logout and renders error ( not to be used for login )
func ValidateSessionOrLogout(w http.ResponseWriter, r *http.Request) error {
	userUUID, err := utils.GetUserFromCookie(r)
	if err != nil || userUUID == "" {
		utils.ClearUserCookie(w)
		utils.ClearSessionCookie(w)
		return errors.New("user cookie missing")
	}

	sessionID, err := utils.GetSessionFromCookie(r)
	if err != nil || sessionID == "" {
		utils.ClearUserCookie(w)
		utils.ClearSessionCookie(w)
		return errors.New("session cookie missing")
	}

	var dbSessionID string
	err = GetSessionIdbyUUIDQuery(userUUID, &dbSessionID)
	if err != nil {
		utils.ClearUserCookie(w)
		utils.ClearSessionCookie(w)
		if err == sql.ErrNoRows {
			return errors.New("user does not exist")
		}
		return err
	}

	if sessionID != dbSessionID {
		utils.ClearUserCookie(w)
		utils.ClearSessionCookie(w)
		return errors.New("session mismatch")
	}

	return nil
}
