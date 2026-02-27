package service

import (
	"flexytest/model"
	"math"
	"time"
)

// AssetRepository defines the interface for accessing asset data.
type AssetRepository interface {
	GetAssetsByAvailability(date time.Time) ([]model.Asset, error)
}

// ActivationService provides methods to activate assets while optimizing for cost and volume.
type ActivationService struct {
	db AssetRepository
}

// dpEntry represents an entry in the dynamic programming table, storing the asset, its activation cost, and the previous volume for backtracking.
type dpEntry struct {
	Asset          model.Asset
	ActivationCost float64
	PreviousVolume int
}

// NewActivationService creates a new instance of ActivationService with the given AssetRepository.
func NewActivationService(database AssetRepository) *ActivationService {
	return &ActivationService{db: database}
}

// ComputeOptimizedAssetsList computes the list of assets to activate based on the requested volume and availability.
// It returns an ActivationResult containing the activated assets, total cost, and total volume.
func (s *ActivationService) ComputeOptimizedAssetsList(date time.Time, volume int) (*model.ActivationResult, error) {
	assets, err := s.db.GetAssetsByAvailability(date)
	if err != nil {
		return nil, err
	}

	if len(assets) == 0 {
		return nil, &model.NoAssetsAvailableAtDateError{Date: date.Format("2006-01-02")}
	}

	// Get max available volume and check it it can fill the requested volume
	totalAvailableVolume := maxVolume(assets)
	if totalAvailableVolume < volume {
		return nil, &model.InsufficientVolumeError{RequestedVolume: volume, AvailableVolume: totalAvailableVolume}
	}

	// Optimize assets selection using a dynamic programming approach
	optimizedAssets := optimizeAssets(assets, totalAvailableVolume, volume)

	result := model.ActivationResult{
		ActivatedAssets: optimizedAssets,
		TotalCost:       maxCost(optimizedAssets),
		TotalVolume:     maxVolume(optimizedAssets),
	}
	return &result, nil
}

func maxVolume(assets []model.Asset) int {
	max := 0
	for _, asset := range assets {
		max += asset.Volume
	}
	return max
}

func maxCost(assets []model.Asset) float64 {
	max := 0.0
	for _, asset := range assets {
		max += asset.ActivationCost
	}
	return max
}

// initTable initializes the dynamic programming table with default values.
// Each entry in the table represents the minimum activation cost for a given volume and the corresponding asset.
func initTable(availableVolume int) []dpEntry {
	dp := make([]dpEntry, availableVolume+1)
	for i := range dp {
		dp[i] = dpEntry{ActivationCost: math.Inf(1), Asset: model.Asset{}}
	}
	dp[0].ActivationCost = 0
	return dp
}

// fillTable populates the dynamic programming table based on the available assets and their activation costs.
// It iterates through each asset and updates the table entries for volumes that can accommodate the asset's volume.
func fillTable(dp []dpEntry, assets []model.Asset, availableVolume int) {
	for _, asset := range assets {
		for v := availableVolume; v >= asset.Volume; v-- {
			newCost := dp[v-asset.Volume].ActivationCost + asset.ActivationCost
			if newCost < dp[v].ActivationCost {
				dp[v].ActivationCost = newCost
				dp[v].Asset = asset
				dp[v].PreviousVolume = v - asset.Volume
			}
		}
	}
}

// computeResult reconstructs the list of assets to activate based on the dynamic programming table.
// It starts from the best index and traces back through the previous volumes to build the result list.
func computeResult(dp []dpEntry, requestedVolume int, availableVolume int) []model.Asset {
	// Get the best index that meets the requested volume with the minimum activation cost
	bestIndex := -1
	for v := requestedVolume; v <= availableVolume; v++ {
		if dp[v].ActivationCost != math.Inf(1) {
			if bestIndex == -1 || dp[v].ActivationCost < dp[bestIndex].ActivationCost {
				bestIndex = v
			}
		}
	}
	if bestIndex == -1 {
		return nil
	}

	// Backtrack to find the list of assets to activate
	var result []model.Asset
	v := bestIndex
	for v > 0 {
		asset := dp[v].Asset
		result = append(result, asset)
		v = dp[v].PreviousVolume
	}
	return result
}

// optimizeAssets is a helper function that combines the initialization, filling, and result computation steps for optimizing asset selection.
func optimizeAssets(assets []model.Asset, availableVolume int, requestedVolume int) []model.Asset {
	dp := initTable(availableVolume)
	fillTable(dp, assets, availableVolume)
	result := computeResult(dp, requestedVolume, availableVolume)
	return result
}
