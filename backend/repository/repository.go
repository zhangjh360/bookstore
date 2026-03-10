package repository

import (
	"gorm.io/gorm"
)

type Repositories struct {
	User     *UserRepository
	Category *CategoryRepository
	Book     *BookRepository
	Cart     *CartRepository
	Address  *AddressRepository
	Order    *OrderRepository
	AuditLog *AuditLogRepository
}

func NewRepositories(db *gorm.DB) *Repositories {
	return &Repositories{
		User:     NewUserRepository(db),
		Category: NewCategoryRepository(db),
		Book:     NewBookRepository(db),
		Cart:     NewCartRepository(db),
		Address:  NewAddressRepository(db),
		Order:    NewOrderRepository(db),
		AuditLog: NewAuditLogRepository(db),
	}
}
