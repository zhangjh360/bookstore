package repository

import (
	"bookstore/models"
	"time"

	"gorm.io/gorm"
)

type AuditLogRepository struct {
	db *gorm.DB
}

func NewAuditLogRepository(db *gorm.DB) *AuditLogRepository {
	return &AuditLogRepository{db: db}
}

func (r *AuditLogRepository) Create(log *models.AuditLog) error {
	return r.db.Create(log).Error
}

func (r *AuditLogRepository) List(page, pageSize int, action string, userID uint) ([]models.AuditLog, int64, error) {
	var logs []models.AuditLog
	var total int64

	query := r.db.Model(&models.AuditLog{})

	if action != "" {
		query = query.Where("action = ?", action)
	}

	if userID > 0 {
		query = query.Where("user_id = ?", userID)
	}

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err = r.db.Offset(offset).
		Limit(pageSize).
		Order("created_at DESC").
		Find(&logs).Error
	return logs, total, err
}

func (r *AuditLogRepository) ListByDateRange(startDate, endDate time.Time) ([]models.AuditLog, error) {
	var logs []models.AuditLog
	err := r.db.Where("created_at >= ? AND created_at <= ?", startDate, endDate).
		Order("created_at DESC").
		Find(&logs).Error
	return logs, err
}
