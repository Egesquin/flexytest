package model

type ActivationResult struct {
	ActivatedAssets []Asset `json:"activated_assets"`
	TotalCost       float64 `json:"total_cost"`
	TotalVolume     int     `json:"total_volume"`
}
