package models

import "github.com/google/uuid"

type User struct {
	ID           uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	TenantID     uuid.UUID
	OutletID     uuid.UUID
	Username     string `gorm:"unique"`
	Email        string
	PasswordHash string
	FullName     string
	Role         string
	Status       string
}
