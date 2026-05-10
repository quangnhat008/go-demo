package auth

import "go-learning/internal/user"

type LoginRequest struct {
	Email    string `json:"username" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	User      *user.User `json:"user"`
	TokenType string     `json:"token_type"`
	Token     string     `json:"access_token"`
}
