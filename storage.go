package main

import (
	"database/sql"
	"log"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"www.github.com/prashantSj789/the_system/models"
)

type storage interface {
	Close() error
}

type PostgresStore struct {
	DB    *gorm.DB
	sqlDb *sql.DB
	dsn   string
}

func NewPostgresStore() (*PostgresStore, error) {
	dsn := "host=localhost user=postgres password=password dbname=postgres port=5432 sslmode=disable TimeZone=UTC"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
		return nil, err
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal("Failed to access sql.DB:", err)
		return nil, err
	}
	sqlDB.SetMaxOpenConns(20)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)
	return &PostgresStore{
		DB:    db,
		sqlDb: sqlDB,
		dsn:   dsn,
	}, nil
}

func (s *PostgresStore) Close() error {
	if s.sqlDb != nil {
		return s.sqlDb.Close()
	}
	return nil
}

func (s *PostgresStore) Init() error {
	return s.DB.AutoMigrate(
		&models.Player{},
		&models.PlayerStats{},
		&models.Goal{},
		&models.Quest{},
		&models.Task{},
		&models.QuestAssignment{},
		&models.QuestAttempt{},
		&models.OutboxEvent{},
		&models.XPTransaction{},
		&models.Penalty{},
		&models.Title{},
	)
}
