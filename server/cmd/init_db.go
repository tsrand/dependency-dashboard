package main

import (
	"fmt"
	"log/slog"

	"github.com/glebarez/sqlite"
	"github.com/ts-alexandr/dependency-dashboard/config"
	"github.com/ts-alexandr/dependency-dashboard/models"
	"gorm.io/gorm"
)

func gormConnection(dbConf config.DBConfig) (*gorm.DB, error) {
	dbPath := dbConf.FileName
	if dbPath == "" {
		dbPath = "dependencies.db"
	}

	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect database: %w", err)
	}

	err = db.AutoMigrate(&models.Dependency{}, &models.Project{})
	if err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	slog.Info("Database connected and migrated: %s", dbPath)

	return db, nil
}
