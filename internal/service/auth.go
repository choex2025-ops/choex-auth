package service

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/choex2025-ops/choex-auth/internal/config"
	"github.com/choex2025-ops/choex-auth/internal/database"
	"github.com/choex2025-ops/choex-auth/internal/model"
)

type AuthService struct{ cfg *config.Config }

func New(cfg *config.Config) *AuthService { return &AuthService{cfg: cfg} }

func (s *AuthService) HashPassword(pw string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(pw), 10)
	return string(b), err
}

func (s *AuthService) CheckPassword(pw, hash string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pw)) == nil
}

func (s *AuthService) GenerateToken(userID uint64, email string) (string, error) {
	c := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": userID, "email": email,
		"exp": time.Now().Add(24 * time.Hour).Unix(),
	})
	return c.SignedString([]byte(s.cfg.JWTSecret))
}

func (s *AuthService) Register(username, email, password string) (string, uint64, string, string, error) {
	var existing model.User
	if err := database.DB.Where("email = ?", email).First(&existing).Error; err == nil {
		return "", 0, "", "", errors.New("email already registered")
	}
	hash, err := s.HashPassword(password)
	if err != nil {
		return "", 0, "", "", err
	}
	u := model.User{Username: username, Email: email, PasswordHash: hash}
	if err := database.DB.Create(&u).Error; err != nil {
		return "", 0, "", "", err
	}
	token, err := s.GenerateToken(u.ID, u.Email)
	if err != nil {
		return "", 0, "", "", err
	}
	return token, u.ID, u.Username, u.Email, nil
}

func (s *AuthService) Login(email, password string) (string, uint64, string, string, error) {
	var u model.User
	if err := database.DB.Where("email = ?", email).First(&u).Error; err != nil {
		return "", 0, "", "", errors.New("invalid credentials")
	}
	if !s.CheckPassword(password, u.PasswordHash) {
		return "", 0, "", "", errors.New("invalid credentials")
	}
	token, err := s.GenerateToken(u.ID, u.Email)
	if err != nil {
		return "", 0, "", "", err
	}
	return token, u.ID, u.Username, u.Email, nil
}

func (s *AuthService) ValidateToken(tokenStr string) (bool, uint64, string) {
	t, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
		return []byte(s.cfg.JWTSecret), nil
	})
	if err != nil || !t.Valid {
		return false, 0, ""
	}
	c := t.Claims.(jwt.MapClaims)
	return true, uint64(c["user_id"].(float64)), c["email"].(string)
}
