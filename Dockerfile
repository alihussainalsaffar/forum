FROM golang:1-bookworm AS builder

# Install build tools for CGO (required by github.com/mattn/go-sqlite3)
RUN apt-get update \
    && apt-get install -y --no-install-recommends \
       build-essential ca-certificates \
    && rm -rf /var/lib/apt/lists/*

ENV CGO_ENABLED=1 \
    GOOS=linux \
    GOARCH=amd64 \
    GOTOOLCHAIN=auto

WORKDIR /src

# Cache dependencies 
COPY go.mod go.sum ./
RUN go mod download

# Copy code
COPY . .

# Build the binary
RUN go build -v -o /app/forum .

# minimal runtime image
FROM debian:bookworm-slim AS runtime
RUN apt-get update \
    && apt-get install -y --no-install-recommends \
       ca-certificates \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app
RUN groupadd -r app && useradd -r -g app app

# Copy binary and required runtime assets
COPY --from=builder /app/forum /app/forum
COPY --from=builder /src/templates /app/templates
COPY --from=builder /src/static /app/static
COPY --from=builder /src/sql /app/sql

# app can create forum.db in /app
RUN chown -R app:app /app

USER app

EXPOSE 8080

ENTRYPOINT ["/app/forum"]
