# homelab-watch

A small Go service for monitoring HTTP and HTTPS endpoints in a homelab.
It checks configured services at a regular interval and sends a Discord
message when an endpoint changes state.

## How it works

- Runs endpoint checks in parallel.
- Compares the response status code with the configured status.
- Sends Discord notifications only when an endpoint goes from working to failed
  or from failed to working.
- Writes JSON logs and response timing data to stdout.
- Shuts down cleanly on `SIGINT` or `SIGTERM`.

## Configuration

Endpoints are defined in `config.yaml`:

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

The `timeout` value uses Go duration syntax, for example `500ms`, `2s`, or `1m`.

The application uses the following environment variables:

| Variable | Description | Example |
| --- | --- | --- |
| `DISCORD_WEBHOOK` | Discord webhook URL | `https://discord.com/api/webhooks/...` |
| `CONFIG_FILE_NAME` | Path to the YAML configuration | `./config.yaml` |
| `TIME_BETWEEN_CHECKS` | Interval between check cycles; defaults to `10m` | `30s` |

```dotenv
DISCORD_WEBHOOK=https://discord.com/api/webhooks/...
CONFIG_FILE_NAME=config.yaml
TIME_BETWEEN_CHECKS=30s
```

Keep the webhook secret and do not commit it to the repository.

## Docker Compose

```bash
cp .env.example .env
# Add the Discord webhook to .env
docker compose up -d --build
```

Compose mounts `config.yaml` as a read-only volume and restarts the container
automatically unless it is explicitly stopped.

View logs:

```bash
docker compose logs -f homelab-watch
```

Stop the service:

```bash
docker compose down
```

## Run locally

Use the Go version specified in `go.mod`.

```bash
cp .env.example .env
set -a && source .env && set +a
go run . config.yaml
```

The configuration and webhook can also be passed as positional arguments:

```bash
go run . config.yaml "https://discord.com/api/webhooks/..."
```

Show the short help text:

```bash
go run . -h
```

## Tests

```bash
go test -race ./...
```
