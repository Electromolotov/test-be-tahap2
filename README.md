# Wallet REST API (Backend Test)

Implementation of the requirements from **"Soal Test BE Tahap 2 – REST API – Golang"**.


### Endpoints
- `POST /register` — create user (PIN stored as bcrypt hash)
- `POST /login` — JWT access token
- `POST /topup` — add balance
- `POST /pay` — deduct balance (remarks supported)
- `POST /transfer` — debit sender + enqueue transfer (receiver credit is processed asynchronously)
- `GET /transactions` — transaction report
- `PUT /profile` — update profile

### Key behaviors (important for review)
- **All balance changes are done in a DB transaction** and use **row locking** (`SELECT ... FOR UPDATE`) to avoid race conditions.
- **Transfer is async**:
  - API request debits sender + creates a `PENDING` transfer record.
  - A background worker credits the receiver and marks it `SUCCESS`.

## Tech stack
- Go + Gin
- PostgreSQL
- GORM (runtime DB access)
- SQL migrations (in `/migrations`)
- JWT

## Repo structure

```
.
├── cmd/api/main.go              # app entry
├── internal
│   ├── config/                  # env config
│   ├── db/                      # db + migrations
│   ├── http/                    # router + handlers
│   ├── middleware/              # JWT auth
│   ├── models/                  # GORM models
│   ├── repo/                    # db access
│   ├── service/                 # business logic
│   └── worker/                  # async transfer worker
├── migrations/                  # SQL migrations
├── postman/                     # Postman collection + environment
└── example_data.sql             # optional sample (structure/demo only)
```

---

# Getting started (Windows + PostgreSQL + Postman)

## 1) Prerequisites
- Go **1.20+**
- PostgreSQL **13+**
- Postman

## 2) Create database
Create an empty database in PostgreSQL (pgAdmin or psql):

```sql
CREATE DATABASE wallet_db;
```

## 3) Configure environment
Copy env template:

```powershell
copy .env.example .env
```

Edit `.env`:

```env
APP_PORT=8080
JWT_SECRET=supersecretjwt

DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=wallet_db
DB_SSLMODE=disable

# Worker polling interval
TRANSFER_POLL_EVERY=1s
```

## 4) Run the server

```powershell
go mod tidy
go run .\cmd\api
```

Server will run on:
- `http://localhost:8080`

> Migrations are executed automatically on startup.

---

# Testing with Postman

This repo includes:
- `postman/Wallet-API.postman_collection.json`
- `postman/Wallet-API.postman_environment.json`

## 1) Import
Postman → **Import** → select both JSON files.

## 2) Run flow
1. **Register**
2. **Login (set token)** → automatically stores JWT into environment variable `token`
3. **Topup**, **Pay**, **Transactions Report**, **Update Profile**

## Transfer (async)
- Register a **second** user to obtain their `user_id`.
- Put it into environment variable `target_user_id`.
- Run **Transfer (Async)**.

Expected behavior:
- Response returns a transfer with `PENDING` (or equivalent).
- Within ~1 second, the worker processes it and the receiver is credited.

---

# Background worker (how to verify)

The transfer worker starts automatically when the app runs:
- Code: `internal/worker/transfer_worker.go`
- Started from: `cmd/api/main.go` (goroutine)

How to verify it works:
1. Run `/transfer` in Postman.
2. Watch logs in the console (worker will process pending transfers).
3. Check DB (optional): transfer status changes from `PENDING` → `SUCCESS`.

---

# Design decisions (interview-ready)

## Why async transfer?
- Keeps HTTP request fast and non-blocking.
- Closer to real-world payment systems: transfer can be retried safely.
- Lets worker handle eventual consistency and operational concerns.

## Concurrency / safety
- Balance operations use a DB transaction + row locking to prevent:
  - double spending
  - race conditions under concurrent requests

## Security
- PIN stored as bcrypt hash.
- JWT required for all non-auth endpoints.

---

# Notes & limitations
- `example_data.sql` is provided for **structure/demo only**. For valid login, create users via `/register` so the PIN hash is correct.
- For production hardening: add request idempotency keys, structured logging, metrics, and a dead-letter state for failed transfers.

---

# License
MIT
