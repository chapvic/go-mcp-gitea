# syntax=docker/dockerfile:1

# Build stage
FROM golang:1.25-alpine AS build

WORKDIR /src

# Copy dependency manifests first for better layer caching.
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source.
COPY . .

# Read version from VERSION file and inject into the binary.
RUN VERSION=$(cat VERSION | tr -d '[:space:]') && \
    CGO_ENABLED=0 GOOS=linux go build \
      -trimpath \
      -ldflags "-s -w -X main.Version=${VERSION}" \
      -o /out/go-mcp-gitea .

# Runtime stage
FROM alpine:3.20

RUN apk add --no-cache ca-certificates

WORKDIR /app

COPY --from=build /out/go-mcp-gitea /app/go-mcp-gitea

# Default config location: /app/go-mcp-gitea.conf (mount it here).
# Default command: HTTP mode on 0.0.0.0:8000.
EXPOSE 8000

ENTRYPOINT ["/app/go-mcp-gitea"]
CMD ["server", "-all", "-p", "8000"]
