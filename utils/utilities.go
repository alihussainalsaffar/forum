package utils

import (
	"crypto/rand"
	"errors"
	"fmt"
	"html/template"
	"math/big"
	"net/http"
	"net/smtp"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

var tpl *template.Template

// SetGuestCookies sets the user and session cookies for a guest user
func SetGuestCookies(w http.ResponseWriter, user *User, r *http.Request) {
	SetUserCookie(w, user.UUID)

	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookie,
		Value:    user.SessionID,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   r.TLS != nil,
		Expires:  time.Now().Add(1 * time.Hour),
	})
}

// ValidateEmail checks if the email is valid
func ValidateEmail(email string) (string, error) {
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

	if email == "" {
		return "", fmt.Errorf("email is empty")
	}

	if !emailRegex.MatchString(email) {
		return "", fmt.Errorf("invalid email format")
	}

	return "Valid email", nil
}

// GenerateOTP generates a random numeric OTP of given length
func GenerateOTP(length int) (string, error) {
	const digits = "0123456789"
	otp := make([]byte, length)
	for i := 0; i < length; i++ {
		num, err := rand.Int(rand.Reader, big.NewInt(int64(len(digits))))
		if err != nil {
			return "", err
		}
		otp[i] = digits[num.Int64()]
	}
	return string(otp), nil
}

// SendOTPEmail sends an OTP to the given email address
func SendOTPEmail(toEmail string) (string, error) {
	if _, err := ValidateEmail(toEmail); err != nil {
		return "", fmt.Errorf("failed to validate email: %v", err)
	}

	from := "rebootworkahmedhasan1@gmail.com"
	password := "fsnhhgnsfxpzqdlz" 
	to := []string{toEmail}

	smtpHost := "smtp.gmail.com"
	smtpPort := "587"

	otp, err := GenerateOTP(6)
	if err != nil {
		return "", fmt.Errorf("failed to generate OTP: %v", err)
	}

	message := []byte("Subject: Your OTP Code\n" +
		"\n" +
		"Your OTP is: " + otp)

	auth := smtp.PlainAuth("", from, password, smtpHost)

	err = smtp.SendMail(smtpHost+":"+smtpPort, auth, from, to, message)
	if err != nil {
		return "", fmt.Errorf("error sending email: %v", err)
	}

	return otp, nil
}

// validatePass checks if password meets the given conditions:
// - All characters must be ASCII
// - Minimum length: 8
// - Maximum length: 16
func ValidatePass(s string) error {
	length := utf8.RuneCountInString(s)

	if length < 8 {
		return errors.New("password must be at least 8 characters long")
	}
	if length > 16 {
		return errors.New("password must be at most 16 characters long")
	}

	for _, r := range s {
		if r > 127 { 
			return errors.New("password contains non-ASCII characters")
		}
	}

	return nil
}

// validateUsername checks if name meets the given conditions:
// - All characters must be ASCII
// - Maximum length: 16
func ValidateUsername(s string) error {
	length := utf8.RuneCountInString(s)

	if length > 16 && length < 3 {
		return errors.New("username must be at most 16 characters long")
	}

	for _, r := range s {
		if strings.ContainsAny(string(r), " !@#$%^&*()+=[]{}|\\;:'\",.<>?/`~") || r > 127 {
			return errors.New("username contains invalid or non-ASCII characters")
		}
	}

	return nil
}

// InitTemplate parses and executes a template
func InitTemplate(w http.ResponseWriter, file string, data interface{}) {
	var err error
	tpl, err = template.ParseFiles(file)
	if err != nil {
		RenderError(w, "Template parsing error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if err := tpl.Execute(w, data); err != nil {
		RenderError(w, "Template execution error: "+err.Error(), http.StatusInternalServerError)
		return
	}
}
