package repository

import (
	"context"
	"encoding/json"
	"sso-jwt-abac/config"
	"sso-jwt-abac/models"

	"github.com/google/uuid"
)

type ModuleRepository interface {
	GetMasterModuleByID(ctx context.Context, id int64) (models.FeatureSet, error)
	GetOverrideByTenantID(ctx context.Context, tenantID uuid.UUID) (models.FeatureOverride, error)
}

type moduleRepository struct{}

func NewModuleRepository() ModuleRepository {
	return &moduleRepository{}
}

func (r *moduleRepository) GetMasterModuleByID(ctx context.Context, id int64) (models.FeatureSet, error) {
	var features models.FeatureSet
	db := config.DB.WithContext(ctx)

	var jsonData []byte
	row := db.
		Table("master_modules").
		Where("id = ?", id).
		Select("features").
		Row()

	if err := row.Scan(&jsonData); err != nil {
		return features, err
	}

	err := json.Unmarshal(jsonData, &features)
	return features, err
}

func (r *moduleRepository) GetOverrideByTenantID(ctx context.Context, tenantID uuid.UUID) (models.FeatureOverride, error) {
	var override models.FeatureOverride
	db := config.DB.WithContext(ctx)

	var jsonData []byte
	row := db.
		Table("module_overrides").
		Where("id = ?", tenantID).
		Select("overrides").
		Row()

	if err := row.Scan(&jsonData); err != nil {
		return override, err
	}

	err := json.Unmarshal(jsonData, &override)
	return override, err
}
