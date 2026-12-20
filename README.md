# BugVay

An automated vulnerability scanning platform for bug bounty work, written in Go.

BugVay takes a list of target endpoints, queues scan jobs, runs scanners against them in background workers, and stores the findings so they can be reviewed and triaged through a REST API.

> **Status:** work in progress. The XSS scanner is implemented; other scanners are planned. Only scan targets you are authorized to test.

## How it works

1. Endpoints are uploaded through the API and stored in PostgreSQL, with URLs normalized and deduplicated.
2. A scan request creates jobs in an Asynq queue (backed by Redis).
3. Workers pick up the jobs and run the selected scanners through a rate-limited HTTP client with retries and exponential backoff.
4. Findings are saved in PostgreSQL; raw scan results are stored in ClickHouse.

## Tech stack

| Part | Technology |
|------|------------|
| Language / API | Go 1.21, Gin |
| Job queue | Asynq (Redis) |
| Main database | PostgreSQL |
| Scan results | ClickHouse |
| Local infrastructure | Docker Compose |

## Project structure

```
cmd/
  api/         HTTP API server
  worker/      background workers
internal/
  api/         Gin router and handlers
  config/      configuration
  database/    PostgreSQL and ClickHouse clients
  httpclient/  rate-limited HTTP client
  queue/       Asynq client
  scanners/    scanner modules (XSS)
  services/    business logic
  worker/      job handlers
migrations/    PostgreSQL and ClickHouse migrations
```

## Getting started

Requirements: Go 1.21+, PostgreSQL 14+, Docker and Docker Compose.

```bash
git clone https://github.com/SpaceLeam/BugVay.git
cd BugVay
cp .env.example .env    # adjust database settings

make dev                # start Redis and ClickHouse
make migrate-up         # PostgreSQL migrations
make migrate-clickhouse # ClickHouse migrations

make api                # terminal 1: API server on :8080
make worker             # terminal 2: worker
```

## API

Base URL: `http://localhost:8080/api/v1`

| Resource | Endpoints |
|----------|-----------|
| Programs | `GET /programs`, `POST /programs`, `GET /programs/:id` |
| Endpoints | `POST /endpoints/upload`, `GET /endpoints`, `GET /endpoints/:id` |
| Scans | `POST /scans`, `GET /scans`, `GET /scans/:id` |
| Findings | `GET /findings`, `GET /findings/:id`, `PATCH /findings/:id/triage` |
| Jobs | `GET /jobs`, `GET /jobs/:id` |

Example: start an XSS scan on two endpoints.

```bash
curl -X POST http://localhost:8080/api/v1/scans \
  -H "Content-Type: application/json" \
  -d '{"endpoint_ids": [1, 2], "scanners": ["xss"], "concurrency": 5, "rate_limit": 10}'
```

## Scanners

| Scanner | Status |
|---------|--------|
| XSS (reflection-based, context-aware payloads) | Implemented |
| SQL injection | Planned |
| Local file inclusion | Planned |
| Open redirect | Planned |

## Not done yet

- Authentication and role-based access for the API
- Test suite and CI pipeline
- Web dashboard

## License

MIT
