package service

import (
	"errors"
	tenantRepo "sso-jwt-abac/controllers/tenant/repository"
	userRepo "sso-jwt-abac/controllers/users/repository"
	"sso-jwt-abac/models"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type UserService interface {
	CreateUser(user *models.User) error
	GetAllUsers() ([]models.User, error)
	GetUserByID(id string) (*models.User, error)
	UpdateUser(id string, user *models.User) (*models.User, error)
	DeleteUser(id string) error
	GetAllUsersWithPagination(limit, offset int) ([]models.User, error)
	UpdateUserStatus(id string, status string) (*models.User, error)
	UpdateProfile(id, fullName, email string) (*models.User, error)
	ChangePassword(id, oldPassword, newPassword string) error
}

type userService struct {
	repo       userRepo.UserRepository
	tenantRepo tenantRepo.TenantRepository
}

func NewUserService(repo userRepo.UserRepository, tenantRepo tenantRepo.TenantRepository) UserService {
	return &userService{
		repo:       repo,
		tenantRepo: tenantRepo,
	}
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

func (s *userService) UpdateUserStatus(id string, status string) (*models.User, error) {
	user, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	user.Status = status

	if err := s.repo.Update(user); err != nil {
		return nil, err
	}

	if user.TenantID != uuid.Nil {
		if err := s.tenantRepo.UpdateTenantStatus(user.TenantID.String(), status); err != nil {
			return nil, err
		}
	}

	return user, nil
}

func (s *userService) ChangePassword(id, oldPassword, newPassword string) error {
	user, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	// Verify old password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(oldPassword)); err != nil {
		return errors.New("old password is incorrect")
	}

	// Hash new password
	hashed, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user.PasswordHash = string(hashed)
	return s.repo.Update(user)
}

func (s *userService) UpdateProfile(id, fullName, email string) (*models.User, error) {
	user, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	user.FullName = fullName
	user.Email = email

	if err := s.repo.Update(user); err != nil {
		return nil, err
	}

	return user, nil
}
