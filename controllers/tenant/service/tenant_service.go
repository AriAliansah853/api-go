package service

import (
	"errors"
	"sso-jwt-abac/controllers/tenant/repository"
	"sso-jwt-abac/models"
	"time"

	"github.com/google/uuid"
)

type PaginationParams struct {
	Page        int  `json:"page" form:"page"`
	Limit       int  `json:"limit" form:"limit"`
	WithOutlets bool `json:"with_outlets" form:"with_outlets"`
}

type PaginationResponse struct {
	Data       interface{} `json:"data"`
	Page       int         `json:"page"`
	Limit      int         `json:"limit"`
	TotalData  int64       `json:"total_data"`
	TotalPages int         `json:"total_pages"`
}

type TenantService interface {
	CreateTenant(tenant *models.Tenant) error
	GetAllTenants(params PaginationParams) (*PaginationResponse, error)
	GetAllTenantsWithOutlets() ([]models.Tenant, error)
	GetTenantByID(id string) (*models.Tenant, error)
	GetTenantByIDWithOutlets(id string) (*models.Tenant, error)
	UpdateTenant(id string, input *models.Tenant) (*models.Tenant, error)
	DeleteTenant(id string) error
	UpdateTenantStatus(id string, status string) (*models.Tenant, error)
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

func (s *tenantService) GetAllTenantsWithOutlets() ([]models.Tenant, error) {
	return s.repo.FindAllWithOutlets()
}

func (s *tenantService) GetAllTenants(params PaginationParams) (*PaginationResponse, error) {

	if params.Page <= 0 {
		params.Page = 1
	}
	if params.Limit <= 0 {
		params.Limit = 10
	}

	if params.Limit > 100 {
		params.Limit = 100
	}

	offset := (params.Page - 1) * params.Limit

	var tenants []models.Tenant
	var err error

	if params.WithOutlets {
		tenants, err = s.repo.FindAllWithOutletsAndPagination(params.Limit, offset)
	} else {
		tenants, err = s.repo.FindAllWithPagination(params.Limit, offset)
	}

	if err != nil {
		return nil, err
	}

	totalData, err := s.repo.CountAll()
	if err != nil {
		return nil, err
	}

	totalPages := int((totalData + int64(params.Limit) - 1) / int64(params.Limit))

	response := &PaginationResponse{
		Data:       tenants,
		Page:       params.Page,
		Limit:      params.Limit,
		TotalData:  totalData,
		TotalPages: totalPages,
	}

	return response, nil
}

func (s *tenantService) GetTenantByID(id string) (*models.Tenant, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, errors.New("invalid tenant ID format")
	}

	return s.repo.FindByID(id)
}

func (s *tenantService) GetTenantByIDWithOutlets(id string) (*models.Tenant, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, errors.New("invalid tenant ID format")
	}

	return s.repo.FindByIDWithOutlets(id)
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
	existing.BusinessType = input.BusinessType
	existing.Email = input.Email
	existing.Phone = input.Phone
	existing.Address = input.Address
	existing.Status = input.Status
	existing.SubscriptionPlan = input.SubscriptionPlan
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

func (s *tenantService) UpdateTenantStatus(id string, status string) (*models.Tenant, error) {
	tenant, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	tenant.Status = status

	if err := s.repo.Update(tenant); err != nil {
		return nil, err
	}

	if err := s.repo.UpdateOutletStatusByTenantID(id, status); err != nil {
		return nil, err
	}

	return tenant, nil
}
