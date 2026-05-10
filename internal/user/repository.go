package user

import (
	"context"
	AppErr "go-learning/defines"
	"strings"

	"gorm.io/gorm"
)

type Repository interface {
	Create(user *User) error
	GetByID(id uint) (*User, error)
	Update(user *User) error
	UpdateByID(ctx context.Context, id uint, input interface{}) error
	GetByUsername(username string) (*User, error)
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) Create(user *User) error {
	err := r.db.Create(user).Error
	if err != nil {
		// MySQL
		// if strings.Contains(err.Error(), "Duplicate entry") {
		// 	return AppErr.EmailExists
		// }

		// Postgres
		if strings.Contains(err.Error(), "duplicate key") {
			return AppErr.EmailExists
		}

		return err
	}

	return nil
}

func (r *repository) GetByID(id uint) (*User, error) {
	var u User
	err := r.db.First(&u, id).Error
	return &u, err
}

func (r *repository) Update(user *User) error {
	return r.db.Save(user).Error
}

func (r *repository) GetByUsername(username string) (*User, error) {
	var user User
	err := r.db.Where("email = ?", username).First(&user).Error
	return &user, err
}

func (r *repository) UpdateByID(ctx context.Context, id uint, input interface{}) error {
	result := r.db.WithContext(ctx).
		Model(&User{}).
		Where("id = ?", id).
		Updates(input)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}
