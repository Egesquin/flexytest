package model

type Asset struct {
	Code           string  `json:"code"`
	Name           string  `json:"name"`
	ActivationCost float64 `json:"activation_cost"`
	Volume         int     `json:"volume"`
}
