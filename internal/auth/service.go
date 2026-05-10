package auth

import (
	"fmt"
	AppErr "go-learning/defines"
	"go-learning/internal/user"
	"go-learning/utils"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/spf13/viper"
	"golang.org/x/crypto/bcrypt"
)

type Service interface {
	Login(req LoginRequest) (*LoginResponse, error)
}

type service struct {
	repo         Repository
	userRepo     user.Repository
	tokenManager *utils.TokenManager
}

func NewService(repo Repository, userRepo user.Repository, tkManager *utils.TokenManager) Service {
	return &service{
		repo:         repo,
		userRepo:     userRepo,
		tokenManager: tkManager,
	}
}

func (this *service) Login(req LoginRequest) (*LoginResponse, error) {
	user, err := this.userRepo.GetByUsername(req.Email)
	if err != nil {
		return nil, fmt.Errorf("User not found: %w", AppErr.UserNotFound)
	}

	// So sánh mật khẩu đã hash (Sử dụng bcrypt)
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		return nil, fmt.Errorf("password invalid: %w", AppErr.InvalidPass)
	}

	// 1. Tạo UserClaims từ user.User
	claims := &utils.UserClaims{
		ID:          user.ID,
		Username:    user.Email,    // Sử dụng Email làm Username
		Role:        user.UserType, // Đổi từ Role sang UserType
		Permissions: []string{},    // Trường Permissions không tồn tại, để trống
		Status:      user.Status,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    viper.GetString("JWT_ISSUER"),
			Audience:  []string{viper.GetString("JWT_AUDIENCE")},
		},
	}

	tokenRes, err := this.tokenManager.GenerateAccessToken(claims)
	if err != nil {
		return nil, fmt.Errorf("Generate access token failed %w", err)
	}

	return &LoginResponse{
		User:      user,
		TokenType: tokenRes.TokenType,
		Token:     tokenRes.Token,
	}, nil
}
