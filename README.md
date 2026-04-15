<h1 align="center">
  <br />
  SetScript
  <br />
</h1>

<p align="center">
  A lightweight, self-hosted Git platform — your own GitHub, built from scratch.
</p>

<p align="center">
  <a href="#"><img alt="Go Version" src="https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat-square&logo=go" /></a>
  &nbsp;
  <a href="#"><img alt="Next.js" src="https://img.shields.io/badge/Next.js-16-black?style=flat-square&logo=next.js" /></a>
  &nbsp;
  <a href="#"><img alt="PostgreSQL" src="https://img.shields.io/badge/PostgreSQL-16-4169E1?style=flat-square&logo=postgresql&logoColor=white" /></a>
  &nbsp;
  <a href="#"><img alt="License" src="https://img.shields.io/github/license/parsherr/http-git-remote-server?style=flat-square" /></a>
  &nbsp;
  <a href="#"><img alt="Stars" src="https://img.shields.io/github/stars/parsherr/http-git-remote-server?style=flat-square&color=yellow" /></a>
</p>
<img width="2816" height="1536" alt="Gemini_Generated_Image_g015eog015eog015" src="https://github.com/user-attachments/assets/bbedb1a4-8dda-4c45-b09d-9e8165bf216f" />

<hr />

<h4 align="center">
  <a href="#-features"><strong>Features</strong></a> &nbsp;·&nbsp;
  <a href="#-quick-start"><strong>Quick Start</strong></a> &nbsp;·&nbsp;
  <a href="#-architecture"><strong>Architecture</strong></a> &nbsp;·&nbsp;
  <a href="#-api-reference"><strong>API Reference</strong></a> &nbsp;·&nbsp;
  <a href="#-contributing"><strong>Contributing</strong></a>
</h4>

<hr />

> [!TIP]
> SetScript is a perfect foundation for building your own Git hosting platform. Fork it, extend it, and make it yours.

SetScript is an open-source, self-hosted Git platform written in **Go** (backend) and **TypeScript / Next.js** (frontend). It implements the Git Smart HTTP protocol natively, giving you real `git clone`, `git push`, and `git pull` over HTTP — no third-party Git server required.

Think of it as the lean, hackable alternative to GitHub, GitLab, or Gitea — built from first principles, easy to read, and easy to extend.

---

## ✨ Features

- **Full Git Smart HTTP** — clone, push, and pull repositories over HTTP using the standard Git protocol
- **Repository management** — create, browse, and delete public or private repositories
- **File browser** — navigate directory trees and view file contents at any branch or commit
- **Commit history** — paginated commit log with full diff viewer per commit
- **Branch support** — list and switch between branches across the entire UI
- **README rendering** — automatic Markdown rendering with GitHub Flavored Markdown support
- **Star system** — star repositories and track stargazers
- **User profiles** — public profile pages listing a user's repositories
- **JWT authentication** — stateless auth with 24-hour tokens, bcrypt password hashing
- **Docker ready** — multi-stage Dockerfile and `docker-compose.yml` included

---

## Tech Stack

| Layer | Technology |
|-------|------------|
| Backend | Go, Chi router, go-git |
| Frontend | Next.js 16, React 19, Tailwind CSS v4 |
| Database | PostgreSQL 16 (pgx driver) |
| Auth | JWT (HS256) + bcrypt |
| Git Protocol | Git Smart HTTP (upload-pack / receive-pack) |
| Containerization | Docker, Docker Compose |

---

## Quick Start

### Prerequisites

- Go 1.21+
- Node.js 20+
- Docker & Docker Compose (for PostgreSQL)

### 1. Clone the repository

```bash
git clone https://github.com/parsherr/setscript-v3.git
cd setscript-v3
```

### 2. Start the database

```bash
cd backend
make db-up
```

### 3. Configure the backend

```bash
cp .env.example .env
```

Edit `.env`:

```env
PORT=3000
DATABASE_URL=postgres://setscript:setscript@localhost:5432/setscript?sslmode=disable
JWT_SECRET=change-me-to-a-random-64-char-string
STORAGE_PATH=./data/repos
CORS_ORIGIN=http://localhost:3001
```

### 4. Configure the frontend

```bash
cd ../frontend
cp .env.local.example .env.local
```

```env
NEXT_PUBLIC_API_URL=http://localhost:3000
```

### 5. Run everything

From the `backend/` directory:

```bash
make dev
```

This starts both the Go backend (`:3000`) and the Next.js frontend (`:3001`) concurrently.

Open [http://localhost:3001](http://localhost:3001) in your browser.

---

## Docker Deployment

Build and run the backend as a container:

```bash
cd backend
docker build -t setscript .
docker-compose up -d
```

The backend exposes port `3000`. Point your reverse proxy (nginx, Caddy, etc.) at it and serve the Next.js frontend separately or export it as a static build.

---

## Architecture

```
setscript-v3/
├── backend/
│   ├── cmd/server/          # Entry point — wires everything together
│   ├── internal/
│   │   ├── config/          # Env-based configuration
│   │   ├── database/        # PostgreSQL connection pool + migrations
│   │   ├── gitops/          # Git Smart HTTP protocol & git operations
│   │   ├── handler/         # HTTP handlers (thin layer over services)
│   │   ├── middleware/       # JWT auth, CORS, logging, panic recovery
│   │   ├── models/          # Request/response structs
│   │   ├── repository/      # Data access layer (SQL queries)
│   │   ├── router/          # Route definitions
│   │   ├── service/         # Business logic
│   │   └── util/            # JWT helpers, validation, response writers
│   ├── migrations/          # SQL migration files
│   └── data/repos/          # Bare Git repository storage
│
└── frontend/
    └── src/
        ├── app/             # Next.js App Router pages
        ├── components/      # Reusable UI components
        ├── contexts/        # AuthContext (JWT + localStorage)
        ├── lib/api/         # Typed API client modules
        └── types/           # Shared TypeScript interfaces
```

### How Git operations work

SetScript implements the [Git Smart HTTP protocol](https://git-scm.com/docs/http-backend) directly in Go. When you run `git clone http://localhost:3000/alice/my-repo.git`:

```
git clone http://localhost:3000/alice/my-repo.git
        ↓
GET /alice/my-repo.git/info/refs?service=git-upload-pack
        ↓   Backend advertises available refs
POST /alice/my-repo.git/git-upload-pack
        ↓   Backend streams a packfile to the client
Repository cloned successfully
```

Push follows the same pattern via `git-receive-pack`. No shell exec, no `git` binary on the server — everything runs through the `go-git` library.

---

## API Reference

### Authentication

| Method | Endpoint | Description |
|--------|----------|-------------|
| `POST` | `/api/auth/register` | Register a new user |
| `POST` | `/api/auth/login` | Login and receive a JWT |

### Users

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/api/users/:username` | Get user profile |
| `GET` | `/api/users/:username/repos` | List a user's repositories |

### Repositories

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| `POST` | `/api/repos` | Required | Create a repository |
| `GET` | `/api/repos/:owner/:repo` | Optional | Get repository details |
| `DELETE` | `/api/repos/:owner/:repo` | Required | Delete a repository |

### Git Content

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/api/repos/:owner/:repo/tree/:ref/*path` | Browse directory tree |
| `GET` | `/api/repos/:owner/:repo/blob/:ref/*path` | View file contents |
| `GET` | `/api/repos/:owner/:repo/raw/:ref/*path` | Download raw file |
| `GET` | `/api/repos/:owner/:repo/commits/:ref` | Paginated commit log |
| `GET` | `/api/repos/:owner/:repo/commits/:ref/sha/:sha` | Single commit with diff |
| `GET` | `/api/repos/:owner/:repo/branches` | List branches |

### Stars

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| `PUT` | `/api/repos/:owner/:repo/star` | Required | Star a repository |
| `DELETE` | `/api/repos/:owner/:repo/star` | Required | Unstar a repository |
| `GET` | `/api/repos/:owner/:repo/star` | Optional | Check star status |
| `GET` | `/api/repos/:owner/:repo/stargazers` | — | Get star count |

### Git Smart HTTP

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/:owner/:repo.git/info/refs` | Ref advertisement |
| `POST` | `/:owner/:repo.git/git-upload-pack` | Clone / fetch |
| `POST` | `/:owner/:repo.git/git-receive-pack` | Push |

---

## Database Schema

SetScript uses four core tables:

```sql
users          -- accounts, profile fields, bcrypt password hash
repositories   -- repo metadata, owner FK, visibility flag
stars          -- user_id + repo_id composite PK
ssh_keys       -- public key storage (scaffolded, ready to extend)
```

Migrations run automatically on server start via the built-in migration runner.

---

## Validation Rules

| Field | Rule |
|-------|------|
| Username | 1–39 chars, alphanumeric + hyphens |
| Email | Valid format, max 255 chars |
| Password | 8–128 chars |
| Repository name | 1–100 chars, lowercase, alphanumeric + hyphens |

---

## Makefile Commands

From the `backend/` directory:

```bash
make run        # Run the server
make build      # Compile to ./bin/setscript
make dev        # Run backend + frontend concurrently
make test       # Run test suite
make db-up      # Start PostgreSQL via Docker Compose
make db-down    # Stop PostgreSQL
make migrate    # Run migrations only
make clean      # Remove build artifacts
```

---

## Roadmap

- [ ] SSH key authentication for git push/pull
- [ ] Issues and pull request system
- [ ] Organization / team support
- [ ] Webhook delivery on push events
- [ ] Rate limiting and abuse protection
- [ ] Email notifications
- [ ] Repository forking
- [ ] Release / tag management

---

## Contributing

Contributions are welcome. To get started:

1. Fork this repository
2. Create a branch: `git checkout -b feat/my-feature`
3. Make your changes and commit: `git commit -m 'feat: add my feature'`
4. Push to your fork: `git push origin feat/my-feature`
5. Open a pull request

Please keep pull requests focused and atomic. If you're planning a large change, open an issue first to discuss the approach.

---

## License

SetScript is open-source software licensed under the [MIT License](./LICENSE).

---

<p align="center">
  Built with Go + Next.js &nbsp;·&nbsp; Inspired by GitHub, GitLab, and Gitea
</p>
