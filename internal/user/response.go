package user

import "time"

type CreateUserResponse struct {
	ID        uint      `json:"id"`
	Email     string    `json:"email"`
	FullName  string    `json:"full_name"`
	UserType  string    `json:"user_type"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type UserProfileResponse struct {
	ID          uint       `json:"id"`
	Avatar      string     `json:"avatar"`
	FullName    string     `json:"full_name"`
	Email       string     `json:"email"`
	PhoneNumber string     `json:"phone_number"`
	Gender      string     `json:"gender"`
	DOB         *time.Time `json:"dob"`
	Address     string     `json:"address"`
	Title       string     `json:"title"`
	UserType    string     `json:"user_type"`
	MSNV        string     `json:"msnv"`
}
