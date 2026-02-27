package db

import (
	"database/sql"
	"flexytest/model"
	"fmt"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

type DB struct {
	conn *sql.DB
}

func getHost() string {
	host := os.Getenv("DB_HOST")
	if host == "" {
		host = "localhost"
	}
	return host
}

func getPort() string {
	port := os.Getenv("DB_PORT")
	if port == "" {
		port = "3306"
	}
	return port
}

func getUser() string {
	user := os.Getenv("DB_USER")
	if user == "" {
		user = "user"
	}
	return user
}

func getPassword() string {
	password := os.Getenv("DB_PASSWORD")
	if password == "" {
		password = "password"
	}
	return password
}

func getDBName() string {
	dbName := os.Getenv("DB_NAME")
	if dbName == "" {
		dbName = "mydb"
	}
	return dbName
}

// ConnectDB establishes a connection to the MySQL database using environment variables for configuration.
// It returns a pointer to a DB struct that implements the AssetRepository interface.
func ConnectDB() *DB {

	conn, err := sql.Open("mysql", fmt.Sprintf("%s:%s@tcp(%s:%s)/%s", getUser(), getPassword(), getHost(), getPort(), getDBName()))
	if err != nil {
		panic(err)
	}
	return &DB{conn: conn}
}

// GetAssetsByAvailability retrieves a list of assets from the database that are available on the specified date.
// It executes a SQL query that checks the availability of assets using JSON_CONTAINS on the availability field.
func (db *DB) GetAssetsByAvailability(date time.Time) ([]model.Asset, error) {
	dateStr := date.Format("2006-01-02")
	rows, err := db.conn.Query("SELECT code, name, activation_cost, volume FROM assets WHERE JSON_CONTAINS(availability, ?)", fmt.Sprintf(`"%s"`, dateStr))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var assets []model.Asset
	for rows.Next() {
		var asset model.Asset
		if err := rows.Scan(&asset.Code, &asset.Name, &asset.ActivationCost, &asset.Volume); err != nil {
			return nil, err
		}
		assets = append(assets, asset)
	}
	return assets, nil
}
