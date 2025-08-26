package services

import (
	"diskominfo/models"
	"diskominfo/repository"
)

// IStaffService defines the contract for our staff business logic.
type IStaffService interface {
    FindAllStaff() ([]models.Staff, error)
}

// staffService implements IStaffService.
type staffService struct {
    repo repository.IStaffRepository
}

// NewStaffService creates a new instance of staffService.
func NewStaffService(repo repository.IStaffRepository) IStaffService {
    return &staffService{repo: repo}
}

// FindAllStaff retrieves all staff.
func (s *staffService) FindAllStaff() ([]models.Staff, error) {
    // Di sini, Anda bisa menambahkan logika bisnis lain,
    // misalnya caching, validasi, atau filtering.
    staff, err := s.repo.GetAllStaff()
    if err != nil {
        return nil, err
    }
    return staff, nil
}