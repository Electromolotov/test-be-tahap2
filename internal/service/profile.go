package service

import (
	"gorm.io/gorm"

	"wallet-api/internal/models"
)

type ProfileService struct {
	db *gorm.DB
}

func NewProfileService(db *gorm.DB) *ProfileService {
	return &ProfileService{db: db}
}

type UpdateProfileInput struct {
	FirstName string `json:"first_name" binding:"required"`
	LastName  string `json:"last_name" binding:"required"`
	Address   string `json:"address" binding:"required"`
}

func (s *ProfileService) Update(userID string, in UpdateProfileInput) (models.User, error) {
	var u models.User
	if err := s.db.First(&u, "id = ?", userID).Error; err != nil {
		return models.User{}, err
	}
	u.FirstName = in.FirstName
	u.LastName = in.LastName
	u.Address = in.Address
	if err := s.db.Save(&u).Error; err != nil {
		return models.User{}, err
	}
	return u, nil
}
