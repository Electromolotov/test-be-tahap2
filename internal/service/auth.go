package service

import (
	"errors"
	"strings"

	"gorm.io/gorm"

	"wallet-api/internal/config"
	"wallet-api/internal/models"
	"wallet-api/internal/utils"
)

var ErrPhoneAlreadyRegistered = errors.New("Phone Number already registered")
var ErrPhonePinMismatch = errors.New("Phone Number and PIN doesn’t match.")

type AuthService struct {
	cfg config.Config
	db  *gorm.DB
}

func NewAuthService(cfg config.Config, db *gorm.DB) *AuthService {
	return &AuthService{cfg: cfg, db: db}
}

type RegisterInput struct {
	FirstName   string `json:"first_name" binding:"required"`
	LastName    string `json:"last_name" binding:"required"`
	PhoneNumber string `json:"phone_number" binding:"required"`
	Address     string `json:"address" binding:"required"`
	PIN         string `json:"pin" binding:"required"`
}

func (s *AuthService) Register(in RegisterInput) (models.User, error) {
	in.PhoneNumber = strings.TrimSpace(in.PhoneNumber)
	pinHash, err := utils.HashPIN(in.PIN)
	if err != nil {
		return models.User{}, err
	}

	u := models.User{
		FirstName:   in.FirstName,
		LastName:    in.LastName,
		PhoneNumber: in.PhoneNumber,
		Address:     in.Address,
		PINHash:     pinHash,
		Balance:     0,
	}

	if err := s.db.Create(&u).Error; err != nil {
		// unique violation - keep it simple for the test
		if strings.Contains(strings.ToLower(err.Error()), "duplicate") || strings.Contains(strings.ToLower(err.Error()), "unique") {
			return models.User{}, ErrPhoneAlreadyRegistered
		}
		return models.User{}, err
	}
	return u, nil
}

type LoginInput struct {
	PhoneNumber string `json:"phone_number" binding:"required"`
	PIN         string `json:"pin" binding:"required"`
}

func (s *AuthService) Login(in LoginInput) (utils.Tokens, error) {
	in.PhoneNumber = strings.TrimSpace(in.PhoneNumber)
	var u models.User
	if err := s.db.Where("phone_number = ?", in.PhoneNumber).First(&u).Error; err != nil {
		return utils.Tokens{}, ErrPhonePinMismatch
	}
	if !utils.CheckPIN(u.PINHash, in.PIN) {
		return utils.Tokens{}, ErrPhonePinMismatch
	}

	return utils.MintTokens(u.ID, s.cfg.JWTSecret, s.cfg.AccessTokenTTL, s.cfg.RefreshTokenTTL)
}
