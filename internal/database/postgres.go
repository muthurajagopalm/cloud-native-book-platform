package database

import (
	"fmt"

	appconfig "github.com/muthu/cloud-native-book-platform/internal/config"

	"github.com/muthu/cloud-native-book-platform/internal/model"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Connect(cfg *appconfig.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",

		cfg.DBHost,
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBName,
		cfg.DBPort,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		return nil, err
	}

	err = db.AutoMigrate(&model.Book{})

	if err != nil {
		return nil, err
	}

	fmt.Println("Database migration completed")

	return db, nil
}
