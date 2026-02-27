package handler

import (
	"encoding/json"
	"errors"
	"flexytest/db"
	"flexytest/model"
	"flexytest/service"
	"fmt"
	"net/http"
	"time"
)

// ActivationServiceInterface defines the interface for the activation service, allowing for easier testing and separation of concerns.
type ActivationServiceInterface interface {
	ComputeOptimizedAssetsList(date time.Time, volume int) (*model.ActivationResult, error)
}

// ActivationHandler handles HTTP requests related to asset activation.
type ActivationHandler struct {
	activationService ActivationServiceInterface
}

// NewActivationHandler creates a new instance of ActivationHandler with the given database connection.
func NewActivationHandler(db *db.DB) *ActivationHandler {
	return &ActivationHandler{activationService: service.NewActivationService(db)}
}

type activateRequestBody struct {
	Date   string `json:"date"`
	Volume int    `json:"volume"`
}

// ActivateHandler processes the activation request, interacts with the activation service, and returns the appropriate response.
// It expects a JSON body with the date and volume, and returns a JSON response with the activated assets, total cost, and total volume.
func (h *ActivationHandler) ActivateHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Activate endpoint called")

	// Parse the request body
	var requestBody activateRequestBody
	if err := json.NewDecoder(r.Body).Decode(&requestBody); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	date, err := time.Parse("02/01/2006", requestBody.Date)
	if err != nil {
		http.Error(w, "invalid date format", http.StatusBadRequest)
		return
	}

	// Call activation service
	assets, err := h.activationService.ComputeOptimizedAssetsList(date, requestBody.Volume)
	if err != nil {
		fmt.Println("Error computing optimized assets list:", err)

		var noAssets *model.NoAssetsAvailableAtDateError
		var insufficientVolume *model.InsufficientVolumeError

		if errors.As(err, &noAssets) || errors.As(err, &insufficientVolume) {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}

		http.Error(w, "Failed to activate assets", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(assets)
}
