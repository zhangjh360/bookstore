package services

import (
	"bookstore/models"
	"bookstore/repository"
)

type AuditLogService struct {
	auditRepo *repository.AuditLogRepository
}

func NewAuditLogService(auditRepo *repository.AuditLogRepository) *AuditLogService {
	return &AuditLogService{auditRepo: auditRepo}
}

func (s *AuditLogService) GetAll(page, pageSize int) ([]models.AuditLog, int64, error) {
	return s.auditRepo.List(page, pageSize, "", 0)
}

func (s *AuditLogService) Create(log *models.AuditLog) error {
	return s.auditRepo.Create(log)
}
