// models/tenant.go
package models

import (
	"time"

	"github.com/google/uuid"
)

type Tenant struct {
	ID               uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	Name             string    `json:"name"`
	BusinessType     string    `json:"business_type"`
	Email            string    `json:"email"`
	Phone            string    `json:"phone"`
	Address          string    `json:"address"`
	Status           string    `json:"status"`
	SubscriptionPlan string    `json:"subscription_plan"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
	// Outlets          []Outlet  `gorm:"foreignKey:TenantID" json:"outlets,omitempty"`
	Outlets []Outlet `gorm:"foreignKey:TenantID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"outlets,omitempty"`
}

type TenantOutlet struct {
	ID       uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	TenantID uuid.UUID `gorm:"type:uuid;not null"`
	// kolom lain
	Status string `gorm:"size:20" json:"status"`
}
