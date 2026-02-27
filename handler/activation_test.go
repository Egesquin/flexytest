package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"flexytest/model"
	"flexytest/service"
	"net/http"
	"net/http/httptest"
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

func newHandler(assets []model.Asset, err error) *ActivationHandler {
	return &ActivationHandler{
		activationService: service.NewActivationService(&mockDB{assets: assets, err: err}),
	}
}

func postRequest(handler *ActivationHandler, body map[string]any) *httptest.ResponseRecorder {
	b, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/activations", bytes.NewReader(b))
	w := httptest.NewRecorder()
	handler.ActivateHandler(w, req)
	return w
}

func TestActivateHandler_NominalCase(t *testing.T) {
	handler := newHandler([]model.Asset{
		{Code: "A", ActivationCost: 1.5, Volume: 100},
		{Code: "B", ActivationCost: 3.0, Volume: 200},
	}, nil)

	w := postRequest(handler, map[string]any{"date": "04/03/2026", "volume": 200})

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestActivateHandler_InvalidBody(t *testing.T) {
	handler := newHandler(nil, nil)

	req := httptest.NewRequest("POST", "/activations", bytes.NewReader([]byte("invalid")))
	w := httptest.NewRecorder()
	handler.ActivateHandler(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestActivateHandler_InvalidDate(t *testing.T) {
	handler := newHandler(nil, nil)

	w := postRequest(handler, map[string]any{"date": "2026-03-04", "volume": 200})

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestActivateHandler_NoAssetsAvailable(t *testing.T) {
	handler := newHandler([]model.Asset{}, nil)

	w := postRequest(handler, map[string]any{"date": "04/03/2026", "volume": 200})

	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

func TestActivateHandler_InsufficientVolume(t *testing.T) {
	handler := newHandler([]model.Asset{
		{Code: "A", ActivationCost: 1.5, Volume: 100},
	}, nil)

	w := postRequest(handler, map[string]any{"date": "04/03/2026", "volume": 500})

	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

func TestActivateHandler_DBError(t *testing.T) {
	handler := newHandler(nil, errors.New("db error"))

	w := postRequest(handler, map[string]any{"date": "04/03/2026", "volume": 200})

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
}
