# eLogika

**eLogika** is an e-learning system developed at **VŠB-TUO** for managing courses, tests, activities, and student progress. It provides a modern web interface for students, tutors, and administrators, backed by a robust Go API.

---

## Overview

The platform supports:

- **Course Management** – Organize courses, chapters, classes, and course items.
- **Tests & Activities** – Create and manage tests with various question types, auto-evaluation, and activity tracking.
- **User Roles** – Student, tutor, and admin views with granular permissions.
- **Notifications** – Email and Firebase push notifications.
- **File Handling** – Uploads, exports, and PDF generation.
- **INBUS Integration** – Synchronization with the VŠB-TUO academic system.

---

## Repository Structure

```
.
├── backend/          # Go REST API (Gin, GORM, SQL Server)
├── frontend/         # SvelteKit web application
├── datamigrator/     # Data migration tooling
├── updater/          # Auto-updater utility
├── docker-compose.yml# Docker services (SQL Server)
└── LICENSE           # Apache 2.0
```

| Directory                         | Description                                                                  |
| --------------------------------- | ---------------------------------------------------------------------------- |
| [`backend/`](backend/README.md)   | Go backend API with Swagger docs, JWT auth, cron jobs, and INBUS integration |
| [`frontend/`](frontend/README.md) | SvelteKit frontend with TipTap editor, Tailwind CSS, and Paraglide i18n      |
| `datamigrator/`                   | Standalone Go tool for migrating legacy data                                 |
| `updater/`                        | Windows updater executable for deployment                                    |

---

## Quick Start

### 1. Start the Database

```bash
docker compose up -d sqlserver
```

### 2. Run the Backend

```bash
cd backend
cp .env.example .env   # Edit with your secrets
make docs              # Generate Swagger documentation
make run
```

> See [`backend/README.md`](backend/README.md) for detailed backend setup.

### 3. Run the Frontend

```bash
cd frontend
pnpm install
pnpm dev
```

> See [`frontend/README.md`](frontend/README.md) for detailed frontend setup.

---

## Tech Stack

| Layer        | Technology                                            |
| ------------ | ----------------------------------------------------- |
| **Backend**  | Go 1.25, Gin, GORM, SQL Server, Firebase, Swagger     |
| **Frontend** | SvelteKit 2, Svelte 5, TypeScript, Tailwind CSS, Vite |

---
