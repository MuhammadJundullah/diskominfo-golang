package repository

import (
	"diskominfo/models"

	"gorm.io/gorm"
)

// IStaffRepository defines the contract for our staff data operations.
type IStaffRepository interface {
    GetAllStaff() ([]models.Staff, error)
}

// staffRepository implements IStaffRepository.
type staffRepository struct {
    db *gorm.DB
}

// NewStaffRepository creates a new instance of staffRepository.
func NewStaffRepository(db *gorm.DB) IStaffRepository {
    return &staffRepository{db: db}
}

// GetAllStaff fetches all staff records from the database.
func (r *staffRepository) GetAllStaff() ([]models.Staff, error) {
    var staff []models.Staff
    result := r.db.Find(&staff)
    if result.Error != nil {
        return nil, result.Error
    }
    return staff, nil
}