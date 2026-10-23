# Personal Research Meeting Portal

A lightweight portal for managing research discussions, notes, and resources with your lecturer.

## Quick Start

### Run locally (Go required)
```bash
go mod tidy
APP_PASSWORD=yourpassword go run .
# Open http://localhost:8080
```

### Run with Docker
```bash
cp .env.example .env
# Edit .env — set APP_PASSWORD and SESSION_SECRET
docker compose up -d
# Open http://localhost:8080
```

## Environment Variables

| Variable | Default | Description |
|---|---|---|
| `APP_PASSWORD` | *(required)* | The shared login password |
| `SESSION_SECRET` | *(required)* | 32+ char random string for cookie signing |
| `DB_PATH` | `/data/portal.db` | SQLite file location |
| `PORT` | `8080` | HTTP listen port |

## Pages

| URL | Page |
|---|---|
| `/` | Dashboard |
| `/notes` | Notes (search, create, edit) |
| `/meetings` | Meeting records |
| `/resources` | Links & documents library |

## Deployment

The app is a single binary + static files. Mount `/data` as a persistent volume for the SQLite database and backups.

```
HTTPS reverse proxy (nginx / Caddy)
      ↓
Docker container (research-portal:8080)
      ↓
./data/portal.db  ← persistent volume
```

Use **Argon2id/bcrypt** — password is hashed at startup from `APP_PASSWORD`. Change the password by updating the env variable and restarting.
