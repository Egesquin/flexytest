package service

import (
	"errors"
	"flexytest/model"
	"testing"
	"time"
)

type mockDB struct {
	assets []model.Asset
	err    error
}

func (m *mockDB) GetAssetsByAvailability(date time.Time) ([]model.Asset, error) {
	return m.assets, m.err
}

func newService(assets []model.Asset, err error) *ActivationService {
	return NewActivationService(&mockDB{assets: assets, err: err})
}

func TestComputeOptimizedAssetsList_NominalCase(t *testing.T) {
	service := newService([]model.Asset{
		{Code: "A", ActivationCost: 1.5, Volume: 100},
		{Code: "B", ActivationCost: 3.0, Volume: 200},
	}, nil)

	result, err := service.ComputeOptimizedAssetsList(time.Now(), 200)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.TotalVolume < 200 {
		t.Errorf("expected volume >= 200, got %d", result.TotalVolume)
	}
	if result.TotalCost > 3.0 {
		t.Errorf("expected cost <= 3.0, got %f", result.TotalCost)
	}
}

func TestComputeOptimizedAssetsList_DBError(t *testing.T) {
	service := newService(nil, errors.New("db error"))

	result, err := service.ComputeOptimizedAssetsList(time.Now(), 200)

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if result != nil {
		t.Errorf("expected nil result, got %v", result)
	}
}

func TestComputeOptimizedAssetsList_NoAssetsAvailable(t *testing.T) {
	service := newService([]model.Asset{}, nil)

	result, err := service.ComputeOptimizedAssetsList(time.Now(), 200)

	if result != nil {
		t.Errorf("expected nil result, got %v", result)
	}

	var noAssets *model.NoAssetsAvailableAtDateError
	if !errors.As(err, &noAssets) {
		t.Errorf("expected NoAssetsAvailableAtDateError, got %v", err)
	}
}

func TestComputeOptimizedAssetsList_InsufficientVolume(t *testing.T) {
	service := newService([]model.Asset{
		{Code: "A", ActivationCost: 1.5, Volume: 100},
	}, nil)

	result, err := service.ComputeOptimizedAssetsList(time.Now(), 500)

	if result != nil {
		t.Errorf("expected nil result, got %v", result)
	}

	var insufficientVolume *model.InsufficientVolumeError
	if !errors.As(err, &insufficientVolume) {
		t.Errorf("expected InsufficientVolumeError, got %v", err)
	}
}
