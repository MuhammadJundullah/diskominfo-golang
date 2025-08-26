package repository

import (
	"diskominfo/models"

	"gorm.io/gorm"
)

// IUserRepository defines the contract for our user data operations.
type IUserRepository interface {
    FindUserByEmail(email string) (*models.User, error)
}

// userRepository implements IUserRepository.
type userRepository struct {
    db *gorm.DB
}

// NewUserRepository creates a new instance of userRepository.
func NewUserRepository(db *gorm.DB) IUserRepository {
    return &userRepository{db: db}
}

// FindUserByEmail fetches a user record by their email.
func (r *userRepository) FindUserByEmail(email string) (*models.User, error) {
    var user models.User
    result := r.db.Where("email = ?", email).First(&user)
    if result.Error != nil {
        return nil, result.Error
    }
    return &user, nil
}