package service

import (
	"sso-jwt-abac/controllers/users/repository"
	"sso-jwt-abac/models"
)

type UserService interface {
	CreateUser(user *models.User) error
	GetAllUsers() ([]models.User, error)
	GetUserByID(id string) (*models.User, error)
	UpdateUser(id string, user *models.User) (*models.User, error)
	DeleteUser(id string) error
	GetAllUsersWithPagination(limit, offset int) ([]models.User, error)
}

type userService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo: repo}
}

func (s *userService) CreateUser(user *models.User) error {
	return s.repo.Create(user)
}

func (s *userService) GetAllUsers() ([]models.User, error) {
	return s.repo.FindAll()
}

func (s *userService) GetUserByID(id string) (*models.User, error) {
	return s.repo.FindByID(id)
}

func (s *userService) UpdateUser(id string, updated *models.User) (*models.User, error) {
	existing, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	// update fields
	existing.Username = updated.Username
	existing.Email = updated.Email
	existing.FullName = updated.FullName
	existing.Role = updated.Role
	existing.Status = updated.Status
	existing.OutletID = updated.OutletID
	existing.TenantID = updated.TenantID

	if err := s.repo.Update(existing); err != nil {
		return nil, err
	}

	return existing, nil
}

func (s *userService) DeleteUser(id string) error {
	return s.repo.Delete(id)
}

func (s *userService) GetAllUsersWithPagination(limit, offset int) ([]models.User, error) {
	return s.repo.FindAllWithPagination(limit, offset)
}
