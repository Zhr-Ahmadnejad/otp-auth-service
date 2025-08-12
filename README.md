# OTP Auth Service

A backend service in Go for OTP-based login/registration with JWT authentication, rate limiting, and user management.

## Features
- OTP login & registration
- Rate limiting (max 3 OTPs / 10 min per phone)
- JWT authentication
- User management with pagination & search
- PostgreSQL + Redis
- Swagger API docs (pre-bundled minimal docs; you can regenerate with swag)

## Quickstart (Docker)
```bash
docker-compose up --build
# App: http://localhost:8080
# Swagger: http://localhost:8080/swagger/index.html
```
OTP will be printed to the app logs/console.

## Local Run
1. Start Postgres & Redis (or use docker-compose).
2. Copy env example: `cp .env.example .env` (optional if using docker-compose envs)
3. Run the app:
```bash
go run main.go
```

## API
- Request OTP: `POST /auth/request-otp` `{ "phone": "+123456789" }`
- Verify OTP: `POST /auth/verify-otp` `{ "phone": "+123456789", "otp": "123456" }` → returns `{ token }`
- List Users: `GET /users?search=+123&page=1&limit=10` (Bearer token required)
- Get User: `GET /users/{id}` (Bearer token required)

## Regenerate Swagger (optional)
```bash
go install github.com/swaggo/swag/cmd/swag@latest
swag init -g main.go
```
