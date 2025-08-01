package config

import (
	"log"
	"sso-jwt-abac/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	dsn := "host=aws-0-ap-southeast-1.pooler.supabase.com user=postgres.oibvcxovjznudgygnnbi password=XP1P5eHMrVZTXlvD dbname=postgres port=5432 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		log.Fatal("Failed to connect to DB: ", err)
	}

	db.AutoMigrate(&models.User{})

	DB = db
}
