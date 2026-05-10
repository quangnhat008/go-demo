package user

import (
	"time"
)

type CreateUserRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	FullName string `json:"fullName" binding:"required"`
}

type UpdateProfileRequest struct {
	FullName    *string    `json:"full_name"`
	Avatar      *string    `json:"avatar"`
	PhoneNumber *string    `json:"phone_number"`
	Gender      *string    `json:"gender" binding:"omitempty,oneof=Male Female Other"`
	DOB         *time.Time `json:"dob"`
	Address     *string    `json:"address"`
	Title       *string    `json:"title"`
}

type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=6"`
}
