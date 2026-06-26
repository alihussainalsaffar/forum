package utils

import (
	"errors"

	"net/http"
	"time"
)

const (
	UserCookie    = "user"
	SessionCookie = "sessionid"
)

// SetUserCookie creates a secure cookie with the user UUID
func SetUserCookie(w http.ResponseWriter, uuid string) {
	http.SetCookie(w, &http.Cookie{
		Name:     UserCookie,
		Value:    uuid,
		Path:     "/",  
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   false,                        
		Expires:  time.Now().Add(1 * time.Hour), 
	})
}

// GetUserFromCookie retrieves the UUID stored in the cookie
func GetUserFromCookie(r *http.Request) (string, error) {
	cookie, err := r.Cookie(UserCookie)
	if err != nil {
		if errors.Is(err, http.ErrNoCookie) {
			return "", nil
		}
		return "", err
	}
	return cookie.Value, nil
}

// ClearUserCookie removes the user cookie (for logout)
func ClearUserCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     UserCookie,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
	})
}

// GetSessionFromCookie retrieves the UUID stored in the cookie
func GetSessionFromCookie(r *http.Request) (string, error) {
	cookie, err := r.Cookie(SessionCookie)
	if err != nil {
		if errors.Is(err, http.ErrNoCookie) {
			return "", nil 
		}
		return "", err
	}
	return cookie.Value, nil
}

// ClearSessionCookie removes the Session cookie (for logout)
func ClearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookie,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
	})
}
