# Backend

Go backend for the legal case management system.

## Stack

- Go
- Gin
- GORM
- PostgreSQL
- JSON structured logs

## Local Environment

Copy the root environment example before running with Docker Compose:

```bash
cp ../.env.example ../.env
```

When using Docker from WSL, make sure the current WSL user can access the Docker socket:

```bash
sudo usermod -aG docker $USER
```

Then restart WSL:

```powershell
wsl --shutdown
```

## Endpoints

```text
GET /healthz
GET /readyz
GET /api/healthz
GET /api/readyz
POST /api/auth/login
GET /api/auth/me
```

Default admin account (auto-seeded on first startup):

```text
email: admin@example.com
password: Admin123456
```

Business APIs are under `/api` and require `Authorization: Bearer <token>` unless noted otherwise.

`/healthz` checks whether the HTTP service is alive.

`/readyz` checks database connectivity and upload directory writability.

## Notes

The local machine used to scaffold this project did not have Go installed, so dependency resolution and compilation should be verified after Go is available or through Docker.

## Commands

```bash
make tidy
make test
make run
```

Docker validation from the repository root:

```bash
docker compose config
docker compose build backend
```

If Docker is only available inside WSL and the current WSL user is not in the `docker` group, validation can be run as root:

```powershell
wsl -u root bash -lc "cd /mnt/d/space/lawer && docker compose config"
wsl -u root bash -lc "cd /mnt/d/space/lawer && docker compose build backend"
```

If Docker reports `network is unreachable` while pulling base images, fix WSL/Docker networking first, then rerun the build.
