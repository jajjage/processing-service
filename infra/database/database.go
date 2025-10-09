package database

import (
	"fmt"
	"log"

	custom_logger "processing_service/infra/logger"

	"github.com/spf13/viper"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gorm_logger "gorm.io/gorm/logger"
)

var (
	_DB  *gorm.DB
	_err error
)

// DbConnection create database connection
func DbConnection(dsn string) error {
	logMode := viper.GetBool("DB_LOG_MODE")

	loglevel := gorm_logger.Silent
	if logMode {
		loglevel = gorm_logger.Info
	}

	_DB, _err = gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: gorm_logger.Default.LogMode(loglevel),
	})
	if _err != nil {
		custom_logger.Fatalf("Db connection error: %v", _err)
		return fmt.Errorf("failed to open database connection: %w", _err)
	}

	custom_logger.Infof("Database connection established successfully")

	return nil
}

// GetDB connection
func GetDB() *gorm.DB {
	return _DB
}

// CloseDB closes the database connection
func CloseDB() {
	if _DB != nil {
		sqlDB, _err := _DB.DB()
		if _err != nil {
			log.Printf("Error getting database instance: %v", _err)
			return
		}

		_err = sqlDB.Close()
		if _err != nil {
			log.Printf("Error closing database connection: %v", _err)
		}
	}
}
