package handlers

import (
	"database/sql"
	"fmt"
	"forum/dbase"
	"forum/utils"
	"net/http"
	"time"
)

func GuestHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		utils.RenderError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if r.URL.Path != "/guest" {
		utils.RenderError(w, "Page Not Found", http.StatusNotFound)
		return
	}

	userUUID, _ := utils.GetUserFromCookie(r)
	sessionID, _ := utils.GetSessionFromCookie(r)

	createGuest := func() {
		_, err := dbase.GenerateGuestAndSetCookies(w, r)
		if err != nil {
			utils.RenderError(w, "Failed to generate guest user", http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/home_guest", http.StatusSeeOther)
	}

	isLoggedIn := func(uuid, session string) bool {
		var loggedIn bool
		err := dbase.GetLoggedInQuery(uuid, session, &loggedIn)
		if err != nil || !loggedIn {
			return false
		}
		return true
	}

	switch {
	case userUUID == "" && sessionID == "":
		createGuest()
		return

	case userUUID != "" || sessionID != "":
		if !isLoggedIn(userUUID, sessionID) {
			utils.ClearUserCookie(w)
			utils.ClearSessionCookie(w)
			createGuest()
		} else {
			http.Redirect(w, r, "/", http.StatusSeeOther)
		}
		return
	default:
		utils.RenderError(w, "Unexpected error", http.StatusInternalServerError)
	}
}

func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		utils.RenderError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if r.URL.Path != "/logout" {
		utils.RenderError(w, "Page not found", http.StatusNotFound)
		return
	}

	uuid, err := utils.GetUserFromCookie(r)
	if err != nil || uuid == "" {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	var is_guest bool
	errGuest := dbase.GetnotRegisteredQuery(uuid, &is_guest)
	if errGuest != nil {
		utils.RenderError(w, "Failed to log out", http.StatusInternalServerError)
		return
	}

	if is_guest {
		err := dbase.DeleteUserQueryByUUID(uuid)
		if err != nil {
			utils.RenderError(w, "Failed to log out", http.StatusInternalServerError)
		}
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	if err := dbase.UpdateLoggedInUserQueryByUUID(uuid); err != nil {
		utils.RenderError(w, "Failed to log out", http.StatusInternalServerError)
		return
	}

	utils.ClearUserCookie(w)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/login" {
		utils.RenderError(w, "Page not found", http.StatusNotFound)
		return
	}

	if r.Method == http.MethodPost {
		utils.ClearUserCookie(w)
		utils.ClearSessionCookie(w)

		username := r.FormValue("username/email")
		password := r.FormValue("password")

		user, err := dbase.Login(w, r, username, password)
		if err != nil {
			utils.RenderError(w, "Error logging in: "+err.Error(), http.StatusBadRequest)
			return
		}

		utils.SetUserCookie(w, user.UUID)

		newSessionID, err := utils.GenerateUserID()
		if err != nil {
			utils.RenderError(w, "Failed to generate session", http.StatusInternalServerError)
			return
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

		if err := dbase.UpdateSessionIDQuery(newSessionID, user.UUID); err != nil {
			utils.RenderError(w, "Failed to update session", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	if r.Method == http.MethodGet {
		userUUID, _ := utils.GetUserFromCookie(r)
		sessionID, _ := utils.GetSessionFromCookie(r)

		if userUUID != "" && sessionID != "" {
			var dbSession string
			err := dbase.GetSessionIDQuery(userUUID, &dbSession)
			if err == nil && dbSession == sessionID {
				http.Redirect(w, r, "/", http.StatusSeeOther)
				return
			}

			utils.ClearUserCookie(w)
			utils.ClearSessionCookie(w)
		}

		// Check if there's a user cookie and if it belongs to a guest
		// If so, delete the guest user from database
		if userUUID != "" {
			var notRegistered bool
			err := dbase.GetnotRegisteredQuery(userUUID, &notRegistered)
			if err == nil && notRegistered {
				dbase.Db.DeleteUser(userUUID)
			}
		}

		utils.ClearUserCookie(w)
		utils.ClearSessionCookie(w)

		utils.InitTemplate(w, "templates/login.html", nil)
		return
	}
	utils.RenderError(w, "Method not allowed", http.StatusMethodNotAllowed)
}

func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/register" {
		utils.RenderError(w, "Page not found", http.StatusNotFound)
		return
	}

	switch r.Method {
	case http.MethodGet:
		uuid, err := utils.GetUserFromCookie(r)
		if err != nil {
			utils.InitTemplate(w, "templates/register.html", nil)
			return
		}
		if uuid == "" {
			utils.InitTemplate(w, "templates/register.html", nil)
			return
		} else {
			var is_guest bool
			errGuest := dbase.GetnotRegisteredQuery(uuid, &is_guest)
			if errGuest != nil {
				utils.RenderError(w, "Failed to log out", http.StatusInternalServerError)
				return
			}

			if is_guest {
				utils.InitTemplate(w, "templates/register.html", nil)
				return
			} else {
				http.Redirect(w, r, "/", http.StatusSeeOther)
				return
			}
		}

	case http.MethodPost:
		username := r.FormValue("username")
		email := r.FormValue("email")
		password := r.FormValue("password")
		confirmPassword := r.FormValue("confirm_password")

		if username == "" || email == "" || password == "" || confirmPassword == "" {
			utils.RenderError(w, "All fields are required", http.StatusBadRequest)
			return
		}
		if password != confirmPassword {
			utils.RenderError(w, "Passwords do not match", http.StatusBadRequest)
			return
		}

		if err := utils.ValidateUsername(username); err != nil {
			data := map[string]string{
				"Error": err.Error(),
			}
			utils.InitTemplate(w, "templates/register.html", data)
			return
		}

		if err := utils.ValidatePass(password); err != nil {
			data := map[string]string{
				"Error": err.Error(),
			}
			utils.InitTemplate(w, "templates/register.html", data)
			return
		}

		var existing utils.User
		err := dbase.DupEmailQuery(username, email, &existing.UUID)
		if err != sql.ErrNoRows {
			if err != nil {
				utils.RenderError(w, "Internal server error", http.StatusInternalServerError)
				return
			}
			utils.RenderError(w, "user with this username or email already exists", http.StatusForbidden)
			return
		}

		otp, err := utils.SendOTPEmail(email)
		if err != nil {
			dbase.DeleteStoredOTP(email)
			utils.RenderError(w, fmt.Sprintf("Failed to send OTP: %v", err), http.StatusInternalServerError)
			return
		}

		expiresAt := time.Now().Add(2 * time.Minute).Unix()

		_, errOtp := dbase.OtpQuery(email, otp, expiresAt)
		if errOtp != nil {
			dbase.DeleteStoredOTP(email)
			utils.RenderError(w, "Failed to store OTP", http.StatusInternalServerError)
			return
		}

		data := map[string]string{
			"username": username,
			"email":    email,
			"password": password,
		}

		http.SetCookie(w, &http.Cookie{
			Name:     "register_username",
			Value:    username,
			Path:     "/",
			HttpOnly: true,
			MaxAge:   300, // 5 minutes
		})

		http.SetCookie(w, &http.Cookie{
			Name:     "register_email",
			Value:    email,
			Path:     "/",
			HttpOnly: true,
			MaxAge:   300,
		})

		http.SetCookie(w, &http.Cookie{
			Name:     "register_password",
			Value:    password,
			Path:     "/",
			HttpOnly: true,
			MaxAge:   300,
		})

		utils.InitTemplate(w, "templates/otp.html", data)
	}
}

func VerifyOTPHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/register", http.StatusSeeOther)
		return
	}

	usernameCookie, err1 := r.Cookie("register_username")
	emailCookie, err2 := r.Cookie("register_email")
	passwordCookie, err3 := r.Cookie("register_password")

	if err1 != nil || err2 != nil || err3 != nil {
		utils.RenderError(w, "Missing registration data. Please register again.", http.StatusBadRequest)
		return
	}

	username := usernameCookie.Value
	email := emailCookie.Value
	password := passwordCookie.Value

	inputOtp := r.FormValue("otp")

	if email == "" {
		utils.RenderError(w, "Missing email", http.StatusBadRequest)
		return
	}

	if inputOtp == "" || username == "" || password == "" {
		dbase.DeleteStoredOTP(email)
		utils.RenderError(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	storedOtp, expiresAt, err := dbase.GetStoredOTP(email)
	if err != nil {
		dbase.DeleteStoredOTP(email)
		utils.RenderError(w, "OTP not found or expired", http.StatusBadRequest)
		return
	}

	if time.Now().Unix() > expiresAt {
		_ = dbase.DeleteStoredOTP(email)
		utils.RenderError(w, "OTP has expired", http.StatusBadRequest)
		return
	}

	if storedOtp != inputOtp {
		dbase.DeleteStoredOTP(email)
		utils.RenderError(w, "Incorrect OTP", http.StatusBadRequest)
		return
	}

	user, err := dbase.RegisterUser(username, email, password)
	if err != nil {
		dbase.DeleteStoredOTP(email)
		utils.RenderError(w, fmt.Sprintf("Registration failed: %v", err), http.StatusBadRequest)
		return
	}

	session, err := dbase.RegisterSession(w, r, user.UUID)
	if err != nil {
		dbase.DeleteStoredOTP(email)
		utils.RenderError(w, fmt.Sprintf("Failed to create session: %v", err), http.StatusInternalServerError)
		return
	}

	user.SessionID = session

	_ = dbase.DeleteStoredOTP(email)

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
