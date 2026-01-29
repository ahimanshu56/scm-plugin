# Build stage
FROM golang:1.21-alpine AS builder

RUN apk add --no-cache git ca-certificates

WORKDIR /build

# Copy go mod files first for better caching
COPY go.mod go.sum* ./
RUN go mod download

# Copy source code
COPY . .

# Build the binary for the target platform
ARG TARGETOS
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build \
    -ldflags="-w -s -X main.version=${VERSION:-dev}" \
    -o /build/create-pr-plugin \
    ./cmd/plugin

# Runtime stage
FROM alpine:3.19

# Install git (required for git operations) and other dependencies
RUN apk add --no-cache ca-certificates tzdata git bash curl jq

# Configure git to trust any directory (for mounted volumes)
RUN git config --global --add safe.directory '*'

WORKDIR /app

# Copy binary from builder
COPY --from=builder /build/create-pr-plugin /app/create-pr-plugin

# Run as root to avoid permission issues with mounted volumes
# The plugin needs to access the git repository and create .netrc in home directory

ENTRYPOINT ["/app/create-pr-plugin"]

