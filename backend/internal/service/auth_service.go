package service

import (
	"errors"
	"go-admin/internal/config"
	"go-admin/internal/model"
	"go-admin/internal/repository"
	"go-admin/internal/util"
	"go-admin/internal/viewmodel"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AuthService struct {
	userRepo *repository.UserRepository
	db       *gorm.DB
}

func NewAuthService(db *gorm.DB) *AuthService {
	return &AuthService{
		userRepo: repository.NewUserRepository(db),
		db:       db,
	}
}

func (s *AuthService) Register(req *viewmodel.RegisterRequest) (*viewmodel.AuthResponse, error) {
	if !util.IsValidEmail(req.Email) {
		return nil, errors.New("invalid email")
	}
	if !util.IsValidPassword(req.Password) {
		return nil, errors.New("password too short")
	}

	existingUser, _ := s.userRepo.FindByEmail(req.Email)
	if existingUser != nil && existingUser.ID != uuid.Nil {
		return nil, errors.New("email exists")
	}

	var user model.User

	err := s.db.Transaction(func(tx *gorm.DB) error {
		user = model.User{Email: req.Email, FullName: req.FullName, IsActive: true}
		if err := user.SetPassword(req.Password); err != nil {
			return err
		}
		return tx.Create(&user).Error
	})

	if err != nil {
		return nil, err
	}

	token, _ := util.GenerateJWT(user.ID.String(), user.Email, config.AppConfig.JWTSecret)
	return &viewmodel.AuthResponse{
		Token: token,
		User:  viewmodel.UserInfo{ID: user.ID, Email: user.Email, FullName: user.FullName, IsActive: user.IsActive},
	}, nil
}

func (s *AuthService) Login(req *viewmodel.LoginRequest) (*viewmodel.AuthResponse, error) {
	user, err := s.userRepo.FindByEmail(req.Email)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}
	if !user.IsActive {
		return nil, errors.New("account disabled")
	}
	if err := user.ComparePassword(req.Password); err != nil {
		return nil, errors.New("invalid credentials")
	}
	s.userRepo.UpdateLastLogin(user.ID)
	token, _ := util.GenerateJWT(user.ID.String(), user.Email, config.AppConfig.JWTSecret)
	return &viewmodel.AuthResponse{
		Token: token,
		User:  viewmodel.UserInfo{ID: user.ID, Email: user.Email, FullName: user.FullName, IsActive: user.IsActive},
	}, nil
}
