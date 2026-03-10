package services

import (
	"bookstore/models"
	"bookstore/repository"
	"bookstore/utils"
	"errors"
)

type AuthService struct {
	userRepo  *repository.UserRepository
	auditRepo *repository.AuditLogRepository
	jwtSecret string
	expHours  int
}

func NewAuthService(userRepo *repository.UserRepository, auditRepo *repository.AuditLogRepository, jwtSecret string, expHours int) *AuthService {
	return &AuthService{
		userRepo:  userRepo,
		auditRepo: auditRepo,
		jwtSecret: jwtSecret,
		expHours:  expHours,
	}
}

func (s *AuthService) Register(username, email, password, phone string) (*models.User, string, error) {
	if _, err := s.userRepo.GetByUsername(username); err == nil {
		return nil, "", errors.New("username already exists")
	}

	if _, err := s.userRepo.GetByEmail(email); err == nil {
		return nil, "", errors.New("email already exists")
	}

	hashedPassword, err := utils.HashPassword(password)
	if err != nil {
		return nil, "", err
	}

	user := &models.User{
		Username: username,
		Email:    email,
		Password: hashedPassword,
		Phone:    phone,
		Role:     models.RoleUser,
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, "", err
	}

	token, err := utils.GenerateToken(user.ID, string(user.Role), s.jwtSecret, s.expHours)
	if err != nil {
		return nil, "", err
	}

	return user, token, nil
}

func (s *AuthService) Login(username, password, ipAddress, userAgent string) (*models.User, string, error) {
	user, err := s.userRepo.GetByUsername(username)
	if err != nil {
		return nil, "", errors.New("invalid username or password")
	}

	if !utils.CheckPassword(password, user.Password) {
		return nil, "", errors.New("invalid username or password")
	}

	token, err := utils.GenerateToken(user.ID, string(user.Role), s.jwtSecret, s.expHours)
	if err != nil {
		return nil, "", err
	}

	s.auditRepo.Create(&models.AuditLog{
		UserID:    user.ID,
		Username:  user.Username,
		Action:    models.AuditActionLogin,
		IPAddress: ipAddress,
		UserAgent: userAgent,
	})

	return user, token, nil
}

func (s *AuthService) GetUserByID(id uint) (*models.User, error) {
	return s.userRepo.GetByID(id)
}

func (s *AuthService) ValidateToken(tokenString string) (*models.User, error) {
	claims, err := utils.ValidateToken(tokenString, s.jwtSecret)
	if err != nil {
		return nil, err
	}

	return s.userRepo.GetByID(claims.UserID)
}
