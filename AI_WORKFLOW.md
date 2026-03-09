# AI Workflow Log

This file documents how AI assistance was used for this assignment, as requested.

## Scope of AI Assistance

AI was used for:
- scaffolding handlers/services/models with interface + struct patterns
- refining API shape and README structure
- suggesting validation rules and edge cases
- generating sample CSV data for manual testing

AI was not used to execute hidden external services or fetch proprietary code.

## Prompt Log (Chronological Summary)

1. "Create entry point for POST /v1/imports and GET /v1/imports/{id} using service interface/implementation pattern."
2. "Add coupon field model and validation for code format, discount type/value, currency, date range, and counters."
3. "Support partial success import: valid records should be imported even if some rows fail."
4. "Make processing memory-efficient for large CSV files using streaming/chunk-like updates."
5. "Simplify project docs and keep README focused on design decisions and trade-offs."
6. "Document setup and rationale clearly for evaluator review."
7. "Use standard net/http for API handlers instead of external frameworks."
8. "Refactor main.go to be minimal (init only) and move route registration to api.go with constants and route setup."

## Human Decisions

The following decisions were made by the author and then applied in code:
- I am not very familiar with building a Go project from scratch, and I had not worked with Gin before this assignment.
- In my previous project, `main.go` imported many libraries and mostly wired the app by calling functions from other packages.
- I used AI assistance to scaffold the initial files and package layout.
- I explicitly asked AI to use a service-layer pattern with an interface, a struct implementation, and `service.go` business logic.
- I chose to use standard net/http for API handlers (no external framework dependency).
- I asked for a clean separation: `main.go` handles only initialization, while `api.go` defines route constants and route registration.
- use Go (not TypeScript)
- keep async import lifecycle (`PENDING`, `PROCESSING`, `COMPLETED`, `FAILED`)
- keep in-memory import tracking for assignment scope
- cap stored failure rows in memory
- keep API minimal: create import + get import status

## Artifacts Produced

- Runtime code in `cmd/api/` (main.go, api.go) and `internal/`
- Evaluator-focused `README.md` with project structure
- This AI usage log (`AI_WORKFLOW.md`)
- sample CSV files for manual testing

## Verification

Local verification command used:

```bash
go build -o bin/api cmd/api/main.go cmd/api/api.go
```
