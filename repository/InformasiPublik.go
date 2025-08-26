package repository

import (
	"diskominfo/models"

	"gorm.io/gorm"
)

// IStaffRepository defines the contract for our staff data operations.
type IInformasiPublikRepository interface {
    GetAllInformasiPublik() ([]models.InformasiPublik, error)
}

// staffRepository implements IStaffRepository.
type InformasiPublikRepository struct {
    db *gorm.DB
}

// NewStaffRepository creates a new instance of staffRepository.
func NewInformasiPublikRepository(db *gorm.DB) IInformasiPublikRepository {
    return &InformasiPublikRepository{db: db}
}

// GetAllStaff fetches all staff records from the database.
func (r *InformasiPublikRepository) GetAllInformasiPublik() ([]models.InformasiPublik, error) {
    var InformasiPublik []models.InformasiPublik
    result := r.db.Find(&InformasiPublik)
    if result.Error != nil {
        return nil, result.Error
    }
    return InformasiPublik, nil
}