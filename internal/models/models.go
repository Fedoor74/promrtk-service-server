package models

import "github.com/golang-jwt/jwt/v5"

type User struct {
	ID       int    `json:"id"`
	Login    string `json:"login"`
	Password string `json:"password"`
}

type RegisterRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token string `json:"token"`
	User  struct {
		ID    int    `json:"id"`
		Login string `json:"login"`
	}
}

type Claims struct {
	UserID int `json:"user_id"`
	jwt.RegisteredClaims
}
type Robot struct {
	Id             int    `json:"id"`
	UserID         int    `json:"user_id"`
	Model          string `json:"model"`
	SerialNumber   string `json:"serial_number"`
	Year           int    `json:"year"`
	OperationName  string `json:"operation_name"`
	AdditionalAxes bool   `json:"additional_axes"`
}

type CreateRobotRequest struct {
	Model          string `json:"model"`
	SerialNumber   string `json:"serial_number"`
	Year           int    `json:"year"`
	OperationName  string `json:"operation_name"`
	AdditionalAxes bool   `json:"additional_axes"`
}

type UpdateRobotRequest struct {
	Model          *string `json:"model,omitempty"`
	SerialNumber   *string `json:"serial_number,omitempty"`
	Year           *int    `json:"year,omitempty"`
	OperationName  *string `json:"operation_name,omitempty"`
	AdditionalAxes *bool   `json:"additional_axes,omitempty"`
}

// Заместо дублирования
// type AuthRequest struct {
//     Login    string `json:"login"`
//     Password string `json:"password"`
// }
