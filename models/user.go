package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID           uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	TenantID     uuid.UUID `gorm:"type:uuid;not null" json:"tenant_id"`
	OutletID     uuid.UUID `gorm:"type:uuid" json:"outlet_id"`
	Username     string    `gorm:"size:100;not null;unique" json:"username"`
	Email        string    `gorm:"size:255;not null;unique" json:"email"`
	PasswordHash string    `gorm:"size:255;not null" json:"password_hash"`
	FullName     string    `gorm:"size:255" json:"full_name"`
	Role         string    `gorm:"type:user_role" json:"role"`
	Status       string    `gorm:"type:user_status;default:'active'" json:"status"`
	LastLogin    time.Time `json:"last_login"`
	CreatedAt    time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt    time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"updated_at"`
}
