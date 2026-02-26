package services

import (
	"errors"
	"time"
	"warehouse-app/config"
	"warehouse-app/model"
	"warehouse-app/repository"
	"warehouse-app/utils"
)

type AuthService interface {
	Register(req *model.RegisterRequest) (*model.AuthResponse, error)
	Login(req *model.LoginRequest) (*model.AuthResponse, error)
	RefreshToken(refreshToken string) (*model.AuthResponse, error)
	Logout(refreshToken string) error
	Me(userID string) (*model.User, error)
}

type authService struct {
	cfg       *config.Config
	userRepo  repository.UserRepository
	tokenRepo repository.TokenRepository
}

func NewAuthService(cfg *config.Config, userRepo repository.UserRepository, tokenRepo repository.TokenRepository) AuthService {
	return &authService{
		cfg:       cfg,
		userRepo:  userRepo,
		tokenRepo: tokenRepo,
	}
}

func (s *authService) Register(req *model.RegisterRequest) (*model.AuthResponse, error) {
	exists, err := s.userRepo.ExistsEmail(req.Email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("email already registered")
	}

	hashed, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: hashed,
		RoleID:   req.RoleID,
	}

	created, err := s.userRepo.Create(user)
	if err != nil {
		return nil, err
	}

	return s.issueTokens(created)
}

func (s *authService) Login(req *model.LoginRequest) (*model.AuthResponse, error) {
	user, err := s.userRepo.FindByEmail(req.Email)
	if err != nil {
		return nil, errors.New("invalid email or password")
	}

	if !user.IsActive {
		return nil, errors.New("account is inactive")
	}

	ok, err := utils.VerifyPassword(req.Password, user.Password)
	if err != nil || !ok {
		return nil, errors.New("invalid email or password")
	}

	return s.issueTokens(user)
}

func (s *authService) RefreshToken(refreshToken string) (*model.AuthResponse, error) {
	userID, err := utils.ParseRefreshToken(s.cfg, refreshToken)
	if err != nil {
		return nil, errors.New("invalid refresh token")
	}

	rt, err := s.tokenRepo.FindByToken(refreshToken)
	if err != nil {
		return nil, errors.New("refresh token not found or revoked")
	}

	if time.Now().After(rt.ExpiresAt) {
		_, _ = s.tokenRepo.DeleteByToken(refreshToken)
		return nil, errors.New("refresh token expired")
	}

	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, errors.New("user not found")
	}

	// 🔥 atomic check → cuma 1 request yang bisa lanjut
	rows, err := s.tokenRepo.DeleteByToken(refreshToken)
	if err != nil {
		return nil, err
	}

	if rows == 0 {
		return nil, errors.New("refresh token already used")
	}

	return s.issueTokens(user)
}

func (s *authService) Logout(refreshToken string) error {
	rows, err := s.tokenRepo.DeleteByToken(refreshToken)
	if err != nil {
		return err
	}

	if rows == 0 {
		return errors.New("refresh token not found")
	}

	return nil
}

func (s *authService) Me(userID string) (*model.User, error) {
	return s.userRepo.FindByID(userID)
}

// issueTokens generates access + refresh tokens and persists the refresh token.
func (s *authService) issueTokens(user *model.User) (*model.AuthResponse, error) {
	access, err := utils.GenerateAccessToken(s.cfg, user.ID, user.Email, user.RoleID)
	if err != nil {
		return nil, err
	}

	refresh, err := utils.GenerateRefreshToken(s.cfg, user.ID)
	if err != nil {
		return nil, err
	}

	expiresAt := time.Now().Add(time.Duration(s.cfg.JWTRefreshExpireHours) * time.Hour)
	if err := s.tokenRepo.Save(user.ID, refresh, expiresAt); err != nil {
		return nil, err
	}

	// Scrub password before returning
	user.Password = ""

	return &model.AuthResponse{
		AccessToken:  access,
		RefreshToken: refresh,
		User:         user,
	}, nil
}
