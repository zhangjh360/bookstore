package services

import (
	"bookstore/models"
	"bookstore/repository"
)

type AdminService struct {
	userRepo  *repository.UserRepository
	auditRepo *repository.AuditLogRepository
}

func NewAdminService(userRepo *repository.UserRepository, auditRepo *repository.AuditLogRepository) *AdminService {
	return &AdminService{
		userRepo:  userRepo,
		auditRepo: auditRepo,
	}
}

func (s *AdminService) ListUsers(page, pageSize int) ([]models.User, int64, error) {
	return s.userRepo.List(page, pageSize)
}

func (s *AdminService) GetAuditLogs(page, pageSize int, action string, userID uint) ([]models.AuditLog, int64, error) {
	return s.auditRepo.List(page, pageSize, action, userID)
}

func (s *AdminService) CreateAuditLog(log *models.AuditLog) error {
	return s.auditRepo.Create(log)
}
