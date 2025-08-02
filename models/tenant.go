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
	Outlets          []Outlet  `gorm:"foreignKey:TenantID" json:"outlets,omitempty"`
}
