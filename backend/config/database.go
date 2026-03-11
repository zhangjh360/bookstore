package config

import (
	"bookstore/models"
	"fmt"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func InitDB(cfg *Config) (*gorm.DB, error) {
	var logLevel logger.LogLevel
	if cfg.Server.GinMode == "debug" {
		logLevel = logger.Info
	} else {
		logLevel = logger.Error
	}

	var db *gorm.DB
	var err error

	// Use SQLite if DB_TYPE is set, otherwise use PostgreSQL
	dbType := os.Getenv("DB_TYPE")

	if dbType == "sqlite" {
		dbPath := cfg.Database.DBPath
		if dbPath == "" {
			dbPath = "./bookstore.db"
		}
		db, err = gorm.Open(sqlite.Open(dbPath), &gorm.Config{
			Logger: logger.Default.LogMode(logLevel),
		})
		if err != nil {
			return nil, fmt.Errorf("failed to connect to sqlite database: %w", err)
		}
		log.Printf("SQLite database connected: %s", dbPath)
	} else {
		// PostgreSQL (default)
		dsn := fmt.Sprintf(
			"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
			cfg.Database.Host,
			cfg.Database.Port,
			cfg.Database.User,
			cfg.Database.Password,
			cfg.Database.DBName,
		)
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
			Logger: logger.Default.LogMode(logLevel),
		})
		if err != nil {
			return nil, fmt.Errorf("failed to connect to postgres database: %w", err)
		}
		log.Println("PostgreSQL database connected")
	}

	// Auto migrate schemas
	if err := db.AutoMigrate(
		&models.User{},
		&models.Category{},
		&models.Book{},
		&models.Address{},
		&models.CartItem{},
		&models.Order{},
		&models.OrderItem{},
		&models.AuditLog{},
	); err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	log.Println("Database schemas migrated successfully")
	return db, nil
}
