<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset=".github/assets/banner-dark.svg">
    <img src=".github/assets/banner-light.svg" alt="DGSMgt — Manage Docker game servers and stream their logs." width="100%">
  </picture>
</div>

# DGSMgt (Docker Game Server Management)

**Manage Docker game servers, stream their logs and schedule restarts.**

Use the [GHCR Compose quick start](#quick-start) to run the published panel; use [local development](#development) when changing the source.

## Features

- **Lightweight UI/UX**: Clean, glassmorphism-inspired design using pure CSS and Vanilla JavaScript.
- **No Dependencies**: No complex frontend build steps, no node_modules, no external CDNs.
- **Docker Integration**: Direct integration with Docker Engine API for container management.
- **RBAC (Role-Based Access Control)**:
  - **Admins**: Full control over users, servers, and assignments.
  - **Users**: Access only to assigned servers with specific permissions (Start, Stop, Restart, View Logs).
- **Real-time Monitoring**: Live log streaming via WebSockets.
- **Scheduled Restarts**: Per-server automated restart schedule using standard 5-field cron syntax (`cron_schedule`).
- **Secure**: JWT-based authentication with bcrypt password hashing.
- **CI/CD**: Fully automated pipeline with GitHub Actions:
  - **Linting**: Golangci-lint for code quality.
  - **Security**: Gosec for automated security scanning.
  - **Testing**: Automated unit tests on every push.
  - **Auto-deployment**: Automated Docker image builds pushed to GitHub Container Registry (GHCR).

## Tech Stack

- **Backend**: the Go version from [go.mod](go.mod)
- **Frontend**: Plain HTML5, CSS3, Vanilla JavaScript (ES6+)
- **Security**: Gosec, golangci-lint, JWT
- **Database**: SQLite (via GORM)
- **Container Engine**: Docker Engine API
- **Deployment**: GitHub Actions, GHCR, Docker

## Quick start

Install Docker Engine and Compose v2 on a trusted Linux host, then use the checked-in [GHCR Compose example](docker-compose.ghcr.example.yml):

```sh
git clone https://github.com/arumes31/dgsmgt.git && cd dgsmgt
docker compose -f docker-compose.ghcr.example.yml up -d
docker compose -f docker-compose.ghcr.example.yml logs --tail=80 dgsmgt
```

Open `http://127.0.0.1:8080`. If you did not set `ADMIN_PASSWORD`, read the initial password from the host-only logs and change it at first login. The host Docker socket is privileged; keep the loopback bind and use a TLS reverse proxy for remote access.

| Verified image alias | Meaning | Linux platforms verified |
| --- | --- | --- |
| `latest`, `main` | Both are moving aliases, not production pins | `amd64` |

For repeatable deployments, record the digest printed by `docker buildx imagetools inspect ghcr.io/arumes31/dgsmgt:latest` and pin that digest in the Compose file. Do not assume a native ARM64 image is available.

<details>
<summary>Docker run without Compose</summary>

```sh
docker run -d --name dgsmgt --restart unless-stopped \
  -p 127.0.0.1:8080:8080 \
  -v dgsmgt_data:/app/data \
  -v /var/run/docker.sock:/var/run/docker.sock \
  -e DATABASE_URL=/app/data/dgsmgt.db -e ADMIN_USER=admin \
  ghcr.io/arumes31/dgsmgt:latest
docker logs --tail=80 dgsmgt
```

Use a distinct volume name for an isolated experiment. For an existing installation, back up the SQLite volume before upgrading and keep the previous image digest available.

</details>

## Development

### Prerequisites

- the Go version from [go.mod](go.mod)
- Docker Engine (running and accessible via local socket)

### Development Setup

1. **Clone the repository**
2. **Run the server**:
   ```bash
   go run cmd/server/main.go
   ```
   On first start an admin user is created. Set `ADMIN_USER` / `ADMIN_PASSWORD` (min. 8 characters) beforehand, or leave
   `ADMIN_PASSWORD` empty to get a random password that is printed once in the log and must be changed at first login.
   Demo data for development can be created with `go run ./cmd/seed -dev` (writes a random demo-user password to `seed_credentials.txt` in the working directory).
3. **Access the portal**:
   Open `http://localhost:8080` in your browser.

### Build

1. **Build Backend**:
   ```bash
   go build -o dgsmgt ./cmd/server/main.go
   ```

## Configuration

Environment variables:
- `PORT`: HTTP port to listen on (default: `8080`)
- `DEBUG`: Set to `true` to enable verbose development logging
- `DATABASE_URL`: Path to SQLite DB (default: `dgsmgt.db`)
- `JWT_SECRET`: Secret for JWT signing, at least 32 bytes. Known placeholder values are rejected and the server refuses
  to start. If unset, a random secret is generated and stored in `jwt_secret` next to the database (or `JWT_SECRET_FILE`).
- `JWT_SECRET_FILE`: Path to a file containing the JWT secret (useful with Docker secrets / mounted secret files)
- `DOCKER_HOST`: Custom Docker daemon socket/URL (default: `unix:///var/run/docker.sock`)
- `ADMIN_USER`: Initial admin username (default: `admin`)
- `ADMIN_PASSWORD`: Initial admin password (min. 8 characters, only used when the database has no users). If unset, a
  random password is generated, printed once in the log, and must be changed at first login.
  Admin accounts that still use a known default password from earlier releases are disabled at startup: their
  password is replaced with `ADMIN_PASSWORD` (if set and strong) or a random one-time password printed once in the
  log, and must be changed at the next login.
- `TRUST_PROXY`: Set to `true` if behind a reverse proxy
- `TRUSTED_PROXIES`: Comma-separated CIDRs of proxies whose `X-Forwarded-For` / `CF-Connecting-IP` headers are trusted
  when `TRUST_PROXY=true` (default: loopback and private ranges; add the Cloudflare ranges when using Cloudflare)
- `ALLOWED_ORIGINS`: Comma-separated extra origins allowed for CORS and WebSockets (default: same origin only)
- `ALLOWED_BIND_ROOT`: Dedicated host directory under which bind mounts may be used for created containers. Empty
  (default) allows named volumes only. The directory must also be mounted into the panel container at the **same
  path** (e.g. `-v /srv/games:/srv/games`) so that bind sources, including symlinks, can be resolved and verified
  before they are handed to Docker; the panel refuses to start otherwise. Roots that are, contain or lie inside
  `/run`, `/var/run`, `/var/lib/docker`, `/var/lib/containerd`, `/proc`, `/sys` or `/dev` are rejected, and
  `*.sock` paths and `/` can never be mounted.
  Bind sources are re-verified right before the container is created, but Docker resolves them again on every
  start: do not give workloads write access to the bind root itself (mount per-server subdirectories instead), or a
  workload could later replace a directory with a symlink that Docker follows.
- `ALLOWED_IMAGE_PREFIXES`: Comma-separated image prefixes allowed for created containers, e.g.
  `docker.io/library/,ghcr.io/myorg/` (default: any image)
- `BIND_ADDR` (docker compose only): host address of the published port (default: `127.0.0.1`)

## Security Notes

- Panel admins can create containers through the Docker socket, so treat admin accounts as highly privileged.
- The panel speaks plain HTTP. Run it behind a reverse proxy that terminates TLS (and sets HSTS), e.g. Caddy, Traefik
  or nginx; the compose files only publish the port on `127.0.0.1` by default.
- Admins that still use a default password from earlier releases are forced to change it at their next login.

## License

MIT
