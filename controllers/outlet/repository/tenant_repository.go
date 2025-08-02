package repository

import (
	"sso-jwt-abac/models"

	"gorm.io/gorm"
)

type OutletRepository interface {
	Create(outlet *models.Outlet) error
	FindAll() ([]models.Outlet, error)
	FindByID(id string) (*models.Outlet, error)
	Update(outlet *models.Outlet) error
	Delete(id string) error
	FindByCode(code string) (*models.Outlet, error)
}

type outletRepository struct {
	db *gorm.DB
}

func NewOutletRepository(db *gorm.DB) OutletRepository {
	return &outletRepository{db: db}
}

func (r *outletRepository) Create(outlet *models.Outlet) error {
	return r.db.Create(outlet).Error
}

func (r *outletRepository) FindAll() ([]models.Outlet, error) {
	var outlets []models.Outlet
	err := r.db.Find(&outlets).Error
	return outlets, err
}

func (r *outletRepository) FindByID(id string) (*models.Outlet, error) {
	var outlet models.Outlet
	err := r.db.First(&outlet, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &outlet, nil
}

func (r *outletRepository) Update(outlet *models.Outlet) error {
	return r.db.Save(outlet).Error
}

func (r *outletRepository) Delete(id string) error {
	return r.db.Delete(&models.Outlet{}, "id = ?", id).Error
}

func (r *outletRepository) FindByCode(cde string) (*models.Outlet, error) {
	var outlet models.Outlet
	err := r.db.First(&outlet, "outlet_code = ?", cde).Error
	if err != nil {
		return nil, err
	}
	return &outlet, nil
}
