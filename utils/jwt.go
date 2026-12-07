package utils

import (
	"PatientService/config"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"regexp"

	"github.com/golang-jwt/jwt/v4"
	"golang.org/x/crypto/bcrypt"
)

func HashPassword(password string) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashedPassword), nil
}

func CheckPasswordHash(password, hash string) bool {
	log.Println("Checking password:", password)
	log.Println("Stored hash:", hash)
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	if err != nil {
		log.Println("Password does not match:", err)
	}
	return err == nil
}

// VerifyPassword compares a hashed password with a plain-text password.
func VerifyPassword(hashedPassword, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	if err != nil {
		log.Println("Password does not match:", err)
		return false
	}
	return true
}

// email verification
func ValidateEmail(email string) bool {
	re := regexp.MustCompile(`^[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,}$`)
	return re.MatchString(email)
}

// phone number verification
func ValidatePhoneNumber(phone string) bool {
	re := regexp.MustCompile(`^\+?[1-9]\d{1,14}$`)
	return re.MatchString(phone)
}

func HandleError(w http.ResponseWriter, err error, message string, statusCode int) {
	http.Error(w, message, statusCode)
	if err != nil {
		w.Write([]byte(err.Error()))
	}
}

func SuccessResponse(w http.ResponseWriter, message string, data interface{}, statusCode int) {
	w.WriteHeader(statusCode)
	response := map[string]interface{}{
		"message": message,
		"data":    data,
	}
	json.NewEncoder(w).Encode(response)
}

func SuccessRespo(w http.ResponseWriter, message string, data interface{}, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	// Ensure data is never null — convert nil or empty to proper empty array/object
	response := map[string]interface{}{
		"success": true,
		"message": message,
	}

	// Only add data if it's not nil
	if data != nil {
		response["data"] = data
	} else {
		// If data is nil → send empty array (safe default)
		response["data"] = []interface{}{} // ← This gives [] not null
	}

	json.NewEncoder(w).Encode(response)
}

func GetString(s sql.NullString) string {
	if s.Valid {
		return s.String
	}
	return ""
}

func ValidateToken(tokenString string) (*CustomClaims, error) {

	cfg, err := config.LoadConfig()
	if err != nil {
		return nil, fmt.Errorf("error loading configuration: %w", err)
	}

	token, err := jwt.ParseWithClaims(tokenString, &CustomClaims{},
		func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return []byte(cfg.JwtSecret), nil
		},
	)

	if err != nil || !token.Valid {
		return nil, errors.New("not a valid token")
	}
	claims, ok := token.Claims.(*CustomClaims)
	if !ok {
		return nil, errors.New("can't parse the claims")
	}
	return claims, nil
}
