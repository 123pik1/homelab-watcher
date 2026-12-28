FROM golang:1.27-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . /app/
# CGO_ENABLED - static binary
# GOOS - compile for what system
RUN CGO_ENABLED=0 GOOS=linux go build -o homelab-watcher .

FROM gcr.io/distroless/static-debian12:nonroot AS runner
WORKDIR /app
COPY --from=builder /app/homelab-watcher .
ENTRYPOINT ["/app/homelab-watcher"]

