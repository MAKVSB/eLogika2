# eLogika Backend

Backend API for **eLogika** — an e-learning system developed at VŠB-TUO. Built with Go and the Gin web framework, it provides RESTful endpoints for course management, tests, user authentication, notifications, and more.

---

## Table of Contents

- [Tech Stack](#tech-stack)
- [Project Structure](#project-structure)
- [Prerequisites](#prerequisites)
- [Getting Started](#getting-started)
  - [Environment Variables](#environment-variables)
  - [Database](#database)
  - [Firebase](#firebase)
  - [SSL Certificates](#ssl-certificates)
- [Running the Application](#running-the-application)
- [Makefile Commands](#makefile-commands)
- [API Documentation (Swagger)](#api-documentation-swagger)
- [Authentication](#authentication)
- [Background Jobs](#background-jobs)

---

## Tech Stack

| Technology           | Purpose                                |
| -------------------- | -------------------------------------- |
| **Go 1.25**          | Programming language                   |
| **Gin**              | HTTP web framework                     |
| **GORM**             | ORM for database operations            |
| **SQL Server**       | Primary database                       |
| **Swagger (swaggo)** | API documentation                      |
| **Firebase**         | Push notifications & external services |
| **JWT**              | Authentication tokens                  |
| **INBUS**            | VŠB-TUO academic system integration    |

---

## Project Structure

```
backend/
├── app/                  # Application container & dependency injection
│   └── app.go
├── assets/               # Static assets (PDFs, fonts)
├── auth/                 # Authentication claims & helpers
├── docs/                 # Generated Swagger documentation
├── initializers/         # App, database & Firebase initialization
│   ├── loadEnvVariables.go
│   ├── database.go
│   └── firebase.go
├── middlewares/          # HTTP middlewares
│   ├── authMiddleware.go
│   ├── accessLogMiddleware.go
│   └── customRecoveryMiddleware.go
├── models/               # GORM data models
├── modules/              # Feature modules (routes, handlers, DTOs)
│   ├── activities/
│   ├── announcements/
│   ├── auth/             # Login, refresh, logout, push tokens
│   ├── autobonus/
│   ├── categories/
│   ├── chapters/
│   ├── classes/
│   ├── common/           # Shared types & enums
│   ├── course_items/
│   ├── course_item_terms/
│   ├── courses/
│   ├── emails/
│   ├── export/
│   ├── files/
│   ├── maintenance/
│   ├── print/
│   ├── questions/
│   ├── recognizer/
│   ├── support/
│   ├── templates/
│   ├── tests/
│   └── users/
├── repositories/         # Data access layer
├── services/             # Business logic layer
├── tools/                # CLI utilities
│   ├── migrate/          # Database migrations
│   ├── typescriptify/    # Generate TypeScript types from Go structs
│   └── vocabulary/       # Vocabulary / LaTeX tooling
├── utils/                # Helper utilities
├── main.go               # Application entry point
├── makefile              # Common development tasks
└── .env                  # Environment configuration
```

---

## Prerequisites

- [Go 1.25+](https://go.dev/dl/)
- [Docker & Docker Compose](https://docs.docker.com/get-docker/) (for SQL Server)
- (Optional) [Air](https://github.com/air-verse/air) for hot-reload development
- (Optional) `golangci-lint` for linting
- Firebase service account key file (`serviceAccountKey.json` or `service-account.json`)

---

## Getting Started

### 1. Clone & Enter the Backend Directory

```bash
cd backend
```

### 2. Environment Variables

Create a `.env` file in the `backend/` directory. Below is an example configuration:

```env
PORT=9000
MODE=dev
PROTOCOL=https
CERTPATH=./localhost
GIN_RELEASE_MODE=false

# Database
DB_URL=[REDACTED]

# JWT Secrets
ACCESS_SECRET=[REDACTED]
ACCESS_LENGTH=10d
REFRESH_SECRET=[REDACTED]
REFRESH_LENGTH=1d
API_SECRET=[REDACTED]
API_LENGTH=40w

ACCESS_TOKEN_REVOKE_SYNC=true

# File uploads
UPLOADS_DESTINATION=./uploads

# INBUS integration (VŠB-TUO academic system)
INBUS_BASE_URL=https://inbus.vsb.cz/
INBUS_CLIENT_ID=[REDACTED]
INBUS_CLIENT_SECRET=[REDACTED]

# SMTP / Email
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USER=your-email@gmail.com
SMTP_PASS=your-app-password
SMTP_FROM=your-email@gmail.com

# Email rate limiting
EMAIL_RPS=2.0
EMAIL_BURST=5
```

> **Note:** Never commit secrets or the `.env` file to version control.

### 3. Database

Start SQL Server via Docker Compose from the **project root**:

```bash
cd ..
docker compose up
```

This launches a SQL Server container on port `1433` with a persistent volume.

### 4. Firebase

Place your Firebase service account key file at:

```
backend/serviceAccountKey.json
```

The app initializes Firebase automatically on startup using this file.

### 5. SSL Certificates

When `PROTOCOL=https`, the server expects certificate files:

- `{CERTPATH}.crt` (e.g., `./localhost.crt`)
- `{CERTPATH}.key` (e.g., `./localhost.key`)

For local development, you can use self-signed certificates or the provided `localhost.crt` / `localhost.key`.

---

## Running the Application

### Standard Run

```bash
make run
```

### Development (Hot Reload)

```bash
make dev
```

### Build Binary

```bash
make build
```

The server will start on the configured `PORT` (default `9000`).

---

## Makefile Commands

| Command           | Description                                     |
| ----------------- | ----------------------------------------------- |
| `make run`        | Run the application                             |
| `make dev`        | Run with hot reload (requires `air`)            |
| `make build`      | Compile the binary (`elogika_core`)             |
| `make test`       | Run all Go tests                                |
| `make lint`       | Run `golangci-lint`                             |
| `make docs`       | **Generate Swagger documentation**              |
| `make typescript` | Generate TypeScript definitions from Go structs |
| `make migrate`    | Run database migrations                         |
| `make seed`       | Seed the database with initial data             |

---

## API Documentation (Swagger)

The project uses [swaggo](https://github.com/swaggo/swag) for OpenAPI documentation.

### Generate Swagger Docs

```bash
make docs
```

This runs:

```bash
swag init --parseInternal --parseDependency
```

### Access Swagger UI

Once the server is running, open:

```
https://localhost:9000/swagger/index.html
```

> Swagger annotations are defined in `main.go` and route handlers across modules.

---

## Authentication

The API uses **JWT-based authentication** with three token types:

| Token             | Purpose                   | Lifespan                        |
| ----------------- | ------------------------- | ------------------------------- |
| **Access Token**  | Authenticate API requests | Configurable (default ~15 min)  |
| **Refresh Token** | Obtain new access tokens  | Configurable (default ~7 days)  |
| **API Token**     | Long-lived service access | Configurable (default ~30 days) |

Protected routes require the header:

```
Authorization: Bearer <access_token>
```

Some endpoints also support role emulation via:

```
X-AS-ROLE: student|tutor|admin
```

---

## Background Jobs

A cron scheduler runs the following periodic tasks:

| Job                 | Interval     | Description                                  |
| ------------------- | ------------ | -------------------------------------------- |
| `ClearTempDir`      | Daily        | Cleans temporary print files                 |
| `ExpireReadyTests`  | Every 5 min  | Expires tests that are ready but not started |
| `FinishActiveTests` | Every 5 min  | Finalizes active tests past their deadline   |
| `SendEmail`         | Every 5 min  | Processes outgoing email queue               |
| `JanitorEmail`      | Every 10 min | Retries failed / stale emails                |
| `SendNotification`  | Every minute | Dispatches push notifications                |

---
