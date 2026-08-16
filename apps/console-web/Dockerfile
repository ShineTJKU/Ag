# ── Build stage ─────────────────────────────────────────────
FROM node:20-alpine AS builder

WORKDIR /app

# Install dependencies first (layer caching). postinstall 脚本依赖 scripts/，
# 因此先复制 package*.json 与 scripts，再 npm ci。
COPY package*.json ./
COPY scripts ./scripts
RUN npm ci

# Copy source and build production bundle
COPY . .
RUN npm run build

# ── Runtime stage ───────────────────────────────────────────
FROM nginx:alpine

ARG GIT_COMMIT=unknown
ARG VERSION=dev
ARG BUILD_TIME=unknown
LABEL org.opencontainers.image.title="AegisDrive Cloud Console" \
      org.opencontainers.image.description="AegisDrive Cloud Console (Vue SPA, nginx)" \
      org.opencontainers.image.vendor="AegisDrive" \
      org.opencontainers.image.revision="${GIT_COMMIT}" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.created="${BUILD_TIME}"

# Copy built static assets from builder
COPY --from=builder /app/dist /usr/share/nginx/html

# Copy SPA-aware nginx server config (try_files fallback to /index.html)
COPY nginx.conf /etc/nginx/conf.d/default.conf

EXPOSE 80

# nginx:alpine ships busybox wget — real healthcheck for the compose dependency
# graph (was missing; compose used an invalid node -e probe). -Y off bypasses
# any injected HTTP proxy (Docker Desktop) so the probe always hits nginx.
HEALTHCHECK --interval=30s --timeout=10s --retries=3 --start-period=10s \
  CMD wget -Y off -q -O /dev/null http://127.0.0.1/ || exit 1

CMD ["nginx", "-g", "daemon off;"]
