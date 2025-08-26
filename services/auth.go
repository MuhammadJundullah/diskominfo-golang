package services

import (
	"diskominfo/repository"
	"errors"
	"log"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// IAuthService defines the contract for our authentication business logic.
type IAuthService interface {
    Login(email string, password string) (string, error)
}

// authService implements IAuthService.
type authService struct {
    userRepo repository.IUserRepository
}

// NewAuthService creates a new instance of authService.
func NewAuthService(userRepo repository.IUserRepository) IAuthService {
    return &authService{userRepo: userRepo}
}

// Login performs user authentication and generates a JWT token.
func (s *authService) Login(email string, password string) (string, error) {
    user, err := s.userRepo.FindUserByEmail(email)
    if err != nil {
        return "", errors.New("email atau kata sandi salah")
    }

    // Compare the provided password with the hashed password from the database.
    err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
    if err != nil {
        return "", errors.New("email atau kata sandi salah")
    }

    // Generate JWT token.
    token, err := s.generateToken(uint(user.ID), user.Email)
    if err != nil {
        return "", errors.New("gagal membuat token")
    }

    return token, nil
}

// generateToken creates a new JWT token.
func (s *authService) generateToken(userID uint, email string) (string, error) {
    // Secret key for signing the token.
    jwtSecret := os.Getenv("JWT_SECRET")

    if jwtSecret == "" {
        log.Fatal("DATABASE_URL environment variable is not set")// Fallback for local development
    }

    claims := jwt.MapClaims{
        "id":    userID,
        "email": email,
        "exp":   time.Now().Add(time.Hour * 24).Unix(), // Token expires in 24 hours
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    signedToken, err := token.SignedString([]byte(jwtSecret))
    if err != nil {
        return "", err
    }

    return signedToken, nil
}