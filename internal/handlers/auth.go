package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"service/internal/models"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var JwtSecret []byte

func (h Handler) RegisterHandler(w http.ResponseWriter, r *http.Request) {
	var regreq models.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&regreq); err != nil {
		http.Error(w, "error data format", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	regreq.Login = strings.TrimSpace(regreq.Login)
	if len(regreq.Login) < 4 || len(regreq.Password) < 6 {
		http.Error(w, "Password may be >= 6 and Login may be >= 4", http.StatusBadRequest)
		return
	}
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(regreq.Password), 12)
	if err != nil {
		log.Printf("Cannot hash password: %s\n", err)
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}
	var exists bool
	err = h.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE login=$1)", regreq.Login).Scan(&exists)
	if err != nil {
		log.Printf("%s\n", err)
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}
	if exists {
		http.Error(w, "Login already used", http.StatusConflict)
		return
	}
	_, err = h.DB.Exec("INSERT INTO users (login, password_hash)  VALUES ($1, $2)", regreq.Login, passwordHash)
	if err != nil {
		log.Printf("Error exec db: %s", err)
		http.Error(w, "Cannot create user", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "Register succeseful"})

}

func (h Handler) LoginHandler(w http.ResponseWriter, r *http.Request) {
	var logreq models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&logreq); err != nil {
		http.Error(w, "error data format", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	logreq.Login = strings.TrimSpace(logreq.Login)
	logreq.Password = strings.TrimSpace(logreq.Password)

	var passwordHash string
	err := h.DB.QueryRow("SELECT password_hash FROM users WHERE login=$1", logreq.Login).Scan(&passwordHash)
	if err != nil {
		log.Printf("Queryrow error%s\n", err)
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}

	if err = bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(logreq.Password)); err != nil {
		log.Printf("Passwrod is incorrect")
		http.Error(w, "Passwrod is incorrect", http.StatusBadRequest)
		return
	}

	var userID int
	err = h.DB.QueryRow("SELECT id FROM users WHERE login=$1", logreq.Login).Scan(&userID)
	if err != nil {
		log.Printf("Error getting user ID: %s", err)
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}

	token, err := GenerateToken(userID)
	if err != nil {
		log.Printf("Error generating token: %s", err)
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Login successful",
		"token":   token,
	})
}

func GenerateToken(userID int) (string, error) {
	claims := models.Claims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(72 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "promrtk",
			Subject:   fmt.Sprintf("%d", userID),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(JwtSecret)
}

func ValidateToken(tokenString string) (*models.Claims, error) {

	token, err := jwt.ParseWithClaims(tokenString, &models.Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected singing method: %v", token.Header["alg"])
		}
		return JwtSecret, nil
	})

	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(*models.Claims); ok && token.Valid {
		return claims, nil
	}
	return nil, fmt.Errorf("Invalid token")
}
