package pg

import (
	"database/sql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"time"
)

const (
	MaxOpenConns = 5
	MaxIdleConns = 5
	MaxLifetime  = 5 * time.Minute
	MaxIdleTime  = 10 * time.Minute
)

type Pg struct {
	db *gorm.DB
}

func configureConnPool(db *sql.DB) {
	db.SetMaxOpenConns(MaxOpenConns)
	db.SetMaxIdleConns(MaxIdleConns)
	db.SetConnMaxLifetime(MaxLifetime)
	db.SetConnMaxIdleTime(MaxIdleTime)
}

func New(dsn string) (*Pg, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	configureConnPool(sqlDB)
	return &Pg{db: db}, nil
}

func (pg *Pg) DB() (*sql.DB, error) {
	return pg.db.DB()
}
