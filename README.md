# Coupon Import API

Go API for importing promotional coupon codes from CSV with asynchronous processing and partial success.

## Problem and Product Behavior

Marketing uploads large CSV files and should not wait for completion.

This service supports that workflow:
- Upload starts an async import and returns an import ID immediately
- Valid rows are imported even when some rows fail
- Failed rows are captured with row-level error details
- Team can fix only failed rows and re-upload

## API Design

Base path: `/coupon-import-api/v1`

| Method | Endpoint | Purpose |
|---|---|---|
| `POST` | `/coupon-import-api/v1/imports` | Upload CSV and create import job |
| `GET` | `/coupon-import-api/v1/imports/{id}` | Fetch current import status and counters |
| `GET` | `/coupon-import-api/v1/hello` | Simple diagnostic endpoint |
| `GET` | `/health` | Service health |

### Import State Model

`PENDING -> PROCESSING -> COMPLETED` or `FAILED`

### Import Response Model

`Import` includes:
- `id`, `fileName`, `status`
- `totalRecords`, `processedRecords`, `successCount`, `failureCount`
- `errorMessage` (job-level)
- `failedRecords` (row-level; capped in memory)
- `createdAt`, `updatedAt`, `completedAt`

`FailedRecord` includes:
- `rowNumber`
- `code` (if parseable)
- `errors` (list of validation/parsing issues)
- `rawData`

## Coupon Data Model

Required CSV columns:

`code,discount_type,discount_value,currency,min_order_value,valid_from,valid_until,max_uses,use_count`

Key validation behavior:
- `code`: uppercase alphanumeric and hyphen only; unique within import
- `discount_type`: `percentage` or `fixed_amount`
- `discount_value`: positive; percentage <= 100
- `currency`: required ISO 4217 subset (e.g., USD, EUR, GBP)
- `valid_until` must be after `valid_from`
- numeric fields cannot be negative
- `use_count` cannot exceed `max_uses` when max is set

## Design Decisions and Trade-offs

| Decision | Why | Trade-off |
|---|---|---|
| Async import job (`POST` returns quickly) | Better UX for large files | Client must poll status |
| Partial success per row | Avoids full-file rejection | Requires detailed failure reporting |
| Streaming CSV read + batch progress updates | Memory-efficient for large files | Slightly more service complexity |
| In-memory import tracking | Fast to implement, easy to reason about | Not durable across restarts |
| Store limited failed rows in memory | Prevents memory blow-up on bad files | Not all failures retained in memory |

## Project Structure

```
cmd/
  api/
    main.go          # Entry point: service initialization, server startup
    api.go           # Route registration and URL constants

internal/
  handler/
    import_handler.go  # HTTP request handlers (net/http based)
  service/
    import_service.go  # Business logic, CSV processing, validation
    validator.go       # Validation rules
  model/
    import.go          # Data structures and domain models
```

## Run Locally

```bash
cd /Users/apurvapatil/IdeaProjects/coupons-import-api
go mod tidy
go run cmd/api/main.go cmd/api/api.go
```

Or build and run:

```bash
go build -o bin/api cmd/api/main.go cmd/api/api.go
./bin/api
```

Server starts at `http://localhost:8080`.

## Quick Test

Upload file:

```bash
curl -X POST http://localhost:8080/coupon-import-api/v1/imports \
  -F "file=@sample_coupons.csv"
```

Check status:

```bash
curl http://localhost:8080/coupon-import-api/v1/imports/{id}
```

## Scope and Next Steps

Current scope:
- CSV import API with async processing
- Validation and partial success reporting
- In-memory state tracking for imports

Next production steps:
1. Persist import jobs and coupons to a database
2. Add authentication/authorization
3. Add structured logs and metrics
4. Add automated tests and CI

## AI Assistance Disclosure

Per assignment instructions, AI-assisted workflow notes and prompt summaries are committed in `AI_WORKFLOW.md`.
