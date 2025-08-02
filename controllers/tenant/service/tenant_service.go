// tenant/service/tenant_service.go
package service

import (
	"errors"
	"sso-jwt-abac/controllers/tenant/repository"
	"sso-jwt-abac/models"
	"time"

	"github.com/google/uuid"
)

type TenantService interface {
	CreateTenant(tenant *models.Tenant) error
	GetAllTenants() ([]models.Tenant, error)
	GetTenantByID(id string) (*models.Tenant, error)
	UpdateTenant(id string, input *models.Tenant) (*models.Tenant, error)
	DeleteTenant(id string) error
}

type tenantService struct {
	repo repository.TenantRepository
}

func NewTenantService(repo repository.TenantRepository) TenantService {
	return &tenantService{repo: repo}
}

func (s *tenantService) CreateTenant(tenant *models.Tenant) error {

	if tenant.Name == "" {
		return errors.New("tenant name is required")
	}

	tenant.ID = uuid.New()
	tenant.CreatedAt = time.Now()
	tenant.UpdatedAt = time.Now()

	return s.repo.Create(tenant)
}

func (s *tenantService) GetAllTenants() ([]models.Tenant, error) {
	return s.repo.FindAll()
}

func (s *tenantService) GetTenantByID(id string) (*models.Tenant, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, errors.New("invalid tenant ID format")
	}

	return s.repo.FindByID(id)
}

func (s *tenantService) UpdateTenant(id string, input *models.Tenant) (*models.Tenant, error) {

	if _, err := uuid.Parse(id); err != nil {
		return nil, errors.New("invalid tenant ID format")
	}

	existing, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("tenant not found")
	}

	if input.Name == "" {
		return nil, errors.New("tenant name is required")
	}

	existing.Name = input.Name
	existing.UpdatedAt = time.Now()

	err = s.repo.Update(existing)
	if err != nil {
		return nil, err
	}

	return existing, nil
}

func (s *tenantService) DeleteTenant(id string) error {
	if _, err := uuid.Parse(id); err != nil {
		return errors.New("invalid tenant ID format")
	}

	_, err := s.repo.FindByID(id)
	if err != nil {
		return errors.New("tenant not found")
	}

	return s.repo.Delete(id)
}
