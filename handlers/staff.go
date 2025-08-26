package handlers

import (
	"encoding/json"
	"net/http"

	"diskominfo/services"
)

// StaffHandler handles HTTP requests for staff-related operations.
type StaffHandler struct {
    service services.IStaffService
}

// NewStaffHandler creates a new instance of StaffHandler.
func NewStaffHandler(service services.IStaffService) *StaffHandler {
    return &StaffHandler{service: service}
}

// GetAllData handles the GET /staff route.
func (h *StaffHandler) GetAllData(w http.ResponseWriter, r *http.Request) {
    staff, err := h.service.FindAllStaff()
    if err != nil {
        // Handle error, e.g., database connection error.
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    json.NewEncoder(w).Encode(staff)
}