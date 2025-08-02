package service

import (
	"errors"
	"sso-jwt-abac/controllers/outlet/repository"
	"sso-jwt-abac/models"
	"time"

	"github.com/google/uuid"
)

type OutletService interface {
	CreateOutlet(outlet *models.Outlet) error
	GetAllOutlets() ([]models.Outlet, error)
	GetOutletByID(id string) (*models.Outlet, error)
	UpdateOutlet(id string, input *models.Outlet) (*models.Outlet, error)
	DeleteOutlet(id string) error
}

type outletService struct {
	repo repository.OutletRepository // Penggunaan OutletRepository
}

func NewOutletService(repo repository.OutletRepository) OutletService {
	return &outletService{repo: repo}
}

func (s *outletService) CreateOutlet(outlet *models.Outlet) error {
	if outlet.OutletName == "" {
		return errors.New("outlet name is required")
	}
	existingOutlet, err := s.repo.FindByCode(outlet.OutletCode)
	if err == nil && existingOutlet != nil {
		return errors.New("outlet code already exists")
	}

	outlet.ID = uuid.New()
	outlet.CreatedAt = time.Now()
	outlet.UpdatedAt = time.Now()

	return s.repo.Create(outlet)
}

func (s *outletService) GetAllOutlets() ([]models.Outlet, error) {
	outlets, err := s.repo.FindAll()
	if err != nil {
		return nil, err
	}

	return outlets, nil
}

func (s *outletService) GetOutletByID(id string) (*models.Outlet, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, errors.New("invalid outlet ID format")
	}

	return s.repo.FindByID(id)
}

func (s *outletService) UpdateOutlet(id string, input *models.Outlet) (*models.Outlet, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, errors.New("invalid outlet ID format")
	}

	existing, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("outlet not found")
	}

	if input.OutletName == "" {
		return nil, errors.New("outlet name is required")
	}

	existing.OutletCode = input.OutletCode
	existing.UpdatedAt = time.Now()

	err = s.repo.Update(existing)
	if err != nil {
		return nil, err
	}

	return existing, nil
}

func (s *outletService) DeleteOutlet(id string) error {
	if _, err := uuid.Parse(id); err != nil {
		return errors.New("invalid outlet ID format")
	}

	_, err := s.repo.FindByID(id)
	if err != nil {
		return errors.New("outlet not found")
	}

	return s.repo.Delete(id)
}
