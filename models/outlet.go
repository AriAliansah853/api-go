package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Outlet struct {
	ID           uuid.UUID       `gorm:"type:uuid;default:uuid_generate_v4();primaryKey" json:"id"`
	TenantID     uuid.UUID       `gorm:"type:uuid;not null" json:"tenant_id"`
	OutletName   string          `gorm:"size:255;not null" json:"outlet_name"`
	OutletCode   string          `gorm:"size:50;unique;not null" json:"outlet_code"`
	Address      string          `json:"address"`
	Phone        string          `gorm:"size:50" json:"phone"`
	Email        string          `gorm:"size:255" json:"email"`
	ManagerName  string          `gorm:"size:255" json:"manager_name"`
	Status       string          `gorm:"size:20;default:active" json:"status"`
	OpeningHours json.RawMessage `gorm:"type:jsonb" json:"opening_hours"`
	Latitude     float64         `gorm:"type:decimal(10,8)" json:"latitude"`
	Longitude    float64         `gorm:"type:decimal(11,8)" json:"longitude"`
	CreatedAt    time.Time       `gorm:"default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt    time.Time       `gorm:"default:CURRENT_TIMESTAMP" json:"updated_at"`
}
