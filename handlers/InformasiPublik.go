package handlers

import (
	"encoding/json"
	"net/http"

	"diskominfo/services"
)

// StaffHandler handles HTTP requests for staff-related operations.
type InformasiPublikHandler struct {
    service services.IInformasiPublikService
}

// NewStaffHandler creates a new instance of StaffHandler.
func NewInformasiPublikHandler(service services.IInformasiPublikService) *InformasiPublikHandler {
    return &InformasiPublikHandler{service: service}
}

// GetAllData handles the GET /staff route.
func (h *InformasiPublikHandler) GetAllData(w http.ResponseWriter, r *http.Request) {
    InformasiPublik, err := h.service.FindAllInformasiPublik()
    if err != nil {
        // Handle error, e.g., database connection error.
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    json.NewEncoder(w).Encode(InformasiPublik)
}