# =============================================================================
# Schul-Orga - Production Dockerfile
# =============================================================================
# Multi-stage build with security hardening:
# - Stage 1: Build frontend (Node.js)
# - Stage 2: Build backend (Go with static linking)
# - Stage 3: Minimal runtime image (Alpine with non-root user)
# =============================================================================

# -----------------------------------------------------------------------------
# Stage 1: Build Frontend
# -----------------------------------------------------------------------------
FROM node:26-alpine AS frontend-builder

WORKDIR /app/frontend

# Copy dependency files first (cache layer)
COPY frontend/package.json frontend/pnpm-lock.yaml frontend/pnpm-workspace.yaml ./

# --frozen-lockfile: Ensures reproducible builds by failing if lockfile is out of sync
# Die Fassung von pnpm steht nur in package.json ("packageManager"), hier wird sie gelesen. Ohne
# Angabe käme die neueste, und eine neue Hauptfassung kann den Bau (und damit das Deploy) abbrechen.
RUN npm install -g "$(node -p "require('./package.json').packageManager")" \
    && pnpm install --frozen-lockfile

# Copy source code
COPY frontend .

# Build arguments for frontend configuration
ARG VITE_API_BASE_URL=/api
ENV VITE_API_BASE_URL=$VITE_API_BASE_URL

# Build production bundle
RUN pnpm run build

# -----------------------------------------------------------------------------
# Stage 2: Build Backend (Go)
# -----------------------------------------------------------------------------
FROM golang:1.27.5-alpine AS backend-builder

# Install build dependencies
RUN apk add --no-cache git ca-certificates

WORKDIR /app/backend

# Copy go.mod and go.sum first (cache layer)
COPY backend/go.mod backend/go.sum ./
RUN go mod download && go mod verify

# Copy source code
COPY backend .

# Build static binary with security flags:
# - CGO_ENABLED=0: Static binary (no libc dependency)
# - -ldflags="-s -w": Strip debug info and symbol table
# - -trimpath: Remove file system paths from binary
# - GOOS/GOARCH: Target Linux AMD64
ARG TARGETOS=linux
ARG TARGETARCH=amd64
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build \
    -ldflags="-s -w -extldflags '-static'" \
    -trimpath \
    -a \
    -installsuffix cgo \
    -o server \
    ./cmd/server

# Verify the binary is statically linked
RUN file server | grep -q "statically linked" || echo "Warning: Binary may not be fully static"

# -----------------------------------------------------------------------------
# Stage 3: Final Runtime Image
# -----------------------------------------------------------------------------
FROM alpine:3.24

# Metadata
LABEL maintainer="Schul-Orga Team"
LABEL description="Production image for Schul-Orga"
LABEL version="5.1.2"

# Install runtime dependencies:
# - ca-certificates: Required for HTTPS/TLS (SMTP, external APIs)
# - tzdata: Required for correct timezone handling
RUN apk add --no-cache \
    ca-certificates \
    tzdata \
    && rm -rf /var/cache/apk/*

# Set timezone (can be overridden via TZ environment variable)
ENV TZ=Europe/Berlin

# Create non-root user and group
# Using fixed UID/GID for consistency across deployments
ARG APP_USER=appuser
ARG APP_UID=10001
ARG APP_GID=10001

RUN addgroup -g ${APP_GID} -S ${APP_USER} \
    && adduser -u ${APP_UID} -S -G ${APP_USER} -h /app -s /sbin/nologin ${APP_USER}

# Create application directories with correct ownership
WORKDIR /app
RUN mkdir -p /app/uploads /app/dist \
    && chown -R ${APP_USER}:${APP_USER} /app

# Copy backend binary from builder
COPY --from=backend-builder --chown=${APP_USER}:${APP_USER} /app/backend/server /app/server

# Copy frontend build artifacts from builder
COPY --from=frontend-builder --chown=${APP_USER}:${APP_USER} /app/frontend/dist /app/dist

# Der Commit, aus dem dieses Image gebaut wurde – update.sh prüft ihn nach dem
# Deploy gegen das Arbeitsverzeichnis ("gesund heißt nicht aktuell").
ARG GIT_COMMIT=""
ENV GIT_COMMIT=${GIT_COMMIT}

# Environment variables (defaults, override in docker-compose or .env)
ENV PORT=8080
ENV STATIC_DIR=/app/dist
ENV UPLOAD_DIR=/app/uploads
ENV ENV=production

# Health check
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:${PORT}/api/health || exit 1

# Expose application port
EXPOSE 8080

# Switch to non-root user (SECURITY: Never run as root in production)
USER ${APP_USER}

# Run the application
CMD ["./server"]
