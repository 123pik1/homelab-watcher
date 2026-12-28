# homelab-watch

A lightweight HTTP endpoint monitor for homelab services, written in Go.
It performs regular health checks and sends Discord notifications when an
endpoint changes state.

## Behavior

- Checks all configured endpoints concurrently.
- Accepts a response only when its HTTP status matches the configured value.
- Applies a separate timeout to each endpoint.
- Reports only state changes:
  - working to failed
  - failed to working
- Sends report payloads to Discord as JSON.
- Writes structured JSON logs to stdout.
- Stops on `SIGINT` or `SIGTERM`.

## Configuration

Create a YAML file with one or more endpoints:

```yaml
endpoints:
  - name: gitea
    url: https://git.example.com/
    status: 200
    timeout: 500ms

  - name: dashboard
    url: http://192.168.1.20:3000/api/health
    status: 200
    timeout: 2s
```

Each endpoint requires `name`, `url`, `status`, and `timeout`.
Duration values use Go duration syntax, such as `500ms`, `2s`, or `1m`.

Configure the application with environment variables:

| Variable | Description | Example |
| --- | --- | --- |
| `DISCORD_WEBHOOK` | Discord webhook URL | `https://discord.com/api/webhooks/...` |
| `CONFIG_FILE_NAME` | Path to the YAML configuration | `./config.yaml` |
| `TIME_BETWEEN_CHECKS` | Time between check cycles; defaults to `10m` | `30s` |

```dotenv
DISCORD_WEBHOOK=https://discord.com/api/webhooks/...
CONFIG_FILE_NAME=config.yaml
TIME_BETWEEN_CHECKS=30s
```

The `.env` file is ignored by Git. Keep webhook URLs out of source control.

## Docker Compose

```bash
cp .env.example .env
# Set DISCORD_WEBHOOK in .env
docker compose up -d --build
```

The Compose configuration:

- mounts `config.yaml` at `/app/config.yaml` as read-only,
- sets `CONFIG_FILE_NAME=/app/config.yaml`,
- restarts the container unless it is explicitly stopped.

View logs:

```bash
docker compose logs -f homelab-watch
```

Stop the service:

```bash
docker compose down
```

## Local execution

The Go version is defined in `go.mod`.

```bash
cp .env.example .env
set -a && source .env && set +a
go run . config.yaml
```

The configuration file and webhook can also be supplied as positional
arguments:

```bash
go run . config.yaml "https://discord.com/api/webhooks/..."
```

Arguments take precedence over environment variables:

1. first argument: configuration file path,
2. second argument: Discord webhook URL.

Display help:

```bash
go run . -h
```

## Tests

```bash
go test -race ./...
```
