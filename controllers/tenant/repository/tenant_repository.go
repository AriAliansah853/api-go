package repository

import (
	"sso-jwt-abac/models"

	"gorm.io/gorm"
)

type TenantRepository interface {
	Create(tenant *models.Tenant) error
	FindAll() ([]models.Tenant, error)
	FindAllWithPagination(limit, offset int) ([]models.Tenant, error)
	CountAll() (int64, error)
	FindByID(id string) (*models.Tenant, error)
	Update(tenant *models.Tenant) error
	Delete(id string) error

	FindAllWithOutlets() ([]models.Tenant, error)
	FindAllWithOutletsAndPagination(limit, offset int) ([]models.Tenant, error)
	FindByIDWithOutlets(id string) (*models.Tenant, error)
	UpdateOutletStatusByTenantID(tenantID string, status string) error
	UpdateTenantStatus(id string, status string) error
}

type tenantRepository struct {
	db *gorm.DB
}

func NewTenantRepository(db *gorm.DB) TenantRepository {
	return &tenantRepository{db: db}
}

func (r *tenantRepository) Create(tenant *models.Tenant) error {
	return r.db.Create(tenant).Error
}

func (r *tenantRepository) FindAll() ([]models.Tenant, error) {
	var tenants []models.Tenant
	err := r.db.Find(&tenants).Error
	return tenants, err
}

func (r *tenantRepository) FindAllWithOutlets() ([]models.Tenant, error) {
	var tenants []models.Tenant
	err := r.db.Preload("Outlets").Find(&tenants).Error
	return tenants, err
}

func (r *tenantRepository) FindAllWithPagination(limit, offset int) ([]models.Tenant, error) {
	var tenants []models.Tenant
	err := r.db.Limit(limit).Offset(offset).Order("created_at DESC").Find(&tenants).Error
	return tenants, err
}

func (r *tenantRepository) FindAllWithOutletsAndPagination(limit, offset int) ([]models.Tenant, error) {
	var tenants []models.Tenant
	err := r.db.Preload("Outlets").Limit(limit).Offset(offset).Order("created_at DESC").Find(&tenants).Error
	return tenants, err
}

func (r *tenantRepository) CountAll() (int64, error) {
	var count int64
	err := r.db.Model(&models.Tenant{}).Count(&count).Error
	return count, err
}

func (r *tenantRepository) FindByID(id string) (*models.Tenant, error) {
	var tenant models.Tenant
	err := r.db.First(&tenant, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &tenant, nil
}

func (r *tenantRepository) FindByIDWithOutlets(id string) (*models.Tenant, error) {
	var tenant models.Tenant
	err := r.db.Preload("Outlets").First(&tenant, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &tenant, nil
}

func (r *tenantRepository) Update(tenant *models.Tenant) error {
	return r.db.Save(tenant).Error
}

func (r *tenantRepository) Delete(id string) error {
	return r.db.Delete(&models.Tenant{}, "id = ?", id).Error
}

func (r *tenantRepository) UpdateOutletStatusByTenantID(tenantID string, status string) error {
	return r.db.Model(&models.TenantOutlet{}).
		Where("tenant_id = ?", tenantID).
		Update("status", status).Error
}

func (r *tenantRepository) UpdateTenantStatus(id string, status string) error {
	return r.db.Model(&models.Tenant{}).Where("id = ?", id).Update("status", status).Error
}


