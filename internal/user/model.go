package user

import (
	"time"
)

type User struct {
	ID          uint       `gorm:"primaryKey" json:"id"`
	Password    string     `gorm:"column:password;not null" json:"-"`
	Avatar      string     `gorm:"column:avatar" json:"avatar"`
	Gender      string     `gorm:"type:text;default:'Other'" json:"gender"`
	UserType    string     `gorm:"column:user_type;type:text;default:'Student'" json:"user_type"`
	FullName    string     `gorm:"column:full_name;not null" json:"full_name"`
	PhoneNumber string     `gorm:"column:phone_number" json:"phone_number"`
	Title       string     `gorm:"column:title" json:"title"`
	DOB         *time.Time `gorm:"column:dob" json:"dob"`
	Email       string     `gorm:"column:email;not null;unique" json:"email"`
	Address     string     `gorm:"column:address" json:"address"`
	Status      string     `gorm:"column:status;type:text;default:'Inited'" json:"status"`
	CreatedAt   time.Time  `gorm:"column:created_at" json:"created_at"`
	UpdatedAt   time.Time  `gorm:"column:updated_at" json:"updated_at"`
	// DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}
