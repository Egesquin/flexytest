# Flexytest

TSO request development API (Go)

## Setup

### Start

This project is packaged using **Docker** and **docker-compose**.
To start the project run

```bash
docker compose -f .docker/docker-compose.yml up -d
```

API will be available at `http://localhost:8080`

### Run unit tests


```bash
go test -v ./...
```
### API

**POST** `/activations`

Request body:
```json
{
  "date": "04/03/2026",
  "volume": 200
}
```

Response:
```json
{
  "activated_assets": [
    {
      "code": "ASSET-4",
      "name": "Asset 4",
      "activation_cost": 5,
      "volume": 300
    },
    ...
  ],
  "total_cost": 6.0,
  "total_volume": 250
}
```

## Design decisions

### Project structure
The project follows a layered architecture with three packages:

- `handler/` — HTTP layer, parses requests and returns responses
- `service/` — business logic and optimization algorithm
- `db/` — database access
- `model/` — shared structs

Each layer only knows the one below it, keeping the code decoupled and testable.

### Optimization algorithm
Asset selection is solved as a **0/1 Knapsack problem** using **dynamic programming**. Given a list of available assets for a date, the algorithm finds the combination that covers the requested volume at minimal activation cost.

Path reconstruction is done using a `previousVolume` field stored in each DP table entry.

### Dependency injection & interfaces
The `service` package depends on an `AssetRepository` interface rather than `*db.DB` directly. This allows the database layer to be mocked in unit tests without any changes to production code.

The same pattern is applied in the `handler` package for the service layer.

### Error handling
Custom error types (`NoAssetsAvailableAtDateError`, `InsufficientVolumeError`) allow the handler to return precise HTTP status codes:

- `404` — no assets available for the requested date
- `404` — no combination found to cover the requested volume
- `500` — unexpected internal error

### Database
Assets are stored in a MySQL databse. To keep implementation as simple as possible they are stored in a single table and availability dates are managed using JSON array of string.

## Trade-offs & assumptions

**Date format** — The API accepts dates in `dd/mm/yyyy`. Internally all dates are handled as `time.Time` and converted to `yyyy-mm-dd` for SQL queries.


**Endpoint type choice** — POST instead of GET Although this endpoint is purely computational and does not persist data, `POST` was chosen over `GET` because the request requires a body with parameters that influence the response. Using `GET` with a body is technically non-standard and discouraged by HTTP specifications

## curl examples

In order to test the server, here is a bunch of curls commands or use postman and import the `flexytest.postman_collection.json` a the root of the project.

### 01/03/2026, volume 200
```bash
curl -X POST http://localhost:8080/activations \
  -H "Content-Type: application/json" \
  -d '{"date":"01/03/2026","volume":200}'
```
```json
{
  "activated_assets": [
    {"code":"ASSET-2","name":"Asset 2","activation_cost":0.1,"volume":200}
  ],
  "total_cost": 0.1,
  "total_volume": 200
}
```

### 04/03/2026, volume 350
```bash
curl -X POST http://localhost:8080/activations \
  -H "Content-Type: application/json" \
  -d '{"date":"04/03/2026","volume":350}'
```
```json
{
  "activated_assets": [
    {"code":"ASSET-2","name":"Asset 2","activation_cost":0.1,"volume":200},
    {"code":"ASSET-10","name":"Asset 10","activation_cost":0.5,"volume":60},
    {"code":"ASSET-1","name":"Asset 1","activation_cost":1.5,"volume":100}
  ],
  "total_cost": 2.1,
  "total_volume": 360
}
```

### 06/03/2026, volume 100
```bash
curl -X POST http://localhost:8080/activations \
  -H "Content-Type: application/json" \
  -d '{"date":"06/03/2026","volume":100}'
```
```json
{
  "activated_assets": [
    {"code":"ASSET-1","name":"Asset 1","activation_cost":1.5,"volume":100}
  ],
  "total_cost": 1.5,
  "total_volume": 100
}
```

### No assets available for the date
```bash
curl -X POST http://localhost:8080/activations \
  -H "Content-Type: application/json" \
  -d '{"date":"01/01/2026","volume":100}'
```
```
HTTP 404 — no assets available for date 2026-01-01
```

### Requested volume unreachable
```bash
curl -X POST http://localhost:8080/activations \
  -H "Content-Type: application/json" \
  -d '{"date":"04/03/2026","volume":99999}'
```
```
HTTP 404 — Requested volume (99999) exceeds available volume (680)
```

### Wrong date format
```bash
curl -X POST http://localhost:8080/activations \
  -H "Content-Type: application/json" \
  -d '{"date":"2026-03-04","volume":200}'
```
```
HTTP 400 — invalid date format
```
