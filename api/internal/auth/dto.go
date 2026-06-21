package auth

import "user-dashboard/api/internal/user"

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token string        `json:"token"`
	User  user.Response `json:"user"`
}
