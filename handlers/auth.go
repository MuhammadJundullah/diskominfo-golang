package handlers

import (
	"encoding/json"
	"net/http"

	"diskominfo/services"
)

// LoginRequest defines the structure for the login request body.
type LoginRequest struct {
    Email    string `json:"email"`
    Password string `json:"password"`
}

// LoginResponse defines the structure for the successful login response.
type LoginResponse struct {
    Status  string `json:"status"`
    Message string `json:"message"`
    Token   string `json:"token"`
}

// AuthHandler handles HTTP requests for authentication.
type AuthHandler struct {
    service services.IAuthService
}

// NewAuthHandler creates a new instance of AuthHandler.
func NewAuthHandler(service services.IAuthService) *AuthHandler {
    return &AuthHandler{service: service}
}

// Login handles the POST /api/login route.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
    var req LoginRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "Invalid request payload", http.StatusBadRequest)
        return
    }

    // Call the service layer to perform the login.
    token, err := h.service.Login(req.Email, req.Password)
    if err != nil {
        http.Error(w, err.Error(), http.StatusUnauthorized)
        return
    }

    // Return the JSON response.
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    json.NewEncoder(w).Encode(LoginResponse{
        Status:  "success",
        Message: "Login successful",
        Token:   token,
    })
}

// LogoutResponse defines the structure for the logout response.
type LogoutResponse struct {
    Status  string `json:"status"`
    Message string `json:"message"`
}

// Logout handles the POST /api/logout route.
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
    // Pada dasarnya, server tidak perlu melakukan apa-apa.
    // Tugas utama ada di sisi client untuk menghapus token JWT.
    // Handler ini hanya memberikan konfirmasi bahwa permintaan diterima.

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    json.NewEncoder(w).Encode(LogoutResponse{
        Status:  "success",
        Message: "Logout successful. Token has been cleared on the client side.",
    })
}