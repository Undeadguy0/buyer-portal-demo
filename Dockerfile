# syntax=docker/dockerfile:1

# Stage 1: Build Vue 3 frontend with live Go API enabled
FROM node:22-alpine AS frontend-builder
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY index.html vite.config.ts tsconfig.json tsconfig.app.json tsconfig.node.json ./
COPY src ./src
COPY public ./public
ENV VITE_BASE=/
ENV VITE_ENABLE_API=true
RUN npm run build

# Stage 2: Build static Go backend binary (pure-Go SQLite, CGO_ENABLED=0)
FROM golang:1.23-alpine AS backend-builder
WORKDIR /src/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend ./
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/buyer-portal ./cmd/server

# Stage 3: Minimal runtime with Typst + Cyrillic fonts
FROM debian:bookworm-slim AS runtime
ARG TARGETARCH
ARG TYPST_VERSION=0.13.1

RUN apt-get update && apt-get install -y --no-install-recommends     ca-certificates     curl     fonts-dejavu-core     fonts-liberation     xz-utils     && rm -rf /var/lib/apt/lists/*

# Install official Typst binary for amd64 or arm64
RUN set -eux;     case "${TARGETARCH}" in       amd64) TYPST_ARCH="x86_64-unknown-linux-musl" ;;       arm64) TYPST_ARCH="aarch64-unknown-linux-musl" ;;       *) echo "Unsupported arch: ${TARGETARCH}" >&2; exit 1 ;;     esac;     curl -fsSL "https://github.com/typst/typst/releases/download/v${TYPST_VERSION}/typst-${TYPST_ARCH}.tar.xz"       | tar -xJ --strip-components=1 -C /usr/local/bin "typst-${TYPST_ARCH}/typst";     chmod +x /usr/local/bin/typst;     typst --version

RUN useradd --system --uid 10001 --create-home app     && mkdir -p /app/static /app/templates /app/data /data     && chown -R app:app /app /data

WORKDIR /app
COPY --from=backend-builder /out/buyer-portal /usr/local/bin/buyer-portal
COPY --from=frontend-builder /src/dist /app/static
COPY templates/invoice.typ /app/templates/invoice.typ
COPY src/data/order.json /app/data/order.json

USER app
EXPOSE 8080

ENV PORT=8080     DB_PATH=/data/portal.db     INTERNAL_API_KEY=dev-internal-key     TYPST_ROOT=/app/templates     TYPST_TEMPLATE=invoice.typ     SEED_PATH=/app/data/order.json     STATIC_DIR=/app/static

HEALTHCHECK --interval=15s --timeout=3s --start-period=5s --retries=3   CMD curl -fsS http://127.0.0.1:8080/healthz || exit 1

ENTRYPOINT ["/usr/local/bin/buyer-portal"]
