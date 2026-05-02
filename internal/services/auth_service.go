package services

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"bank-api/internal/models"
	"bank-api/internal/repository"
	"bank-api/pkg/apierr"
	"bank-api/pkg/crypto"

	"github.com/golang-jwt/jwt/v5"
	"github.com/sirupsen/logrus"
)

type AuthService struct {
	userRepo  *repository.UserRepository
	jwtSecret string
	log       *logrus.Logger
}

func NewAuthService(userRepo *repository.UserRepository, jwtSecret string, log *logrus.Logger) *AuthService {
	return &AuthService{userRepo: userRepo, jwtSecret: jwtSecret, log: log}
}

func (s *AuthService) Register(ctx context.Context, req *models.RegisterRequest) (*models.User, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %s", apierr.ErrValidation, err.Error())
	}

	hash, err := crypto.HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	user, err := s.userRepo.Create(ctx, req.Username, req.Email, hash)
	if err != nil {
		return nil, err
	}

	s.log.WithField("user_id", user.ID).Info("user registered")
	return user, nil
}

func (s *AuthService) Login(ctx context.Context, req *models.LoginRequest) (*models.LoginResponse, error) {
	if req.Email == "" || req.Password == "" {
		return nil, fmt.Errorf("%w: email and password are required", apierr.ErrValidation)
	}

	user, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		return nil, apierr.ErrUnauthorized
	}

	if err := crypto.CheckPassword(user.PasswordHash, req.Password); err != nil {
		return nil, apierr.ErrUnauthorized
	}

	token, err := s.generateToken(user.ID)
	if err != nil {
		return nil, fmt.Errorf("generate token: %w", err)
	}

	s.log.WithField("user_id", user.ID).Info("user logged in")
	return &models.LoginResponse{Token: token, User: user}, nil
}

func (s *AuthService) generateToken(userID int) (string, error) {
	claims := jwt.RegisteredClaims{
		Subject:   strconv.Itoa(userID),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.jwtSecret))
}
