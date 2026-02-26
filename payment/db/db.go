package db

import (
	"context"
	"payment/config"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/plugin/dbresolver"
)

type options struct {
	readDSN         string
	writeDSN        string
	maxIdleConn     int
	maxOpenConn     int
	connMaxLifetime time.Duration
}

func Init(ctx context.Context, cfg *config.AppConfig) (*gorm.DB, error) {
	options := options{
		readDSN:         cfg.Database.Postgres.ReadDSN,
		writeDSN:        cfg.Database.Postgres.WriteDSN,
		maxIdleConn:     10,
		maxOpenConn:     100,
		connMaxLifetime: time.Hour,
	}

	db, err := gorm.Open(postgres.Open(options.writeDSN), &gorm.Config{
		TranslateError: true,
	})
	if err != nil {
		return nil, err
	}

	db.Use(dbresolver.Register(dbresolver.Config{
		Replicas: []gorm.Dialector{postgres.Open(options.readDSN)},
	}))

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	sqlDB.SetMaxIdleConns(options.maxIdleConn)
	sqlDB.SetMaxOpenConns(options.maxOpenConn)
	sqlDB.SetConnMaxLifetime(options.connMaxLifetime)

	return db, nil
}
