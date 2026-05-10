package user

import (
	"context"
	"errors"
	"fmt"
	AppErr "go-learning/defines"

	"github.com/rs/zerolog/log"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type Service interface {
	Register(user *CreateUserRequest) (*User, error)
	GetProfile(id uint) (*User, error)
	UpdateProfile(ctx context.Context, userID uint, input UpdateProfileRequest) (*User, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{
		repo: repo,
	}
}

func (s *service) Register(req *CreateUserRequest) (*User, error) {
	// 1. Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		log.Error().Err(err).Str("service", "register").Msg("failed to hashPass")
		return nil, fmt.Errorf("service.register hashPass %w", AppErr.Internal)
	}

	userModel := &User{
		Email:    req.Email,
		Password: string(hashedPassword),
		FullName: req.FullName,
		Status:   "Inited",
		UserType: "Student",
	}

	if err := s.repo.Create(userModel); err != nil {
		return nil, fmt.Errorf("service.register %w", err)
	}

	return userModel, nil
}

func (s *service) GetProfile(id uint) (*User, error) {
	user, err := s.repo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, AppErr.UserNotFound
		}

		return nil, AppErr.Internal
	}

	return user, nil
}

func (s *service) UpdateProfile(ctx context.Context, userID uint, input UpdateProfileRequest) (*User, error) {
	updates, err := buildUserUpdatesDTO(input)
	if err != nil {
		return nil, fmt.Errorf("service.updateProfile build DTO %w", err)
	}

	if len(updates) == 0 {
		return nil, fmt.Errorf("service.updateProfile no thing to update")
	}

	if err := s.repo.UpdateByID(ctx, userID, updates); err != nil {
		return nil, fmt.Errorf("service.updateProfile repo update fail with err %w", err)
	}

	return s.repo.GetByID(userID)
}

func buildUserUpdatesDTO(input UpdateProfileRequest) (map[string]interface{}, error) {
	updates := map[string]interface{}{}

	if input.FullName != nil {
		if len(*input.FullName) < 2 {
			return nil, fmt.Errorf("full_name too short")
		}
		updates["full_name"] = *input.FullName
	}

	if input.PhoneNumber != nil {
		// ví dụ validate đơn giản
		if len(*input.PhoneNumber) < 9 {
			return nil, fmt.Errorf("invalid phone_number")
		}
		updates["phone_number"] = *input.PhoneNumber
	}

	if input.Avatar != nil {
		updates["avatar"] = *input.Avatar
	}

	if input.Gender != nil {
		updates["gender"] = *input.Gender
	}

	if input.Title != nil {
		updates["title"] = *input.Title
	}

	if input.DOB != nil {
		updates["dob"] = *input.DOB
	}

	if input.Address != nil {
		updates["address"] = *input.Address
	}

	return updates, nil
}
