package services

import (
	"diskominfo/models"
	"diskominfo/repository"
)

// IStaffService defines the contract for our staff business logic.
type IInformasiPublikService interface {
    FindAllInformasiPublik() ([]models.InformasiPublik, error)
}

// staffService implements IStaffService.
type InformasiPublikService struct {
    repo repository.IInformasiPublikRepository
}

// NewStaffService creates a new instance of staffService.
func NewInformasiPublikService(repo repository.IInformasiPublikRepository) IInformasiPublikService {
    return &InformasiPublikService{repo: repo}
}

// FindAllStaff retrieves all staff.
func (s *InformasiPublikService) FindAllInformasiPublik() ([]models.InformasiPublik, error) {
    // Di sini, Anda bisa menambahkan logika bisnis lain,
    // misalnya caching, validasi, atau filtering.
    InformasiPublik, err := s.repo.GetAllInformasiPublik()
    if err != nil {
        return nil, err
    }
    return InformasiPublik, nil
}