// Package database opens the GORM connection and runs migrations/seeding,
// the counterpart of Laravel's database/ layer (migrations + seeders).
package database

import (
	"fmt"
	"log"

	"github.com/glebarez/sqlite"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/mrmhthegreat/vcards-go/internal/config"
)

// Connect opens the database. The engine is selected with DB_DRIVER:
//
//	sqlite   (default) — pure-Go driver, zero configuration, DB_PATH file
//	mysql    — requires DB_DSN="user:pass@tcp(127.0.0.1:3306)/vcards?parseTime=true"
//	postgres — requires DB_DSN="host=127.0.0.1 user=vcards password=secret dbname=vcards port=5432"
func Connect(cfg *config.Config) (*gorm.DB, error) {
	var dialector gorm.Dialector
	label := cfg.DBPath
	switch cfg.DBDriver {
	case "mysql":
		if cfg.DBDSN == "" {
			return nil, fmt.Errorf("DB_DRIVER=mysql requires DB_DSN (user:pass@tcp(host:3306)/vcards?parseTime=true)")
		}
		dialector = mysql.Open(cfg.DBDSN)
		label = "mysql:" + cfg.DBDSN
	case "postgres", "postgresql":
		if cfg.DBDSN == "" {
			return nil, fmt.Errorf("DB_DRIVER=postgres requires DB_DSN (host=... user=... password=... dbname=vcards port=5432)")
		}
		dialector = postgres.Open(cfg.DBDSN)
		label = "postgres:" + cfg.DBDSN
	default:
		dialector = sqlite.Open(cfg.DBPath)
	}

	db, err := gorm.Open(dialector, &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to open %s database: %w", cfg.DBDriver, err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	if cfg.DBDriver == "" || cfg.DBDriver == "sqlite" {
		sqlDB.SetMaxOpenConns(1) // SQLite + concurrent writes = lock contention
	} else {
		sqlDB.SetMaxOpenConns(10)
		sqlDB.SetMaxIdleConns(5)
	}
	if err := sqlDB.Ping(); err != nil {
		return nil, err
	}
	log.Printf("database connected (%s): %s", cfg.DBDriver, label)
	return db, nil
}
