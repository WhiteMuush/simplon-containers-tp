# Build
FROM golang:1.26.4-alpine AS builder

WORKDIR /src

# Dependencies first: this layer stays cached as long as go.mod and go.sum
# do not change, so editing the source does not trigger a re-download.
COPY go.mod go.sum ./

RUN go mod download

COPY main.go handlers.go ./

# Static binary: it carries everything it needs and runs on any base image.
RUN CGO_ENABLED=0 go build -o /out/app .

# Runtime
FROM alpine:3.21 AS runtime

# -D no password prompt, -H no home directory: the app writes nothing to disk.
RUN adduser -D -H mon-app

COPY --from=builder /out/app /usr/local/bin/app

USER mon-app

EXPOSE 8080

HEALTHCHECK --interval=15s --timeout=3s --start-period=10s --retries=3 \
    CMD wget -qO- http://127.0.0.1:8080/healthz || exit 1

ENTRYPOINT ["app"]
