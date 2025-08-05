package service

import (
	"context"
	"sso-jwt-abac/controllers/module/repository"
	"sso-jwt-abac/models"

	"github.com/google/uuid"
)

type ModuleService interface {
	GetMergedFeatures(ctx context.Context, tenantID uuid.UUID) (models.FeatureSet, error)
}

type moduleService struct {
	repo repository.ModuleRepository
}

func NewModuleService(r repository.ModuleRepository) ModuleService {
	return &moduleService{repo: r}
}

func (s *moduleService) GetMergedFeatures(ctx context.Context, tenantID uuid.UUID) (models.FeatureSet, error) {
	master, err := s.repo.GetMasterModuleByID(ctx, 1)
	if err != nil {
		return models.FeatureSet{}, err
	}

	override, err := s.repo.GetOverrideByTenantID(ctx, tenantID)
	if err != nil {
		return models.FeatureSet{}, err
	}

	return MergeForFrontend(master, override), nil
}
