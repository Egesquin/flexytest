package db

import (
	"fmt"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func newMockDB(t *testing.T) (*DB, sqlmock.Sqlmock) {
	conn, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	return &DB{conn: conn}, mock
}

func TestGetAssetsByAvailability_NominalCase(t *testing.T) {
	db, mock := newMockDB(t)
	defer db.conn.Close()

	rows := sqlmock.NewRows([]string{"code", "name", "activation_cost", "volume"}).
		AddRow("ASSET-1", "Asset 1", 1.5, 100).
		AddRow("ASSET-2", "Asset 2", 3.0, 200)

	mock.ExpectQuery("SELECT(.+)JSON_CONTAINS(.+)").WithArgs(sqlmock.AnyArg()).WillReturnRows(rows)
	assets, err := db.GetAssetsByAvailability(time.Now())

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(assets) != 2 {
		t.Errorf("expected 2 assets, got %d", len(assets))
	}
	if assets[0].Code != "ASSET-1" {
		t.Errorf("expected ASSET-1, got %s", assets[0].Code)
	}
}

func TestGetAssetsByAvailability_NoResults(t *testing.T) {
	db, mock := newMockDB(t)
	defer db.conn.Close()

	rows := sqlmock.NewRows([]string{"code", "name", "activation_cost", "volume"})

	mock.ExpectQuery("SELECT(.+)JSON_CONTAINS(.+)").WithArgs(sqlmock.AnyArg()).WillReturnRows(rows)

	assets, err := db.GetAssetsByAvailability(time.Now())

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if assets != nil {
		t.Errorf("expected nil, got %v", assets)
	}
}

func TestGetAssetsByAvailability_DBError(t *testing.T) {
	db, mock := newMockDB(t)
	defer db.conn.Close()

	mock.ExpectQuery("SELECT(.+)JSON_CONTAINS(.+)").WithArgs(sqlmock.AnyArg()).
		WillReturnError(fmt.Errorf("db error"))

	assets, err := db.GetAssetsByAvailability(time.Now())

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if assets != nil {
		t.Errorf("expected nil, got %v", assets)
	}
}

func TestGetAssetsByAvailability_ScanError(t *testing.T) {
	db, mock := newMockDB(t)
	defer db.conn.Close()

	rows := sqlmock.NewRows([]string{"code", "name", "activation_cost", "volume"}).
		AddRow("ASSET-1", "Asset 1", "invalid_cost", 100) // wrong type for activation_cost to trigger scan error

	mock.ExpectQuery("SELECT(.+)JSON_CONTAINS(.+)").WithArgs(sqlmock.AnyArg()).
		WillReturnRows(rows)

	assets, err := db.GetAssetsByAvailability(time.Now())

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if assets != nil {
		t.Errorf("expected nil, got %v", assets)
	}
}
