# Wallet REST API (Golang)

Backend REST API untuk sistem wallet sederhana menggunakan **Golang**, **Gin**, **GORM**, **PostgreSQL**, dan **Docker Compose**.

## Features
- Register & Login (JWT)
- Top Up Balance
- Pay Transaction
- Transfer Balance (**Asynchronous / Background Worker**)
- Transaction History
- Update Profile

---

## Tech Stack
- Golang 1.20+
- Gin Framework
- GORM
- PostgreSQL (Docker)
- JWT Authentication
- Docker & Docker Compose

---

## Project Structure
```
.
├── cmd/api/main.go
├── config/
├── internal/
│   ├── handler
│   ├── service
│   ├── repository
│   └── worker
├── migrations/
├── models/
├── postman/
│   └── Onick-Wallet-API.postman_collection.json
├── docker-compose.yml
├── Dockerfile
├── .env.example
└── README.md
```

---

## Prerequisites
- Docker Desktop
- Docker Compose
- Postman (for API testing)

PostgreSQL **tidak perlu di-install di local machine**  
Database berjalan **di dalam Docker container**

---

## Environment Configuration

Copy file environment:
```bash
cp .env.example .env
```

Isi `.env` **(JANGAN DIUBAH JIKA PAKAI DOCKER)**:
```env
HTTP_ADDR=:8080

DB_DRIVER=postgres
DB_DSN=postgres://wallet:wallet@db:5432/wallet?sslmode=disable

JWT_SECRET=change-me
ACCESS_TOKEN_TTL=15m
REFRESH_TOKEN_TTL=168h

TRANSFER_POLL_EVERY=2s
TRANSFER_BATCH_SIZE=20
MIGRATIONS_PATH=migrations
```

`db` adalah **service name** database di `docker-compose.yml`

---

## Database Configuration
Database dikonfigurasi di `docker-compose.yml`:

- User: `wallet`
- Password: `wallet`
- Database: `wallet`

Database akan otomatis dibuat saat container pertama kali dijalankan.

---

## Run Application (FROM SCRATCH)

Dari root project:

```bash
docker compose down -v
docker compose up --build
```

Service yang berjalan:
- API: http://localhost:8080
- PostgreSQL: container `db`

Cek status container:
```bash
docker compose ps
```

---

## Verify Database
Masuk ke container database:
```bash
docker compose exec db psql -U wallet -d wallet
```

Test query:
```sql
select 1;
```

---

## API Testing (Postman)

Import file berikut ke Postman:
```
postman/Wallet-API.postman_collection.json
```

### Environment Variables
| Key | Value |
|-----|------|
| base_url | http://localhost:8080 |
| token | (empty) |
| target_user_id | (empty) |

---

## API Test Flow (WAJIB URUT)
1. Register
2. Login (JWT otomatis disimpan ke environment `token`)
3. Topup
4. Pay
5. Register user kedua → simpan `user_id` ke `target_user_id`
6. Transfer (Async) → status awal `PENDING`
7. Tunggu 1–2 detik
8. Transactions Report → status `SUCCESS`

---

## Asynchronous Transfer Worker
Transfer saldo diproses oleh **background worker**:
- `/transfer` hanya melakukan debit saldo pengirim
- Worker akan credit saldo penerima & update status menjadi `SUCCESS`

Worker dijalankan otomatis saat aplikasi start.

---

## Common Issues

### lookup db: no such host
Aplikasi dijalankan tanpa Docker.  
Gunakan:
```bash
docker compose up
```

### password authentication failed
Credential DB tidak sinkron / volume lama.  
Solusi:
```bash
docker compose down -v
docker compose up --build
```

---

## Notes
- Project ini **Docker-only**
- Jangan jalankan `go run` langsung di host
- Semua konfigurasi database mengikuti `docker-compose.yml`

---

## License
MIT
